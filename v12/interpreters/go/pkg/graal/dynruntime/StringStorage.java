package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.VarHandle;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;

/**
 * UTF-8 measures of java.lang.String. A compact (Latin-1) String stores one
 * byte per char, so its UTF-8 length is its length plus one for each byte at
 * or above 0x80. Reading that storage needs java.lang opened to this code
 * (the jar manifest does); without it, or with compact strings disabled,
 * every String is measured char by char. The same access reaches the JDK's
 * vectorized byte scans (StringCoding.countPositives, StringLatin1.indexOf),
 * which byte loops here cannot match: Graal CE does not vectorize loops.
 */
public final class StringStorage {
    private StringStorage() {}

    private static final VarHandle VALUE, CODER;
    private static final MethodHandle COUNT_POSITIVES, INDEX_OF, ADOPT;

    static {
        VarHandle value = null, coder = null;
        if (!NativeImage.IMAGE) try {
            MethodHandles.Lookup lookup = MethodHandles.privateLookupIn(String.class, MethodHandles.lookup());
            value = lookup.findVarHandle(String.class, "value", byte[].class);
            coder = lookup.findVarHandle(String.class, "coder", byte.class);
            // Trust the layout only if a Latin-1 sample reads back as expected.
            String sample = "ab\u00e9";
            byte[] bytes = (byte[]) value.get(sample);
            if ((byte) coder.get(sample) != 0 || bytes.length != 3 || bytes[2] != (byte) 0xe9 || (byte) coder.get("\u0100") != 1) {
                value = coder = null;
            }
        } catch (ReflectiveOperationException | RuntimeException unavailable) {
            value = coder = null;
        }
        VALUE = value;
        CODER = coder;
        MethodHandle positives = null, indexOf = null;
        if (!NativeImage.IMAGE) try {
            MethodHandles.Lookup lookup = MethodHandles.privateLookupIn(String.class, MethodHandles.lookup());
            MethodType scan = MethodType.methodType(int.class, byte[].class, int.class, int.class);
            positives = lookup.findStatic(Class.forName("java.lang.StringCoding"), "countPositives", scan);
            indexOf = lookup.findStatic(Class.forName("java.lang.StringLatin1"), "indexOf", scan.appendParameterTypes(int.class));
            byte[] sample = {'a', '\n', (byte) 0xe9, '\n'};
            if ((int) indexOf.invokeExact(sample, (int) '\n', 2, 4) != 3 || (int) positives.invokeExact(sample, 0, 2) != 2
                    || (int) positives.invokeExact(sample, 0, 4) > 2) positives = indexOf = null;
        } catch (Throwable unavailable) {
            positives = indexOf = null;
        }
        COUNT_POSITIVES = positives;
        INDEX_OF = indexOf;
        MethodHandle adopt = null;
        if (value != null && ShortBytes.available()) try {
            // String(byte[] value, byte coder) keeps the array it is given.
            adopt = MethodHandles.privateLookupIn(String.class, MethodHandles.lookup())
                .findConstructor(String.class, MethodType.methodType(void.class, byte[].class, byte.class));
            byte[] sample = {'a', (byte) 0xe9};
            String text = (String) adopt.invokeExact(sample, (byte) 0);
            if (!text.equals("a\u00e9") || (byte[]) value.get(text) != sample) adopt = null;
        } catch (Throwable unavailable) {
            adopt = null;
        }
        ADOPT = adopt;
    }

    /** True when the JDK byte scans below are available. */
    static boolean scans() { return NativeImage.IMAGE || INDEX_OF != null; }

    /**
     * The index of the first `value` byte in data[from, to), else -1.
     * Requires scans().
     */
    static int indexOf(byte[] data, int value, int from, int to) {
        if (NativeImage.IMAGE) return NativeText.indexOf(data, value, from, to);
        try { return (int) INDEX_OF.invokeExact(data, value, from, to); }
        catch (Throwable impossible) { throw new IllegalStateException(impossible); }
    }

    /**
     * A count of leading bytes in data[from, from + length) below 0x80: the
     * whole length exactly when all are, otherwise at most the index of the
     * first other byte. Requires scans().
     */
    static int countPositives(byte[] data, int from, int length) {
        if (NativeImage.IMAGE) return NativeText.countPositives(data, from, length);
        try { return (int) COUNT_POSITIVES.invokeExact(data, from, length); }
        catch (Throwable impossible) { throw new IllegalStateException(impossible); }
    }

    /** HostSupport may run in a child loader. Only expose the representation test. */
    public static boolean isCompactLatin1(String value) {
        if (NativeImage.IMAGE) return NativeText.latin1(value);
        return CODER != null && (byte) CODER.get(value) == 0;
    }

    private static byte[] latin1(String value) {
        if (NativeImage.IMAGE) return NativeText.latin1(value) ? NativeText.value(value) : null;
        return isCompactLatin1(value) ? (byte[]) VALUE.get(value) : null;
    }

    /** The String of `count` Latin-1 chars from data[from]. */
    static String latin1String(byte[] data, int from, int count) {
        if (count == 0) return "";
        if (ADOPT == null) return new String(data, from, count, StandardCharsets.ISO_8859_1);
        java.util.Objects.checkFromIndexSize(from, count, data.length);
        try { return (String) ADOPT.invokeExact(ShortBytes.copy(data, from, count), (byte) 0); }
        catch (Throwable impossible) { throw new IllegalStateException(impossible); }
    }

    /** UTF-8 byte length. An unpaired surrogate counts three bytes. */
    public static long utf8Length(String value) {
        byte[] bytes = latin1(value);
        if (bytes == null) return utf16Length(value);
        if (bytes.length <= 32) return bytes.length + shortHighs(bytes);
        int ascii = !scans() ? 0 : countPositives(bytes, 0, bytes.length);
        // A branch-free sum of sign bits over the rest.
        int high = 0;
        for (int index = ascii; index < bytes.length; index++) high -= bytes[index] >> 7;
        return (long) bytes.length + high;
    }

    /**
     * How many bytes are at or above 0x80, for texts too short to repay a call
     * of the vectorized scan. Without loops up to 15 bytes: the lengths of
     * words vary too much for a loop's exit to be predicted.
     */
    private static int shortHighs(byte[] bytes) {
        int count = bytes.length;
        if (count <= 15) return Long.bitCount(shortHead(bytes) & ~LOWS) + Long.bitCount(shortTail(bytes) & ~LOWS << 8 >>> 8);
        int high = 0, at = 0;
        for (; at <= count - 8; at += 8) high += Long.bitCount(word(bytes, at) & ~LOWS);
        // The last eight bytes, without those counted already.
        return at == count ? high : high + Long.bitCount(word(bytes, count - 8) >>> (8 * (at + 8 - count)) & ~LOWS);
    }

    /**
     * Writes the UTF-8 of `value` into dst from `at` and returns the new end,
     * or returns -1 and writes nothing when it does not fit. An ASCII String
     * is one array copy; others encode as the kernel's String bytes do.
     */
    public static int putUtf8(String value, byte[] dst, int at) {
        byte[] bytes = latin1(value);
        if (bytes != null && scans() && countPositives(bytes, 0, bytes.length) == bytes.length) {
            if (bytes.length > dst.length - at) return -1;
            System.arraycopy(bytes, 0, dst, at, bytes.length);
            return at + bytes.length;
        }
        byte[] encoded = value.getBytes(StandardCharsets.UTF_8);
        if (encoded.length > dst.length - at) return -1;
        System.arraycopy(encoded, 0, dst, at, encoded.length);
        return at + encoded.length;
    }

    private static final VarHandle LONGS = NativeImage.IMAGE ? null : MethodHandles.byteArrayViewVarHandle(long[].class, ByteOrder.LITTLE_ENDIAN);
    private static final VarHandle INTS = NativeImage.IMAGE ? null : MethodHandles.byteArrayViewVarHandle(int[].class, ByteOrder.LITTLE_ENDIAN);

    /** Eight bytes from data[at], little-endian. */
    static long word(byte[] data, int at) { return NativeImage.IMAGE ? NativeText.word(data, at) : (long) LONGS.get(data, at); }
    private static int half(byte[] data, int at) { return NativeImage.IMAGE ? NativeText.half(data, at) : (int) INTS.get(data, at); }

    /**
     * shortHead and shortTail hold a Latin-1 String of at most 15 chars whole:
     * the first eight bytes, then the rest below a byte with its length + 1.
     * Two such Strings are equal exactly when both words are. The tail is 0
     * for any other String (whose head means nothing), and never 0 for these.
     */
    static long shortTail(String value) {
        byte[] bytes = latin1(value);
        return bytes == null || bytes.length > 15 ? 0 : shortTail(bytes);
    }

    private static long shortTail(byte[] bytes) {
        int count = bytes.length;
        long length = (long) (count + 1) << 56;
        if (ShortBytes.available()) return length | ShortBytes.rest(bytes);
        return count <= 8 ? length : length | word(bytes, count - 8) >>> (128 - 8 * count);
    }

    static long shortHead(String value) { return shortHead(latin1(value)); }

    private static long shortHead(byte[] bytes) {
        if (ShortBytes.available()) return ShortBytes.head(bytes);
        int count = bytes.length;
        if (count >= 8) return word(bytes, 0);
        if (count >= 4) {
            return half(bytes, 0) & 0xffffffffL
                    | (half(bytes, count - 4) & 0xffffffffL) << (8 * (count - 4));
        }
        if (count == 0) return 0;
        int middle = count >>> 1, last = count - 1;
        return bytes[0] & 255 | (bytes[middle] & 255) << (8 * middle) | (bytes[last] & 255) << (8 * last);
    }

    private static final long ONES = 0x0101010101010101L, LOWS = 0x7f7f7f7f7f7f7f7fL;

    /** The high bit of each byte of `word` that equals the byte repeated in `pattern`. */
    private static long matches(long word, long pattern) {
        long other = word ^ pattern;
        return ~((other & LOWS) + LOWS | other | LOWS);
    }

    /**
     * The parts of `value` between non-overlapping occurrences of the
     * non-empty `delimiter`. One-byte delimiters of a compact String are
     * found eight bytes at a time: parts are often shorter than the cost of
     * starting a search for each.
     */
    public static String[] split(String value, String delimiter) {
        byte[] bytes = latin1(value);
        int width = delimiter.length();
        if (bytes == null || width != 1) return splitSearch(value, delimiter, width);
        char wanted = delimiter.charAt(0);
        if (wanted > 0xff) return new String[] {value};
        long pattern = wanted * ONES;
        int length = bytes.length, words = length & ~7, count = 1;
        for (int at = 0; at < words; at += 8) count += Long.bitCount(matches(word(bytes, at), pattern));
        for (int at = words; at < length; at++) if (bytes[at] == (byte) wanted) count++;
        String[] parts = new String[count];
        int start = 0, next = 0;
        for (int at = 0; at < words; at += 8) {
            for (long hits = matches(word(bytes, at), pattern); hits != 0; hits &= hits - 1) {
                int hit = at + (Long.numberOfTrailingZeros(hits) >>> 3);
                parts[next++] = latin1String(bytes, start, hit - start);
                start = hit + 1;
            }
        }
        for (int at = words; at < length; at++) {
            if (bytes[at] != (byte) wanted) continue;
            parts[next++] = latin1String(bytes, start, at - start);
            start = at + 1;
        }
        parts[next] = latin1String(bytes, start, length - start);
        return parts;
    }

    private static String[] splitSearch(String value, String delimiter, int width) {
        int count = 1;
        for (int start = 0, hit; (hit = value.indexOf(delimiter, start)) >= 0; start = hit + width) count++;
        String[] parts = new String[count];
        int start = 0;
        for (int i = 0; i < count - 1; i++) {
            int hit = value.indexOf(delimiter, start);
            parts[i] = value.substring(start, hit);
            start = hit + width;
        }
        parts[count - 1] = value.substring(start);
        return parts;
    }

    private static long utf16Length(String value) {
        int count = value.length();
        long total = 0;
        for (int index = 0; index < count; index++) {
            char current = value.charAt(index);
            if (current < 0x80) total += 1;
            else if (current < 0x800) total += 2;
            else if (Character.isHighSurrogate(current) && index + 1 < count && Character.isLowSurrogate(value.charAt(index + 1))) {
                total += 4;
                index++;
            } else total += 3;
        }
        return total;
    }
}
