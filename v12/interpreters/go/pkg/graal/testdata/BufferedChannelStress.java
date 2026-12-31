package able.prog;

import java.util.ArrayList;
import java.util.List;
import java.util.SplittableRandom;
import java.util.concurrent.Callable;
import java.util.concurrent.FutureTask;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicIntegerArray;
import java.util.concurrent.locks.LockSupport;

/**
 * Randomized races on channels, most of them buffered. Each check would hang (a lost
 * wake-up), lose or duplicate a value, break the per-sender order, or see an
 * unpublished payload if the protocol in BufferedChannel or Chan were wrong.
 * usage: BufferedChannelStress MILLISECONDS [seed]
 */
public final class BufferedChannelStress {
    private static final int[] CAPACITIES = {0, 1, 1, 2, 3, 7, 16, 17, 40, 200};

    private static final boolean ONE_CARRIER = Integer.getInteger("jdk.virtualThreadScheduler.parallelism", 2) == 1;
    // Two tasks that only yield can starve a third on a single carrier.
    private static void pause() {
        if (ONE_CARRIER) LockSupport.parkNanos(1_000); else Thread.yield();
    }

    /** Written with plain stores before the send, read after the receive. */
    private static final class Item {
        int sender, number, check;
        Item(int sender, int number) {
            this.sender = sender;
            this.number = number;
            check = sender * 31 + number;
        }
    }
    private static void check(boolean value, String message) {
        if (!value) throw new AssertionError(message);
    }
    private static <T> FutureTask<T> start(List<Thread> threads, Callable<T> body) {
        FutureTask<T> task = new FutureTask<>(body);
        Thread thread = Thread.startVirtualThread(task);
        if (threads != null) threads.add(thread);
        return task;
    }
    private static <T> T finish(FutureTask<T> task, String what) throws Exception {
        try { return task.get(20, TimeUnit.SECONDS); }
        catch (TimeoutException stuck) { throw new AssertionError(what + " hung: lost wake-up"); }
    }
    private static Object payload(Object received) { return ((Chan.Received) received).value; }

    private static AwaitProtocol.Arm arm(Chan channel, boolean sending, Object value) {
        return new AwaitProtocol.Arm() {
            public boolean isReady() {
                return sending ? channel.awaitSendReady(this) : channel.awaitRecvReady(this);
            }
            public boolean isDefault() { return false; }
            public Runnable register(Runnable waker) { return channel.registerAwait(this, sending, value, waker); }
            public Object commit() {
                if (!sending) return channel.commitAwaitReceive(this);
                return channel.commitAwaitSend(this, value) ? "sent" : Futures.AWAIT_RETRY;
            }
        };
    }
    // Two tasks that only try never meet on a channel without a buffer.
    private static int way(SplittableRandom random, int capacity) {
        int way = Math.max(0, random.nextInt(6) - 3);
        return capacity == 0 && way == 1 ? 0 : way;
    }
    /** Sends in one of the ways a program can. */
    private static void send(Chan channel, Object value, int way) throws Exception {
        if (way == 1) while (!channel.trySend(value)) pause();
        else if (way == 2) choose(arm(channel, true, value));
        else channel.send(value);
    }
    /** The received wrapper, or null when the channel is closed and drained. */
    private static Object receive(Chan channel, int way) throws Exception {
        if (way == 1) {
            for (;;) {
                Object value = channel.tryAwaitReceive();
                if (!Futures.awaitRetry(value)) return value;
                pause();
            }
        }
        return way == 2 ? choose(arm(channel, false, null)) : channel.receive();
    }
    private static Object choose(AwaitProtocol.Arm arm) throws Exception {
        try { return AwaitProtocol.choose(new AwaitProtocol.Arm[]{arm}); }
        catch (Exception | java.lang.Error failure) { throw failure; }
        catch (Throwable failure) { throw new AssertionError(failure); }
    }

    /** Every value arrives once, in its sender's order; close ends every receiver. */
    private static void deliver(SplittableRandom random) throws Exception {
        int capacity = CAPACITIES[random.nextInt(CAPACITIES.length)];
        Chan channel = Chan.create(capacity);
        int senders = 1 + random.nextInt(6), receivers = 1 + random.nextInt(6), count = 50 + random.nextInt(400);
        AtomicIntegerArray seen = new AtomicIntegerArray(senders * count);
        List<FutureTask<Object>> sending = new ArrayList<>(), receiving = new ArrayList<>();
        for (int r = 0; r < receivers; r++) {
            int way = way(random, capacity);
            receiving.add(start(null, () -> {
                int[] last = new int[senders];
                java.util.Arrays.fill(last, -1);
                for (Object got; (got = receive(channel, way)) != null; ) {
                    Item item = (Item) payload(got);
                    check(item.check == item.sender * 31 + item.number, "unpublished payload");
                    check(item.number > last[item.sender], "a sender's values were reordered");
                    last[item.sender] = item.number;
                    seen.incrementAndGet(item.sender * count + item.number);
                }
                return null;
            }));
        }
        for (int s = 0; s < senders; s++) {
            int sender = s, way = way(random, capacity);
            sending.add(start(null, () -> {
                for (int i = 0; i < count; i++) send(channel, new Item(sender, i), way);
                return null;
            }));
        }
        for (var task : sending) finish(task, "sender");
        channel.close();
        for (var task : receiving) finish(task, "receiver");
        for (int i = 0; i < seen.length(); i++) check(seen.get(i) == 1, "value lost or duplicated");
    }

    /**
     * Tasks are cancelled at random while others use the channel. A cancelled
     * task must hand on a wake-up it was given: the rest still finish. A send
     * succeeds exactly when its value arrives.
     */
    private static void cancel(SplittableRandom random) throws Exception {
        Chan channel = Chan.createLong(CAPACITIES[random.nextInt(4)]);
        int pairs = 4 + random.nextInt(12);
        AtomicInteger sent = new AtomicInteger(), received = new AtomicInteger();
        List<Thread> victims = new ArrayList<>();
        List<FutureTask<Object>> doomed = new ArrayList<>();
        for (int i = 0; i < pairs; i++) {
            boolean sender = random.nextBoolean();
            doomed.add(start(victims, () -> {
                try {
                    for (;;) {
                        if (sender) { channel.send(1L); sent.incrementAndGet(); }
                        else { channel.receive(); received.incrementAndGet(); }
                    }
                } catch (KernelFailure expected) {
                    check(expected.type.equals("FutureError") && Thread.currentThread().isInterrupted(), "wrong cancellation");
                    return null;
                }
            }));
        }
        int each = 100;
        List<FutureTask<Object>> steady = new ArrayList<>();
        for (int i = 0; i < 2; i++) {
            steady.add(start(null, () -> {
                for (int n = 0; n < each; n++) { channel.send(2L); sent.incrementAndGet(); }
                return null;
            }));
            steady.add(start(null, () -> {
                for (int n = 0; n < each; n++) { channel.receive(); received.incrementAndGet(); }
                return null;
            }));
        }
        // The victims alone may leave the channel empty or full for the
        // others, so the main task evens it out until these are done.
        for (int i = victims.size(); i-- > 0; ) {
            if (random.nextInt(3) == 0) Thread.yield();
            victims.get(i).interrupt();
        }
        for (var task : doomed) finish(task, "cancelled task");
        long limit = System.nanoTime() + TimeUnit.SECONDS.toNanos(20);
        for (var task : steady) {
            while (!task.isDone()) {
                check(System.nanoTime() < limit, "a survivor hung: lost wake-up");
                if (!steady.get(1).isDone() || !steady.get(3).isDone()) {
                    if (channel.trySend(3L)) sent.incrementAndGet();
                }
                if (!steady.get(0).isDone() || !steady.get(2).isDone()) {
                    if (channel.tryReceive() != null) received.incrementAndGet();
                }
                Thread.yield();
            }
            task.get();
        }
        while (channel.tryReceive() != null) received.incrementAndGet();
        check(sent.get() == received.get(), "sent " + sent + " but received " + received);
    }

    /** Exactly one parked task per value: a wake-up given to a cancelled one must move on. */
    private static void handOn(SplittableRandom random) throws Exception {
        boolean sending = random.nextBoolean();
        Chan channel = Chan.createLong(1);
        if (sending) channel.send(0L);
        List<Thread> threads = new ArrayList<>();
        FutureTask<Object>[] tasks = new FutureTask[3];
        for (int i = 0; i < tasks.length; i++)
            tasks[i] = start(threads, () -> {
                try {
                    if (sending) channel.send(1L); else channel.receive();
                    return "done";
                } catch (KernelFailure cancelled) { return "cancelled"; }
            });
        while (threads.get(0).getState() != Thread.State.WAITING) Thread.onSpinWait();
        int spin = random.nextInt(200);
        FutureTask<Object> canceller = start(null, () -> {
            for (int i = 0; i < spin; i++) Thread.onSpinWait();
            threads.get(0).interrupt();
            return null;
        });
        int moved = 0;
        // One operation at a time: the next only once the last was answered.
        for (int i = 0; i < 2; i++) {
            if (sending) channel.receive(); else channel.send(5L);
            int want = ++moved;
            long limit = System.nanoTime() + TimeUnit.SECONDS.toNanos(20);
            for (;;) {
                int done = 0;
                for (var task : tasks) if (task.isDone() && task.get().equals("done")) done++;
                if (done >= want) break;
                check(System.nanoTime() < limit, "no parked task took the turn");
                Thread.onSpinWait();
            }
        }
        finish(canceller, "canceller");
        channel.close();
        for (var task : tasks) try { finish(task, "parked task"); } catch (java.util.concurrent.ExecutionException closed) { }
    }

    /** Raw kernel values: the primitive shape appears while a receiver drains, and the ring grows. */
    private static void shapes(SplittableRandom random) throws Exception {
        Chan channel = Chan.createSemantic(1 + random.nextInt(300));
        int count = 1000, first = random.nextInt(40), every = 2 + random.nextInt(5);
        var sender = start(null, () -> {
            for (int i = 0; i < count; i++) {
                boolean number = i >= first && i % every != 0;
                Object value = number ? (Object) (long) i : "text " + i;
                channel.send(new FieldValue(value, number ? "i64" : "String", number ? 1 : 5, false, true, null, null));
            }
            channel.close();
            return null;
        });
        var receiver = start(null, () -> {
            int i = 0;
            for (Object got; (got = channel.receive()) != null; i++) {
                boolean number = i >= first && i % every != 0;
                FieldValue value = (FieldValue) payload(got);
                check(value.value.equals(number ? (Object) (long) i : "text " + i)
                    && value.identity.equals(number ? "i64" : "String") && value.truth, "raw value " + i + " changed");
            }
            return i;
        });
        finish(sender, "raw sender");
        check(finish(receiver, "raw receiver") == count, "raw values were lost");
    }

    /** Senders race close(): what was accepted is received, the rest is refused. */
    private static void close(SplittableRandom random) throws Exception {
        Chan channel = Chan.create(CAPACITIES[random.nextInt(CAPACITIES.length)]);
        AtomicInteger sent = new AtomicInteger(), received = new AtomicInteger();
        List<FutureTask<Object>> tasks = new ArrayList<>();
        for (int i = 0; i < 4; i++)
            tasks.add(start(null, () -> {
                try { for (;;) { channel.send("v"); sent.incrementAndGet(); } }
                catch (KernelFailure refused) {
                    check(refused.type.equals("ChannelSendOnClosed"), "wrong close failure");
                    return null;
                }
            }));
        for (int i = 0; i < 3; i++)
            tasks.add(start(null, () -> {
                while (channel.receive() != null) received.incrementAndGet();
                return null;
            }));
        for (int i = random.nextInt(2000); i > 0; i--) Thread.onSpinWait();
        channel.close();
        for (var task : tasks) finish(task, "task at close");
        check(sent.get() == received.get(), "close lost accepted values");
    }

    /** A value sent just before the close is received, not taken for the end. */
    private static void last(SplittableRandom random) throws Exception {
        for (int round = 0; round < 50; round++) {
            Chan channel = Chan.create(2);
            int spin = random.nextInt(300);
            var receiver = start(null, () -> {
                started = channel;
                int count = 0;
                for (;;) {
                    Object got = channel.tryAwaitReceive();
                    if (got == null) return count;
                    if (!Futures.awaitRetry(got)) count++;
                    else if (ONE_CARRIER) pause();
                }
            });
            while (started != channel) Thread.onSpinWait();
            for (int i = 0; i < spin; i++) Thread.onSpinWait();
            channel.send("last");
            channel.close();
            check(finish(receiver, "last receiver") == 1, "the last value was lost");
        }
    }
    private static volatile Chan started;

    private static volatile int published, consumed;
    /** A completed operation is visible to every later probe and try operation. */
    private static void probe(SplittableRandom random) throws Exception {
        int capacity = 1 + random.nextInt(20), count = ONE_CARRIER ? 100 : 2000;
        Chan channel = Chan.createLong(capacity);
        Object owner = new Object();
        published = consumed = 0;
        var sender = start(null, () -> {
            for (int i = 0; i < count; i++) {
                while (i - consumed >= capacity) pause();
                check(channel.awaitSendReady(owner), "a freed slot was not visible");
                check(channel.trySend((long) i), "a freed slot was refused");
                published = i + 1;
            }
            return null;
        });
        var receiver = start(null, () -> {
            for (int i = 0; i < count; i++) {
                while (published <= i) pause();
                check(channel.awaitRecvReady(owner), "a sent value was not visible");
                Object got = channel.tryReceive();
                check(got != null && payload(got).equals((long) i), "a sent value was not received");
                consumed = i + 1;
            }
            return null;
        });
        finish(sender, "probing sender");
        finish(receiver, "probing receiver");
    }

    /** What senders write and what receivers write must be on lines of their own, also for a prefetcher of pairs. */
    @SuppressWarnings("removal")
    private static void layout() throws Exception {
        var field = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
        field.setAccessible(true);
        var unsafe = (sun.misc.Unsafe) field.get(null);
        long[][] range = {{Long.MAX_VALUE, 0}, {Long.MAX_VALUE, 0}, {Long.MAX_VALUE, 0}};
        Class<?>[] owners = {ChannelState.Shared.class, ChannelState.Senders.class, ChannelState.Receivers.class};
        for (int i = 0; i < owners.length; i++)
            for (var member : owners[i].getDeclaredFields()) {
                if (java.lang.reflect.Modifier.isStatic(member.getModifiers())) continue;
                long offset = unsafe.objectFieldOffset(member);
                range[i][0] = Math.min(range[i][0], offset);
                range[i][1] = Math.max(range[i][1], offset);
            }
        for (int i = 1; i < range.length; i++)
            check(range[i][0] - range[i - 1][1] >= 120, "fields of " + owners[i].getSimpleName() + " are too near to the others");
    }

    /** Tasks that wait for long use no processor. */
    private static void idle() throws Exception {
        List<Thread> threads = new ArrayList<>();
        List<Chan> channels = new ArrayList<>();
        for (int capacity : new int[]{0, 1, 200}) {
            Chan empty = Chan.create(capacity), full = Chan.create(capacity);
            for (int i = 0; i < capacity; i++) full.send("v");
            channels.add(empty);
            channels.add(full);
            for (int i = 0; i < 3; i++) {
                start(threads, () -> empty.receive());
                start(threads, () -> { full.send("w"); return null; });
                start(threads, () -> choose(arm(empty, false, null)));
            }
        }
        var system = (com.sun.management.OperatingSystemMXBean) java.lang.management.ManagementFactory.getOperatingSystemMXBean();
        long used = Long.MAX_VALUE;
        // The first tries still see the compiler at work.
        for (int i = 0; i < 20 && used > 20_000_000; i++) {
            long before = system.getProcessCpuTime();
            Thread.sleep(200);
            used = system.getProcessCpuTime() - before;
        }
        check(used <= 20_000_000, "waiting tasks used " + used + " ns of processor time in 200 ms");
        for (Thread thread : threads) check(thread.getState() == Thread.State.WAITING, "a waiting task is " + thread.getState());
        for (Chan channel : channels) channel.close();
    }

    public static void main(String[] args) throws Throwable {
        // On the scheduler of Able programs, spinning tasks heed waiting ones.
        if (!Boolean.getBoolean("scheduler")) { run(args); return; }
        Futures.runMain(() -> {
            try { run(args); } catch (Exception failure) { throw new AssertionError(failure); }
        });
    }
    private static void run(String[] args) throws Exception {
        layout();
        idle();
        long end = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(Long.parseLong(args[0]));
        long seed = args.length > 1 ? Long.parseLong(args[1]) : System.nanoTime();
        SplittableRandom random = new SplittableRandom(seed);
        int rounds = 0;
        try {
            do {
                deliver(random.split());
                cancel(random.split());
                handOn(random.split());
                close(random.split());
                shapes(random.split());
                last(random.split());
                probe(random.split());
                rounds++;
            } while (System.nanoTime() < end);
        } catch (Throwable failure) { throw new AssertionError("seed " + seed + ", round " + rounds, failure); }
        System.err.println(rounds + " rounds");
        System.out.println("buffered channel stress passed");
        System.exit(0);
    }
}
