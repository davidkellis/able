package able.prog;

import java.io.Flushable;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.channels.ClosedChannelException;
import java.nio.channels.FileChannel;
import java.nio.channels.SeekableByteChannel;

/**
 * File capability with the access modes requested by Able. A regular file
 * never blocks indefinitely, so its reads, writes and seeks run on the caller,
 * as the JDK runs FileChannel IO on virtual threads; other files (FIFOs,
 * devices) keep their syscalls on BlockingIO workers. fsync and close always
 * use a worker.
 */
public final class FileHandle implements SeekableByteChannel, Flushable {
    private final FileChannel channel;
    private final boolean readable, writable, positionedAppend, direct;
    public final String path;

    FileHandle(FileChannel channel, String path, boolean readable, boolean writable, boolean positionedAppend) {
        this.channel = channel;
        this.path = path;
        this.readable = readable;
        this.writable = writable;
        this.positionedAppend = positionedAppend;
        // Also makes the channel ignore interrupts, as a worker never sees them.
        this.direct = NativeOS.available() && NativeOS.directFile(channel);
    }
    private void check() throws IOException {
        if (!channel.isOpen()) throw new ClosedChannelException();
    }
    public synchronized int read(ByteBuffer buffer) throws IOException {
        check();
        if (!readable) throw new IOException("bad file descriptor");
        return direct ? channel.read(buffer) : BlockingIO.call(() -> channel.read(buffer));
    }
    public synchronized int write(ByteBuffer buffer) throws IOException {
        check();
        if (!writable) throw new IOException("bad file descriptor");
        // Java rejects READ+APPEND. Preserve a shared read/write position and
        // serialize writes on this capability in that configuration.
        if (direct) return writeChannel(buffer);
        return BlockingIO.call(() -> writeChannel(buffer));
    }
    private int writeChannel(ByteBuffer buffer) throws IOException {
        if (positionedAppend) channel.position(channel.size());
        return channel.write(buffer);
    }
    public synchronized long position() throws IOException {
        check(); return direct ? channel.position() : BlockingIO.call(() -> channel.position());
    }
    public synchronized SeekableByteChannel position(long value) throws IOException {
        check();
        if (direct) channel.position(value);
        else BlockingIO.call(() -> {channel.position(value); return null;});
        return this;
    }
    public synchronized long size() throws IOException { check(); return direct ? channel.size() : BlockingIO.call(() -> channel.size()); }
    public synchronized SeekableByteChannel truncate(long value) throws IOException {
        check();
        if (!writable) throw new IOException("bad file descriptor");
        if (direct) channel.truncate(value);
        else BlockingIO.call(() -> {channel.truncate(value); return null;});
        return this;
    }
    public synchronized void flush() throws IOException { check(); BlockingIO.call(() -> {channel.force(true); return null;}); }
    public boolean isOpen() { return channel.isOpen(); }
    public void close() throws IOException { BlockingIO.call(() -> {channel.close(); return null;}); }
}
