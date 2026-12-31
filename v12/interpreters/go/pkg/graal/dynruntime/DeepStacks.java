package able.prog;

import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.util.concurrent.Executor;
import java.util.concurrent.ForkJoinPool;
import java.util.concurrent.ForkJoinWorkerThread;
import java.util.concurrent.TimeUnit;

/**
 * Able recursion runs as deep as a Go goroutine (a 1 GiB stack). A virtual
 * thread runs on its carrier's stack, and the JDK's default carriers get the
 * small -Xss default. The entrypoint therefore runs as a virtual thread of a
 * scheduler configured exactly like the JDK default, whose carriers have
 * large stacks. Virtual threads started from a virtual thread inherit its
 * scheduler, so tasks, generators and wakers started by Able code run there
 * too. The jar manifest opens the JDK internals this needs; without them
 * (another launcher) the default scheduler is used unchanged.
 */
final class DeepStacks {
    // -Dable.stackMiB=N sets another size (tests use small stacks).
    static final long STACK_BYTES = Math.max(1, Long.getLong("able.stackMiB", 1024)) << 20;

    static String stackText() {
        long mib = STACK_BYTES >> 20;
        return mib % 1024 == 0 ? (mib >> 10) + " GiB" : mib + " MiB";
    }

    private DeepStacks() {}

    static Thread.Builder.OfVirtual virtualThreads() {
        // In executables of GraalVM CE 25.5 the JDK's virtual poller threads
        // now and then miss that a socket is ready, and its task sleeps for
        // ever. That also happens to plain Java, though less often than on this
        // scheduler. Platform threads as pollers do not miss it.
        if (NativeImage.IMAGE && System.getProperty("jdk.pollerMode") == null) System.setProperty("jdk.pollerMode", "1");
        try {
            Constructor<?> carrier = Class.forName("jdk.internal.misc.CarrierThread")
                    .getConstructor(ForkJoinPool.class);
            Field holder = Thread.class.getDeclaredField("holder");
            holder.setAccessible(true);
            Field stackSize = holder.getType().getDeclaredField("stackSize");
            stackSize.setAccessible(true);
            Constructor<?> builder = Class.forName("java.lang.ThreadBuilders$VirtualThreadBuilder")
                    .getDeclaredConstructor(Executor.class);
            builder.setAccessible(true);
            ForkJoinPool.ForkJoinWorkerThreadFactory factory = pool -> {
                try {
                    ForkJoinWorkerThread thread = (ForkJoinWorkerThread) carrier.newInstance(pool);
                    // Read when the carrier starts, like `new Thread(..., stackSize)`.
                    stackSize.setLong(holder.get(thread), STACK_BYTES);
                    return thread;
                } catch (ReflectiveOperationException unavailable) {
                    throw new IllegalStateException(unavailable);
                }
            };
            ForkJoinPool pool = scheduler(factory);
            var threads = (Thread.Builder.OfVirtual) builder.newInstance(pool);
            Spinning.scheduler = pool;
            return threads;
        } catch (Throwable unavailable) {
            return Thread.ofVirtual();
        }
    }

    // The JDK default scheduler's configuration (java.lang.VirtualThread).
    private static ForkJoinPool scheduler(ForkJoinPool.ForkJoinWorkerThreadFactory factory) {
        String parallelismValue = System.getProperty("jdk.virtualThreadScheduler.parallelism");
        String maxPoolSizeValue = System.getProperty("jdk.virtualThreadScheduler.maxPoolSize");
        String minRunnableValue = System.getProperty("jdk.virtualThreadScheduler.minRunnable");
        int parallelism = parallelismValue != null ? Integer.parseInt(parallelismValue)
                : Runtime.getRuntime().availableProcessors();
        int maxPoolSize;
        if (maxPoolSizeValue != null) {
            maxPoolSize = Integer.parseInt(maxPoolSizeValue);
            parallelism = Integer.min(parallelism, maxPoolSize);
        } else {
            maxPoolSize = Integer.max(parallelism, 256);
        }
        int minRunnable = minRunnableValue != null ? Integer.parseInt(minRunnableValue)
                : Integer.max(parallelism / 2, 1);
        Thread.UncaughtExceptionHandler handler = (thread, error) -> { };
        return new ForkJoinPool(parallelism, factory, handler, true,
                0, maxPoolSize, minRunnable, pool -> true, 30, TimeUnit.SECONDS);
    }
}
