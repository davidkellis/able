package able.prog;

import java.io.Closeable;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.lang.ref.ReferenceQueue;
import java.lang.ref.WeakReference;
import java.nio.ByteBuffer;
import java.nio.channels.ClosedChannelException;
import java.nio.channels.FileChannel;
import java.nio.channels.ReadableByteChannel;
import java.nio.channels.WritableByteChannel;
import java.util.HashSet;

/** Core Java stream operations. Language records are constructed by Able. */
public final class ProcessIO {
    private ProcessIO() {}
    private static InputStream standardInput;
    public static synchronized InputStream standardInput() throws IOException {
        // A language stdin capability must not read ahead before its descriptor
        // is inherited by a child. NIO also parks virtual readers on pipes.
        if (standardInput == null) standardInput = NativeOS.available()
            ? java.nio.channels.Channels.newInputStream(NativeOS.source(0)) : System.in;
        return standardInput;
    }
    private static final ReferenceQueue<Object> collected = new ReferenceQueue<>();
    private static final HashSet<Identity> closed = new HashSet<>();
    private static final class Identity extends WeakReference<Object> {
        private final int hash;
        Identity(Object value) { super(value, collected); hash = System.identityHashCode(value); }
        public int hashCode() { return hash; }
        public boolean equals(Object other) {
            if (this == other) return true;
            Object value = get();
            return value != null && other instanceof Identity identity && value == identity.get();
        }
    }
    private static void clean() {
        for (Object reference; (reference = collected.poll()) != null;) closed.remove(reference);
    }
    private static void validate(Object handle) throws IOException {
        if (!(handle instanceof InputStream || handle instanceof OutputStream
                || handle instanceof ReadableByteChannel || handle instanceof WritableByteChannel))
            throw new IOException("invalid IoHandle");
    }
    private static void check(Object handle) throws IOException {
        validate(handle);
        synchronized (closed) {
            clean();
            if (closed.contains(new Identity(handle))) throw new ClosedChannelException();
        }
    }
    public static short[] read(Object handle, int maximum) throws IOException {
        validate(handle);
        if (maximum <= 0) return new short[0];
        check(handle);
        byte[] data = new byte[maximum];
        int count = readBytes(handle, data);
        if (count < 0) return null;
        short[] result = new short[count];
        for (int i = 0; i < count; i++) result[i] = (short)(data[i] & 255);
        return result;
    }
    static int readBytes(Object handle, byte[] data) throws IOException {
        check(handle);
        if (handle instanceof InputStream input) return input.read(data);
        if (handle instanceof ReadableByteChannel channel) return channel.read(ByteBuffer.wrap(data));
        throw new IOException("handle is not readable");
    }
    public static int write(Object handle, short[] bytes) throws IOException {
        validate(handle);
        if (bytes.length == 0) return 0;
        check(handle);
        byte[] data = new byte[bytes.length];
        for (int i = 0; i < data.length; i++) data[i] = (byte)bytes[i];
        if (handle instanceof OutputStream output) { output.write(data); return data.length; }
        if (handle instanceof WritableByteChannel channel) return channel.write(ByteBuffer.wrap(data));
        throw new IOException("handle is not writable");
    }
    public static void flush(Object handle) throws IOException {
        check(handle);
        if (handle instanceof FileChannel channel) channel.force(true);
        else if (handle instanceof java.io.Flushable output) output.flush();
        else throw new IOException("handle cannot be flushed");
    }
    public static void close(Object handle) throws IOException {
        check(handle);
        synchronized (closed) {
            clean();
            if (!closed.add(new Identity(handle))) throw new ClosedChannelException();
        }
        ((Closeable)handle).close();
    }
}
