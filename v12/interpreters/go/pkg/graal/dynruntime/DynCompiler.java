package able.prog;

import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Semaphore;

/** Cold compiler admission; waiting virtual tasks release their carriers. */
public final class DynCompiler {
    private DynCompiler() {}
    private static final Semaphore slots = new Semaphore(1, true);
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

    static Result run(List<String> command) throws IOException, InterruptedException {
        try { slots.acquire(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        }
        Process process = null;
        try {
            if ("able".equals(ProcessState.environment("ABLEGRAAL_MODE"))) {
                command = new ArrayList<>(command);
                command.add(1, "__jvm-compile");
            }
            process = ProcessState.configure(new ProcessBuilder(command)).redirectErrorStream(true).start();
            byte[] output = process.getInputStream().readAllBytes();
            return new Result(process.waitFor(), output);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw interrupted;
        } finally {
            boolean interrupted = Thread.interrupted();
            if (process != null && process.isAlive()) {
                process.descendants().forEach(ProcessHandle::destroyForcibly);
                process.destroyForcibly();
                // Do not admit another compiler while this one still owns
                // memory. Preserve cancellation after reaping our own process.
                while (process.isAlive()) {
                    try { process.waitFor(); }
                    catch (InterruptedException failure) { interrupted = true; }
                }
            }
            slots.release();
            if (interrupted) Thread.currentThread().interrupt();
        }
    }
}
