package able.prog;

import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.FilterInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.PrintStream;
import java.nio.charset.Charset;
import java.nio.file.Files;
import java.nio.file.Path;

/**
 * Standard output and error of an Able program, both UTF-8.
 *
 * `print`, the io module's stdout handle and System.out share one buffer, so
 * their output keeps program order. Writes to a terminal are flushed after
 * each line; other destinations get a block buffer. The buffer is flushed
 * before anything is written to standard error, before standard input is
 * read, before a child process starts, when main ends, on os.exit and on the
 * fatal stack-overflow abort (shutdown hook or explicit flush), so output
 * never appears out of order or goes missing.
 *
 * A JDK FileOutputStream does the writes: it ignores thread interrupts, which
 * Able cancellation uses, where an NIO channel would close itself.
 */
public final class Console {
    private Console() {}

    private static final int CAPACITY = 1 << 15;
    private static final Object lock = new Object();
    private static final byte[] buffer = new byte[CAPACITY];
    private static int used;
    private static final FileOutputStream stdout = new FileOutputStream(FileDescriptor.out);
    private static final FileOutputStream stderr = new FileOutputStream(FileDescriptor.err);
    private static final boolean lineMode = terminal();
    private static final byte[] TRUE = {'t', 'r', 'u', 'e', '\n'};
    private static final byte[] FALSE = {'f', 'a', 'l', 's', 'e', '\n'};
    // Not StandardCharsets, whose initialization builds eight charsets.
    private static final Charset UTF_8 = Charset.forName("UTF-8");

    static {
        System.setOut(new PrintStream(new Out(), lineMode, UTF_8));
        System.setErr(new PrintStream(new Err(), true, UTF_8));
        Runtime.getRuntime().addShutdownHook(new FlushHook());
    }

    /** Installs the console streams; the program entry calls it first. */
    public static void install() {}

    // Linux names a terminal's device; elsewhere every line is flushed.
    private static boolean terminal() {
        try {
            String target = Files.readSymbolicLink(Path.of("/proc/self/fd/1")).toString();
            return target.startsWith("/dev/pts/") || target.startsWith("/dev/tty") || target.equals("/dev/console");
        } catch (Exception | LinkageError unknown) {
            return true;
        }
    }

    public static void println(String text) {
        synchronized (lock) {
            try {
                int end = putUtf8(text, used);
                if (end < 0) {
                    drain();
                    end = putUtf8(text, 0);
                    if (end < 0) {
                        stdout.write(text.getBytes(UTF_8));
                        end = 0;
                    }
                }
                if (end == CAPACITY) {
                    used = end;
                    drain();
                    end = 0;
                }
                buffer[end] = '\n';
                // Advanced only once the line is complete (a stack overflow
                // may interrupt this method), so lines are never torn.
                used = end + 1;
                if (lineMode) drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    /*
     * Writes text's UTF-8 bytes into the buffer at `at` and returns the end,
     * or -1 if they do not fit. A short ASCII String is copied char by char;
     * others go through the JDK's encoder. (StringStorage could copy without
     * the encoder's array, but its setup costs milliseconds of startup.)
     */
    private static int putUtf8(String text, int at) {
        int length = text.length();
        if (length <= SHORT && length <= CAPACITY - at) {
            int index = 0;
            for (; index < length; index++) {
                char c = text.charAt(index);
                if (c >= 0x80) break;
                buffer[at + index] = (byte) c;
            }
            if (index == length) return at + length;
        }
        byte[] encoded = text.getBytes(UTF_8);
        if (encoded.length > CAPACITY - at) return -1;
        System.arraycopy(encoded, 0, buffer, at, encoded.length);
        return at + encoded.length;
    }

    private static final int SHORT = 64;

    public static void println(long value) {
        synchronized (lock) {
            try {
                if (CAPACITY - used < 21) drain();
                int end = putLong(buffer, used, value);
                buffer[end] = '\n';
                used = end + 1;
                if (lineMode) drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    /** A float's Display text (FloatDisplay) and a newline. */
    public static void println(double value) {
        synchronized (lock) {
            try {
                if (CAPACITY - used <= FloatDisplay.MAX_LENGTH) drain();
                int end = FloatDisplay.write(value, buffer, used);
                buffer[end] = '\n';
                used = end + 1;
                if (lineMode) drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    public static void println(float value) {
        synchronized (lock) {
            try {
                if (CAPACITY - used <= FloatDisplay.MAX_LENGTH) drain();
                int end = FloatDisplay.write(value, buffer, used);
                buffer[end] = '\n';
                used = end + 1;
                if (lineMode) drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    public static void println(boolean value) {
        byte[] bytes = value ? TRUE : FALSE;
        synchronized (lock) {
            try {
                if (CAPACITY - used < bytes.length) drain();
                System.arraycopy(bytes, 0, buffer, used, bytes.length);
                used += bytes.length;
                if (lineMode) drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    // Writes value's decimal digits at offset and returns the end offset.
    private static int putLong(byte[] target, int offset, long value) {
        if (value == Long.MIN_VALUE) {
            byte[] digits = "-9223372036854775808".getBytes(UTF_8);
            System.arraycopy(digits, 0, target, offset, digits.length);
            return offset + digits.length;
        }
        if (value < 0) {
            target[offset++] = '-';
            value = -value;
        }
        int length = 1;
        for (long bound = 10; length < 19 && value >= bound; bound *= 10) length++;
        int end = offset + length;
        for (int at = end - 1; at >= offset; at--) {
            target[at] = (byte) ('0' + value % 10);
            value /= 10;
        }
        return end;
    }

    /** Writes everything buffered to standard output. */
    public static void flush() {
        synchronized (lock) {
            try {
                drain();
            } catch (IOException failed) {
                used = 0;
            }
        }
    }

    private static void drain() throws IOException {
        if (used == 0) return;
        int size = used;
        used = 0;
        stdout.write(buffer, 0, size);
    }

    private static void write(byte[] bytes, int offset, int size) throws IOException {
        synchronized (lock) {
            if (size >= CAPACITY - used) {
                drain();
                if (size >= CAPACITY) {
                    stdout.write(bytes, offset, size);
                    return;
                }
            }
            System.arraycopy(bytes, offset, buffer, used, size);
            used += size;
        }
    }

    // A class, not a method reference: a lambda's first link costs startup time.
    private static final class FlushHook extends Thread {
        FlushHook() { super("able-stdout-flush"); }
        @Override public void run() { flush(); }
    }

    /** Standard output as System.out and the io stdout handle see it. */
    private static final class Out extends OutputStream {
        // NativeOS.descriptor finds the file descriptor through this field.
        private final OutputStream out = stdout;
        @Override public void write(int value) throws IOException { Console.write(new byte[]{(byte) value}, 0, 1); }
        @Override public void write(byte[] bytes, int offset, int size) throws IOException {
            java.util.Objects.checkFromIndexSize(offset, size, bytes.length);
            Console.write(bytes, offset, size);
        }
        @Override public void flush() throws IOException {
            synchronized (lock) { drain(); }
        }
        @Override public void close() throws IOException {
            synchronized (lock) { drain(); out.close(); }
        }
    }

    /** Standard error: unbuffered, after everything printed so far. */
    private static final class Err extends OutputStream {
        private final OutputStream out = stderr;
        @Override public void write(int value) throws IOException { write(new byte[]{(byte) value}, 0, 1); }
        @Override public void write(byte[] bytes, int offset, int size) throws IOException {
            java.util.Objects.checkFromIndexSize(offset, size, bytes.length);
            synchronized (lock) {
                drain();
                out.write(bytes, offset, size);
            }
        }
        @Override public void close() throws IOException { out.close(); }
    }

    /** Standard input: a read first shows the program's pending output (a prompt). */
    public static InputStream input(InputStream raw) {
        return new In(raw);
    }

    private static final class In extends FilterInputStream {
        In(InputStream raw) { super(raw); }
        @Override public int read() throws IOException { flush(); return in.read(); }
        @Override public int read(byte[] bytes, int offset, int size) throws IOException { flush(); return in.read(bytes, offset, size); }
        @Override public long skip(long count) throws IOException { return in.skip(count); }
    }
}
