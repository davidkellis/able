package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.VarHandle;
import java.util.ArrayDeque;
import java.util.concurrent.locks.LockSupport;
import java.util.concurrent.locks.ReentrantLock;

// Senders and receivers work on separate cache lines. The superclass chain
// fixes the field order: the JVM lays out inherited fields first.
abstract class BufferedChannelShared {
    final int capacity;
    final ChannelBuffer buffer;
    /** Set once, with both `lock` and the sender lock held. */
    volatile boolean closed;
    /** Parked receivers (senders) plus registered await arms; written with `lock` held. */
    volatile int receiversWaiting, sendersWaiting;

    BufferedChannelShared(int capacity, ChannelBuffer buffer) {
        this.capacity = capacity;
        this.buffer = buffer;
    }
}
abstract class BufferedChannelPad0 extends BufferedChannelShared {
    long p00, p01, p02, p03, p04, p05, p06, p07, p08, p09, p10, p11, p12, p13, p14, p15;
    BufferedChannelPad0(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
}
abstract class BufferedChannelSenders extends BufferedChannelPad0 {
    volatile int senderLock;
    int tail;            // the next slot to fill
    int sendWaits = 2;   // see BufferedChannel.settle
    long takenSeen;      // a past value of `taken`
    volatile long sent;  // values ever sent
    BufferedChannelSenders(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
}
abstract class BufferedChannelPad1 extends BufferedChannelSenders {
    long q00, q01, q02, q03, q04, q05, q06, q07, q08, q09, q10, q11, q12, q13, q14, q15;
    BufferedChannelPad1(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
}
abstract class BufferedChannelReceivers extends BufferedChannelPad1 {
    volatile int receiverLock;
    int head;             // the next slot to empty
    int receiveWaits = 2;
    long sentSeen;        // a past value of `sent`
    volatile long taken;  // values ever received
    BufferedChannelReceivers(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
}
abstract class BufferedChannelPad2 extends BufferedChannelReceivers {
    long r00, r01, r02, r03, r04, r05, r06, r07, r08, r09, r10, r11, r12, r13, r14, r15;
    BufferedChannelPad2(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
}

/**
 * The buffered half of Chan: a ring filled under a sender lock and emptied
 * under a receiver lock, so a sender and a receiver never wait for each other.
 *
 * Order. A value takes its place in the FIFO when `sent` is raised and leaves
 * it when `taken` is, each with its side's lock held. Both are volatile, so a
 * receiver that sees `sent` sees the payload and all the sender did before,
 * and a sender that sees `taken` sees the slot free. close() sets `closed`
 * with the sender lock held: a send is wholly before or after it, and a
 * receiver that reads `closed` and then finds nothing has drained the channel.
 *
 * Waiting. A task that has to wait enters its queue and raises the waiting
 * count, and only then tries again before it parks. The other side publishes
 * its operation and then reads the count. These accesses are volatile, hence
 * totally ordered, so either the retry sees the operation or the operation
 * sees the waiter. An operation wakes one waiter. A waiter that leaves for any
 * reason (success, close or cancellation) wakes the next one if the channel
 * is still ready, so a wake-up is never lost with the task that received it.
 *
 * Lock order: `lock`, senderLock, receiverLock. The last two are spin locks
 * around a few memory accesses (and a rare growth of the ring); no code that
 * can park or call out runs inside them.
 */
final class BufferedChannel extends BufferedChannelPad2 {
    private static final VarHandle SENDER_LOCK, RECEIVER_LOCK;
    static {
        try {
            var lookup = MethodHandles.lookup();
            SENDER_LOCK = lookup.findVarHandle(BufferedChannelSenders.class, "senderLock", int.class);
            RECEIVER_LOCK = lookup.findVarHandle(BufferedChannelReceivers.class, "receiverLock", int.class);
        } catch (ReflectiveOperationException error) { throw new ExceptionInInitializerError(error); }
    }
    /** No value now, and none ever again; both distinct from a queued nil. */
    private static final Object EMPTY = new Object(), END = new Object();
    // Waiting for another task by spinning is futile on one processor.
    private static final boolean PARALLEL = Runtime.getRuntime().availableProcessors() > 1
        && Integer.getInteger("jdk.virtualThreadScheduler.parallelism", 2) > 1;
    private static final int MAX_WAITS = 4;
    private static final long FIRST_WAIT_NANOS = 500;

    private static final class Waiter {
        final Thread thread = Thread.currentThread();
        volatile boolean queued; // written with `lock` held
        boolean woken;           // guarded by `lock`
    }

    /** Guards the waiter queues and await arms. */
    private final ReentrantLock lock;
    private final ArrayDeque<Waiter> senders = new ArrayDeque<>(2), receivers = new ArrayDeque<>(2);
    private ChannelAwait awaiting; // guarded by `lock`

    BufferedChannel(int capacity, ChannelBuffer buffer, ReentrantLock lock) {
        super(capacity, buffer);
        this.lock = lock;
    }

    private void acquire(VarHandle side) {
        if (!side.compareAndSet(this, 0, 1)) acquireContended(side);
    }
    private void acquireContended(VarHandle side) {
        for (int spins = 1; ; spins++) {
            if ((int) side.getOpaque(this) == 0 && side.compareAndSet(this, 0, 1)) return;
            // The holder is a few instructions from done, unless the system
            // suspended its processor: then give this one away.
            if (PARALLEL && (spins & 255) != 0) Thread.onSpinWait();
            else if (spins < 4096) Thread.yield();
            else LockSupport.parkNanos(this, 50_000);
        }
    }
    private void release(VarHandle side) { side.setRelease(this, 0); }

    /** Appends a value unless the channel is full. */
    boolean offer(Object value) {
        acquire(SENDER_LOCK);
        try {
            if (closed) throw Chan.sendOnClosed();
            long count = sent;
            if (count - takenSeen >= buffer.length) {
                takenSeen = taken;
                if (count - takenSeen >= buffer.length && !grow(count)) return false;
            }
            int slot = tail;
            buffer.put(slot, value);
            tail = ++slot == buffer.length ? 0 : slot;
            sent = count + 1;
        } finally { release(SENDER_LOCK); }
        if (receiversWaiting != 0) wakeReceiver();
        return true;
    }

    /** With the sender lock held and every slot full: false at the capacity. */
    private boolean grow(long count) {
        int length = buffer.length;
        if (length == capacity) return false;
        acquire(RECEIVER_LOCK);
        try {
            int size = (int) (count - taken);
            buffer.resize(head, size, (int) Math.min(capacity, 2L * length));
            head = 0;
            tail = size;
        } finally { release(RECEIVER_LOCK); }
        return true;
    }

    /** Removes the first value, or returns EMPTY. */
    private Object take() {
        Object value;
        acquire(RECEIVER_LOCK);
        try {
            long count = taken;
            if (count == sentSeen && count == (sentSeen = sent)) return EMPTY;
            int slot = head;
            value = buffer.take(slot);
            head = ++slot == buffer.length ? 0 : slot;
            taken = count + 1;
        } finally { release(RECEIVER_LOCK); }
        if (sendersWaiting != 0) wakeSender();
        return value;
    }
    /** take(), or END when the channel is closed and drained. */
    private Object takeOrEnd() {
        Object value = take();
        if (value != EMPTY || !closed) return value;
        // The value sent just before the close may have come after the look.
        value = take();
        return value == EMPTY ? END : value;
    }

    // The counter read first can only be behind when the second is read, so
    // "empty" and "full" are reported only when true at the second read.
    boolean readable() {
        long count = taken;
        return sent - count > 0 || closed;
    }
    boolean writable() {
        long count = sent;
        return count - taken < capacity || closed;
    }

    void send(Object value) {
        if (!offer(value)) sendWaiting(value);
    }
    private void sendWaiting(Object value) {
        for (int tries = 0; tries < 8 && settle(true); tries++)
            if (offer(value)) return;
        Waiter self = new Waiter();
        try {
            for (;;) {
                enqueue(senders, self);
                if (offer(value)) return;
                park(self, "channel send interrupted");
            }
        } finally { leave(senders, self); }
    }

    /** The next value as Chan.Received, or null once closed and drained. */
    Chan.Received receive() {
        Object value = takeOrEnd();
        if (value == EMPTY) value = receiveWaiting();
        return value == END ? null : new Chan.Received(value);
    }
    private Object receiveWaiting() {
        Object value;
        for (int tries = 0; tries < 8 && settle(false); tries++)
            if ((value = takeOrEnd()) != EMPTY) return value;
        Waiter self = new Waiter();
        try {
            for (;;) {
                enqueue(receivers, self);
                if ((value = takeOrEnd()) != EMPTY) return value;
                park(self, "channel receive interrupted");
            }
        } finally { leave(receivers, self); }
    }

    /** A value if there is one, else null. */
    Chan.Received poll() {
        Object value = take();
        return value == EMPTY ? null : new Chan.Received(value);
    }

    /** Chan's await protocol: null is closed and drained. */
    Object receiveOrRetry() {
        Object value = takeOrEnd();
        return value == EMPTY ? Futures.AWAIT_RETRY : value == END ? null : new Chan.Received(value);
    }

    /**
     * Waits a few microseconds for the channel to become ready; false if it did
     * not. Parking costs more than that. The wait also looks at the other
     * side's counter only now and then: a receiver just faster than its sender
     * would otherwise take the cache line from it for every single value,
     * while after a pause it finds several. The number of waits follows their
     * success, so a channel that is mostly idle soon parks after the first.
     */
    private boolean settle(boolean sending) {
        if (!PARALLEL) return false;
        int waits = sending ? sendWaits : receiveWaits;
        long nanos = FIRST_WAIT_NANOS;
        for (int i = 0; i < waits; i++, nanos <<= 1) {
            long start = System.nanoTime();
            do Thread.onSpinWait(); while (System.nanoTime() - start < nanos);
            if (sending ? writable() : readable()) {
                adapt(sending, Math.min(waits + 1, MAX_WAITS));
                return true;
            }
        }
        adapt(sending, Math.max(waits - 1, 1));
        return false;
    }
    // An unlocked heuristic: a lost update is harmless.
    private void adapt(boolean sending, int waits) {
        if (sending) { if (sendWaits != waits) sendWaits = waits; }
        else if (receiveWaits != waits) receiveWaits = waits;
    }

    // Cancellation interrupts an operation that has to wait, not one that can
    // complete at once (spec 12.5): the caller has just tried it. The attempt
    // may itself have parked for a lock and so used up the permit of a wake-up;
    // `queued` still tells. A stray permit only makes the caller try once more.
    private void park(Waiter self, String interruption) {
        if (Thread.currentThread().isInterrupted()) throw new KernelFailure("FutureError", interruption);
        if (self.queued) LockSupport.park(this);
    }
    private void enqueue(ArrayDeque<Waiter> queue, Waiter self) {
        lock.lock();
        try {
            if (self.queued) return;
            self.queued = true;
            // One that was woken but found nothing left keeps its turn.
            if (self.woken) queue.addFirst(self); else queue.addLast(self);
            countWaiting();
        } finally { lock.unlock(); }
    }
    private void leave(ArrayDeque<Waiter> queue, Waiter self) {
        lock.lock();
        try {
            if (self.queued) {
                queue.remove(self);
                self.queued = false;
                countWaiting();
            }
            if (!queue.isEmpty() && (queue == senders ? writable() : readable())) wake(queue);
        } finally { lock.unlock(); }
    }
    private void wake(ArrayDeque<Waiter> queue) {
        Waiter next = queue.pollFirst();
        if (next == null) return;
        next.queued = false;
        next.woken = true;
        countWaiting();
        LockSupport.unpark(next.thread);
    }
    private void wakeReceiver() { wakeOne(receivers); }
    private void wakeSender() { wakeOne(senders); }
    private void wakeOne(ArrayDeque<Waiter> queue) {
        lock.lock();
        try {
            wake(queue);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
    }
    private void countWaiting() {
        int arms = awaiting == null ? 0 : awaiting.size();
        receiversWaiting = receivers.size() + arms;
        sendersWaiting = senders.size() + arms;
    }
    /** The set of registered await arms changed; `lock` is held. */
    void armsChanged(ChannelAwait arms) {
        awaiting = arms;
        countWaiting();
    }

    void close() {
        lock.lock();
        try {
            acquire(SENDER_LOCK);
            try {
                if (closed) throw new KernelFailure("ChannelClosed", "close of closed channel");
                closed = true;
            } finally { release(SENDER_LOCK); }
            while (!senders.isEmpty()) wake(senders);
            while (!receivers.isEmpty()) wake(receivers);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
    }
}
