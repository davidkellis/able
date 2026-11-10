package able.prog;

import java.io.BufferedInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.PushbackInputStream;
import java.nio.ByteBuffer;
import java.nio.charset.CodingErrorAction;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

/** UTF-8 and line operations at the core host boundary. */
public final class FileText {
    private FileText() {}
    public static String decode(byte[] data) throws IOException {
        return StandardCharsets.UTF_8.newDecoder().onMalformedInput(CodingErrorAction.REPORT)
            .onUnmappableCharacter(CodingErrorAction.REPORT).decode(ByteBuffer.wrap(data)).toString();
    }
    public static String normalize(String value) { return value.replace("\r\n", "\n").replace('\r', '\n'); }
    public static String[] split(String value) {
        if (value.isEmpty()) return new String[0];
        String[] lines = value.split("\n", -1);
        return lines[lines.length-1].isEmpty() ? Arrays.copyOf(lines, lines.length-1) : lines;
    }
    public static String readPrefix(Path path, int count) throws IOException {
        // Open even for an empty prefix, matching the missing-path behavior.
        try (var input = new PushbackInputStream(new BufferedInputStream(Files.newInputStream(path), 65536), 1)) {
            StringBuilder result = new StringBuilder();
            ByteArrayOutputStream line = new ByteArrayOutputStream();
            for (int number = 0; number < count; number++) {
                line.reset();
                int value = input.read();
                if (value < 0) break;
                while (value >= 0 && value != 10 && value != 13) {
                    line.write(value); value = input.read();
                }
                if (value == 13) {
                    int next = input.read();
                    if (next >= 0 && next != 10) input.unread(next);
                }
                result.append(decode(line.toByteArray())).append('\n');
                if (value < 0) break;
            }
            return result.toString();
        }
    }
    // UTF-16 ordering differs from scalar/UTF-8 order for supplementary names.
    public static int compareNames(String left, String right) {
        int a = 0, b = 0;
        while (a < left.length() && b < right.length()) {
            int x = left.codePointAt(a), y = right.codePointAt(b);
            if (x != y) return Integer.compare(x, y);
            a += Character.charCount(x); b += Character.charCount(y);
        }
        return Integer.compare(left.length()-a, right.length()-b);
    }
}
