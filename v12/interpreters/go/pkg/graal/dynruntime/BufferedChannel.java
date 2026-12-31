package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.VarHandle;
import java.util.ArrayDeque;
import java.util.concurrent.locks.LockSupport;
import java.util.concurrent.locks.ReentrantLock;

/**
 * The buffered half of Chan: a ring filled under a sender lock and emptied
 * under a receiver lock, so a sender and a receiver never wait for each other.
 *
 * Order. A value takes its place in the FIFO when `sent` is raised and leaves
 * it when `taken` is, each with its side's lock held. Both are published with
 * release and read with acquire, so a receiver that sees `sent` sees the payload
 * and all the sender did before, and a sender that sees `taken` sees the slot
 * free. close() sets `closed`
 * with the sender lock held: a send is wholly before or after it, and a
 * receiver that reads `closed` and then finds nothing has drained the channel.
 *
 * Waiting. A task that has to wait enters its queue and raises the waiting
 * count, and only then tries again before it parks. The count belongs to the
 * lock of the other side: an operation there is wholly before the change, and
 * the retry sees it, or after it, and sees the waiter. So one atomic instruction
 * per operation is enough. An operation wakes one waiter. A waiter that was
 * woken and then succeeds has used up that wake-up; one that leaves otherwise
 * (on its own, by close or by cancellation) wakes the next if the channel is
 * still ready, so a wake-up is never lost with the task that received it.
 *
 * Lock order: `lock`, senderLock, receiverLock. The last two are spin locks
 * around a few memory accesses (and a rare growth of the ring); no code that
 * can park or call out runs inside them.
 */
final class BufferedChannel extends ChannelState.Pad2 {
    private static final VarHandle SENDER_LOCK, RECEIVER_LOCK, SENT, TAKEN;
    static {
        try {
            var lookup = MethodHandles.lookup();
            SENDER_LOCK = lookup.findVarHandle(ChannelState.Senders.class, "senderLock", int.class);
            RECEIVER_LOCK = lookup.findVarHandle(ChannelState.Receivers.class, "receiverLock", int.class);
            SENT = lookup.findVarHandle(ChannelState.Senders.class, "sent", long.class);
            TAKEN = lookup.findVarHandle(ChannelState.Receivers.class, "taken", long.class);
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
        boolean waiting;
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
            SENT.setRelease(this, count + 1);
            waiting = receiversWaiting != 0;
        } finally { release(SENDER_LOCK); }
        if (waiting) wakeOne(receivers);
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
        boolean waiting;
        acquire(RECEIVER_LOCK);
        try {
            long count = taken;
            if (count == sentSeen && count == (sentSeen = sent)) return EMPTY;
            int slot = head;
            value = buffer.take(slot);
            head = ++slot == buffer.length ? 0 : slot;
            TAKEN.setRelease(this, count + 1);
            waiting = sendersWaiting != 0;
        } finally { release(RECEIVER_LOCK); }
        if (waiting) wakeOne(senders);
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
        boolean leaving = true;
        try {
            for (;;) {
                enqueue(senders, self);
                if (offer(value)) return;
                park(self, "channel send interrupted");
                if (!self.queued && offer(value)) { leaving = false; return; }
            }
        } finally { if (leaving) leave(senders, self); }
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
        boolean leaving = true;
        try {
            for (;;) {
                enqueue(receivers, self);
                if ((value = takeOrEnd()) != EMPTY) return value;
                park(self, "channel receive interrupted");
                if (!self.queued && (value = takeOrEnd()) != EMPTY) { leaving = false; return value; }
            }
        } finally { if (leaving) leave(receivers, self); }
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
        Waiter next = null;
        lock.lock();
        try {
            if (self.queued) {
                queue.remove(self);
                self.queued = false;
                countWaiting();
            }
            if (!queue.isEmpty() && (queue == senders ? writable() : readable())) next = first(queue);
        } finally { lock.unlock(); }
        if (next != null) LockSupport.unpark(next.thread);
    }
    /** Takes the next waiter out of its queue; the caller unparks it, best after it has let go of `lock`. */
    private Waiter first(ArrayDeque<Waiter> queue) {
        Waiter next = queue.pollFirst();
        if (next == null) return null;
        next.woken = true;
        next.queued = false;
        countWaiting();
        return next;
    }
    private void wakeOne(ArrayDeque<Waiter> queue) {
        Waiter next;
        lock.lock();
        try {
            next = first(queue);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
        if (next != null) LockSupport.unpark(next.thread);
    }
    private void countWaiting() {
        int arms = awaiting == null ? 0 : awaiting.size();
        int receiving = receivers.size() + arms, sending = senders.size() + arms;
        acquire(SENDER_LOCK);
        receiversWaiting = receiving;
        release(SENDER_LOCK);
        acquire(RECEIVER_LOCK);
        sendersWaiting = sending;
        release(RECEIVER_LOCK);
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
            for (Waiter next; (next = first(senders)) != null; ) LockSupport.unpark(next.thread);
            for (Waiter next; (next = first(receivers)) != null; ) LockSupport.unpark(next.thread);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
    }
}
