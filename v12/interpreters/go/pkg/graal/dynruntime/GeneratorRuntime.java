package able.prog;

import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.locks.LockSupport;

/** Stackful suspension for generator bodies, including ordinary callbacks. */
public abstract class GeneratorRuntime implements Runnable, AutoCloseable {
    private static final int NEW = 0, RUNNING = 1, YIELDED = 2, DONE = 3;
    private volatile int phase = NEW;
    private volatile boolean stopping;
    private volatile Thread consumer;
    private Thread producer;
    private volatile Throwable failure;
    private final AtomicBoolean busy = new AtomicBoolean();
    private volatile Object taskContext;
    private final Replacements.Resumer replacements = new Replacements.Resumer();

    protected abstract void execute();
    protected boolean direct() { return false; }
    protected boolean step() { throw new AssertionError("missing generator continuation"); }

    public static void closeObject(Object value) {
        if (value instanceof AutoCloseable resource) {
            try { resource.close(); }
            catch (Throwable error) { GeneratorRuntime.<RuntimeException>raise(error); }
        }
    }

    public final boolean advance() {
        if (!busy.compareAndSet(false, true))
            throw new KernelFailure("GeneratorError", "iterator.next re-entered while suspended at yield");
        try {
            if (phase == DONE) return false;
            consumer = Thread.currentThread();
            if (direct()) {
                phase = RUNNING;
                try {
                    boolean yielded = step();
                    phase = yielded ? YIELDED : DONE;
                    return yielded;
                } catch (Throwable error) {
                    phase = DONE;
                    return GeneratorRuntime.<RuntimeException, Boolean>raiseValue(error);
                }
            }
            taskContext = Futures.generatorContext();
            replacements.resume();
            phase = RUNNING;
            if (producer == null) {
                producer = Thread.ofVirtual().unstarted(this);
                producer.start();
            } else {
                LockSupport.unpark(producer);
            }
            boolean interrupted = waitForProducer(false);
            if (failure != null) propagateFailure();
            if (interrupted) throw new KernelFailure("GeneratorError", "generator wait interrupted");
            return phase == YIELDED;
        } finally {
            busy.set(false);
        }
    }

    public final void requireActive() {
        if (Thread.currentThread() != producer && !(direct() && phase == RUNNING && Thread.currentThread() == consumer))
            throw new KernelFailure("GeneratorError", "generator driver used outside its body");
        if (stopping) throw new Stop();
    }

    public final void publish() {
        requireActive();
        Futures.restoreGeneratorContext(null);
        Futures.generatorThread(taskContext, consumer);
        phase = YIELDED;
        LockSupport.unpark(consumer);
        while (phase == YIELDED && !stopping) LockSupport.park(this);
        Futures.restoreGeneratorContext(taskContext);
        Futures.generatorThread(taskContext, producer);
        if (stopping) throw new Stop();
    }

    public final void stop() {
        if (Thread.currentThread() != producer)
            throw new KernelFailure("GeneratorError", "generator driver used outside its body");
        throw new Stop();
    }

    public final void close() {
        if (Thread.currentThread() == producer) throw new Stop();
        if (!busy.compareAndSet(false, true))
            throw new KernelFailure("GeneratorError", "generator is already running");
        try {
            if (phase == DONE) return;
            if (producer == null) { phase = DONE; return; }
            consumer = Thread.currentThread();
            taskContext = Futures.generatorContext();
            replacements.resume();
            // The producer may see this and finish before it is unparked, so
            // only it may change the phase from here on.
            stopping = true;
            LockSupport.unpark(producer);
            waitForProducer(true);
            if (failure != null) propagateFailure();
        } finally {
            busy.set(false);
        }
    }

    @Override public final void run() {
        Futures.restoreGeneratorContext(taskContext);
        Futures.generatorThread(taskContext, producer);
        Replacements.start(replacements);
        try { execute(); }
        catch (Stop stopped) { }
        catch (Throwable error) { failure = error; }
        finally {
            Futures.restoreGeneratorContext(null);
            Futures.generatorThread(taskContext, consumer);
            phase = DONE;
            LockSupport.unpark(consumer);
        }
    }

    private boolean waitForProducer(boolean closing) {
        boolean interrupted = false;
        for (;;) {
            if (Thread.interrupted()) {
                interrupted = true;
                closing = true;
                stopping = true;
                producer.interrupt();
                LockSupport.unpark(producer);
            }
            if (phase != RUNNING && (!closing || phase == DONE)) break;
            LockSupport.park(this);
        }
        if (interrupted) Thread.currentThread().interrupt();
        return interrupted;
    }

    private void propagateFailure() {
        // Suspension split the JVM stack. Retain the original failure and its
        // producer frames, then attach the consumer's source call chain.
        StackTraceElement[] origin = failure.getStackTrace();
        StackTraceElement[] caller = Thread.currentThread().getStackTrace();
        StackTraceElement[] combined = java.util.Arrays.copyOf(origin, origin.length + caller.length);
        System.arraycopy(caller, 0, combined, origin.length, caller.length);
        failure.setStackTrace(combined);
        GeneratorRuntime.<RuntimeException>raise(failure);
    }

    @SuppressWarnings("unchecked")
    private static <E extends Throwable> void raise(Throwable error) throws E { throw (E) error; }

    @SuppressWarnings("unchecked")
    private static <E extends Throwable, T> T raiseValue(Throwable error) throws E { throw (E) error; }

    // Able rescue catches language/runtime exceptions; ensure catches all exits.
    private static final class Stop extends java.lang.Error {
        Stop() { super(null, null, false, false); }
    }
}
