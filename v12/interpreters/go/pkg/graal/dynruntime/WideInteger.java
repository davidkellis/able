package able.prog;

import java.math.BigDecimal;
import java.math.BigInteger;

/** Fixed 128-bit bits. Signedness belongs to Able's type, not this carrier. */
public final class WideInteger {
    public final long high;
    public final long low;
    public static final WideInteger ZERO = new WideInteger(0, 0);
    public static final WideInteger ONE = new WideInteger(0, 1);
    public static final WideInteger MIN = new WideInteger(Long.MIN_VALUE, 0);
    public static final WideInteger MAX = new WideInteger(Long.MAX_VALUE, -1);
    public static final WideInteger UMAX = new WideInteger(-1, -1);

    public WideInteger(long high, long low) { this.high = high; this.low = low; }
    public static WideInteger of(long high, long low) { return new WideInteger(high, low); }
    public static WideInteger fromLong(long value, boolean unsigned) {
        return new WideInteger(unsigned ? 0 : value >> 63, value);
    }
    public static boolean zero(WideInteger value) { return (value.high | value.low) == 0; }
    public static int compare(WideInteger a, WideInteger b, boolean unsigned) {
        int high = unsigned ? Long.compareUnsigned(a.high, b.high) : Long.compare(a.high, b.high);
        return high != 0 ? high : Long.compareUnsigned(a.low, b.low);
    }
    /** Mathematical order of operands whose signedness differs, such as i128 against u128. */
    public static int compareMixed(WideInteger a, WideInteger b, boolean leftUnsigned) {
        if (leftUnsigned ? b.high < 0 : a.high < 0) return leftUnsigned ? 1 : -1;
        return compare(a, b, true);
    }
    private static ArithmeticException overflow() { return new ArithmeticException("integer overflow"); }

    public static WideInteger add(WideInteger a, WideInteger b, boolean unsigned) {
        long low = a.low + b.low;
        long carry = Long.compareUnsigned(low, a.low) < 0 ? 1 : 0;
        long sum = a.high + b.high;
        long high = sum + carry;
        if (unsigned ? Long.compareUnsigned(sum, a.high) < 0 || Long.compareUnsigned(high, sum) < 0
                     : ((a.high ^ high) & (b.high ^ high)) < 0) throw overflow();
        return new WideInteger(high, low);
    }
    public static WideInteger subtract(WideInteger a, WideInteger b, boolean unsigned) {
        long low = a.low - b.low;
        long high = a.high - b.high - (Long.compareUnsigned(a.low, b.low) < 0 ? 1 : 0);
        if (unsigned ? compare(a, b, true) < 0 : ((a.high ^ b.high) & (a.high ^ high)) < 0) throw overflow();
        return new WideInteger(high, low);
    }
    public static WideInteger negateBits(WideInteger value) {
        return new WideInteger(~value.high + (value.low == 0 ? 1 : 0), -value.low);
    }
    public static WideInteger negate(WideInteger value, boolean unsigned) {
        if (unsigned ? !zero(value) : value.high == Long.MIN_VALUE && value.low == 0) throw overflow();
        return negateBits(value);
    }
    public static WideInteger multiply(WideInteger a, WideInteger b, boolean unsigned) {
        return new WideInteger(multiplyHigh(a.high,a.low,b.high,b.low,unsigned), a.low*b.low);
    }
    private static long multiplyHigh(long ah, long al, long bh, long bl, boolean unsigned) {
        boolean negative = !unsigned && (ah < 0) != (bh < 0);
        if (!unsigned && ah < 0) { ah = ~ah + (al == 0 ? 1 : 0); al = -al; }
        if (!unsigned && bh < 0) { bh = ~bh + (bl == 0 ? 1 : 0); bl = -bl; }
        long low = al * bl;
        long base = Math.unsignedMultiplyHigh(al, bl);
        long midA = ah * bl;
        long midB = al * bh;
        long sum = base + midA;
        long high = sum + midB;
        if ((ah != 0 && bh != 0) || Math.unsignedMultiplyHigh(ah, bl) != 0
            || Math.unsignedMultiplyHigh(al, bh) != 0
            || Long.compareUnsigned(sum, base) < 0 || Long.compareUnsigned(high, sum) < 0) throw overflow();
        if (!unsigned && high < 0 && !(negative && high == Long.MIN_VALUE && low == 0)) throw overflow();
        return negative ? ~high + (low == 0 ? 1 : 0) : high;
    }
    public static WideInteger wrapping(WideInteger a, WideInteger b, int operation) {
        if (operation == 0) {
            long low = a.low + b.low;
            return new WideInteger(a.high + b.high + (Long.compareUnsigned(low, a.low) < 0 ? 1 : 0), low);
        }
        if (operation == 1) return new WideInteger(a.high - b.high - (Long.compareUnsigned(a.low, b.low) < 0 ? 1 : 0), a.low - b.low);
        return new WideInteger(Math.unsignedMultiplyHigh(a.low, b.low) + a.high * b.low + a.low * b.high, a.low * b.low);
    }
    private static WideInteger exact(WideInteger a, WideInteger b, boolean unsigned, int operation) {
        return operation == 0 ? add(a, b, unsigned) : operation == 1 ? subtract(a, b, unsigned) : multiply(a, b, unsigned);
    }
    public static WideInteger checked(WideInteger a, WideInteger b, boolean unsigned, int operation) {
        try { return exact(a, b, unsigned, operation); }
        catch (ArithmeticException overflow) { return null; }
    }
    public static WideInteger saturating(WideInteger a, WideInteger b, boolean unsigned, int operation) {
        try { return exact(a, b, unsigned, operation); }
        catch (ArithmeticException overflow) {
            if (unsigned) return operation == 1 ? ZERO : UMAX;
            boolean negative = operation == 2 ? (a.high < 0) != (b.high < 0) : a.high < 0;
            return negative ? MIN : MAX;
        }
    }
    public static WideInteger and(WideInteger a, WideInteger b) { return new WideInteger(a.high & b.high, a.low & b.low); }
    public static WideInteger or(WideInteger a, WideInteger b) { return new WideInteger(a.high | b.high, a.low | b.low); }
    public static WideInteger xor(WideInteger a, WideInteger b) { return new WideInteger(a.high ^ b.high, a.low ^ b.low); }
    public static WideInteger not(WideInteger value) { return new WideInteger(~value.high, ~value.low); }

    public static int shiftCount(WideInteger value) {
        if (value.high != 0 || Long.compareUnsigned(value.low, 128) >= 0) {
            throw badShift(value.high == (value.low >> 63) ? value.low : 0);
        }
        return (int) value.low;
    }
    // The message carries the count for ShiftOutOfRangeError.shift.
    private static KernelFailure badShift(long count) { return new KernelFailure("ShiftOutOfRangeError", Long.toString(count)); }
    public static WideInteger shiftRight(WideInteger value, long count, boolean unsigned) {
        if (count < 0 || count >= 128) throw badShift(count);
        return shiftRightBits(value, (int) count, unsigned);
    }
    static WideInteger shiftRightBits(WideInteger value, int count, boolean unsigned) {
        if (count == 0) return value;
        if (count >= 64) return new WideInteger(unsigned ? 0 : value.high >> 63,
            unsigned ? value.high >>> (count - 64) : value.high >> (count - 64));
        return new WideInteger(unsigned ? value.high >>> count : value.high >> count,
            (value.low >>> count) | (value.high << (64 - count)));
    }
    static WideInteger shiftLeftBits(WideInteger value, int count) {
        if (count == 0) return value;
        if (count >= 64) return new WideInteger(value.low << (count - 64), 0);
        return new WideInteger((value.high << count) | (value.low >>> (64 - count)), value.low << count);
    }
    public static WideInteger shiftLeft(WideInteger value, long count, boolean unsigned) {
        if (count < 0 || count >= 128) throw badShift(count);
        // Left shift discards the bits shifted out of the 128-bit width.
        return shiftLeftBits(value, (int) count);
    }
    /** A `^` exponent as a non-negative long. Beyond 2^63 only parity matters: every base but 0, 1 and -1 overflows. */
    public static long exponent(long value) { return value >= 0 ? value : Long.MAX_VALUE - 1 | value & 1; }
    public static long exponent(WideInteger value, boolean unsigned) {
        if (!unsigned && value.high < 0) return -1;
        return value.high == 0 ? exponent(value.low) : Long.MAX_VALUE - 1 | value.low & 1;
    }
    public static long powUnsigned(long base, long exponent) {
        WideInteger result = pow(new WideInteger(0, base), exponent, true);
        if (result.high != 0) throw overflow();
        return result.low;
    }
    public static WideInteger pow(WideInteger base, long exponent, boolean unsigned) {
        if (exponent < 0) throw new KernelFailure("NegativeExponentError", "negative exponent");
        if (exponent == 0) return ONE;
        if (zero(base)) return ZERO;
        if (base.high == 0 && base.low == 1) return ONE;
        if (!unsigned && base.high == -1 && base.low == -1) return (exponent & 1) == 0 ? ONE : base;
        long high = 0, low = 1, baseHigh = base.high, baseLow = base.low;
        while (exponent != 0) {
            if ((exponent & 1) != 0) {
                high = multiplyHigh(high,low,baseHigh,baseLow,unsigned);
                low *= baseLow;
            }
            exponent >>>= 1;
            if (exponent != 0) {
                baseHigh = multiplyHigh(baseHigh,baseLow,baseHigh,baseLow,unsigned);
                baseLow *= baseLow;
            }
        }
        return new WideInteger(high,low);
    }

    private static BigInteger unsignedBig(long value) {
        return value >= 0 ? BigInteger.valueOf(value) : BigInteger.valueOf(value & Long.MAX_VALUE).setBit(63);
    }
    public static BigInteger big(WideInteger value, boolean unsigned) {
        BigInteger high = unsigned ? unsignedBig(value.high) : BigInteger.valueOf(value.high);
        return high.shiftLeft(64).add(unsignedBig(value.low));
    }
    public static String format(WideInteger value, boolean unsigned) { return big(value, unsigned).toString(); }
    public static WideInteger fromFloat(double value, boolean unsigned) {
        if (!Double.isFinite(value)) throw overflow();
        BigInteger integer = new BigDecimal(value).toBigInteger();
        if (unsigned ? integer.signum() < 0 || integer.bitLength() > 128 : integer.bitLength() > 127) throw overflow();
        return new WideInteger(integer.shiftRight(64).longValue(), integer.longValue());
    }

    // Round once to the target mantissa. Converting via double would double-round
    // some 128-bit integers when the requested destination is f32.
    private static long roundedMantissa(WideInteger value, int bits, int precision) {
        int shift = bits - precision;
        if (shift <= 0) return value.low;
        long mantissa = shiftRightBits(value, shift, true).low;
        int guardIndex = shift - 1;
        boolean guard = guardIndex < 64 ? ((value.low >>> guardIndex) & 1) != 0 : ((value.high >>> (guardIndex - 64)) & 1) != 0;
        boolean sticky = guardIndex == 0 ? false : guardIndex < 64 ? (value.low << (64 - guardIndex)) != 0
            : value.low != 0 || (guardIndex > 64 && (value.high << (128 - guardIndex)) != 0);
        return guard && (sticky || (mantissa & 1) != 0) ? mantissa + 1 : mantissa;
    }
    private static int bitLength(WideInteger value) { return value.high != 0 ? 128 - Long.numberOfLeadingZeros(value.high) : 64 - Long.numberOfLeadingZeros(value.low); }
    public static double toDouble(WideInteger value, boolean unsigned) {
        boolean negative = !unsigned && value.high < 0;
        WideInteger magnitude = negative ? negateBits(value) : value;
        int bits = bitLength(magnitude);
        double result = Math.scalb((double) roundedMantissa(magnitude, bits, 53), Math.max(0, bits - 53));
        return negative ? -result : result;
    }
    public static float toFloat(WideInteger value, boolean unsigned) {
        boolean negative = !unsigned && value.high < 0;
        WideInteger magnitude = negative ? negateBits(value) : value;
        int bits = bitLength(magnitude);
        float result = Math.scalb((float) roundedMantissa(magnitude, bits, 24), Math.max(0, bits - 24));
        return negative ? -result : result;
    }
}
