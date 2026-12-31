package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.util.ArrayDeque;
import java.util.concurrent.atomic.AtomicIntegerFieldUpdater;
import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.locks.LockSupport;

/**
 * An Able channel. Buffered channels live in BufferedChannel; this class holds
 * the unbuffered (rendezvous) protocol and the shared await arms. Typed payload
 * boxing is confined to the channel boundary.
 */
public final class Chan {
    public static final class Received {
        public final Object value;
        Received(Object value) { this.value = value; }
    }
    /** A task in the queue of a rendezvous channel, and the value it gives or gets. */
    private static final class Peer {
        private static final int WAITING = 0, PARKED = 1, MET = 2;
        private static final AtomicIntegerFieldUpdater<Peer> STATE = AtomicIntegerFieldUpdater.newUpdater(Peer.class, "state");
        final Thread thread = Thread.currentThread();
        Object value;
        private volatile int state;

        void enter(Object value) {
            this.value = value;
            state = WAITING;
        }
        boolean met() { return state == MET; }
        /** Completes the rendezvous, `lock` held; returns the thread to unpark, or null. */
        Thread meet() { return STATE.getAndSet(this, MET) == PARKED ? thread : null; }
        void park(Object channel) {
            if (state == PARKED || STATE.compareAndSet(this, WAITING, PARKED)) LockSupport.park(channel);
        }
    }
    private static final ThreadLocal<Peer> peers = ThreadLocal.withInitial(Peer::new);

    final int capacity;
    final ReentrantLock lock = new ReentrantLock();
    /** Null for a rendezvous channel. */
    private final BufferedChannel buffered;
    private final ArrayDeque<Peer> senders = new ArrayDeque<>(2), receivers = new ArrayDeque<>(2);
    private final Spinning spinning = new Spinning();
    private volatile boolean closed; // of a rendezvous channel
    private ChannelAwait awaiting; // guarded by `lock`

    private Chan(int capacity, boolean integers, boolean semantic) {
        this.capacity = capacity;
        buffered = capacity == 0 ? null : new BufferedChannel(capacity, semantic
            ? new ChannelBuffer.Fields(capacity) : ChannelBuffer.create(capacity, integers), lock);
    }
    public static Chan create(long capacity) {
        return create(capacity, false);
    }
    public static Chan createLong(long capacity) {
        return create(capacity, true);
    }
    public static Chan createSemantic(long capacity) {
        return create(capacity, false, true);
    }
    private static Chan create(long capacity, boolean integers) {
        return create(capacity, integers, false);
    }
    private static Chan create(long capacity, boolean integers, boolean semantic) {
        if (capacity < 0 || capacity > Sizes.LIMIT)
            throw new KernelFailure("ChannelError", capacity < 0 ? "channel capacity is out of range" : Sizes.arrayMessage(capacity));
        return new Chan((int) capacity, integers, semantic);
    }

    // Cancellation interrupts an operation that has to wait, not one that can
    // complete at once (§12.5): taking the lock ignores the interrupt, and the
    // first wait reports it. Cleanup in a cancelled task can therefore send.
    public void send(Object value) {
        if (buffered != null) buffered.send(value);
        else sendRendezvous(value);
    }

    public boolean trySend(Object value) {
        if (buffered != null) return buffered.offer(value);
        lock.lock();
        try { return trySendLocked(value); }
        finally { lock.unlock(); }
    }
    private boolean trySendLocked(Object value) {
        checkOpen();
        return deliver(value) || (awaiting != null && awaiting.send(value));
    }

    public Object receive() {
        return buffered != null ? buffered.receive() : receiveRendezvous();
    }

    public Object tryReceive() {
        if (buffered != null) return buffered.poll();
        lock.lock();
        try { return poll(); }
        finally { lock.unlock(); }
    }

    public Object tryAwaitReceive() {
        if (buffered != null) return buffered.receiveOrRetry();
        lock.lock();
        try {
            Received ready = poll();
            return ready != null || closed ? ready : Futures.AWAIT_RETRY;
        } finally { lock.unlock(); }
    }

    public void close() {
        if (buffered != null) { buffered.close(); return; }
        lock.lock();
        try {
            if (closed) throw new KernelFailure("ChannelClosed", "close of closed channel");
            closed = true;
            for (Peer sender : senders) LockSupport.unpark(sender.thread);
            for (Peer receiver : receivers) LockSupport.unpark(receiver.thread);
            signalArms();
        } finally { lock.unlock(); }
    }

    public boolean isClosed() { return buffered != null ? buffered.closed : closed; }
    public boolean awaitRecvReady() {
        lock.lock();
        try { return awaitRecvReadyLocked(); }
        finally { lock.unlock(); }
    }
    public boolean awaitSendReady() {
        lock.lock();
        try { return awaitSendReadyLocked(); }
        finally { lock.unlock(); }
    }
    boolean awaitRecvReadyLocked() {
        return buffered != null ? buffered.readable() : !senders.isEmpty() || closed;
    }
    boolean awaitSendReadyLocked() {
        return buffered != null ? buffered.writable() : closed || !receivers.isEmpty();
    }
    /** An await arm was added or removed; `lock` is held. */
    void armsChanged() {
        if (buffered != null) buffered.armsChanged(awaiting);
    }

    public Runnable registerAwait(Object owner, boolean sending, Object value, Runnable waker) {
        lock.lock();
        try {
            if (awaiting == null) awaiting = new ChannelAwait(this);
            return awaiting.register(owner, sending, value, waker);
        } finally { lock.unlock(); }
    }
    public boolean awaitRecvReady(Object owner) {
        // A probe never consumes, and a commit checks again.
        if (buffered != null) return buffered.readable();
        lock.lock();
        try { return awaitRecvReadyLocked() || (awaiting != null && awaiting.ready(owner, false)); }
        finally { lock.unlock(); }
    }
    public boolean awaitSendReady(Object owner) {
        if (buffered != null) {
            if (buffered.closed) throw sendOnClosed();
            return buffered.writable();
        }
        lock.lock();
        try {
            checkOpen();
            return awaitSendReadyLocked() || (awaiting != null && awaiting.ready(owner, true));
        }
        finally { lock.unlock(); }
    }
    public Object commitAwaitReceive(Object owner) {
        if (buffered != null) {
            Object result = buffered.receiveOrRetry();
            retire(owner, false);
            return result;
        }
        lock.lock();
        try {
            Received received = awaiting == null ? null : awaiting.completed(owner, false);
            if (received == null) received = poll();
            Object result = received != null || closed ? received : Futures.AWAIT_RETRY;
            if (awaiting != null) awaiting.retire(owner, false);
            return result;
        } finally { lock.unlock(); }
    }
    public boolean commitAwaitSend(Object owner, Object value) {
        if (buffered != null) {
            boolean sent = buffered.offer(value);
            retire(owner, true);
            return sent;
        }
        lock.lock();
        try {
            if (awaiting != null && awaiting.completed(owner, true) != null) return true;
            boolean result = trySendLocked(value);
            if (awaiting != null) awaiting.retire(owner, true);
            return result;
        } finally { lock.unlock(); }
    }
    private void retire(Object owner, boolean sending) {
        // A task sees its own registrations without the lock, and only those matter here.
        ChannelAwait arms = awaiting;
        if (arms == null || arms.size() == 0) return;
        lock.lock();
        try { if (awaiting != null) awaiting.retire(owner, sending); }
        finally { lock.unlock(); }
    }
    private void signalArms() {
        if (awaiting != null) awaiting.signal();
    }

    private Received poll() {
        if (!senders.isEmpty() && !closed) {
            Peer sender = senders.removeFirst();
            Object value = sender.value;
            LockSupport.unpark(sender.meet());
            signalArms();
            return new Received(value);
        }
        return !closed && awaiting != null ? awaiting.receive() : null;
    }
    private boolean deliver(Object value) {
        if (receivers.isEmpty()) return false;
        Peer receiver = receivers.removeFirst();
        receiver.value = value;
        LockSupport.unpark(receiver.meet());
        signalArms();
        return true;
    }
    private void checkOpen() {
        if (closed) throw sendOnClosed();
    }
    static KernelFailure sendOnClosed() {
        return new KernelFailure("ChannelSendOnClosed", "send on closed channel");
    }

    // Each ordinary operation uses the one Peer of its task. Select arms keep
    // their own reservation protocol. A peer that completes the rendezvous
    // writes the value before the state, so the waiting task returns without
    // taking the lock again. It is unparked only if it parked, and only after
    // the lock is free, or it would at once wait for that.
    private void lockSoon() {
        for (int i = 0; Spinning.PARALLEL && i < 100; i++) {
            if (!lock.isLocked() && lock.tryLock()) return;
            Thread.onSpinWait();
        }
        lock.lock();
    }
    private void sendRendezvous(Object value) {
        Peer self;
        lockSoon();
        Thread met = null;
        try {
            checkOpen();
            Peer receiver = receivers.pollFirst();
            if (receiver != null) {
                receiver.value = value;
                met = receiver.meet();
                signalArms();
                return;
            }
            if (awaiting != null && awaiting.send(value)) return;
            self = peers.get();
            self.enter(value);
            senders.addLast(self);
            signalArms();
        } finally {
            lock.unlock();
            if (met != null) LockSupport.unpark(met);
        }
        try { await(self, senders, "channel send interrupted"); }
        finally { self.value = null; }
    }

    private Object receiveRendezvous() {
        Peer self;
        lockSoon();
        Thread met = null;
        try {
            if (closed) return null;
            Peer sender = senders.pollFirst();
            if (sender != null) {
                Received ready = new Received(sender.value);
                met = sender.meet();
                signalArms();
                return ready;
            }
            Received ready = awaiting == null ? null : awaiting.receive();
            if (ready != null) return ready;
            self = peers.get();
            self.enter(null);
            receivers.addLast(self);
            signalArms();
        } finally {
            lock.unlock();
            if (met != null) LockSupport.unpark(met);
        }
        try { return await(self, receivers, "channel receive interrupted") ? new Received(self.value) : null; }
        finally { self.value = null; }
    }

    private static MethodHandle awaitParked = SlowPath.of(MethodHandles.lookup(), // not final, see SlowPath
        "awaitParked", boolean.class, Chan.class, Peer.class, ArrayDeque.class, String.class);

    /** Waits for the rendezvous of a queued task; false when the channel was closed to a receiver. */
    private boolean await(Peer self, ArrayDeque<Peer> queue, String interruption) {
        spin(self);
        if (self.met()) return true;
        if (NativeImage.IMAGE) return awaitParked(self, queue, interruption);
        try { return (boolean) awaitParked.invokeExact(this, self, queue, interruption); }
        catch (Throwable failure) { throw SlowPath.rethrow(failure); }
    }
    private static boolean awaitParked(Chan channel, Peer self, ArrayDeque<Peer> queue, String interruption) {
        return channel.awaitParked(self, queue, interruption);
    }
    private boolean awaitParked(Peer self, ArrayDeque<Peer> queue, String interruption) {
        for (;;) {
            if (self.met()) return true;
            boolean interrupted = Thread.currentThread().isInterrupted();
            if (closed || interrupted) {
                lock.lock();
                try {
                    if (self.met()) return true;
                    queue.remove(self);
                    signalArms();
                    if (interrupted) throw new KernelFailure("FutureError", interruption);
                    if (queue == senders) checkOpen();
                    return false;
                } finally { lock.unlock(); }
            }
            self.park(this);
        }
    }
    private void spin(Peer self) {
        for (int i = 0, budget = spinning.budget(); i < budget; i++) {
            if (self.met()) { spinning.succeeded(); return; }
            if (Spinning.crowded(i)) return;
            Thread.onSpinWait();
        }
        spinning.failed();
    }
}
