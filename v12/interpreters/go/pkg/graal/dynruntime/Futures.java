package able.prog;

import java.lang.invoke.CallSite;
import java.lang.invoke.ConstantCallSite;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.SwitchPoint;
import java.util.concurrent.Callable;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CancellationException;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.concurrent.atomic.AtomicIntegerFieldUpdater;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.locks.LockSupport;
import java.util.ArrayList;

/** Shared scheduler capabilities, including across dynamic class loaders. */
public final class Futures {
    private static final ConcurrentHashMap<Task<?>, Thread> pending = new ConcurrentHashMap<>();
    private static final AtomicInteger activeTasks = new AtomicInteger();
    private static final ThreadLocal<Task<?>> current = new ThreadLocal<>();
    private static final SwitchPoint singleTask = new SwitchPoint();
    private static final long quantumNanos = 1_000_000;
    /** The most polls between two looks at the clock. */
    private static final int MAX_SKIPPED_POLLS = 16;
    private static final class PollBudget {
        long looked = System.nanoTime(), deadline = looked + quantumNanos;
        int stride = 1, left = 1;
    }
    private static final ThreadLocal<PollBudget> polling = ThreadLocal.withInitial(PollBudget::new);
    /**
     * `pollTask`, behind a handle that is on purpose not final. A compiler
     * cannot inline through it, so a loop is compiled without the scheduler
     * code behind Thread.yield, which took Graal 300 ms instead of 10 for the
     * first hot loop of a program with tasks.
     */
    private static MethodHandle pollTask;
    static {
        try {
            pollTask = MethodHandles.lookup().findStatic(Futures.class, "pollTask", MethodType.methodType(void.class));
        } catch (ReflectiveOperationException failure) { throw new ExceptionInInitializerError(failure); }
    }
    public static final Object AWAIT_RETRY = new Object();

    private Futures() {}

    static Object generatorContext() { return current.get(); }

    static void restoreGeneratorContext(Object context) {
        if (context == null) current.remove();
        else current.set((Task<?>) context);
    }

    static void generatorThread(Object context, Thread thread) {
        if (context instanceof Task<?> task && task.registered) pending.replace(task, thread);
    }

    public static boolean awaitRetry(Object value) { return value == AWAIT_RETRY; }

    public static Runnable register(FutureTask<?> future, Runnable waker) {
        if (future instanceof Task<?> task) return task.register(waker);
        Thread waiter = Thread.startVirtualThread(() -> {
            try { future.get(); }
            catch (InterruptedException cancelled) { return; }
            catch (ExecutionException | CancellationException terminal) { }
            waker.run();
        });
        return waiter::interrupt;
    }

    public static void awaitPause() {
        if (Thread.currentThread().isInterrupted())
            throw new Failure("await interrupted", new InterruptedException());
        LockSupport.parkNanos(1_000_000);
        if (Thread.currentThread().isInterrupted())
            throw new Failure("await interrupted", new InterruptedException());
    }

    public static void runMain(Runnable main) throws Throwable {
        FutureTask<Void> entry = new FutureTask<>(main, null);
        DeepStacks.virtualThreads().start(entry);
        value(entry);
    }

    public static <T> FutureTask<T> start(Callable<T> body) {
        if (body instanceof OpenSpawn.PureCallable) return startInline(body);
        enablePolling();
        Task<T> task = new Task<>(body,false,true);
        Thread thread = Thread.ofVirtual().unstarted(task);
        task.scheduled = thread;
        // Count before publishing runnable work. Polls need only an exact
        // presence check, without summing the map's striped counters.
        activeTasks.incrementAndGet();
        pending.put(task, thread);
        try { thread.start(); }
        catch (Throwable error) { retire(task); throw error; }
        return task;
    }

    public static <T> FutureTask<T> startInline(Callable<T> body) {
        // Only closed, pure, bounded bodies reach this lane. Running such a
        // task before returning its already terminal handle is observationally
        // a permitted child-first schedule. It creates no additional runnable
        // work, so the single-thread polling assumption remains valid.
        Task<T> task = new Task<>(body,true,false);
        task.runEager(body);
        return task;
    }

    public static <T> FutureTask<T> startBounded(Callable<T> body) {
        // A closed bounded body may inspect its own task context. Its handle
        // cannot escape before this child-first schedule reaches completion.
        // No independent runnable work is created. The proof excludes handles,
        // shared effects and queue inspection; only the private task context
        // needs installing for cancellation/yield helpers.
        Task<T> task = new Task<>(body, false, false);
        task.runEager(body);
        return task;
    }

    public static <T> FutureTask<T> startJoined(Callable<T> body) {
        // The next caller operation unconditionally joins this fresh handle.
        // The compiler proves the native body cannot suspend or invoke user
        // callbacks. Shared mutations remain real; this is not a pure task.
        // Keep child context and terminal Future publication, including errors.
        Task<T> task = new Task<>(body, false, false);
        task.runEager(body);
        return task;
    }

    // Negative means there is no asynchronous context; the lowerer raises an
    // Able FutureError, rather than exposing a Java bookkeeping exception.
    public static int cancelled() {
        Task<?> task = current.get();
        return task == null ? -1 : task.isCancelled() ? 1 : 0;
    }

    public static void yield() {
        Task<?> task = current.get();
        Thread caller = Thread.currentThread();
        if (task == null) { Thread.yield(); return; }
        Thread root = task.root;
        if (root != caller && root.isVirtual() && root.getState() == Thread.State.RUNNABLE) {
            Thread.yield();
            return;
        }
        int active = activeTasks.get();
        if (active == 0 || (task.registered && active == 1)) return;
        for (var entry : pending.entrySet()) {
            Thread other = entry.getValue();
            if (other == caller) continue;
            Thread.State state = other.getState();
            if (!entry.getKey().started || state == Thread.State.NEW || state == Thread.State.RUNNABLE) {
                Thread.yield();
                return;
            }
        }
    }

    public static int status(FutureTask<?> task) {
        return switch (task.state()) {
            case RUNNING -> 0;
            case SUCCESS -> 1;
            case CANCELLED -> 2;
            case FAILED -> 3;
        };
    }

    // The Error the task's body raised, or null for any other failure.
    private static Object raisedError(Throwable error) {
        if (!error.getClass().getName().equals("able.prog.Raised")) return null;
        // Reading immutable failure data also works across dynamic loaders.
        try { return error.getClass().getField("value").get(error); }
        catch (ReflectiveOperationException absent) { return null; }
    }

    // Also valid in the entrypoint. Backedge polls must not change the public
    // helpers' requirement for an asynchronous task context.
    public static void poll() {
        // There is no other Able work to schedule when the registry is empty.
        if (activeTasks.get() == 0) return;
        try { pollTask.invokeExact(); }
        catch (RuntimeException | java.lang.Error failure) { throw failure; }
        catch (Throwable impossible) { throw new AssertionError(impossible); }
    }

    // Bounded compiler polls preserve progress without remounting a short CPU
    // worker at every arithmetic-loop boundary. Some hosts take a microsecond
    // to read the clock, as long as a short loop takes from poll to poll, so
    // polls in quick succession share a look at it.
    private static void pollTask() {
        PollBudget budget = polling.get();
        if (--budget.left > 0) return;
        long now = System.nanoTime();
        if (now - budget.looked > quantumNanos / 8) budget.stride = 1;
        else if (budget.stride < MAX_SKIPPED_POLLS) budget.stride <<= 1;
        budget.left = budget.stride;
        budget.looked = now;
        if (now - budget.deadline >= 0) {
            budget.deadline = now + quantumNanos;
            Thread.yield();
        }
    }

    public static CallSite bootstrapPoll(MethodHandles.Lookup caller, String name, MethodType type) {
        if (!type.equals(MethodType.methodType(boolean.class))) throw new IllegalArgumentException("invalid poll signature");
        return new ConstantCallSite(singleTask.guardWithTest(
                MethodHandles.constant(boolean.class, false), MethodHandles.constant(boolean.class, true)));
    }

    private static void enablePolling() {
        if (!singleTask.hasBeenInvalidated()) SwitchPoint.invalidateAll(new SwitchPoint[]{singleTask});
    }

    private static void retire(Task<?> task) {
        if (pending.remove(task) != null) activeTasks.decrementAndGet();
    }

    public static Object value(FutureTask<?> task) throws Throwable {
        try { return task.get(); }
        catch (CancellationException cancelled) { throw new Failure("Future cancelled", cancelled); }
        catch (ExecutionException failed) {
            // Implicit value view re-raises the original memoized failure.
            if (failed.getCause() != null) throw failed.getCause();
            throw new Failure("future failed", failed);
        }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new Failure("future wait interrupted", interrupted);
        }
    }

    public static final class Observed {
        public final boolean ok;
        public final Object value;
        /** The Error the body raised; when null, the other fields tell the failure. */
        public Object raised;
        /** The operation of an arithmetic overflow. */
        public String overflow;
        /** The text of a FutureError: cancellation or a failure of the host. */
        public final String error;
        private Observed(boolean ok, Object value, String error) {
            this.ok = ok;
            this.value = value;
            this.error = error;
        }
        private static Observed failed(Throwable failure) {
            String message = failure.getMessage();
            Observed observed = new Observed(false, null,
                    "Future failed: " + (message == null ? failure.getClass().getSimpleName() : message));
            observed.raised = raisedError(failure);
            if (failure instanceof ArithmeticException arithmetic) observed.overflow = Numerics.overflowOperation(arithmetic);
            return observed;
        }
    }

    // The explicit handle protocol returns the task's error as a value. It runs
    // no user code. Implicit evaluation stays on value(), which rethrows it.
    public static Observed observe(FutureTask<?> task) {
        try { return new Observed(true, task.get(), null); }
        catch (CancellationException cancelled) {
            return new Observed(false, null, "Future cancelled");
        }
        catch (ExecutionException failed) {
            return Observed.failed(failed.getCause() == null ? failed : failed.getCause());
        }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            return new Observed(false, null, "future wait interrupted");
        }
    }

    public static final class Failure extends KernelFailure {
        Failure(String message, Throwable cause) { super("FutureError", message); initCause(cause); }
    }

    public static void flush() {
        Thread caller = Thread.currentThread();
        for (;;) {
            boolean runnable = false;
            for (var entry : pending.entrySet()) {
                Thread thread = entry.getValue();
                if (thread == caller) continue;
                Thread.State state = thread.getState();
                if (!entry.getKey().started || state == Thread.State.NEW || state == Thread.State.RUNNABLE) {
                    runnable = true;
                    break;
                }
            }
            // Blocked host operations do not prevent the diagnostic drain
            // from returning. This helper is never a synchronization primitive.
            if (!runnable) return;
            LockSupport.parkNanos(10_000);
        }
    }

    private static final class Task<T> extends FutureTask<T> {
        private static final AtomicIntegerFieldUpdater<Task> claim = AtomicIntegerFieldUpdater.newUpdater(Task.class,"claimed");
        private volatile int claimed;
        final boolean inline;
        final boolean registered;
        final Thread root;
        Thread scheduled;
        volatile boolean started;
        private volatile ArrayList<Runnable> listeners;
        Runnable register(Runnable waker) {
            synchronized (this) {
                if (!isDone()) {
                    if (listeners == null) listeners = new ArrayList<>();
                    listeners.add(waker);
                    return () -> {
                        synchronized (this) {
                            if (listeners != null) listeners.remove(waker);
                        }
                    };
                }
            }
            waker.run();
            return () -> {};
        }
        @Override protected void done() {
            if (listeners == null) return;
            ArrayList<Runnable> ready;
            synchronized (this) { ready = listeners; listeners = null; }
            if (ready != null)
                for (Runnable waker : ready) {
                    try { waker.run(); } catch (Throwable ignored) { }
                }
        }
        Task(Callable<T> body,boolean inline,boolean registered) {
            super(body);
            this.inline=inline;
            this.registered=registered;
            Task<?> parent = inline ? null : current.get();
            this.root = inline ? null : parent == null ? Thread.currentThread() : parent.root;
        }
        @Override public void run() {
            if (!claim.compareAndSet(this,0,1)) return;
            // Pure bounded bodies cannot inspect task context or publish their
            // handle while running. They need no registry or context mutation.
            Thread runner = Thread.currentThread();
            boolean ownedThread = registered && scheduled == runner;
            Task<?> parent=inline || ownedThread ? null : current.get();
            if (registered) {
                // start() already registered this logical virtual thread.
                // A host invoking FutureTask.run() can claim it on another
                // thread; only that path needs to replace the registry entry.
                if (!ownedThread) pending.replace(this,runner);
                scheduled = null;
            }
            if (!inline) current.set(this);
            started = true;
            try { super.run(); }
            finally {
                // The owned virtual thread has no prior task context and
                // terminates after this runnable. Borrowed threads restore it.
                if (!inline && !ownedThread) current.set(parent);
                if (registered) retire(this);
            }
        }
        void runEager(Callable<T> body) {
            // The handle has not escaped, and no other thread can run or
            // cancel it. Keep FutureTask's terminal publication/memoization,
            // without its independently scheduled runner-claim protocol.
            Task<?> parent = inline ? null : current.get();
            if (!inline) current.set(this);
            try {
                try { set(body.call()); }
                catch (Throwable error) { setException(error); }
            } finally {
                if (!inline) current.set(parent);
            }
        }
        @Override protected void setException(Throwable error) {
            // Inlining a wait must not add the waiting task's source frames
            // to the asynchronous task's original memoized failure.
            StackTraceElement[] trace=error.getStackTrace();
            for (int i=0;i<trace.length;i++) {
                if (trace[i].getClassName().equals(Task.class.getName()) &&
                        (trace[i].getMethodName().equals("run") || trace[i].getMethodName().equals("runEager"))) {
                    error.setStackTrace(java.util.Arrays.copyOf(trace,i+1));
                    break;
                }
            }
            super.setException(error);
        }
    }
}
