package able.prog;

import java.io.IOException;
import java.nio.channels.ReadableByteChannel;
import java.nio.channels.FileChannel;
import java.nio.channels.WritableByteChannel;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.security.MessageDigest;
import java.util.HexFormat;

/** POSIX capabilities absent from the public Java process/terminal APIs. */
public final class NativeOS {
    private static final String ABI = "@ABLE_NATIVE_ABI@";
    static {
        if (!ABI.isEmpty()) {
            try (var input = NativeOS.class.getResourceAsStream("/META-INF/able-native/libableos.so")) {
                if (input == null) throw new IOException("missing POSIX runtime");
                byte[] bytes = input.readAllBytes();
                if (!HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(bytes)).equals(ABI))
                    throw new IOException("POSIX runtime ABI mismatch");
                var file = Files.createTempFile("able-posix-", ".so");
                try { Files.write(file, bytes); System.load(file.toAbsolutePath().toString()); }
                finally { Files.deleteIfExists(file); }
            } catch (Exception error) { throw new ExceptionInInitializerError(error); }
        }
    }
    private NativeOS() {}
    public static boolean available() { return !ABI.isEmpty(); }
    static void require() throws IOException {
        if (!available()) throw new Failure("Unsupported", "POSIX runtime is unavailable on this platform");
    }
    public static final class Failure extends IOException {
        public final String kind;
        public Failure(String kind, String message) { super(message); this.kind = kind; }
    }
    static byte[] text(String value) throws IOException {
        if (value.indexOf(0) >= 0) throw new Failure("InvalidInput", "argument contains NUL");
        return value.getBytes(StandardCharsets.UTF_8);
    }
    static byte[][] texts(String[] values) throws IOException {
        byte[][] result = new byte[values.length][];
        for (int i = 0; i < result.length; i++) result[i] = text(values[i]);
        return result;
    }
    public static int descriptor(Object handle) throws IOException { require(); return descriptor0(handle); }
    public static ReadableByteChannel source(int fd) throws IOException { require(); return source0(fd); }
    public static WritableByteChannel sink(int fd) throws IOException { require(); return sink0(fd); }
    /** True for a regular-file FileChannel, which then ignores interrupts. */
    static boolean directFile(FileChannel channel) {
        try { return directFile0(channel); } catch (RuntimeException | UnsatisfiedLinkError unavailable) { return false; }
    }
    static native int descriptor0(Object handle);
    static native boolean directFile0(Object channel);
    static native byte[] listDirectory0(byte[] path);
    static native ReadableByteChannel source0(int fd) throws IOException;
    static native WritableByteChannel sink0(int fd) throws IOException;
    static native void close0(int fd) throws IOException;
    static native void append0(int fd) throws IOException;
    static native FileChannel openFile0(byte[] path, boolean readable, boolean writable, boolean append, boolean create, boolean truncate, int mode) throws IOException;
    static native long[] stat0(byte[] path) throws IOException;
    static native int[] spawn0(byte[] executable, byte[][] arguments, byte[][] environment, byte[] directory, int[] handles) throws IOException;
    static native int[] await0(int pid) throws IOException;
    static native void reap0(int pid) throws IOException;
    static native void signal0(int pid, int pidfd, int signal) throws IOException;
    static native boolean tty0(int fd);
    static native byte[] termios0(int fd) throws IOException;
    static native void raw0(int fd) throws IOException;
    static native void restore0(int fd, byte[] termios) throws IOException;
    static native int[] size0(int fd) throws IOException;
}
