package able.prog;

import java.util.ArrayDeque;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.VarHandle;
import java.util.concurrent.locks.Condition;
import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.locks.LockSupport;

/** Typed payload boxing is confined to the channel boundary. */
public final class Chan {
    private static final VarHandle readableCount;
    static {
        try { readableCount = MethodHandles.lookup().findVarHandle(Chan.class, "readable", int.class); }
        catch (ReflectiveOperationException error) { throw new ExceptionInInitializerError(error); }
    }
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
    private static final Object emptyBuffer = new Object();
    private static final ThreadLocal<Sender> senderWaiter = ThreadLocal.withInitial(Sender::new);
    private static final ThreadLocal<Receiver> receiverWaiter = ThreadLocal.withInitial(Receiver::new);

    final int capacity;
    final ReentrantLock lock = new ReentrantLock();
    final Condition changed = lock.newCondition();
    private final ChannelBuffer buffer;
    private final ArrayDeque<Sender> senders = new ArrayDeque<>();
    private final ArrayDeque<Receiver> receivers = new ArrayDeque<>();
    volatile boolean closed;
    private volatile int readable = -1; // A buffered await probe enables publication.
    private boolean publishReadable; // Protected by the channel state lock.
    private ChannelAwait awaiting;

    private Chan(int capacity, boolean integers, boolean semantic) {
        this.capacity = capacity;
        buffer = capacity == 0 ? null : semantic ? new ChannelBuffer.Fields(capacity)
            : ChannelBuffer.create(capacity, integers);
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
        if (capacity < 0 || capacity > Integer.MAX_VALUE)
            throw new KernelFailure("ChannelError", "channel capacity is out of range");
        return new Chan((int) capacity, integers, semantic);
    }

    public void send(Object value) {
        if (capacity == 0) { sendRendezvous(value); return; }
        acquire("channel send interrupted");
        try {
            checkOpen();
            while (buffer.size() == capacity && !closed) changed.await();
            checkOpen();
            boolean wasEmpty = buffer.isEmpty();
            buffer.add(value);
            signalChanged(wasEmpty);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            signalChanged();
            throw new KernelFailure("FutureError", "channel send interrupted");
        } finally { lock.unlock(); }
    }

    public boolean trySend(Object value) {
        lock.lock();
        try { return trySendLocked(value); }
        finally { lock.unlock(); }
    }
    private boolean trySendLocked(Object value) {
        checkOpen();
        if (capacity == 0) return deliver(value) || (awaiting != null && awaiting.send(value));
        if (buffer.size() == capacity) return false;
        boolean wasEmpty = buffer.isEmpty();
        buffer.add(value);
        signalChanged(wasEmpty);
        return true;
    }

    public Object receive() {
        if (capacity == 0) return receiveRendezvous();
        acquire("channel receive interrupted");
        Object value;
        try {
            int size;
            while ((size = buffer.size()) == 0 && !closed) changed.await();
            if (size == 0) return null;
            value = buffer.remove();
            signalChanged(size == capacity);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", "channel receive interrupted");
        } finally {
            if (awaiting != null) awaiting.signal();
            lock.unlock();
        }
        return new Received(value);
    }

    public Object tryReceive() {
        lock.lock();
        try { return poll(); }
        finally { lock.unlock(); }
    }

    public Object tryAwaitReceive() {
        lock.lock();
        try {
            Received ready = poll();
            return ready != null || closed ? ready : Futures.AWAIT_RETRY;
        } finally { lock.unlock(); }
    }

    public void close() {
        lock.lock();
        try {
            if (closed) throw new KernelFailure("ChannelClosed", "close of closed channel");
            closed = true;
            for (Sender sender : senders) LockSupport.unpark(sender.thread);
            for (Receiver receiver : receivers) LockSupport.unpark(receiver.thread);
            signalChanged();
        } finally { lock.unlock(); }
    }

    public boolean isClosed() { return closed; }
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
    boolean awaitRecvReadyLocked() { return (capacity > 0 && !buffer.isEmpty()) || !senders.isEmpty() || closed; }
    boolean awaitSendReadyLocked() {
        return closed || (capacity == 0 ? !receivers.isEmpty() : buffer.size() < capacity);
    }

    public Runnable registerAwait(Object owner, boolean sending, Object value, Runnable waker) {
        lock.lock();
        try {
            if (awaiting == null) awaiting = new ChannelAwait(this);
            return awaiting.register(owner, sending, value, waker);
        } finally { lock.unlock(); }
    }
    public boolean awaitRecvReady(Object owner) {
        // Buffered probes only need a published count. Consumption still takes
        // the state lock and rechecks availability, so a stale positive retries.
        if (capacity > 0) return bufferedReadable() > 0 || closed;
        lock.lock();
        try { return awaitRecvReadyLocked() || (awaiting != null && awaiting.ready(owner, false)); }
        finally { lock.unlock(); }
    }
    public boolean awaitSendReady(Object owner) {
        if (capacity > 0) {
            checkOpen();
            return bufferedReadable() < capacity;
        }
        lock.lock();
        try {
            checkOpen();
            return awaitSendReadyLocked() || (awaiting != null && awaiting.ready(owner, true));
        }
        finally { lock.unlock(); }
    }
    private int bufferedReadable() {
        int count = readable;
        if (count >= 0) return count;
        lock.lock();
        try {
            if (!publishReadable) {
                publishReadable = true;
                readableCount.setRelease(this, buffer.size());
            }
            return readable;
        } finally { lock.unlock(); }
    }
    public Object commitAwaitReceive(Object owner) {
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
        lock.lock();
        try {
            if (awaiting != null && awaiting.completed(owner, true) != null) return true;
            boolean result = trySendLocked(value);
            if (awaiting != null) awaiting.retire(owner, true);
            return result;
        } finally { lock.unlock(); }
    }
    private void signalChanged() {
        signalChanged(true);
    }
    private void signalChanged(boolean wakeWaiters) {
        // Publish after the queue update. Release/acquire is enough: probes
        // never read a payload, and commits acquire the ordinary channel lock.
        if (capacity > 0) {
            if (publishReadable) readableCount.setRelease(this, buffer.size());
            // Only an empty->nonempty or full->nonfull transition enables
            // ordinary blocked operations. Close always wakes every waiter.
            if (wakeWaiters) changed.signalAll();
        }
        if (awaiting != null) awaiting.signal();
    }

    private Object pollBuffered() {
        if (buffer.isEmpty()) return emptyBuffer;
        boolean wasFull = buffer.size() == capacity;
        Object value = buffer.remove();
        signalChanged(wasFull);
        return value;
    }
    private static Received bufferedResult(Object value) {
        // The private sentinel keeps a queued nil distinct from an empty buffer.
        return value == emptyBuffer ? null : new Received(value);
    }
    private Received poll() {
        if (capacity > 0) return bufferedResult(pollBuffered());
        if (capacity == 0 && !senders.isEmpty() && !closed) {
            Sender sender = senders.removeFirst();
            Object value = sender.value;
            sender.taken = true;
            LockSupport.unpark(sender.thread);
            signalChanged();
            return new Received(value);
        }
        if (capacity == 0 && !closed && awaiting != null) return awaiting.receive();
        return null;
    }
    private boolean deliver(Object value) {
        if (receivers.isEmpty()) return false;
        Receiver receiver = receivers.removeFirst();
        receiver.value = value;
        receiver.received = true;
        LockSupport.unpark(receiver.thread);
        signalChanged();
        return true;
    }
    private void checkOpen() {
        if (closed) throw new KernelFailure("ChannelSendOnClosed", "send on closed channel");
    }

    // Each ordinary operation owns one reusable node on its logical virtual
    // thread. Select registrations keep their independent reservation protocol.
    // Flags publish the committed payload before waking the peer, allowing a
    // completed handoff to return without reacquiring the channel state lock.
    private void sendRendezvous(Object value) {
        acquire("channel send interrupted");
        Sender sender;
        try {
            checkOpen();
            if (deliver(value)) return;
            sender = senderWaiter.get();
            sender.value = value;
            sender.taken = false;
            senders.addLast(sender);
            signalChanged();
        } finally { lock.unlock(); }
        try {
            for (;;) {
                if (sender.taken) return;
                if (closed || Thread.currentThread().isInterrupted()) {
                    lock.lock();
                    try {
                        if (sender.taken) return;
                        senders.remove(sender);
                        signalChanged();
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
        acquire("channel receive interrupted");
        Receiver receiver;
        try {
            Received ready = poll();
            if (ready != null || closed) return ready;
            receiver = receiverWaiter.get();
            receiver.value = null;
            receiver.received = false;
            receivers.addLast(receiver);
            if (awaiting != null) awaiting.signal();
        } finally { lock.unlock(); }
        try {
            for (;;) {
                if (receiver.received) return new Received(receiver.value);
                if (closed || Thread.currentThread().isInterrupted()) {
                    lock.lock();
                    try {
                        if (receiver.received) return new Received(receiver.value);
                        receivers.remove(receiver);
                        if (awaiting != null) awaiting.signal();
                        if (Thread.currentThread().isInterrupted())
                            throw new KernelFailure("FutureError", "channel receive interrupted");
                        return null;
                    } finally { lock.unlock(); }
                }
                LockSupport.park(this);
            }
        } finally { receiver.value = null; }
    }
    private void acquire(String message) {
        try { lock.lockInterruptibly(); }
        catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", message);
        }
    }
}
