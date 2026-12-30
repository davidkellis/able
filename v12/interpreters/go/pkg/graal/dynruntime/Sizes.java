package able.prog;

/**
 * The most elements one array and the most code units one String can hold.
 * Able sizes are i64; the JVM stores both in arrays indexed by int, so growth
 * is computed in long and fails here instead of wrapping.
 */
public final class Sizes {
    /** 2^31 - 8: the largest array every supported JVM allocates. */
    public static final int LIMIT = Integer.MAX_VALUE - 7;
    /** A String with a char above U+00FF takes two bytes a code unit. */
    public static final int WIDE_TEXT_LIMIT = (1 << 30) - 1;
    private Sizes() {}

    /** The capacity to grow to for `needed` elements: doubled, at least 4; -1 above the limit. */
    public static int grown(long needed, int capacity) {
        if (needed > LIMIT) return -1;
        return (int) Math.min(LIMIT, Math.max(needed, Math.max(4L, 2L * capacity)));
    }

    public static String arrayMessage(long asked) {
        return "array size " + asked + " is above the limit of " + LIMIT;
    }

    /** Why left + right cannot be stored, or null when it can. Called only for long results. */
    public static String textFailure(String left, String right) {
        long length = (long) left.length() + right.length();
        return textFailure(length, length > WIDE_TEXT_LIMIT && (wide(left) || wide(right)));
    }

    static String textFailure(long length, boolean wide) {
        int limit = wide ? WIDE_TEXT_LIMIT : LIMIT;
        return length <= limit ? null : textMessage(length, limit);
    }

    static String textMessage(long length, int limit) {
        return "string size " + length + " (UTF-16 code units) is above the limit of " + limit;
    }

    /**
     * Why the JVM could not make a text of `length` code units, or null when
     * the heap was too small for it. A length between the two limits fails
     * otherwise only for a wide text.
     */
    public static String textFailure(OutOfMemoryError failure, long length) {
        if (length > LIMIT) return textMessage(length, LIMIT);
        return length > WIDE_TEXT_LIMIT && !heap(failure) ? textMessage(length, WIDE_TEXT_LIMIT) : null;
    }

    /** Whether the heap is too small; otherwise the JVM refused the size. */
    static boolean heap(OutOfMemoryError failure) {
        String message = failure.getMessage();
        return message == null || message.contains("heap space") || message.contains("GC overhead");
    }

    /** The length of a text of `length` code units with one more part. */
    public static long more(long length, String part) { return length + String.valueOf(part).length(); }
    public static long more(long length, long part) { return length + Long.toString(part).length(); }
    public static long more(long length, boolean part) { return length + (part ? 4 : 5); }

    /** The length of value.replace(old, replacement) for a non-empty `old`. */
    public static long replaced(String value, String old, String replacement) {
        long length = value.length();
        for (int at = 0; (at = value.indexOf(old, at)) >= 0; at += old.length()) length += replacement.length() - old.length();
        return length;
    }

    /** Why value with `replacement` before each char and at the end cannot be stored, or null. */
    public static String separatedFailure(String value, String replacement) {
        long length = value.length() + (value.codePointCount(0, value.length()) + 1L) * replacement.length();
        return textFailure(length, length > WIDE_TEXT_LIMIT && (wide(value) || wide(replacement)));
    }

    private static boolean wide(String text) {
        for (int i = 0; i < text.length(); i++) if (text.charAt(i) > 0xff) return true;
        return false;
    }
}
