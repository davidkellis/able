package able.prog;

import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Semaphore;

/** Cold compiler admission; waiting virtual tasks release their carriers. */
public final class DynCompiler {
    private DynCompiler() {}
    // Each may hold a gigabyte while it compiles.
    private static final Semaphore slots = new Semaphore(2, true);
    record Result(int exit, byte[] output) {}

    /** Explains a missing ABLEGRAAL, using the launcher's reason when it gave one. */
    static String missing() {
        String reason = ProcessState.environment("ABLEGRAAL_UNAVAILABLE");
        if (reason != null && !reason.isEmpty()) return reason;
        return "no Able compiler for dynamic compilation: ABLEGRAAL is not set";
    }

    static String message(byte[] output) {
        return new String(output, java.nio.charset.StandardCharsets.UTF_8).strip();
    }

    /**
     * Runs the compiler in a process that later requests use again, or with
     * ABLE_GRAAL_SERVE=off in one of its own.
     */
    static Result run(List<String> command) throws IOException, InterruptedException {
        try { slots.acquire(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        }
        try {
            var compiler = new ArrayList<>(command.subList(0, 1));
            if ("able".equals(ProcessState.environment("ABLEGRAAL_MODE"))) compiler.add("__jvm-compile");
            var arguments = command.subList(1, command.size());
            if (!"off".equals(ProcessState.environment("ABLE_GRAAL_SERVE"))) return CompilerServer.compile(compiler, arguments);
            compiler.addAll(arguments);
            return once(compiler);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        } finally { slots.release(); }
    }

    private static Result once(List<String> command) throws IOException, InterruptedException {
        Process process = ProcessState.configure(new ProcessBuilder(command)).redirectErrorStream(true).start();
        try {
            byte[] output = process.getInputStream().readAllBytes();
            return new Result(process.waitFor(), output);
        } finally { end(process); }
    }

    /**
     * Ends our own process and waits for its end: the next compiler must not
     * start while this one still owns memory. Keeps the caller's interruption.
     */
    static void end(Process process) {
        boolean interrupted = Thread.interrupted();
        if (process.isAlive()) {
            process.descendants().forEach(ProcessHandle::destroyForcibly);
            process.destroyForcibly();
            while (process.isAlive()) {
                try { process.waitFor(); }
                catch (InterruptedException failure) { interrupted = true; }
            }
        }
        if (interrupted) Thread.currentThread().interrupt();
    }
}
