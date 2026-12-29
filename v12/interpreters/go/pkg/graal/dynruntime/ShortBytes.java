package able.prog;

import java.nio.ByteOrder;
import jdk.internal.misc.Unsafe;

/**
 * Reads and copies byte arrays of word length (a few bytes to 16) without
 * branching on the length: the lengths of the words of a text cannot be
 * predicted, and a mispredicted branch costs more than the work itself.
 *
 * An array's data starts at a multiple of eight and objects are aligned to
 * eight bytes, so the eight bytes from the start of a non-empty array, or from
 * index 8 of one longer than that, lie inside the object. Those after the
 * last element are padding: masked away when read, harmless when written.
 */
final class ShortBytes {
    private ShortBytes() {}

    private static final Unsafe UNSAFE = unsafe();
    private static final long BASE = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(byte[].class);

    /** Null unless the package is exported and the layout is as described. */
    private static Unsafe unsafe() {
        if (ByteOrder.nativeOrder() != ByteOrder.LITTLE_ENDIAN) return null;
        try {
            Unsafe unsafe = Unsafe.getUnsafe();
            return unsafe.arrayBaseOffset(byte[].class) % 8 == 0 && unsafe.unalignedAccess() ? unsafe : null;
        } catch (IllegalAccessError hidden) { return null; }
    }

    static boolean available() { return UNSAFE != null; }

    /** The first eight bytes, little-endian, with zeros past the end. */
    static long head(byte[] bytes) {
        int count = bytes.length;
        if (count == 0) return 0;
        long word = UNSAFE.getLong(bytes, BASE);
        return word & (-1L >>> (64 - 8 * Math.min(count, 8)));
    }

    /** Bytes 8 to 14 of at most 15, little-endian, with zeros past the end. */
    static long rest(byte[] bytes) {
        int count = bytes.length;
        if (count == 0) return 0;
        // At most 8 bytes: the shifts add up to 64 and leave nothing.
        long word = UNSAFE.getLongUnaligned(bytes, BASE + Math.max(count - 8, 0));
        return (word >>> 1) >>> Math.min(127 - 8 * count, 63);
    }

    /** A copy of data[from, from + count), which must lie in the array. */
    static byte[] copy(byte[] data, int from, int count) {
        // The source may hold other data after the part, but not end there.
        if (count < 1 || count > 16 || data.length - from < 8) return java.util.Arrays.copyOfRange(data, from, from + count);
        byte[] copy = (byte[]) UNSAFE.allocateUninitializedArray(byte.class, count);
        // Two words that overlap: the same one twice for at most 8 bytes.
        long source = BASE + from, last = Math.max(count - 8, 0);
        long first = UNSAFE.getLongUnaligned(data, source), second = UNSAFE.getLongUnaligned(data, source + last);
        UNSAFE.putLong(copy, BASE, first);
        UNSAFE.putLongUnaligned(copy, BASE + last, second);
        return copy;
    }
}
