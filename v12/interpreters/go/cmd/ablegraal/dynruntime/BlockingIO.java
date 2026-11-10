package able.prog;

import java.io.IOException;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.FutureTask;
import java.util.concurrent.ThreadFactory;

/** Isolate blocking filesystem syscalls from virtual-thread carriers. */
public final class BlockingIO {
    @FunctionalInterface public interface Operation<T> { T run() throws IOException; }
    private static final ThreadFactory factory = Thread.ofPlatform().daemon(true)
        .inheritInheritableThreadLocals(false).name("able-blocking-io-", 0).factory();
    private static final ExecutorService workers = Executors.newCachedThreadPool(body -> {
        Thread worker = factory.newThread(body);
        worker.setContextClassLoader(BlockingIO.class.getClassLoader());
        return worker;
    });
    private BlockingIO() {}

    public static <T> T call(Operation<T> operation) throws IOException {
        if (!Thread.currentThread().isVirtual()) return operation.run();
        FutureTask<T> work = new FutureTask<>(operation::run);
        workers.execute(work);
        boolean interrupted = false;
        try {
            for (;;) {
                try { return work.get(); }
                catch (InterruptedException cancellation) { interrupted = true; }
                catch (ExecutionException failure) {
                    Throwable cause = failure.getCause();
                    if (cause instanceof IOException io) throw io;
                    if (cause instanceof RuntimeException runtime) throw runtime;
                    if (cause instanceof java.lang.Error fatal) throw fatal;
                    throw new IOException(cause);
                }
            }
        } finally {
            // A native open may ignore interruption. Do not abandon an acquired
            // descriptor: return it to the original caller for normal cleanup.
            // Cancellation remains a request, not a join (§12.1.1/§12.2.3).
            if (interrupted) Thread.currentThread().interrupt();
        }
    }
}
