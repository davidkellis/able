package able.prog;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Base64;
import java.util.concurrent.ConcurrentHashMap;

/** Source metadata is read only on publication or an uncaught error. */
public final class Diagnostics {
    private Diagnostics() {}
    private static final ConcurrentHashMap<String, String[]> sources = new ConcurrentHashMap<>();

    public static void register(Class<?> program) {
        ClassLoader loader = program.getClassLoader();
        String name = loader == null ? "" : loader.getName();
        sources.computeIfAbsent(name == null ? "" : name, ignored -> {
            ArrayList<String> positions = new ArrayList<>();
            positions.add("");
            // A parent-first resource lookup could select another artifact's
            // unrelated numeric site IDs. Read the defining JAR directly.
            try {
                var location = program.getProtectionDomain().getCodeSource().getLocation();
                var resource = new java.net.URL("jar:" + location.toExternalForm() + "!/META-INF/able-source-sites");
                try (var input = resource.openStream();
                     var reader = new BufferedReader(new InputStreamReader(input, StandardCharsets.UTF_8))) {
                    if (!"ABLE-SOURCE-SITES-1".equals(reader.readLine())) return new String[0];
                    for (String line; (line = reader.readLine()) != null;) {
                        positions.add(new String(Base64.getDecoder().decode(line), StandardCharsets.UTF_8));
                    }
                }
            } catch (Exception unavailable) {
                return new String[0];
            }
            return positions.toArray(String[]::new);
        });
    }

    public static void uncaught(Throwable error, Class<?> program) {
        register(program);
        if (error instanceof StackOverflowError) {
            // Spec leaves stack exhaustion open; it ends the program like an
            // uncaught error, naming the deepest Able call site only.
            stackOverflow(error);
            return;
        }
        String message = message(error);
        if (message == null) {
            error.printStackTrace(System.err);
            return;
        }
        boolean first = true;
        for (StackTraceElement frame : error.getStackTrace()) {
            if ((!frame.getClassName().equals("able.prog.Program") &&
                 !frame.getClassName().startsWith("able.prog.Program$ArgumentProfile$")) ||
                frame.getMethodName().equals("main")) continue;
            String loader = frame.getClassLoaderName();
            String[] positions = sources.get(loader == null ? "" : loader);
            int site = frame.getLineNumber();
            if (positions == null || site <= 0 || site >= positions.length) continue;
            for (String position : positions[site].split("\n")) {
                System.err.println((first ? "runtime: " : "note: ") + position +
                                   (first ? " " + message : " called from here"));
                first = false;
            }
        }
        if (first) System.err.println("runtime: " + message);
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

    private static void stackOverflow(Throwable error) {
        String message = "stack overflow: recursion exceeded the " + DeepStacks.stackText() + " stack";
        for (StackTraceElement frame : error.getStackTrace()) {
            if (!frame.getClassName().equals("able.prog.Program")) continue;
            String loader = frame.getClassLoaderName();
            String[] positions = sources.get(loader == null ? "" : loader);
            int site = frame.getLineNumber();
            if (positions == null || site <= 0 || site >= positions.length) continue;
            System.err.println("runtime: " + positions[site].split("\n")[0] + " " + message);
            return;
        }
        System.err.println("runtime: " + message);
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
        if (value == null || !implementsInterface(value.getClass(), "Error")) return null;
        try {
            return (String) value.getClass().getMethod("message").invoke(value);
        } catch (ReflectiveOperationException unavailable) {
            return null;
        }
    }

    // Able interfaces compile to JVM interfaces named able.prog.<Name> or
    // able.prog.I_<package>_<Name>.
    private static boolean implementsInterface(Class<?> type, String name) {
        for (Class<?> current = type; current != null; current = current.getSuperclass()) {
            for (Class<?> iface : current.getInterfaces()) {
                String full = iface.getName();
                if (full.equals("able.prog." + name) || full.endsWith("_" + name) || implementsInterface(iface, name)) {
                    return true;
                }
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
