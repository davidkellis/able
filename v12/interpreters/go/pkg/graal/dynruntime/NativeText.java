package able.prog;

import java.util.Objects;
import jdk.internal.misc.Unsafe;

/**
 * What StringStorage does with method handles, for native executables: those
 * interpret a handle that they made at run time.
 */
final class NativeText {
    private NativeText() {}

    private static final Unsafe UNSAFE = Unsafe.getUnsafe();
    // The image builder replaces these with the layout of its own objects.
    private static final long VALUE = UNSAFE.objectFieldOffset(String.class, "value");
    private static final long CODER = UNSAFE.objectFieldOffset(String.class, "coder");
    private static final long BASE = UNSAFE.arrayBaseOffset(byte[].class);

    static boolean latin1(String text) { return UNSAFE.getByte(text, CODER) == 0; }

    static byte[] value(String text) { return (byte[]) UNSAFE.getReference(text, VALUE); }

    static long word(byte[] data, int at) {
        Objects.checkFromIndexSize(at, 8, data.length);
        return UNSAFE.getLongUnaligned(data, BASE + at, false);
    }

    static int half(byte[] data, int at) {
        Objects.checkFromIndexSize(at, 4, data.length);
        return UNSAFE.getIntUnaligned(data, BASE + at, false);
    }

    private static final long ONES = 0x0101010101010101L, HIGHS = 0x8080808080808080L;

    /** See StringStorage.indexOf. */
    static int indexOf(byte[] data, int value, int from, int to) {
        int at = from;
        for (long pattern = (value & 0xffL) * ONES; at <= to - 8; at += 8) {
            long other = word(data, at) ^ pattern, hit = other - ONES & ~other & HIGHS;
            if (hit != 0) return at + (Long.numberOfTrailingZeros(hit) >>> 3);
        }
        for (; at < to; at++) if (data[at] == (byte) value) return at;
        return -1;
    }

    /** See StringStorage.countPositives. */
    static int countPositives(byte[] data, int from, int length) {
        int at = 0;
        for (; at <= length - 8; at += 8) {
            long high = word(data, from + at) & HIGHS;
            if (high != 0) return at + (Long.numberOfTrailingZeros(high) >>> 3);
        }
        for (; at < length; at++) if (data[from + at] < 0) return at;
        return length;
    }
}
