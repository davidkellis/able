package able.prog;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.charset.CharsetDecoder;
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
    public static String[] readLines(Path path, int count) throws IOException {
        // Open even for an empty prefix, matching missing-path behavior.
        try (var input = Files.newInputStream(path)) {
            Reader reader = new Reader(input, 65536);
            var lines = new java.util.ArrayList<String>();
            for (int number = 0; number < count; number++) {
                String line = reader.next(false);
                if (line == null) break;
                lines.add(line);
            }
            return lines.toArray(String[]::new);
        }
    }
    public static String readPrefix(Path path, int count) throws IOException {
        String[] lines = readLines(path, count);
        return lines.length == 0 ? "" : String.join("\n", lines) + "\n";
    }
    // Scalar (UTF-8 byte) order. UTF-16 order differs from it only where one
    // side has a surrogate: after an equal prefix that side holds a
    // supplementary scalar, which is above every BMP char.
    public static int compareNames(String left, String right) {
        int count = Math.min(left.length(), right.length());
        for (int i = 0; i < count; i++) {
            char x = left.charAt(i), y = right.charAt(i);
            if (x == y) continue;
            boolean high = Character.isSurrogate(x);
            if (high != Character.isSurrogate(y)) return high ? 1 : -1;
            return x < y ? -1 : 1;
        }
        return Integer.compare(left.length(), right.length());
    }
    /** Chunk-scanned UTF-8 lines; read-ahead belongs to one buffered reader. */
    public static final class Reader {
        private final Object handle;
        private final byte[] buffer;
        private final CharsetDecoder decoder = StandardCharsets.UTF_8.newDecoder()
            .onMalformedInput(CodingErrorAction.REPORT).onUnmappableCharacter(CodingErrorAction.REPORT);
        private int offset, end;
        private boolean eof;
        private byte[] invalid;

        public Reader(Object handle, int chunkSize) {
            this.handle = handle;
            this.buffer = new byte[Math.max(1, chunkSize)];
        }
        private void fill() throws IOException {
            if (eof) return;
            offset = end = 0;
            int count;
            do { count = ProcessIO.readBytes(handle, buffer); } while (count == 0);
            if (count < 0) eof = true;
            else end = count;
        }
        public String next(boolean streaming) throws IOException {
            invalid = null;
            ByteArrayOutputStream fragments = null;
            int highBits = 0;
            while (true) {
                if (offset == end) fill();
                int start = offset;
                while (offset < end && buffer[offset] != 10 && buffer[offset] != 13) highBits |= buffer[offset++];
                int length = offset - start;
                byte[] data = buffer;
                int base = start, size = length;
                if (offset < end || eof) {
                    int terminator = offset < end ? buffer[offset++] : -1;
                    if (fragments != null) {
                        fragments.write(buffer, start, length);
                        data = fragments.toByteArray(); base = 0; size = data.length;
                    }
                    if (terminator == 13) {
                        if (offset == end) {
                            if (data == buffer) { data = Arrays.copyOfRange(data, base, base + size); base = 0; }
                            fill();
                        }
                        if (offset < end && buffer[offset] == 10) offset++;
                    }
                    // CR lookahead at EOF suppresses empty streaming lines; eager
                    // fs reads retain them.
                    if (size == 0 && eof && (streaming || terminator < 0)) return null;
                    // ASCII needs only a byte copy; non-ASCII keeps strict UTF-8 decoding.
                    if (highBits >= 0) return new String(data, base, size, StandardCharsets.ISO_8859_1);
                    try { return decoder.reset().decode(ByteBuffer.wrap(data, base, size)).toString(); }
                    catch (CharacterCodingException error) {
                        invalid = Arrays.copyOfRange(data, base, base + size);
                        throw error;
                    }
                }
                if (fragments == null) fragments = new ByteArrayOutputStream(Math.max(32, length));
                fragments.write(buffer, start, length);
            }
        }
        /** Read-ahead left by line scanning first, then one fresh read; null at EOF. */
        public byte[] read(int maximum) throws IOException {
            if (maximum <= 0) return new byte[0];
            if (offset == end) fill();
            if (offset == end) return null;
            int count = Math.min(maximum, end - offset);
            byte[] data = Arrays.copyOfRange(buffer, offset, offset + count);
            offset += count;
            return data;
        }
        public byte[] invalidBytes() {
            return invalid;
        }
    }

}
