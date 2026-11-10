package able.prog;

import java.util.concurrent.locks.Condition;
import java.util.concurrent.locks.ReentrantLock;
import java.util.ArrayList;

/** Able mutexes have Go-style, rather than JVM thread, ownership. */
public final class Mutex {
    private final ReentrantLock state = new ReentrantLock();
    private final Condition changed = state.newCondition();
    private volatile boolean held;
    private ArrayList<Runnable> listeners;
    public static Mutex create() { return new Mutex(); }

    public void lock() {
        try { state.lockInterruptibly(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", "mutex lock interrupted");
        }
        try {
            while (held) changed.await();
            held = true;
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", "mutex lock interrupted");
        } finally { state.unlock(); }
    }

    public void unlock() {
        ArrayList<Runnable> ready = null;
        state.lock();
        try {
            if (!held) throw new KernelFailure("MutexUnlocked", "unlock of unlocked mutex");
            held = false;
            changed.signal();
            ready = listeners;
            listeners = null;
        } finally { state.unlock(); }
        if (ready != null)
            for (Runnable waker : ready) {
                try { waker.run(); } catch (Throwable ignored) { }
            }
    }
    public Runnable register(Runnable waker) {
        state.lock();
        try {
            if (held) {
                if (listeners == null) listeners = new ArrayList<>();
                listeners.add(waker);
                return () -> {
                    state.lock();
                    try { if (listeners != null) listeners.remove(waker); }
                    finally { state.unlock(); }
                };
            }
        } finally { state.unlock(); }
        waker.run();
        return () -> {};
    }
    public boolean awaitLockReady() { return !held; }
    public boolean tryLock() {
        state.lock();
        try {
            if (held) return false;
            held = true;
            return true;
        } finally { state.unlock(); }
    }
}
