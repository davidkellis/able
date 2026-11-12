package able.prog;

import java.util.Arrays;
import java.nio.charset.StandardCharsets;

public final class UnicodeFold {
    public static long fromCodepoint(long value) {
        if (value < 0 || value > 0x10ffff)
            throw new KernelFailure("StringEncodingError", "codepoint must be within Unicode range 0..0x10FFFF");
        if (value >= 0xd800 && value <= 0xdfff)
            throw new KernelFailure("StringEncodingError", "invalid Unicode codepoint " + value);
        return value;
    }

    public static long next(long value) {
        if (value >= 'A' && value <= 'Z') return value + 32;
        if (value >= 'a' && value <= 'z') {
            if (value == 'k') return 0x212a;
            if (value == 's') return 0x17f;
            return value - 32;
        }
        long key = value << 21;
        int index = Arrays.binarySearch(UnicodeFoldData.MAPPINGS, key);
        if (index < 0) index = -index - 1;
        if (index < UnicodeFoldData.MAPPINGS.length && UnicodeFoldData.MAPPINGS[index] >>> 21 == value)
            return UnicodeFoldData.MAPPINGS[index] & 0x1fffff;
        return value;
    }

    public static String decode(byte[] bytes) {
        return decode(bytes, bytes.length);
    }

    public static String decode(byte[] bytes, int size) {
        int ascii = 0;
        while (ascii < size && bytes[ascii] >= 0) ascii++;
        if (ascii == size) return new String(bytes, 0, size, StandardCharsets.ISO_8859_1);
        int first = bytes[ascii] & 255;
        if (first == 194 || first == 195) return decodeLatin1(bytes, size, ascii);
        return decodeGeneral(bytes, size, ascii);
    }

    private static String decodeLatin1(byte[] bytes, int size, int ascii) {
        byte[] decoded = new byte[size];
        System.arraycopy(bytes, 0, decoded, 0, ascii);
        int output = ascii;
        for (int index = ascii; index < size;) {
            int first = bytes[index] & 255;
            if (first < 128) {
                decoded[output++] = (byte)first;
                index++;
            } else if ((first == 194 || first == 195) && index + 1 < size && (bytes[index + 1] & 192) == 128) {
                decoded[output++] = (byte)(((first & 3) << 6) | (bytes[index + 1] & 63));
                index += 2;
            } else {
                return decodeGeneral(bytes, size, ascii);
            }
        }
        return new String(decoded, 0, output, StandardCharsets.ISO_8859_1);
    }

    private static String decodeGeneral(byte[] bytes, int size, int ascii) {
        char[] decoded = new char[size];
        for (int index = 0; index < ascii; index++) decoded[index] = (char)bytes[index];
        int output = ascii;
        for (int index = ascii; index < size;) {
            int first = bytes[index] & 255;
            if (first < 128) {
                decoded[output++] = (char)first;
                index++;
                continue;
            }
            int count = first < 224 ? 2 : first < 240 ? 3 : 4;
            if (first < 194 || first > 244 || size - index < count)
                throw invalidUTF8(index);
            int second = bytes[index + 1] & 255;
            if (second < 128 || second > 191 ||
                first == 224 && second < 160 || first == 237 && second >= 160 ||
                first == 240 && second < 144 || first == 244 && second >= 144)
                throw invalidUTF8(index);
            int codepoint = first & (127 >> count);
            codepoint = (codepoint << 6) | (second & 63);
            for (int offset = 2; offset < count; offset++) {
                int next = bytes[index + offset] & 255;
                if ((next & 192) != 128) throw invalidUTF8(index);
                codepoint = (codepoint << 6) | (next & 63);
            }
            if (codepoint < 65536) decoded[output++] = (char)codepoint;
            else {
                codepoint -= 65536;
                decoded[output++] = (char)(55296 + (codepoint >> 10));
                decoded[output++] = (char)(56320 + (codepoint & 1023));
            }
            index += count;
        }
        return new String(decoded, 0, output);
    }

    private static KernelFailure invalidUTF8(int index) {
        return new KernelFailure("StringEncodingError", "invalid UTF-8 at byte " + index);
    }
}
