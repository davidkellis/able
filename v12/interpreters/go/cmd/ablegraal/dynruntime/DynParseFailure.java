package able.prog;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Base64;

// Compiler diagnostic transport. Generated code constructs the language-owned
// ParseError and Span through ordinary nominal fields and Error methods.
public final class DynParseFailure extends IllegalStateException {
    public final long start;
    public final long end;
    public final boolean incomplete;

    private DynParseFailure(String message, long start, long end, boolean incomplete) {
        super(message);
        this.start = start;
        this.end = end;
        this.incomplete = incomplete;
    }

    static DynParseFailure read(Path path, int sourceBytes) throws IOException {
        if (!Files.exists(path)) return null;
        var lines = Files.readAllLines(path, StandardCharsets.UTF_8);
        try {
            if (lines.size() != 3 || !lines.get(0).equals("ABLE-JVM-PARSE-ERROR-1"))
                throw new IllegalArgumentException();
            String[] span = lines.get(1).split("\t", -1);
            if (span.length != 3 || !span[2].equals("true") && !span[2].equals("false"))
                throw new IllegalArgumentException();
            long start = Long.parseLong(span[0]), end = Long.parseLong(span[1]);
            if (start < 0 || end < start || end > sourceBytes) throw new IllegalArgumentException();
            String message = new String(Base64.getDecoder().decode(lines.get(2)), StandardCharsets.UTF_8);
            return new DynParseFailure(message, start, end, Boolean.parseBoolean(span[2]));
        } catch (IllegalArgumentException exc) {
            throw new IOException("invalid dynamic parse diagnostic", exc);
        }
    }
}
