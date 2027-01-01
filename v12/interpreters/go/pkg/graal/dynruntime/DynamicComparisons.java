package able.prog;

/** Comparison at an explicit dynamic boundary; stable leaf types inline. */
public final class DynamicComparisons {
    private DynamicComparisons() {}
    private static boolean integer(FieldValue v) { return v.kind == 1 || v.kind == 9; }
    private static boolean number(FieldValue v) { return integer(v) || v.kind == 2 || v.kind == 3; }
    private static long high(FieldValue v) {
        return v.kind == 9 ? ((WideInteger)v.value).high : v.unsigned ? 0 : ((Long)v.value) >> 63;
    }
    private static long low(FieldValue v) { return v.kind == 9 ? ((WideInteger)v.value).low : (Long)v.value; }
    private static int integerCompare(FieldValue a, FieldValue b) {
        long ah = high(a), bh = high(b);
        boolean an = !a.unsigned && ah < 0, bn = !b.unsigned && bh < 0;
        if (an != bn) return an ? -1 : 1;
        int result = Long.compareUnsigned(ah, bh);
        return result == 0 ? Long.compareUnsigned(low(a), low(b)) : result;
    }
    private static double asDouble(FieldValue value) {
        if (value.kind == 3) return (Double)value.value;
        if (value.kind == 2) return (Float)value.value;
        if (value.kind == 9) return WideInteger.toDouble((WideInteger)value.value, value.unsigned);
        long n = (Long)value.value;
        return value.unsigned && n < 0 ? WideInteger.toDouble(WideInteger.fromLong(n, true), true) : (double)n;
    }
    private static float asFloat(FieldValue value) {
        if (value.kind == 2) return (Float)value.value;
        if (value.kind == 9) return WideInteger.toFloat((WideInteger)value.value, value.unsigned);
        long n = (Long)value.value;
        return value.unsigned && n < 0 ? WideInteger.toFloat(WideInteger.fromLong(n, true), true) : (float)n;
    }
    private static boolean ordered(int result, String op) {
        return switch (op) {
            case "==" -> result == 0; case "!=" -> result != 0;
            case "<" -> result < 0; case "<=" -> result <= 0;
            case ">" -> result > 0; case ">=" -> result >= 0;
            default -> throw new KernelFailure("ComparisonError", "invalid comparison operator");
        };
    }
    private static FieldValue literal(FieldValue value, FieldValue context, String fallback) {
        if (value.kind != 11) return value;
        if (!number(context)) {
            if (fallback == null) throw new KernelFailure("ComparisonError", "integer literal has no resolving context");
            return IntegerLiterals.adopt(value, fallback, 32, false, 1);
        }
        int bits = context.kind == 9 ? 128 : context.kind == 2 ? 32 : 64;
        if (context.kind == 1) {
            if (context.identity.endsWith("i8") || context.identity.endsWith("u8")) bits = 8;
            else if (context.identity.endsWith("i16") || context.identity.endsWith("u16")) bits = 16;
            else if (context.identity.endsWith("i32") || context.identity.endsWith("u32")) bits = 32;
        }
        return IntegerLiterals.adopt(value, context.identity, bits, context.unsigned, context.kind);
    }
    public static boolean compare(FieldValue a, FieldValue b, String op) {
        return compare(a, b, op, null);
    }
    public static boolean compare(FieldValue a, FieldValue b, String op, String defaultInteger) {
        boolean equality = op.equals("==") || op.equals("!=");
        if (a.kind == 0 && (b.kind != 6 || !a.carriesOutcome())) {
            int result = FieldValue.compare(a, b, op);
            if (result != 2) return result != 0;
        }
        if ((a.isTask() || b.isTask()) && a.kind != 6 && b.kind != 6)
            throw new KernelFailure("ComparisonError", FieldValue.mismatch("'" + op + "' does not work on a task", a, b));
        a = literal(a, b, defaultInteger);
        b = literal(b, a, defaultInteger);
        if (a.kind == 6 || b.kind == 6) {
            if (!equality) throw new KernelFailure("ComparisonError", "nil does not support ordering");
            return ordered(a.kind == b.kind ? 0 : 1, op);
        }
        if (integer(a) && integer(b)) return ordered(integerCompare(a, b), op);
        if (number(a) && number(b)) {
            double x, y;
            if (a.kind == 3 || b.kind == 3) { x = asDouble(a); y = asDouble(b); }
            else { x = asFloat(a); y = asFloat(b); }
            return switch (op) {
                case "==" -> x == y; case "!=" -> x != y;
                case "<" -> x < y; case "<=" -> x <= y;
                case ">" -> x > y; case ">=" -> x >= y;
                default -> throw new KernelFailure("ComparisonError", "invalid comparison operator");
            };
        }
        if (a.kind == 5 && b.kind == 5) {
            if (equality) return ordered(a.value.equals(b.value) ? 0 : 1, op);
            return ordered(UnicodeOrder.compare((String)a.value, (String)b.value), op);
        }
        if (a.kind == 8 && b.kind == 8) return ordered(Long.compare((Long)a.value, (Long)b.value), op);
        if (a.kind == 4 && b.kind == 4 && equality)
            return ordered(Boolean.compare((Boolean)a.value, (Boolean)b.value), op);
        if (a.kind == 7 && b.kind == 7 && equality) return ordered(0, op);
        if (equality) {
            long length = a.arrayLength();
            if (length >= 0 && b.arrayLength() >= 0) return equalElements(a, b, length) == op.equals("==");
        }
        throw new KernelFailure("ComparisonError", "incompatible dynamic comparison operands");
    }

    /** Equality of arrays: equal lengths and elements (spec 14.1.5). */
    private static boolean equalElements(FieldValue a, FieldValue b, long length) {
        if (b.arrayLength() != length) return false;
        for (long i = 0; i < length; i++)
            if (!compare(a.arrayElement(i), b.arrayElement(i), "==")) return false;
        return true;
    }
}
