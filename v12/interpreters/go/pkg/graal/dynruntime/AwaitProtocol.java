package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.locks.LockSupport;

/** Shared readiness protocol; generated adapters retain Able nominal identity. */
public final class AwaitProtocol {
    public interface Arm {
        boolean isReady() throws Throwable;
        boolean isDefault() throws Throwable;
        Runnable register(Runnable waker) throws Throwable;
        Object commit() throws Throwable;
    }

    // Native rendezvous claims the peer's whole selection, rather than just
    // one channel registration. A losing arm can never consume a payload.
    interface Choice extends Runnable {
        boolean claim(Object reservation);
        boolean available(Object reservation);
        Thread owner();
    }

    private static final ThreadLocal<Choice> registering = new ThreadLocal<>();
    static Choice registrationChoice(Runnable waker) {
        Choice ambient = registering.get();
        return ambient != null ? ambient : waker instanceof Choice choice ? choice : null;
    }
    private static Runnable register(Arm arm, Choice choice) throws Throwable {
        Choice parent = registering.get();
        registering.set(choice);
        try { return arm.register(choice); }
        finally {
            if (parent == null) registering.remove(); else registering.set(parent);
        }
    }

    public interface WakeBridge { Runnable runnable(); }
    public static Runnable unwrapWaker(Object function, Runnable adapter) {
        return function instanceof WakeBridge bridge ? bridge.runnable() : adapter;
    }

    private static final class Retry extends RuntimeException {
        Retry() { super(null, null, false, false); }
    }
    private static final Retry retry = new Retry();
    public static Object committed(Object value) {
        if (Futures.awaitRetry(value)) throw retry;
        return value;
    }
    private static Object commit(Arm arm) throws Throwable {
        try { return arm.commit(); }
        catch (Retry stale) { return Futures.AWAIT_RETRY; }
    }

    private static final AtomicInteger cursor = new AtomicInteger();

    private AwaitProtocol() {}

    public static Object choose(Arm[] supplied) throws Throwable {
        return chooseCollected(supplied.clone());
    }

    // Compiler callers transfer a fresh private array, already collected before
    // any protocol calls. Source mutations cannot reach this selection snapshot.
    public static Object chooseCollected(Arm[] arms) throws Throwable {
        if (arms.length == 0)
            throw new KernelFailure("FutureError", "nothing to wait for: the list is empty");
        boolean[] defaults = new boolean[arms.length];
        int fallback = -1;
        for (int i = 0; i < arms.length; i++) {
            if (arms[i] == null)
                throw new KernelFailure("FutureError", "await arm is nil");
            if (defaults[i] = arms[i].isDefault()) {
                if (fallback >= 0)
                    throw new KernelFailure("FutureError", "await accepts at most one default arm");
                fallback = i;
            }
        }
        int[] ready = new int[arms.length];
        for (;;) {
            checkCancellation();
            int winner = select(arms, defaults, ready);
            if (winner < 0) winner = fallback >= 0 ? fallback : settle(arms, defaults, ready);
            if (winner >= 0) {
                Object value = commit(arms[winner]);
                if (!Futures.awaitRetry(value)) return value;
                continue;
            }
            Object value = NativeImage.IMAGE ? waitFor(arms, defaults, ready) : (Object) waitFor.invokeExact(arms, defaults, ready);
            if (!Futures.awaitRetry(value)) return value;
        }
    }

    private static MethodHandle waitFor = SlowPath.of(MethodHandles.lookup(), // not final, see SlowPath
        "waitFor", Object.class, Arm[].class, boolean[].class, int[].class);

    /** Registers with every arm and parks; the value of the winner, or AWAIT_RETRY when another task was faster. */
    private static Object waitFor(Arm[] arms, boolean[] defaults, int[] ready) throws Throwable {
        Signal signal = new Signal(Thread.currentThread());
        Runnable[] registrations = new Runnable[arms.length];
        try {
            for (int i = 0; i < arms.length; i++)
                if (!defaults[i]) registrations[i] = register(arms[i], signal.choice(i));
            // Readiness can change between the initial probe and register.
            // Probe again before parking, even for an arm that did not
            // observe that earlier transition when installing its waker.
            for (;;) {
                checkCancellation();
                int winner = signal.selected.get();
                if (winner < 0) {
                    winner = select(arms, defaults, ready);
                    if (winner >= 0) winner = signal.select(winner);
                }
                if (winner >= 0) {
                    cancel(registrations, winner);
                    return commit(arms[winner]);
                }
                // Retire stale one-shot registrations only if no native
                // peer claimed one while readiness was being probed.
                if (signal.fired && signal.retireIfUnselected()) return Futures.AWAIT_RETRY;
                if (signal.fired) continue;
                if (!signal.spin()) LockSupport.park(signal);
            }
        } finally {
            signal.retire();
            signal.active = false;
            // Every wake retires its registrations. Another task can consume
            // the resource before our next probe; a new wait needs new ones.
            cancel(registrations, -1);
        }
    }

    private static final Spinning settling = new Spinning();
    private static final int LOOK = 16;
    /**
     * Waits a few microseconds for an arm to become ready; -1 if none did. To
     * register with every channel, be woken and withdraw again costs more than
     * most waits between tasks that work closely together. The looks are some
     * pauses apart, as each takes cache lines from the tasks awaited.
     */
    private static int settle(Arm[] arms, boolean[] defaults, int[] ready) throws Throwable {
        for (int spent = LOOK, budget = settling.budget(); spent <= budget; spent += LOOK) {
            if (Spinning.crowded(spent)) return -1;
            Spinning.pause(LOOK);
            int winner = select(arms, defaults, ready);
            if (winner >= 0) {
                settling.succeeded();
                return winner;
            }
        }
        settling.failed();
        return -1;
    }

    private static int select(Arm[] arms, boolean[] defaults, int[] ready) throws Throwable {
        int count = 0;
        for (int i = 0; i < arms.length; i++)
            if (!defaults[i] && arms[i].isReady()) ready[count++] = i;
        if (count == 0) return -1;
        if (count == 1) return ready[0];
        return ready[Math.floorMod(cursor.getAndIncrement(), count)];
    }

    private static void checkCancellation() {
        if (Thread.currentThread().isInterrupted() || Futures.cancelled() > 0)
            throw new Futures.Failure("await interrupted", new InterruptedException());
    }

    private static void cancel(Runnable[] registrations, int keep) {
        for (int i = 0; i < registrations.length; i++) {
            if (i == keep) continue;
            Runnable registration = registrations[i];
            registrations[i] = null;
            if (registration != null) {
                // Cleanup attempts every registration, matching the Go
                // reference. A cancel callback cannot hide the original error.
                try { registration.run(); } catch (Throwable ignored) { }
            }
        }
    }

    private static final class Signal implements Runnable {
        private final Thread waiter;
        final AtomicInteger selected = new AtomicInteger(-1);
        private Object reservation;
        volatile boolean active = true;
        volatile boolean fired;
        private boolean spun;
        private static final Spinning spinning = new Spinning();
        /** Waits a little for a waker, once; true when one has fired. */
        boolean spin() {
            if (spun) return false;
            spun = true;
            for (int i = 0, budget = spinning.budget(); i < budget; i++) {
                if (fired) { spinning.succeeded(); return true; }
                if (Spinning.crowded(i)) return false;
                Thread.onSpinWait();
            }
            spinning.failed();
            return false;
        }
        Signal(Thread waiter) { this.waiter = waiter; }
        Choice choice(int index) {
            return new Choice() {
                public boolean claim(Object resource) {
                    synchronized (Signal.this) {
                        int winner = selected.get();
                        if (winner != -1 && winner != index) return false;
                        if (reservation != null && reservation != resource) return false;
                        reservation = resource;
                        selected.set(index);
                        return true;
                    }
                }
                public boolean available(Object resource) {
                    synchronized (Signal.this) {
                        int winner = selected.get();
                        return (winner == -1 || winner == index) && (reservation == null || reservation == resource);
                    }
                }
                public Thread owner() { return waiter; }
                public void run() { Signal.this.run(); }
            };
        }
        synchronized int select(int index) {
            if (selected.get() == -1) selected.set(index);
            return selected.get();
        }
        synchronized boolean retireIfUnselected() {
            if (selected.get() != -1) return false;
            selected.set(-2);
            return true;
        }
        synchronized void retire() { selected.set(-2); }
        @Override public void run() {
            if (active) {
                fired = true;
                LockSupport.unpark(waiter);
            }
        }
    }
}
