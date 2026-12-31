package able.prog;

import java.util.concurrent.ForkJoinPool;

/**
 * How long a task that has to wait for another spins before it parks. Parking
 * and waking cost some microseconds, often in the operating system, and tasks
 * that work closely together wait for less than that. But a processor on which
 * a task spins is lost to the others: only an idle one may be used, and only
 * while no task is waiting for a processor.
 *
 * One object serves one kind of wait, such as the receivers of a channel. It
 * follows the success of past waits: where spinning is in vain it soon does
 * little of it, and now and then tries again in full. Time is counted in
 * processor pauses (20 to 40 ns on current machines), because reading the
 * clock can itself take a microsecond. The fields are heuristics without
 * locks: a lost update is harmless.
 */
final class Spinning {
    // Waiting for another task by spinning is futile on one processor.
    static final boolean PARALLEL = Runtime.getRuntime().availableProcessors() > 1
        && Integer.getInteger("jdk.virtualThreadScheduler.parallelism", 2) > 1;
    /** The scheduler of Able tasks (see DeepStacks); null when it is not known. */
    static volatile ForkJoinPool scheduler;

    private static final int LEAST = 32, MOST = 512;
    private int budget = 64, waits;
    long p0, p1, p2, p3, p4, p5, p6, p7; // away from other objects

    static void pause(int count) {
        for (int i = 0; i < count; i++) Thread.onSpinWait();
    }

    /** The number of pauses that the next wait may take. */
    int budget() {
        if (!PARALLEL) return 0;
        return (++waits & 31) == 0 ? MOST : budget;
    }
    void succeeded() { if (budget < MOST) budget <<= 1; }
    void failed() { if (budget > LEAST) budget >>= 1; }

    /**
     * Whether to give up instead of going on to `spent` pauses in all, because
     * a task is waiting for a processor. The first few pauses take less time
     * than a change of tasks, so they are free.
     */
    static boolean crowded(int spent) {
        if (spent < 16 || (spent & 15) != 0) return false;
        ForkJoinPool pool = scheduler;
        return pool == null || pool.getQueuedTaskCount() > 0 || pool.hasQueuedSubmissions();
    }
}
