package able.prog;

import java.lang.invoke.MethodHandle;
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
 * free. close() sets `closed` with the sender lock held: a send is wholly
 * before or after it, and a receiver that reads `closed` and then finds nothing
 * has drained the channel.
 *
 * Waiting. A task that has to wait enters its queue, sets the flag that asks
 * the other side for a wake-up, and only then tries again before it parks. The
 * flag belongs to the lock of the other side: an operation there is wholly
 * before the change, and the retry sees it, or after it, and sees the flag. So
 * one atomic instruction per operation is enough.
 *
 * Waking. In each direction at most one woken task is on its way. While it is,
 * the flag is down, and the side that is ahead works on undisturbed. The woken
 * task tries its operation, and then wakes the next one if the channel is still
 * ready. It also does so when it gives up because it was cancelled. So a ready
 * channel with a waiting task always has a task on its way, and a wake-up is
 * never lost with the task that received it.
 *
 * Lock order: `lock`, senderLock, receiverLock. The last two are spin locks
 * around a few memory accesses (and a rare growth of the ring); no code that
 * can park or call out runs inside them.
 */
final class BufferedChannel extends ChannelState.Pad2 {
    // Not final on purpose, see SlowPath.
    private static MethodHandle acquireContended, sendWaiting, receiveWaiting, wakeOne;
    private static final VarHandle SENDER_LOCK, RECEIVER_LOCK, SENT, TAKEN;
    static {
        try {
            var lookup = MethodHandles.lookup();
            SENDER_LOCK = lookup.findVarHandle(ChannelState.Senders.class, "senderLock", int.class);
            RECEIVER_LOCK = lookup.findVarHandle(ChannelState.Receivers.class, "receiverLock", int.class);
            SENT = lookup.findVarHandle(ChannelState.Senders.class, "sent", long.class);
            TAKEN = lookup.findVarHandle(ChannelState.Receivers.class, "taken", long.class);
            acquireContended = SlowPath.of(lookup, "acquireContended", void.class, BufferedChannel.class, boolean.class);
            sendWaiting = SlowPath.of(lookup, "sendWaiting", void.class, BufferedChannel.class, Object.class);
            receiveWaiting = SlowPath.of(lookup, "receiveWaiting", Object.class, BufferedChannel.class);
            wakeOne = SlowPath.of(lookup, "wakeOne", void.class, BufferedChannel.class, Waiters.class);
        } catch (ReflectiveOperationException error) { throw new ExceptionInInitializerError(error); }
    }
    /** No value now, and none ever again; both distinct from a queued nil. */
    private static final Object EMPTY = new Object(), END = new Object();
    /**
     * Pauses between looks at the other side's counter: at most 2 to 4
     * microseconds, and less than it takes to fill or drain a small ring.
     */
    private final int look;

    private static final class Waiter {
        final Thread thread = Thread.currentThread();
        volatile boolean queued; // written with `lock` held
        boolean woken;           // guarded by `lock`: taken out of the queue and not yet done
    }
    /** The parked tasks of one side; guarded by `lock`. */
    private static final class Waiters {
        final ArrayDeque<Waiter> queue = new ArrayDeque<>(2);
        boolean waking; // a woken task is on its way
        boolean wanted() { return !waking && !queue.isEmpty(); }
    }

    /** Guards the waiter queues and await arms. */
    private final ReentrantLock lock;
    private final Waiters senders = new Waiters(), receivers = new Waiters();
    private ChannelAwait awaiting; // guarded by `lock`
    private final Spinning sendSpinning = new Spinning(), receiveSpinning = new Spinning();

    BufferedChannel(int capacity, ChannelBuffer buffer, ReentrantLock lock) {
        super(capacity, buffer);
        this.lock = lock;
        look = Math.clamp(capacity / 4, 1, 128);
    }

    // The handles stand in the operations as constants, not as parameters: only
    // then does the builder of a native executable make instructions of them.
    private static final boolean SENDER = true, RECEIVER = false;
    private boolean tryLock(boolean side) {
        return side ? SENDER_LOCK.compareAndSet(this, 0, 1) : RECEIVER_LOCK.compareAndSet(this, 0, 1);
    }
    private boolean locked(boolean side) {
        return (side ? (int) SENDER_LOCK.getOpaque(this) : (int) RECEIVER_LOCK.getOpaque(this)) != 0;
    }
    private void release(boolean side) {
        if (side) SENDER_LOCK.setRelease(this, 0);
        else RECEIVER_LOCK.setRelease(this, 0);
    }
    private void acquire(boolean side) {
        if (tryLock(side)) return;
        if (NativeImage.IMAGE) { acquireContended(side); return; }
        try { acquireContended.invokeExact(this, side); }
        catch (Throwable failure) { throw SlowPath.rethrow(failure); }
    }
    private static void acquireContended(BufferedChannel channel, boolean side) { channel.acquireContended(side); }
    private void acquireContended(boolean side) {
        // Looking at the lock takes its cache line, with the counters on it,
        // from the task that is at work. So look less and less often: the
        // lock then stays with one task for several values.
        for (int tries = 1, wait = 1; ; tries++) {
            if (Spinning.PARALLEL) {
                Spinning.pause(wait);
                if (wait < 64) wait <<= 1;
            }
            if (!locked(side) && tryLock(side)) return;
            // The holder is a few instructions from done, unless the system
            // suspended its processor: then give this one away.
            if (tries >= 256) LockSupport.parkNanos(this, 50_000);
            else if (!Spinning.PARALLEL || tries >= 16) Thread.yield();
        }
    }

    /** Appends a value unless the channel is full. */
    boolean offer(Object value) {
        boolean waiting;
        if (sendThin == GATHER && sent - takenSeen >= buffer.length) Spinning.pause(look);
        acquire(SENDER);
        try {
            if (closed) throw Chan.sendOnClosed();
            long count = sent;
            if (count - takenSeen >= buffer.length) {
                takenSeen = taken;
                sendThin = thin(sendThin, buffer.length - (count - takenSeen));
                if (count - takenSeen >= buffer.length && !grow(count)) return false;
            }
            int slot = tail;
            buffer.put(slot, value);
            tail = ++slot == buffer.length ? 0 : slot;
            SENT.setRelease(this, count + 1);
            waiting = receiverWanted;
        } finally { release(SENDER); }
        if (waiting) wakeSoon(receivers);
        return true;
    }

    /** With the sender lock held and every slot full: false at the capacity. */
    private boolean grow(long count) {
        int length = buffer.length;
        if (length == capacity) return false;
        acquire(RECEIVER);
        try {
            int size = (int) (count - taken);
            buffer.resize(head, size, (int) Math.min(capacity, 2L * length));
            head = 0;
            tail = size;
        } finally { release(RECEIVER); }
        return true;
    }

    /** Removes the first value, or returns EMPTY. */
    private Object take() {
        Object value;
        boolean waiting;
        if (receiveThin == GATHER && taken == sentSeen) Spinning.pause(look);
        acquire(RECEIVER);
        try {
            long count = taken;
            if (count == sentSeen) {
                sentSeen = sent;
                receiveThin = thin(receiveThin, sentSeen - count);
                if (count == sentSeen) return EMPTY;
            }
            int slot = head;
            value = buffer.take(slot);
            head = ++slot == buffer.length ? 0 : slot;
            TAKEN.setRelease(this, count + 1);
            waiting = senderWanted;
        } finally { release(RECEIVER); }
        if (waiting) wakeSoon(senders);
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
        if (offer(value)) return;
        if (NativeImage.IMAGE) { sendWaiting(value); return; }
        try { sendWaiting.invokeExact(this, value); }
        catch (Throwable failure) { throw SlowPath.rethrow(failure); }
    }
    private static void sendWaiting(BufferedChannel channel, Object value) { channel.sendWaiting(value); }
    private void sendWaiting(Object value) {
        for (int tries = 0; tries < 8 && settle(true); tries++)
            if (offer(value)) return;
        Waiter self = new Waiter();
        try {
            for (;;) {
                enqueue(senders, self);
                if (offer(value)) return;
                park(self, "channel send interrupted");
                if (!self.queued && offer(value)) return;
            }
        } finally { leave(senders, self); }
    }

    /** The next value as Chan.Received, or null once closed and drained. */
    Chan.Received receive() {
        Object value = takeOrEnd();
        if (value == EMPTY) {
            if (NativeImage.IMAGE) value = receiveWaiting();
            else try { value = (Object) receiveWaiting.invokeExact(this); }
            catch (Throwable failure) { throw SlowPath.rethrow(failure); }
        }
        return value == END ? null : new Chan.Received(value);
    }
    private static Object receiveWaiting(BufferedChannel channel) { return channel.receiveWaiting(); }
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
                if (!self.queued && (value = takeOrEnd()) != EMPTY) return value;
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
     * not. The wait looks at the other side's counter only now and then: a
     * receiver just faster than its sender would otherwise take the cache line
     * from it for every single value, while after a pause it finds several. A
     * small ring cannot hold several, so there the looks are closer together.
     */
    private boolean settle(boolean sending) {
        Spinning spinning = sending ? sendSpinning : receiveSpinning;
        for (int spent = look, budget = Math.max(spinning.budget(), look); spent <= budget; spent += look) {
            if (Spinning.crowded(spent)) return false;
            Spinning.pause(look);
            if (sending ? writable() : readable()) {
                spinning.succeeded();
                return true;
            }
        }
        spinning.failed();
        return false;
    }

    /**
     * One look at the other side's counter shows a side how many operations it
     * can do before it has to look again. When both sides are equally fast and
     * the channel is nearly empty (or full), that is one or two each time, and
     * the cache lines go back and forth for every value. Then the side that is
     * ahead does better to pause before it looks, as long as many values do
     * gather in that time. Where they do not, because the senders wait for
     * answers for example, the next attempts are ever further apart.
     *
     * Takes the state after the last look and what this one found, gives the
     * next state: GATHER to pause before the next look, a number up to
     * THIN_LOOKS counts poor looks, and negative ones postpone.
     */
    private static int thin(int state, long found) {
        if (state == GATHER) return found >= 4 * THIN ? found > 64 * THIN ? 0 : GATHER : -THIN_LOOKS * 32;
        if (found == 0 || found >= THIN) return Math.min(state, 0);
        return state + 1 < THIN_LOOKS ? state + 1 : Spinning.PARALLEL ? GATHER : 0;
    }
    private static final int THIN = 8, THIN_LOOKS = 8, GATHER = Integer.MAX_VALUE;

    // Cancellation interrupts an operation that has to wait, not one that can
    // complete at once (spec 12.5): the caller has just tried it. The attempt
    // may itself have parked for a lock and so used up the permit of a wake-up;
    // `queued` still tells. A stray permit only makes the caller try once more.
    private void park(Waiter self, String interruption) {
        if (Thread.currentThread().isInterrupted()) throw new KernelFailure("FutureError", interruption);
        if (self.queued) LockSupport.park(this);
    }
    private void enqueue(Waiters side, Waiter self) {
        lock.lock();
        try {
            if (self.queued) return;
            self.queued = true;
            // One that was woken but found nothing left keeps its turn.
            if (self.woken) {
                self.woken = side.waking = false;
                side.queue.addFirst(self);
            } else side.queue.addLast(self);
            askForWaking();
        } finally { lock.unlock(); }
    }
    private void leave(Waiters side, Waiter self) {
        Waiter next = null;
        lock.lock();
        try {
            if (self.queued) {
                side.queue.remove(self);
                self.queued = false;
            } else if (self.woken) side.waking = false;
            // The flag goes up before the look, as for a task that waits.
            askForWaking();
            if (side.wanted() && (side == senders ? writable() : readable())) next = first(side);
        } finally { lock.unlock(); }
        if (next != null) LockSupport.unpark(next.thread);
    }
    /** Takes the first waiter out; the caller unparks it, best after it has let go of `lock`. */
    private Waiter first(Waiters side) {
        Waiter next = side.queue.pollFirst();
        next.woken = side.waking = true;
        next.queued = false;
        askForWaking();
        return next;
    }
    private void wakeSoon(Waiters side) {
        if (NativeImage.IMAGE) { wakeOne(side); return; }
        try { wakeOne.invokeExact(this, side); }
        catch (Throwable failure) { throw SlowPath.rethrow(failure); }
    }
    private static void wakeOne(BufferedChannel channel, Waiters side) { channel.wakeOne(side); }
    private void wakeOne(Waiters side) {
        Waiter next = null;
        lock.lock();
        try {
            if (side.wanted()) next = first(side);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
        if (next != null) LockSupport.unpark(next.thread);
    }
    private void askForWaking() {
        boolean arms = awaiting != null && awaiting.size() > 0;
        boolean receiver = arms || receivers.wanted(), sender = arms || senders.wanted();
        if (receiverWanted != receiver) {
            acquire(SENDER);
            receiverWanted = receiver;
            release(SENDER);
        }
        if (senderWanted != sender) {
            acquire(RECEIVER);
            senderWanted = sender;
            release(RECEIVER);
        }
    }
    /** The set of registered await arms changed; `lock` is held. */
    void armsChanged(ChannelAwait arms) {
        awaiting = arms;
        askForWaking();
    }

    void close() {
        lock.lock();
        try {
            acquire(SENDER);
            try {
                if (closed) throw new KernelFailure("ChannelClosed", "close of closed channel");
                closed = true;
            } finally { release(SENDER); }
            // Each woken task finds the channel ready and wakes the next.
            if (senders.wanted()) LockSupport.unpark(first(senders).thread);
            if (receivers.wanted()) LockSupport.unpark(first(receivers).thread);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
    }
}
