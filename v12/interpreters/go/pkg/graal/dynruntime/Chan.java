package able.prog;

import java.util.ArrayDeque;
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
    private static final class Sender {
        final Thread thread = Thread.currentThread();
        Object value;
        volatile boolean taken;
    }
    private static final class Receiver {
        final Thread thread = Thread.currentThread();
        Object value;
        volatile boolean received;
    }
    private static final ThreadLocal<Sender> senderWaiter = ThreadLocal.withInitial(Sender::new);
    private static final ThreadLocal<Receiver> receiverWaiter = ThreadLocal.withInitial(Receiver::new);

    final int capacity;
    final ReentrantLock lock = new ReentrantLock();
    /** Null for a rendezvous channel. */
    private final BufferedChannel buffered;
    private final ArrayDeque<Sender> senders = new ArrayDeque<>();
    private final ArrayDeque<Receiver> receivers = new ArrayDeque<>();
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
            for (Sender sender : senders) LockSupport.unpark(sender.thread);
            for (Receiver receiver : receivers) LockSupport.unpark(receiver.thread);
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
        lock.lock();
        try { if (awaiting != null) awaiting.retire(owner, sending); }
        finally { lock.unlock(); }
    }
    private void signalArms() {
        if (awaiting != null) awaiting.signal();
    }

    private Received poll() {
        if (!senders.isEmpty() && !closed) {
            Sender sender = senders.removeFirst();
            Object value = sender.value;
            sender.taken = true;
            LockSupport.unpark(sender.thread);
            signalArms();
            return new Received(value);
        }
        return !closed && awaiting != null ? awaiting.receive() : null;
    }
    private boolean deliver(Object value) {
        if (receivers.isEmpty()) return false;
        Receiver receiver = receivers.removeFirst();
        receiver.value = value;
        receiver.received = true;
        LockSupport.unpark(receiver.thread);
        signalArms();
        return true;
    }
    private void checkOpen() {
        if (closed) throw sendOnClosed();
    }
    static KernelFailure sendOnClosed() {
        return new KernelFailure("ChannelSendOnClosed", "send on closed channel");
    }

    // Each ordinary operation owns one reusable node on its logical virtual
    // thread. Select registrations keep their independent reservation protocol.
    // Flags publish the committed payload before waking the peer, allowing a
    // completed handoff to return without reacquiring the channel state lock.
    private void sendRendezvous(Object value) {
        lock.lock();
        Sender sender;
        try {
            checkOpen();
            if (deliver(value)) return;
            sender = senderWaiter.get();
            sender.value = value;
            sender.taken = false;
            senders.addLast(sender);
            signalArms();
        } finally { lock.unlock(); }
        try {
            for (;;) {
                if (sender.taken) return;
                if (closed || Thread.currentThread().isInterrupted()) {
                    lock.lock();
                    try {
                        if (sender.taken) return;
                        senders.remove(sender);
                        signalArms();
                        if (Thread.currentThread().isInterrupted())
                            throw new KernelFailure("FutureError", "channel send interrupted");
                        checkOpen();
                    } finally { lock.unlock(); }
                }
                LockSupport.park(this);
            }
        } finally { sender.value = null; }
    }

    private Object receiveRendezvous() {
        lock.lock();
        Receiver receiver;
        try {
            Received ready = poll();
            if (ready != null || closed) return ready;
            receiver = receiverWaiter.get();
            receiver.value = null;
            receiver.received = false;
            receivers.addLast(receiver);
            signalArms();
        } finally { lock.unlock(); }
        try {
            for (;;) {
                if (receiver.received) return new Received(receiver.value);
                if (closed || Thread.currentThread().isInterrupted()) {
                    lock.lock();
                    try {
                        if (receiver.received) return new Received(receiver.value);
                        receivers.remove(receiver);
                        signalArms();
                        if (Thread.currentThread().isInterrupted())
                            throw new KernelFailure("FutureError", "channel receive interrupted");
                        return null;
                    } finally { lock.unlock(); }
                }
                LockSupport.park(this);
            }
        } finally { receiver.value = null; }
    }
}
