package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.VarHandle;
import java.util.concurrent.ConcurrentLinkedQueue;
import java.util.concurrent.locks.AbstractQueuedSynchronizer;

/**
 * Able mutexes have Go-style, rather than JVM thread, ownership: any task may
 * unlock a held mutex. An uncontended lock or unlock is one compare-and-set;
 * contended lockers queue and park in the synchronizer, which lets newcomers
 * barge as Go's mutex does in its normal mode.
 *
 * A locker that finds the mutex locked keeps away from it for some
 * microseconds before each further look. Every look takes the cache line from
 * the task that is working with the mutex, so tasks that try again at once
 * slow down the very task they wait for, and take the mutex over after one or
 * two of its rounds. With the pause a short critical section stays on one
 * processor for many rounds. The first locker to wait queues without a pause:
 * a mutex that is seldom contended is usually free again by then.
 */
public final class Mutex {
    /** State 0 is unlocked, 1 is locked; there is no owner. */
    private static final class Sync extends AbstractQueuedSynchronizer {
        /** Processor pauses after a look in vain; together they take about as long as parking does. */
        private static final int KEEP_AWAY = Spinning.PARALLEL ? 64 : 0;

        boolean tryLock() { return getState() == 0 && compareAndSetState(0, 1); }
        /** The synchronizer calls this once more before it queues and parks a locker, and after each wake-up. */
        @Override protected boolean tryAcquire(int ignored) {
            if (tryLock()) return true;
            if (hasQueuedThreads()) Spinning.pause(KEEP_AWAY);
            return false;
        }
        @Override protected boolean tryRelease(int ignored) { return compareAndSetState(1, 0); }
        boolean held() { return getState() != 0; }
    }

    private static final VarHandle LISTENERS;
    static {
        try {
            LISTENERS = MethodHandles.lookup().findVarHandle(Mutex.class, "listeners", ConcurrentLinkedQueue.class);
        } catch (ReflectiveOperationException failure) {
            throw new ExceptionInInitializerError(failure);
        }
    }

    private final Sync sync = new Sync();
    /** Wakers of `await_lock` arms waiting for an unlock; made on first use. */
    private volatile ConcurrentLinkedQueue<Runnable> listeners;
    public static Mutex create() { return new Mutex(); }

    public void lock() {
        try { sync.acquireInterruptibly(1); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", "mutex lock interrupted");
        }
    }

    public void unlock() {
        if (!sync.release(1)) throw new KernelFailure("MutexUnlocked", "unlock of unlocked mutex");
        ConcurrentLinkedQueue<Runnable> waiting = listeners;
        if (waiting != null && !waiting.isEmpty()) wake(waiting);
    }

    private static void wake(ConcurrentLinkedQueue<Runnable> waiting) {
        Runnable waker;
        while ((waker = waiting.poll()) != null) {
            try { waker.run(); } catch (Throwable ignored) { }
        }
    }

    /**
     * Runs `waker` once the mutex is (or becomes) unlocked. The waker is added
     * before the state is read again and `unlock` releases before it looks for
     * wakers, so one of the two sees the other; whichever removes the waker
     * from the queue runs it, so it runs exactly once.
     */
    public Runnable register(Runnable waker) {
        if (!sync.held()) {
            waker.run();
            return () -> {};
        }
        ConcurrentLinkedQueue<Runnable> waiting = listeners;
        if (waiting == null) {
            ConcurrentLinkedQueue<Runnable> created = new ConcurrentLinkedQueue<>();
            waiting = LISTENERS.compareAndSet(this, null, created) ? created : listeners;
        }
        waiting.add(waker);
        if (!sync.held() && waiting.remove(waker)) {
            waker.run();
            return () -> {};
        }
        ConcurrentLinkedQueue<Runnable> registered = waiting;
        return () -> registered.remove(waker);
    }
    public boolean awaitLockReady() { return !sync.held(); }
    public boolean tryLock() { return sync.tryLock(); }
}
