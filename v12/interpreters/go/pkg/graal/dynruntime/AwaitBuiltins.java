package able.prog;

import java.util.concurrent.ScheduledThreadPoolExecutor;
import java.util.concurrent.TimeUnit;
import java.util.function.Function;

/** Kernel constructors; callbacks run on commit in the awaiting Able task. */
public final class AwaitBuiltins {
    private static final Runnable noCancellation = () -> {};
    private static final ScheduledThreadPoolExecutor timers = timers();

    private AwaitBuiltins() {}

    private static ScheduledThreadPoolExecutor timers() {
        var executor = new ScheduledThreadPoolExecutor(1, action -> {
            var thread = new Thread(action, "able-await-timers");
            thread.setDaemon(true);
            return thread;
        });
        executor.setRemoveOnCancelPolicy(true);
        return executor;
    }

    public static AwaitProtocol.Arm defaultArm(Function<Object,Object> callback) {
        return new Default(callback);
    }

    public static AwaitProtocol.Arm sleep(long milliseconds, Function<Object,Object> callback) {
        return new Sleep(Math.max(0, milliseconds), callback);
    }

    private static final class Default implements AwaitProtocol.Arm {
        private final Function<Object,Object> callback;
        Default(Function<Object,Object> callback) { this.callback = callback; }
        public boolean isReady() { return true; }
        public boolean isDefault() { return true; }
        public Runnable register(Runnable waker) { return noCancellation; }
        public Object commit() { return callback.apply(null); }
    }

    private static final class Sleep implements AwaitProtocol.Arm {
        private final long started = System.nanoTime();
        private final long nanoseconds;
        private final Function<Object,Object> callback;
        Sleep(long milliseconds, Function<Object,Object> callback) {
            nanoseconds = TimeUnit.MILLISECONDS.toNanos(milliseconds);
            this.callback = callback;
        }
        private long remaining() {
            long elapsed = System.nanoTime() - started;
            return elapsed >= nanoseconds ? 0 : nanoseconds - elapsed;
        }
        public boolean isReady() { return remaining() == 0; }
        public boolean isDefault() { return false; }
        public Runnable register(Runnable waker) {
            long delay = remaining();
            if (delay == 0) {
                waker.run();
                return noCancellation;
            }
            // A user-provided waker can block. It must not hold up unrelated
            // timer notifications or run the selected arm's callback here.
            var registration = timers.schedule(() -> Thread.startVirtualThread(waker), delay, TimeUnit.NANOSECONDS);
            return () -> registration.cancel(false);
        }
        public Object commit() { return callback.apply(null); }
    }
}
