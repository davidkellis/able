package able.prog;

import java.io.Closeable;
import java.io.IOException;
import java.nio.channels.Channels;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

/** Owned child processes, with exact POSIX exit/signal status and pipe handles. */
public final class NativeProcess {
    private static final ExecutorService reapers = Executors.newCachedThreadPool(
        Thread.ofPlatform().daemon(true).name("able-process-reaper-", 0).factory());
    private final int pid, pidfd;
    private final Object lock = new Object();
    private final CompletableFuture<int[]> exit = new CompletableFuture<>();
    public final Object stdin, stdout, stderr;

    private NativeProcess(int[] child, Object input, Object output, Object error) {
        pid = child[0]; pidfd = child[4]; stdin = input; stdout = output; stderr = error;
    }
    public static NativeProcess spawn(String command, String[] args, String cwd, String[] env, Object input, Object output, Object error) throws IOException {
        NativeOS.require();
        if (command.isEmpty()) throw new NativeOS.Failure("Other", "missing command");
        String executable = executable(command);
        String[] argv = new String[args.length+1]; argv[0] = command;
        System.arraycopy(args, 0, argv, 1, args.length);
        Path directory = cwd == null || cwd.isEmpty() ? ProcessState.directory() : ProcessState.resolve(cwd);
        Map<String,String> values = new LinkedHashMap<>();
        if (env == null) {
            ProcessState.environmentValues().forEach((name, value) -> values.put(name, name+"="+value));
            if (cwd != null && !cwd.isEmpty()) values.put("PWD", "PWD="+directory.toAbsolutePath().normalize());
        } else {
            for (String value : env) {
                if (value.indexOf(0) >= 0) throw new NativeOS.Failure("Other", "environment variable contains NUL");
                int equals = value.indexOf('=');
                values.put(equals < 0 ? value : value.substring(0, equals), value);
            }
        }
        int[] handles = {-1,-1,-1};
        Object[] given = {input, output, error};
        for (int i = 0; i < 3; i++) {
            if (given[i] != null) {
                handles[i] = NativeOS.descriptor(given[i]);
                if (handles[i] < 0) throw new NativeOS.Failure("Other", "invalid IoHandle");
            }
        }
        // A child that shares our stdout must write after what we printed.
        Console.flush();
        int[] child = NativeOS.spawn0(NativeOS.text(executable), NativeOS.texts(argv), NativeOS.texts(values.values().toArray(String[]::new)), NativeOS.text(directory.toString()), handles);
        Object[] streams = {input, output, error};
        boolean[] owned = {false,false,false};
        try {
            if (streams[0] == null) { streams[0] = Channels.newOutputStream(NativeOS.sink(child[1])); child[1] = -1; owned[0] = true; }
            if (streams[1] == null) { streams[1] = Channels.newInputStream(NativeOS.source(child[2])); child[2] = -1; owned[1] = true; }
            if (streams[2] == null) { streams[2] = Channels.newInputStream(NativeOS.source(child[3])); child[3] = -1; owned[2] = true; }
            NativeProcess process = new NativeProcess(child, streams[0], streams[1], streams[2]);
            reapers.execute(process::reap);
            return process;
        } catch (Throwable failure) {
            for (int i = 0; i < 3; i++) {
                if (owned[i]) try { ((Closeable)streams[i]).close(); } catch (Exception ignored) {}
                else if (child[i+1] >= 0) try { NativeOS.close0(child[i+1]); } catch (Exception ignored) {}
            }
            try { NativeOS.signal0(child[0], child[4], 9); NativeOS.await0(child[0]); NativeOS.reap0(child[0]); } catch (Exception ignored) {}
            if (child[4] >= 0) try { NativeOS.close0(child[4]); } catch (Exception ignored) {}
            if (failure instanceof IOException io) throw io;
            if (failure instanceof RuntimeException runtime) throw runtime;
            if (failure instanceof java.lang.Error fatal) throw fatal;
            throw new IOException(failure);
        }
    }
    private static String executable(String command) throws IOException {
        NativeOS.text(command);
        if (command.indexOf('/') >= 0) return command;
        String search = ProcessState.environment("PATH");
        boolean denied = false;
        if (search != null && !search.isEmpty()) {
            for (String entry : search.split(":", -1)) {
                Path spelling = Path.of(entry).resolve(command);
                Path candidate = ProcessState.resolve(spelling.toString());
                if (Files.exists(candidate)) {
                    if (!Files.isDirectory(candidate) && Files.isExecutable(candidate)) {
                        if (!spelling.isAbsolute()) throw new NativeOS.Failure("Other", "cannot run executable found relative to current directory");
                        return candidate.toString();
                    }
                    denied = true;
                }
            }
        }
        throw new NativeOS.Failure(denied ? "PermissionDenied" : "NotFound", "executable not found: "+command);
    }
    private void reap() {
        try {
            int[] status = NativeOS.await0(pid);
            synchronized (lock) { NativeOS.reap0(pid); exit.complete(status); closePidfd(); }
        } catch (Throwable error) {
            synchronized (lock) { exit.completeExceptionally(error); closePidfd(); }
        }
    }
    private void closePidfd() {
        if (pidfd >= 0) try { NativeOS.close0(pidfd); } catch (IOException ignored) {}
    }
    /** Waits for the end; a cancelled task stops waiting, and the process goes on. */
    public int[] waitStatus() throws IOException, InterruptedException {
        try { return exit.get().clone(); }
        catch (ExecutionException error) { throw failed(error); }
    }
    /** As waitStatus, but null if the process still runs after that time. */
    public int[] waitStatus(long nanos) throws IOException, InterruptedException {
        try { return exit.get(nanos, TimeUnit.NANOSECONDS).clone(); }
        catch (TimeoutException late) { return null; }
        catch (ExecutionException error) { throw failed(error); }
    }
    private static IOException failed(ExecutionException error) {
        return error.getCause() instanceof IOException io ? io : new IOException(error.getCause());
    }
    /**
     * Asks the process and all that it has started to end, and kills what is left
     * after `grace`. Returns when they have ended, also in a cancelled task, which
     * stays cancelled. A process that has detached itself is not touched.
     */
    public void end(long grace) {
        boolean cancelled = Thread.interrupted();
        long deadline = System.nanoTime() + grace;
        List<ProcessHandle> family = new ArrayList<>();
        try {
            ask(family, grace > 0);
            while (running(family) && System.nanoTime() - deadline < 0) cancelled |= pause();
            if (!running(family)) return;
            ask(family, false);
            // Killed processes end at once, unless the system itself is stuck.
            deadline = System.nanoTime() + 1_000_000_000L;
            while (running(family) && System.nanoTime() - deadline < 0) cancelled |= pause();
        } finally {
            if (cancelled) Thread.currentThread().interrupt();
        }
    }
    private static boolean pause() {
        try { Thread.sleep(1); return false; } catch (InterruptedException cancelled) { return true; }
    }
    /** Signals the process and its descendants, adding those to `family`, whose processes may have lost their parents. */
    private void ask(List<ProcessHandle> family, boolean politely) {
        for (ProcessHandle known : List.copyOf(family)) add(family, known);
        synchronized (lock) {
            if (!exit.isDone()) {
                ProcessHandle.of(pid).ifPresent(self -> add(family, self));
                try { NativeOS.signal0(pid, pidfd, politely ? 15 : 9); } catch (IOException ended) {}
            }
        }
        for (ProcessHandle each : family) {
            try { if (politely) each.destroy(); else each.destroyForcibly(); } catch (RuntimeException ended) {}
        }
    }
    private static void add(List<ProcessHandle> family, ProcessHandle parent) {
        parent.descendants().forEach(child -> { if (!family.contains(child)) family.add(child); });
    }
    private boolean running(List<ProcessHandle> family) {
        if (!exit.isDone()) return true;
        for (ProcessHandle each : family) if (each.isAlive() && !zombie(each.pid())) return true;
        return false;
    }
    /** Has ended, but its parent has not asked how; it may never do so. */
    private static boolean zombie(long pid) {
        try {
            String state = Files.readString(Path.of("/proc/" + pid + "/stat"), java.nio.charset.StandardCharsets.ISO_8859_1);
            return state.startsWith("Z", state.lastIndexOf(')') + 2);
        } catch (IOException | RuntimeException gone) { return false; }
    }
    /** The processes that a running call waits for, which end with the program. */
    private static final Map<NativeProcess, Long> kept = new ConcurrentHashMap<>();
    private static boolean hooked;
    /** Ends this process with the program, until `release`. */
    public void keep(long grace) {
        synchronized (kept) {
            if (!hooked) {
                try { Runtime.getRuntime().addShutdownHook(new Thread(NativeProcess::endKept, "able-process-end")); }
                catch (IllegalStateException ending) {}
                hooked = true;
            }
        }
        kept.put(this, grace);
    }
    public void release() { kept.remove(this); }
    private static void endKept() {
        List<Thread> enders = new ArrayList<>();
        kept.forEach((process, grace) -> enders.add(Thread.ofPlatform().daemon(true).start(() -> process.end(grace))));
        for (Thread ender : enders) try { ender.join(); } catch (InterruptedException ignored) {}
    }
    public void signal(String name) throws IOException {
        int signal = signalNumber(name);
        synchronized (lock) {
            if (exit.isDone()) throw new NativeOS.Failure("Other", "process already finished");
            NativeOS.signal0(pid, pidfd, signal);
        }
    }
    private static int signalNumber(String name) throws IOException {
        String value = name.toUpperCase(Locale.ROOT);
        if (value.startsWith("SIG")) value = value.substring(3);
        switch (value) {
            case "HUP": return 1;
            case "INT": return 2;
            case "QUIT": return 3;
            case "ABRT": return 6;
            case "KILL": return 9;
            case "PIPE": return 13;
            case "TERM": return 15;
            default:
                if (value.matches("[+-]?[0-9]+")) {
                    try { return (int)Long.parseLong(value); } catch (NumberFormatException ignored) {}
                }
                throw new NativeOS.Failure("Other", "unknown signal");
        }
    }
    public static NativeProcess handle(Object value) throws IOException {
        if (!(value instanceof NativeProcess process)) throw new NativeOS.Failure("Other", "invalid ProcHandle");
        return process;
    }
    public static String signalName(int number) {
        // Preserve the canonical Linux signal spelling/normalization contract.
        String[] names = {"", "HUP", "INT", "QUIT", "ILLEGAL_INSTRUCTION", "TRACE/BREAKPOINT_TRAP", "ABRT", "BUS_ERROR", "FLOATING_POINT_EXCEPTION", "KILL", "USER_DEFINED_SIGNAL_1", "SEGMENTATION_FAULT", "USER_DEFINED_SIGNAL_2", "PIPE", "ALARM_CLOCK", "TERM", "STACK_FAULT", "CHILD_EXITED", "CONTINUED", "STOPPED_(SIGNAL)", "STOPPED", "STOPPED_(TTY_INPUT)", "STOPPED_(TTY_OUTPUT)", "URGENT_I/O_CONDITION", "CPU_TIME_LIMIT_EXCEEDED", "FILE_SIZE_LIMIT_EXCEEDED", "VIRTUAL_TIMER_EXPIRED", "PROFILING_TIMER_EXPIRED", "WINDOW_CHANGED", "I/O_POSSIBLE", "POWER_FAILURE", "BAD_SYSTEM_CALL"};
        return number < names.length && number >= 0 ? names[number] : "SIGNAL_"+number;
    }
}
