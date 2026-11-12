package able.prog;

import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.atomic.AtomicLong;

/** Numeric kernel identities share the ordinary channel/mutex implementation. */
public final class RawSync {
    private RawSync() {}
    private static final AtomicLong nextChannel = new AtomicLong(1);
    private static final AtomicLong nextMutex = new AtomicLong(1);
    private static final ConcurrentHashMap<Long, Chan> channels = new ConcurrentHashMap<>();
    private static final ConcurrentHashMap<Long, Mutex> mutexes = new ConcurrentHashMap<>();

    public static long channelNew(long capacity) {
        Chan channel = Chan.createSemantic(capacity);
        long handle = nextChannel.getAndIncrement();
        if (handle <= 0) throw new KernelFailure("ChannelError", "channel handles exhausted");
        channels.put(handle, channel);
        return handle;
    }
    public static Chan channel(long handle) {
        if (handle == 0) return null;
        Chan channel = channels.get(handle);
        if (channel == null) throw new KernelFailure("ChannelError", "invalid channel handle " + handle);
        return channel;
    }
    private static void waitNil() {
        try { new CountDownLatch(1).await(); }
        catch (InterruptedException cancelled) {
            Thread.currentThread().interrupt();
            throw new KernelFailure("FutureError", "nil channel operation interrupted");
        }
    }
    public static void channelSend(long handle, FieldValue value) {
        Chan channel = channel(handle);
        if (channel == null) { waitNil(); return; }
        channel.send(value);
    }
    public static boolean channelTrySend(long handle, FieldValue value) {
        Chan channel = channel(handle);
        return channel != null && channel.trySend(value);
    }
    public static FieldValue received(Object received) {
        return received == null ? null : (FieldValue) ((Chan.Received) received).value;
    }
    public static FieldValue channelReceive(long handle) {
        Chan channel = channel(handle);
        if (channel == null) { waitNil(); return null; }
        return received(channel.receive());
    }
    public static FieldValue channelTryReceive(long handle) {
        Chan channel = channel(handle);
        return channel == null ? null : received(channel.tryReceive());
    }
    public static void channelClose(long handle) {
        Chan channel = channel(handle);
        if (channel == null) throw new KernelFailure("ChannelNil", "close of nil channel");
        channel.close();
    }
    public static boolean channelIsClosed(long handle) {
        Chan channel = channel(handle);
        return channel != null && channel.isClosed();
    }
    public static long mutexNew() {
        long handle = nextMutex.getAndIncrement();
        if (handle <= 0) throw new KernelFailure("MutexError", "mutex handles exhausted");
        mutexes.put(handle, Mutex.create());
        return handle;
    }
    public static Mutex mutex(long handle) {
        Mutex mutex = mutexes.get(handle);
        if (mutex == null) throw new KernelFailure("MutexError", "invalid mutex handle " + handle);
        return mutex;
    }
    public static void mutexLock(long handle) { mutex(handle).lock(); }
    public static void mutexUnlock(long handle) { mutex(handle).unlock(); }
}
