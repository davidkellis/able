package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.lang.invoke.VarHandle;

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
    private static final MethodHandle COUNT_POSITIVES, INDEX_OF;

    static {
        VarHandle value = null, coder = null;
        try {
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
        try {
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
    }

    /** True when the JDK byte scans below are available. */
    static boolean scans() { return INDEX_OF != null; }

    /**
     * The index of the first `value` byte in data[from, to), else -1.
     * Requires scans().
     */
    static int indexOf(byte[] data, int value, int from, int to) {
        try { return (int) INDEX_OF.invokeExact(data, value, from, to); }
        catch (Throwable impossible) { throw new IllegalStateException(impossible); }
    }

    /**
     * A count of leading bytes in data[from, from + length) below 0x80: the
     * whole length exactly when all are, otherwise at most the index of the
     * first other byte. Requires scans().
     */
    static int countPositives(byte[] data, int from, int length) {
        try { return (int) COUNT_POSITIVES.invokeExact(data, from, length); }
        catch (Throwable impossible) { throw new IllegalStateException(impossible); }
    }

    /** HostSupport may run in a child loader. Only expose the representation test. */
    public static boolean isCompactLatin1(String value) {
        return CODER != null && (byte) CODER.get(value) == 0;
    }

    private static byte[] latin1(String value) {
        return isCompactLatin1(value) ? (byte[]) VALUE.get(value) : null;
    }

    /** UTF-8 byte length. An unpaired surrogate counts three bytes. */
    public static long utf8Length(String value) {
        byte[] bytes = latin1(value);
        if (bytes == null) return utf16Length(value);
        int ascii = COUNT_POSITIVES == null ? 0 : countPositives(bytes, 0, bytes.length);
        // A branch-free sum of sign bits over the rest.
        int high = 0;
        for (int index = ascii; index < bytes.length; index++) high -= bytes[index] >> 7;
        return (long) bytes.length + high;
    }

    /**
     * Writes the UTF-8 of `value` into dst from `at` and returns the new end,
     * or returns -1 and writes nothing when it does not fit. An ASCII String
     * is one array copy; others encode as the kernel's String bytes do.
     */
    public static int putUtf8(String value, byte[] dst, int at) {
        byte[] bytes = latin1(value);
        if (bytes != null && COUNT_POSITIVES != null && countPositives(bytes, 0, bytes.length) == bytes.length) {
            if (bytes.length > dst.length - at) return -1;
            System.arraycopy(bytes, 0, dst, at, bytes.length);
            return at + bytes.length;
        }
        byte[] encoded = value.getBytes(java.nio.charset.StandardCharsets.UTF_8);
        if (encoded.length > dst.length - at) return -1;
        System.arraycopy(encoded, 0, dst, at, encoded.length);
        return at + encoded.length;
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
