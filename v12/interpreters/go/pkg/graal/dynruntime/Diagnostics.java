package able.prog;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.lang.ref.WeakReference;
import java.util.ArrayList;
import java.util.Base64;
import java.util.concurrent.ConcurrentHashMap;

/** Source metadata is read only on publication or an uncaught error. */
public final class Diagnostics {
    private Diagnostics() {}
    // The programs by the names of their loaders, which stack frames give.
    private static final ConcurrentHashMap<String, WeakReference<Class<?>>> programs = new ConcurrentHashMap<>();

    public static void register(Class<?> program) {
        programs.values().removeIf(known -> known.get() == null);
        programs.putIfAbsent(loaderName(NativeImage.IMAGE || program.getClassLoader() == null ? null : program.getClassLoader().getName()), new WeakReference<>(program));
    }

    /** The source positions of a program by site number, or null. */
    private static String[] positions(String loader) {
        var known = programs.get(loader);
        Class<?> program = known == null ? null : known.get();
        if (program == null) return null;
        ArrayList<String> positions = new ArrayList<>();
        positions.add("");
        // A parent-first resource lookup could select another artifact's
        // unrelated numeric site IDs. Read the defining JAR directly.
        try (var input = sites(program);
             var reader = new BufferedReader(new InputStreamReader(input, StandardCharsets.UTF_8))) {
            if (!"ABLE-SOURCE-SITES-1".equals(reader.readLine())) return null;
            for (String line; (line = reader.readLine()) != null;) {
                // "#CLASS" begins the sites of a class that numbers its own.
                positions.add(line.startsWith("#") ? line : new String(Base64.getDecoder().decode(line), StandardCharsets.UTF_8));
            }
        } catch (Exception unavailable) {
            return null;
        }
        return positions.toArray(String[]::new);
    }

    // A native executable has one program and no loaders to tell apart.
    private static String loaderName(String name) { return NativeImage.IMAGE || name == null ? "" : name; }

    private static java.io.InputStream sites(Class<?> program) throws java.io.IOException {
        if (NativeImage.IMAGE) return Diagnostics.class.getResourceAsStream("/META-INF/able-source-sites");
        var location = program.getProtectionDomain().getCodeSource().getLocation();
        return new java.net.URL("jar:" + location.toExternalForm() + "!/META-INF/able-source-sites").openStream();
    }

    public static void uncaught(Throwable error, Class<?> program) {
        register(program);
        if (error instanceof StackOverflowError) {
            stackOverflow(error);
            return;
        }
        String message = message(error);
        if (message == null) {
            error.printStackTrace(System.err);
            return;
        }
        boolean first = true;
        for (String position : positions(error)) {
            System.err.println((first ? "runtime: " : "note: ") + position +
                               (first ? " " + message : " called from here"));
            if (first) printCauses(raised(error));
            first = false;
        }
        if (first) {
            System.err.println("runtime: " + message);
            printCauses(raised(error));
        }
    }

    /**
     * The message about a failed task that nobody asked (spec 12.2.5), for a task
     * that was started at the site of the program, in the test if any.
     */
    static String taskFailure(Throwable error, Class<?> program, int site, String test) {
        register(program);
        StringBuilder text = new StringBuilder("Unhandled error in a task");
        if (test != null) text.append(" of the test \"").append(test).append('"');
        text.append(": ").append(failureText(error)).append('\n');
        boolean first = true;
        for (String position : positions(error)) {
            text.append(first ? "  at " : "  called from ").append(position).append('\n');
            if (first) for (String cause : causes(raised(error))) text.append("  caused by: ").append(cause).append('\n');
            first = false;
        }
        if (first) for (String cause : causes(raised(error))) text.append("  caused by: ").append(cause).append('\n');
        ClassLoader loader = program.getClassLoader();
        String[] sites = positions(loaderName(NativeImage.IMAGE || loader == null ? null : loader.getName()));
        if (sites != null && site > 0 && site < sites.length)
            text.append("  task started at ").append(sites[site].split("\n")[0]).append('\n');
        return text.toString();
    }

    /** What an error says; for a failure of the host, as FutureError does. */
    static String failureText(Throwable error) {
        if (error instanceof StackOverflowError) return STACK_OVERFLOW;
        String message = message(error);
        if (message == null) message = error.getMessage();
        return message == null ? error.getClass().getSimpleName() : message;
    }

    /** Where the error was raised, and the calls that led there. */
    private static ArrayList<String> positions(Throwable error) {
        ArrayList<String> found = new ArrayList<>();
        var known = new java.util.HashMap<String, String[]>();
        for (StackTraceElement frame : error.getStackTrace()) {
            if ((!ProgramParts.programClass(frame.getClassName()) &&
                 !frame.getClassName().startsWith("able.prog.Program$ArgumentProfile$")) ||
                frame.getMethodName().equals("main")) continue;
            String[] positions = known.computeIfAbsent(loaderName(frame.getClassLoaderName()), Diagnostics::positions);
            int site = frame.getLineNumber();
            if (positions == null || site <= 0 || site >= positions.length) continue;
            site += Math.max(0, java.util.Arrays.asList(positions).indexOf("#" + frame.getClassName()));
            found.addAll(java.util.Arrays.asList(positions[site].split("\n")));
        }
        return found;
    }

    private static final java.util.concurrent.atomic.AtomicBoolean overflowed = new java.util.concurrent.atomic.AtomicBoolean();

    /**
     * Handler of a recursive function's deepest frame. Reporting needs stack,
     * so a fresh thread reports and halts while this one waits. Should this
     * call overflow too, the caller frame's handler retries one frame higher.
     */
    public static java.lang.Error stackOverflow(StackOverflowError error, Class<?> program) {
        Thread reporter = new Thread(() -> {
            if (!overflowed.compareAndSet(false, true)) return;
            register(program);
            stackOverflow(error);
            System.out.flush();
            System.err.flush();
            Runtime.getRuntime().halt(1);
        }, "able-stack-overflow");
        reporter.start();
        // Parking would copy this deep virtual thread stack to the heap.
        for (;;) Thread.onSpinWait();
    }

    // Stack exhaustion is a fatal abort with the same single line and exit
    // status 1 on every backend; rescue cannot catch it.
    static final String STACK_OVERFLOW = "stack overflow: recursion too deep";

    private static void stackOverflow(Throwable error) {
        System.err.println(STACK_OVERFLOW);
    }

    // Exit status chosen by main's result (spec §15.3); 0 means "return normally".
    private static volatile int mainExitCode = 0;

    /** main returned an i32: that value is the exit code. */
    public static void mainReturned(long code) {
        mainExitCode = (int) code;
    }

    /** main returned a !void or !i32 value: an i32 or an Error. */
    public static void mainReturned(Object value) {
        Object payload = value;
        if (payload != null && payload.getClass().getName().equals("able.prog.Outcome")) {
            try {
                Class<?> outcome = payload.getClass();
                boolean ok = outcome.getField("ok").getBoolean(payload);
                payload = outcome.getField(ok ? "value" : "error").get(payload);
            } catch (ReflectiveOperationException unavailable) {
                return;
            }
        }
        if (payload instanceof Number code) {
            mainExitCode = code.intValue();
            return;
        }
        String message = errorMessage(payload);
        if (message != null) {
            System.err.println(message);
            printCauses(payload);
            mainExitCode = exitStatus(payload);
        }
    }

    public static int mainExitCode() {
        return mainExitCode;
    }

    /** Exit status of an exception no rescue handled: its ExitStatus or 1. */
    public static int exitCode(Throwable error) {
        if (!error.getClass().getName().equals("able.prog.Raised")) return 1;
        try {
            return exitStatus(error.getClass().getField("value").get(error));
        } catch (ReflectiveOperationException unavailable) {
            return 1;
        }
    }

    // The compiler emits ExitStatusTable.exitStatus for the ExitStatus
    // implementations it lowered. Reflection is confined to program exit.
    private static int exitStatus(Object value) {
        if (value == null) return 1;
        try {
            Class<?> table = Class.forName("able.prog.ExitStatusTable", true, value.getClass().getClassLoader());
            return (int) table.getMethod("exitStatus", Object.class).invoke(null, value);
        } catch (ReflectiveOperationException unavailable) {
            return 1;
        }
    }

    private static String errorMessage(Object value) {
        if (value == null || !isError(value.getClass())) return null;
        try {
            return (String) value.getClass().getMethod("message").invoke(value);
        } catch (ReflectiveOperationException unavailable) {
            return null;
        }
    }

    /** The error value of a raised exception, or null. */
    private static Object raised(Throwable error) {
        if (!error.getClass().getName().equals("able.prog.Raised")) return null;
        try {
            return error.getClass().getField("value").get(error);
        } catch (ReflectiveOperationException unavailable) {
            return null;
        }
    }

    /** Prints what caused an error, the cause of that, and so on (spec 15.3). */
    private static void printCauses(Object error) {
        for (String cause : causes(error)) System.err.println("caused by: " + cause);
    }

    private static ArrayList<String> causes(Object error) {
        ArrayList<String> found = new ArrayList<>();
        var seen = new java.util.IdentityHashMap<Object, Object>();
        try {
            while (error != null && seen.put(error, error) == null) {
                Object cause = error.getClass().getMethod("cause").invoke(error);
                if (cause == null || !cause.getClass().getField("ok").getBoolean(cause)) return found;
                error = cause.getClass().getField("value").get(cause);
                String message = errorMessage(error);
                if (message != null && !seen.containsKey(error)) found.add(message);
            }
        } catch (ReflectiveOperationException unavailable) { }
        return found;
    }

    // Able's Error compiles to able.prog.Error or able.prog.I_<package>_Error.
    // The full name is not written out: the jar of a program holds every class
    // that its code names so, here the support for run-time code with it.
    private static boolean isError(Class<?> type) {
        for (Class<?> current = type; current != null; current = current.getSuperclass()) {
            for (Class<?> face : current.getInterfaces()) {
                String name = face.getSimpleName();
                if (face.getPackageName().equals("able.prog") && (name.equals("Error") || name.endsWith("_Error")) || isError(face)) return true;
            }
        }
        return false;
    }

    private static String message(Throwable error) {
        if (error instanceof ArithmeticException) {
            return "/ by zero".equals(error.getMessage()) ? "division by zero" : "integer overflow";
        }
        if (!error.getClass().getName().equals("able.prog.Raised")) return null;
        // Error values may come from a dynamically compiled child artifact.
        // Reflection is confined to this uncaught diagnostic path.
        try {
            Object value = error.getClass().getField("value").get(error);
            return (String) value.getClass().getMethod("message").invoke(value);
        } catch (ReflectiveOperationException unavailable) {
            return null;
        }
    }
}
