package able.prog;

import java.math.BigDecimal;

/** Primitive numeric display, shared by print and string interpolation. */
public final class Numerics {
    private Numerics() {}

    public static long check(long value, int bits, boolean unsigned) {
        if (bits == 64) {
            // Unsigned values already use all 64 carrier bits. Signed values
            // enter this function only from a signed carrier operation.
            return value;
        }
        long min = unsigned ? 0 : -(1L << (bits - 1));
        long max = unsigned ? (1L << bits) - 1 : (1L << (bits - 1)) - 1;
        if (value < min || value > max) throw new ArithmeticException("integer overflow");
        return value;
    }

    /** ShiftOutOfRangeError.shift: the count, or 0 when it does not fit i32. */
    public static long shiftErrorCount(long count) {
        return count < Integer.MIN_VALUE || count > Integer.MAX_VALUE ? 0 : count;
    }

    /** The shift count of a failed `left .<< count` pair. */
    public static long shiftErrorCount(long left, long count) {
        return shiftErrorCount(count);
    }

    /** The count a wide-integer shift failure carries as its message. */
    public static long shiftErrorCountText(String count) {
        try {
            return shiftErrorCount(Long.parseLong(count));
        } catch (NumberFormatException notCount) {
            return 0;
        }
    }

    /** OverflowError.operation for a host overflow caught by rescue. */
    public static String overflowOperation(ArithmeticException error) {
        return "ratio overflow".equals(error.getMessage()) ? "ratio overflow" : "integer overflow";
    }

    public static long castInteger(long value, int bits, boolean unsigned) {
        return wrapping(value, 0, bits, unsigned, 0);
    }

    public static long add(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            long value = a + b;
            if (Long.compareUnsigned(value, a) < 0) throw new ArithmeticException("integer overflow");
            return value;
        }
        return check(Math.addExact(a, b), bits, unsigned);
    }

    public static long subtract(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            if (Long.compareUnsigned(a, b) < 0) throw new ArithmeticException("integer overflow");
            return a - b;
        }
        return check(Math.subtractExact(a, b), bits, unsigned);
    }

    public static long multiply(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            if (Math.unsignedMultiplyHigh(a, b) != 0) throw new ArithmeticException("integer overflow");
            return a * b;
        }
        return check(Math.multiplyExact(a, b), bits, unsigned);
    }

    public static long negate(long value, int bits, boolean unsigned) {
        if (unsigned && value != 0) throw new ArithmeticException("integer overflow");
        return check(Math.negateExact(value), bits, unsigned);
    }

    public static long wrapping(long a, long b, int bits, boolean unsigned, int op) {
        long value = op == 0 ? a + b : op == 1 ? a - b : a * b;
        if (bits == 64) return value;
        if (unsigned) return value & ((1L << bits) - 1);
        int shift = 64 - bits;
        return (value << shift) >> shift;
    }

    private static long exact(long a, long b, int bits, boolean unsigned, int op) {
        return op == 0 ? add(a, b, bits, unsigned) :
               op == 1 ? subtract(a, b, bits, unsigned) : multiply(a, b, bits, unsigned);
    }

    public static Long checked(long a, long b, int bits, boolean unsigned, int op) {
        try { return exact(a, b, bits, unsigned, op); }
        catch (ArithmeticException overflow) { return null; }
    }

    public static long saturating(long a, long b, int bits, boolean unsigned, int op) {
        try { return exact(a, b, bits, unsigned, op); }
        catch (ArithmeticException overflow) {
            if (unsigned) return op == 1 ? 0 : bits == 64 ? -1L : (1L << bits) - 1;
            boolean negative = op == 2 ? (a < 0) != (b < 0) : a < 0;
            long min = bits == 64 ? Long.MIN_VALUE : -(1L << (bits - 1));
            long max = bits == 64 ? Long.MAX_VALUE : (1L << (bits - 1)) - 1;
            return negative ? min : max;
        }
    }

    public static double unsignedDouble(long value) {
        return value >= 0 ? (double) value : (double) (value >>> 1) * 2 + (value & 1);
    }

    public static long[] ratioParts(double value) {
        if (!Double.isFinite(value)) throw new ArithmeticException("cannot convert non-finite float to Ratio");
        long raw = Double.doubleToRawLongBits(value);
        int encoded = (int) ((raw >>> 52) & 2047);
        long magnitude = raw & ((1L << 52) - 1);
        if (encoded != 0) magnitude |= 1L << 52;
        if (magnitude == 0) return new long[] {0, 1};
        int exponent = (encoded == 0 ? -1022 : encoded - 1023) - 52;
        int factors = Long.numberOfTrailingZeros(magnitude);
        magnitude >>>= factors;
        exponent += factors;
        boolean negative = raw < 0;
        if (exponent >= 0) {
            int width = 64 - Long.numberOfLeadingZeros(magnitude) + exponent;
            if (width > 63 && !(negative && magnitude == 1 && exponent == 63))
                throw new ArithmeticException("ratio overflow");
            long numerator = magnitude << exponent;
            return new long[] {negative ? -numerator : numerator, 1};
        }
        if (-exponent >= 63) throw new ArithmeticException("ratio overflow");
        return new long[] {negative ? -magnitude : magnitude, 1L << -exponent};
    }

    public static long floatToUnsigned(double value) {
        if (!Double.isFinite(value)) throw new ArithmeticException("integer overflow");
        double integral = value < 0 ? Math.ceil(value) : Math.floor(value);
        if (integral < 0 || integral >= 0x1p64) throw new ArithmeticException("integer overflow");
        return integral < 0x1p63 ? (long) integral : ((long) (integral - 0x1p63)) | Long.MIN_VALUE;
    }

    public static long shiftRight(long value, long count, int bits, boolean unsigned) {
        return unsigned ? value >>> (int) count : value >> (int) count;
    }

    public static long shiftLeft(long value, long count, int bits, boolean unsigned) {
        if (count == 0) return value;
        if (unsigned) {
            if ((value >>> (bits - (int) count)) != 0) throw new ArithmeticException("integer overflow");
        } else {
            long min = bits == 64 ? Long.MIN_VALUE : -(1L << (bits - 1));
            long max = bits == 64 ? Long.MAX_VALUE : (1L << (bits - 1)) - 1;
            if (value < (min >> (int) count) || value > (max >> (int) count))
                throw new ArithmeticException("integer overflow");
        }
        return value << (int) count;
    }

    public static String format(double value) {
        if (Double.isNaN(value)) return "NaN";
        if (Double.isInfinite(value)) return value < 0 ? "-inf" : "inf";
        if (value == 0) return Double.doubleToRawLongBits(value) < 0 ? "-0" : "0";
        return new BigDecimal(Double.toString(value)).stripTrailingZeros().toPlainString();
    }

    public static String format(float value) {
        if (Float.isNaN(value)) return "NaN";
        if (Float.isInfinite(value)) return value < 0 ? "-inf" : "inf";
        if (value == 0) return Float.floatToRawIntBits(value) < 0 ? "-0" : "0";
        return new BigDecimal(Float.toString(value)).stripTrailingZeros().toPlainString();
    }
}
