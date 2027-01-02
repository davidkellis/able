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
    private static final int LINE_BLOCK = 16384;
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
            // Lines gather in small blocks, copied once at the end. A growing
            // list of a large file is copied many times and, being too large
            // for the young generation, costs the collector a scan each time.
            var full = new java.util.ArrayList<String[]>();
            String[] block = new String[16];
            int used = 0, total = 0;
            while (total < count) {
                String line = reader.next();
                if (line == null) break;
                if (used == block.length) {
                    full.add(block);
                    block = new String[Math.min(total, LINE_BLOCK)];
                    used = 0;
                }
                block[used++] = line;
                total++;
            }
            String[] lines = new String[total];
            int at = 0;
            for (String[] part : full) {
                System.arraycopy(part, 0, lines, at, part.length);
                at += part.length;
            }
            System.arraycopy(block, 0, lines, at, used);
            return lines;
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
    private static final long ONES = 0x0101010101010101L, HIGHS = 0x8080808080808080L, LF = 0x0A * ONES, CR = 0x0D * ONES;

    /** Chunk-scanned UTF-8 lines; read-ahead belongs to one buffered reader. */
    public static final class Reader {
        private final Object handle;
        private final byte[] buffer;
        private final CharsetDecoder decoder = StandardCharsets.UTF_8.newDecoder()
            .onMalformedInput(CodingErrorAction.REPORT).onUnmappableCharacter(CodingErrorAction.REPORT);
        private static final boolean SCANS = StringStorage.scans();
        /** Index of the next CR in the buffer at or after the last scan, `end` if none, -1 before a scan. */
        private int carriage = -1;
        private int offset, end;
        private boolean eof, nonAscii;
        /** The chunk ended with the CR of a line: an LF that follows belongs to it. */
        private boolean afterCarriage;
        private byte[] invalid;

        public Reader(Object handle, int chunkSize) {
            this.handle = handle;
            this.buffer = new byte[Math.max(1, chunkSize)];
        }
        private void fill() throws IOException {
            if (eof) return;
            offset = end = 0;
            carriage = -1;
            int count;
            do { count = ProcessIO.readBytes(handle, buffer); } while (count == 0);
            if (count < 0) eof = true;
            else end = count;
        }
        /**
         * Has bytes to scan, or the end of the input. A line that ends with
         * CR is complete without them, so it does not wait for an LF: that is
         * left out here.
         */
        private void ready() throws IOException {
            while (offset == end && !eof) {
                fill();
                if (!afterCarriage || eof) continue;
                afterCarriage = false;
                if (buffer[offset] == 10) offset++;
            }
        }
        /** The first LF or CR at or after `from`, else `end`; notes non-ASCII bytes before it. */
        private int lineEnd(int from) {
            if (!SCANS) return lineEndWords(from);
            // The next CR of the chunk is found once and kept, so mostly-LF
            // text is scanned once for each terminator kind.
            if (carriage < from) {
                carriage = StringStorage.indexOf(buffer, 13, from, end);
                if (carriage < 0) carriage = end;
            }
            int index = carriage == from ? from : StringStorage.indexOf(buffer, 10, from, carriage);
            if (index < 0) index = carriage;
            if (StringStorage.countPositives(buffer, from, index - from) != index - from) nonAscii = true;
            return index;
        }
        private int lineEndWords(int from) {
            byte[] data = buffer;
            int index = from, limit = end;
            long seen = 0;
            // Eight bytes per step: a zero byte in word ^ LF or word ^ CR marks
            // a terminator. The lowest flagged byte is always a real match.
            for (; limit - index >= 8; index += 8) {
                long word = StringStorage.word(data, index);
                long lf = word ^ LF, cr = word ^ CR;
                long hits = ((lf - ONES) & ~lf | (cr - ONES) & ~cr) & HIGHS;
                if (hits != 0) {
                    int before = Long.numberOfTrailingZeros(hits) >>> 3;
                    seen |= word & ((1L << (before << 3)) - 1);
                    nonAscii |= (seen & HIGHS) != 0;
                    return index + before;
                }
                seen |= word;
            }
            for (; index < limit; index++) {
                byte value = data[index];
                if (value == 10 || value == 13) break;
                seen |= value;
            }
            nonAscii |= (seen & HIGHS) != 0;
            return index;
        }
        public String next() throws IOException {
            invalid = null;
            ByteArrayOutputStream fragments = null;
            nonAscii = false;
            while (true) {
                ready();
                int start = offset;
                offset = lineEnd(start);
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
                        if (offset == end) afterCarriage = true;
                        else if (buffer[offset] == 10) offset++;
                    }
                    if (size == 0 && terminator < 0) return null;
                    // ASCII needs only a byte copy; non-ASCII keeps strict UTF-8 decoding.
                    if (!nonAscii) return StringStorage.latin1String(data, base, size);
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
            ready();
            if (offset == end) return null;
            int count = Math.min(maximum, end - offset);
            byte[] data = Arrays.copyOfRange(buffer, offset, offset + count);
            offset += count;
            return data;
        }
        /** Hands the bytes to Able, which owns a returned array (spec 16.2). */
        public byte[] invalidBytes() {
            byte[] bytes = invalid;
            invalid = null;
            return bytes;
        }
    }

}
