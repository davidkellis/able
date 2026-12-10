package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.VarHandle;
import java.nio.ByteOrder;

/**
 * UTF-8 measures of java.lang.String. A compact (Latin-1) String stores one
 * byte per char, so its UTF-8 length is its length plus one for each byte at
 * or above 0x80, counted eight bytes at a time. Reading that storage needs
 * java.lang opened to this code (the jar manifest does); without it, or with
 * compact strings disabled, every String is measured char by char.
 */
public final class StringStorage {
    private StringStorage() {}

    private static final VarHandle VALUE, CODER;
    private static final VarHandle WORDS = MethodHandles.byteArrayViewVarHandle(long[].class, ByteOrder.LITTLE_ENDIAN);
    private static final long HIGHS = 0x8080808080808080L;

    static {
        VarHandle value = null, coder = null;
        try {
            MethodHandles.Lookup lookup = MethodHandles.privateLookupIn(String.class, MethodHandles.lookup());
            value = lookup.findVarHandle(String.class, "value", byte[].class);
            coder = lookup.findVarHandle(String.class, "coder", byte.class);
            // Trust the layout only if a Latin-1 sample reads back as expected.
            String sample = "abé";
            byte[] bytes = (byte[]) value.get(sample);
            if ((byte) coder.get(sample) != 0 || bytes.length != 3 || bytes[2] != (byte) 0xe9 || (byte) coder.get("Ā") != 1) {
                value = coder = null;
            }
        } catch (ReflectiveOperationException | RuntimeException unavailable) {
            value = coder = null;
        }
        VALUE = value;
        CODER = coder;
    }

    /** The bytes of a Latin-1 String (never modify them), else null. */
    static byte[] latin1(String value) {
        return CODER != null && (byte) CODER.get(value) == 0 ? (byte[]) VALUE.get(value) : null;
    }

    /** UTF-8 byte length. An unpaired surrogate counts three bytes. */
    public static long utf8Length(String value) {
        byte[] bytes = latin1(value);
        if (bytes == null) return utf16Length(value);
        int count = bytes.length, index = 0;
        long high = 0;
        for (; count - index >= 8; index += 8) high += Long.bitCount((long) WORDS.get(bytes, index) & HIGHS);
        for (; index < count; index++) if (bytes[index] < 0) high++;
        return count + high;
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
