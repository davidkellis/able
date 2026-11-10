package able.prog;

import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** Unicode extended grapheme boundaries; each iterator owns its matcher. */
public final class Graphemes {
    private static final Pattern CLUSTER = Pattern.compile("\\X");

    private Graphemes() {}

    public static Matcher matcher(String text) {
        return CLUSTER.matcher(text);
    }

    public static int next(Matcher cursor, int start) {
        if (!cursor.find(start)) throw new IllegalStateException("missing grapheme boundary");
        return cursor.end();
    }

    // A separate cursor preserves the iterator's current position on size().
    public static long size(String text, int start) {
        Matcher cursor = matcher(text).region(start, text.length());
        long count = 0;
        while (cursor.find()) count++;
        return count;
    }
}
