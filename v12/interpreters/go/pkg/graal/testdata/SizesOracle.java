package able.prog;

/** Growth near and above the limit, checked without allocating anything. */
public final class SizesOracle {
    private static void check(Object got, Object want, String what) {
        if (!String.valueOf(got).equals(String.valueOf(want))) throw new AssertionError(what + ": " + got + ", want " + want);
    }

    public static void main(String[] args) {
        int limit = 2147483640;
        check(Sizes.grown(1, 0), 4, "first push");
        check(Sizes.grown(5, 4), 8, "doubling");
        check(Sizes.grown(100, 4), 100, "a larger request");
        check(Sizes.grown((1L << 30) + 1, 1 << 30), limit, "doubling past 2^31");
        check(Sizes.grown(limit, limit - 1), limit, "the last element");
        check(Sizes.grown(limit + 1L, limit), -1, "one above the limit");
        check(Sizes.grown((1L << 32) + 1, 4), -1, "above 32 bits");
        check(Sizes.grown(Long.MAX_VALUE, 4), -1, "the largest i64");
        check(Sizes.arrayMessage(3000000000L), "array size 3000000000 is above the limit of 2147483640", "array message");
        check(Sizes.textFailure(limit, false), null, "the longest narrow String");
        check(Sizes.textFailure(limit + 1L, false), "string size 2147483641 (UTF-16 code units) is above the limit of 2147483640", "narrow String");
        check(Sizes.textFailure((1 << 30) - 1, true), null, "the longest wide String");
        check(Sizes.textFailure(1L << 30, true), "string size 1073741824 (UTF-16 code units) is above the limit of 1073741823", "wide String");
        check(Sizes.textFailure("a", "é"), null, "short text");
        OutOfMemoryError heap = new OutOfMemoryError("Java heap space"), refused = new OutOfMemoryError("Overflow: String length out of range");
        check(Sizes.textFailure(heap, 1L << 30), null, "a heap too small");
        check(Sizes.textFailure(refused, 10), null, "a short String");
        check(Sizes.textFailure(refused, 1L << 30), "string size 1073741824 (UTF-16 code units) is above the limit of 1073741823", "a refused wide String");
        check(Sizes.textFailure(heap, limit + 1L), "string size 2147483641 (UTF-16 code units) is above the limit of 2147483640", "a refused String");
        check(Sizes.more(Sizes.more(Sizes.more(1, "ab"), -10), false), 11, "parts");
        check(Sizes.replaced("banana", "an", "x"), 4, "replace");
        check(Sizes.separatedFailure("ab", "-"), null, "separators");
        System.out.println("sizes oracle passed");
    }
}
