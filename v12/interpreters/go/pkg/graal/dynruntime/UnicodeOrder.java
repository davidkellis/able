package able.prog;

/** UTF-8/scalar ordering over the runtime's validated Java String carrier. */
public final class UnicodeOrder {
    private UnicodeOrder() {}
    public static int compare(String a, String b) {
        int result = a.compareTo(b);
        // UTF-16 can reverse scalar order only for a high surrogate against
        // a BMP scalar above the surrogate range. Other differences are final.
        int distance = Math.abs(result);
        if (distance < 1025 || distance > 10239) return result;
        int limit = Math.min(a.length(), b.length()), i = 0;
        while (i < limit && a.charAt(i) == b.charAt(i)) i++;
        return i == limit ? result : Integer.compare(a.codePointAt(i), b.codePointAt(i));
    }
}
