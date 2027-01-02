package able.prog;

import java.lang.ref.Cleaner;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * Failed tasks that nobody has asked for their result (spec 12.2.5). Nothing
 * here runs, or is loaded, before a task fails: tasks that succeed pay nothing.
 */
public final class TaskFailures {
    private TaskFailures() {}

    /** Those that somebody may still ask, the oldest first. */
    private static final LinkedHashSet<Failure> open = new LinkedHashSet<>();
    private static Cleaner cleaner;
    private static boolean hooked;
    private static volatile Inbox inbox;

    /** What a task's failure tells, without the task, which may be collected. */
    static final class Failure implements Runnable {
        final Throwable error;
        final Class<?> program;
        final int site;
        final Scope scope;
        private boolean settled;
        private Cleaner.Cleanable watch;

        Failure(Throwable error, Class<?> program, int site, Scope scope) {
            this.error = error;
            this.program = program;
            this.site = site;
            this.scope = scope;
        }

        private synchronized boolean claim() {
            if (settled) return false;
            return settled = true;
        }

        /** Somebody has seen the failure. */
        void settle() {
            if (claim()) forget();
        }

        /** Nobody can ask any more. */
        void report() {
            if (!claim()) return;
            forget();
            Inbox handled = inbox;
            if (handled == null || !handled.add(this)) print();
        }

        private void forget() {
            synchronized (open) { open.remove(this); }
            Cleaner.Cleanable watched;
            synchronized (this) { watched = watch; watch = null; }
            if (watched != null) watched.clean(); // runs report, which finds the claim
        }

        /** The task has been collected. */
        @Override public void run() { report(); }

        String text() {
            return Diagnostics.taskFailure(error, program, site, scope == null ? null : scope.test);
        }

        void print() { System.err.print(text()); }
    }

    /** The task has failed, and somebody may still ask it. */
    static void failed(Object task, Failure failure) {
        if (!atEnd()) { // the program is ending: nobody will ask
            failure.report();
            return;
        }
        synchronized (open) {
            open.add(failure);
            if (cleaner == null) cleaner = Cleaner.create();
        }
        Cleaner.Cleanable watch = cleaner.register(task, failure);
        synchronized (failure) {
            if (!failure.settled) {
                failure.watch = watch;
                return;
            }
        }
        failure.forget(); // it was asked meanwhile
        watch.clean();
    }

    /** Has the rest reported when the program ends, by itself or with `exit`. */
    private static boolean atEnd() {
        synchronized (open) {
            if (hooked) return true;
            Console.install(); // a host may not have; it needs a shutdown hook of its own
            try { Runtime.getRuntime().addShutdownHook(new Thread(TaskFailures::end, "able-task-failures")); }
            catch (IllegalStateException ending) { return false; }
            return hooked = true;
        }
    }

    private static void end() {
        reportAll(null);
        Inbox handled = inbox;
        if (handled != null) handled.finish();
        Console.flush();
    }

    private static void reportAll(Scope scope) {
        ArrayList<Failure> rest = new ArrayList<>();
        synchronized (open) {
            for (Failure failure : open) if (scope == null || failure.scope == scope) rest.add(failure);
        }
        for (Failure failure : rest) failure.report();
    }

    // ---- The tests of `able test`

    /** A running test: the failures of the tasks that it starts belong to it. */
    public static final class Scope {
        final String test;
        private final Scope outer;
        private Scope(String test, Scope outer) { this.test = test; this.outer = outer; }
    }

    public static Object beginTest(String name) {
        Scope scope = new Scope(name, Futures.scope());
        Futures.scope(scope);
        return scope;
    }

    public static void endTest(Object test) {
        Scope scope = (Scope) test;
        Futures.scope(scope.outer);
        reportAll(scope);
    }

    // ---- A handler of the program

    /** The failures that wait for the handler, which a task of its own runs. */
    public static final class Inbox {
        private static final Failure CLOSED = new Failure(null, null, 0, null);
        private final LinkedBlockingQueue<Failure> waiting = new LinkedBlockingQueue<>();
        /** Those waiting and the one that the handler has. */
        private final AtomicInteger unfinished = new AtomicInteger();
        private volatile Thread worker;
        private Failure taken;
        private boolean closed;

        synchronized boolean add(Failure failure) {
            if (closed) return false;
            atEnd();
            unfinished.incrementAndGet();
            waiting.add(failure);
            return true;
        }

        private synchronized void close() {
            closed = true;
            waiting.add(CLOSED);
        }

        private boolean next() {
            worker = Thread.currentThread();
            if (taken != null) unfinished.decrementAndGet();
            taken = null;
            for (;;) {
                try {
                    Failure next = waiting.take();
                    if (next == CLOSED) return false;
                    taken = next;
                    return true;
                } catch (InterruptedException ignored) { }
            }
        }

        /** Waits for the handler, unless it is itself what ends the program. */
        private void finish() {
            long limit = System.nanoTime() + 5_000_000_000L;
            while (unfinished.get() > 0 && System.nanoTime() < limit) {
                Thread handling = worker;
                if (handling != null)
                    for (StackTraceElement frame : handling.getStackTrace())
                        if (frame.getClassName().equals("java.lang.Runtime") && frame.getMethodName().equals("exit")) return;
                try { Thread.sleep(1); } catch (InterruptedException stop) { return; }
            }
        }
    }

    /** Later failures go to this inbox, no longer to the one before. */
    public static synchronized Object handle() {
        Inbox before = inbox;
        inbox = new Inbox();
        if (before != null) before.close();
        return inbox;
    }

    /** Waits for the next failure; false once another handler has taken over. */
    public static boolean next(Object handled) { return ((Inbox) handled).next(); }

    public static String text(Object handled) { return ((Inbox) handled).taken.text(); }

    /** Throws the error that the task failed with. */
    public static void raise(Object handled) throws Exception {
        Throwable error = ((Inbox) handled).taken.error;
        if (error instanceof Exception raised && error.getClass().getName().equals("able.prog.Raised")) throw raised;
        throw new RuntimeException(Diagnostics.failureText(error));
    }

    /** The handler failed: its failure and the one that it was given are printed. */
    public static void refused(Object handled, String problem) {
        System.err.print("The handler of failed tasks failed: " + problem + "\n" + text(handled));
    }
}
