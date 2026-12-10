package able.prog;

/** Euclidean division using unsigned long limbs, with no arbitrary-precision hot path. */
public final class WideDivision {
    public final WideInteger quotient;
    public final WideInteger remainder;
    private WideDivision(WideInteger quotient, WideInteger remainder) {
        this.quotient = quotient; this.remainder = remainder;
    }
    public static WideInteger quotient(WideInteger dividend, WideInteger divisor, boolean unsigned) {
        if (WideInteger.zero(divisor)) throw new KernelFailure("DivisionByZeroError", "division by zero");
        if (divisor.high == 0 && divisor.low == 1) return dividend;
        if ((dividend.high | divisor.high) == 0 && (dividend.low | divisor.low) >= 0)
            return new WideInteger(0, dividend.low / divisor.low);
        return divide(dividend, divisor, unsigned).quotient;
    }
    /** The Euclidean remainder always fits, so MIN % -1 is 0 rather than overflow. */
    public static WideInteger remainder(WideInteger dividend, WideInteger divisor, boolean unsigned) {
        if (WideInteger.zero(divisor)) throw new KernelFailure("DivisionByZeroError", "division by zero");
        if ((dividend.high | divisor.high) == 0 && (dividend.low | divisor.low) >= 0)
            return new WideInteger(0, dividend.low % divisor.low);
        return divide(dividend, divisor, unsigned, false).remainder;
    }
    public static WideDivision divide(WideInteger dividend, WideInteger divisor, boolean unsigned) {
        return divide(dividend, divisor, unsigned, true);
    }
    private static WideDivision divide(WideInteger dividend, WideInteger divisor, boolean unsigned, boolean quotientChecked) {
        if (WideInteger.zero(divisor)) throw new KernelFailure("DivisionByZeroError", "division by zero");
        // The quotient is representable for every signed/unsigned bit pattern.
        if (divisor.high == 0 && divisor.low == 1)
            return new WideDivision(dividend, WideInteger.ZERO);
        // Nonnegative values fitting a signed limb have identical signed and
        // unsigned Euclidean results. Keep one hardware divide on this path.
        if ((dividend.high | divisor.high) == 0 && (dividend.low | divisor.low) >= 0) {
            long quotient = dividend.low / divisor.low;
            long remainder = dividend.low - quotient * divisor.low;
            return new WideDivision(new WideInteger(0, quotient), new WideInteger(0, remainder));
        }
        boolean negativeA = !unsigned && dividend.high < 0;
        boolean negativeB = !unsigned && divisor.high < 0;
        WideInteger a = negativeA ? WideInteger.negateBits(dividend) : dividend;
        WideInteger b = negativeB ? WideInteger.negateBits(divisor) : divisor;
        WideDivision pair = unsignedDivide(a, b);
        WideInteger q = pair.quotient;
        WideInteger r = pair.remainder;
        if (negativeA && !WideInteger.zero(r)) {
            q = WideInteger.add(q, WideInteger.ONE, true);
            r = WideInteger.subtract(b, r, true);
        }
        boolean negativeQ = negativeA != negativeB;
        if (quotientChecked && !unsigned && q.high < 0 && !(negativeQ && q.high == Long.MIN_VALUE && q.low == 0))
            throw new ArithmeticException("integer overflow");
        if (negativeQ) q = WideInteger.negateBits(q);
        return new WideDivision(q, r);
    }
    private static int bits(WideInteger value) {
        return value.high != 0 ? 128 - Long.numberOfLeadingZeros(value.high) : 64 - Long.numberOfLeadingZeros(value.low);
    }
    private static WideDivision unsignedDivide(WideInteger a, WideInteger b) {
        if (WideInteger.compare(a, b, true) < 0) return new WideDivision(WideInteger.ZERO, a);
        if (a.high == 0 && b.high == 0) return new WideDivision(new WideInteger(0, Long.divideUnsigned(a.low, b.low)), new WideInteger(0, Long.remainderUnsigned(a.low, b.low)));
        int shift = bits(a) - bits(b);
        WideInteger aligned = WideInteger.shiftLeftBits(b, shift);
        long high = 0, low = 0, remainingHigh = a.high, remainingLow = a.low;
        long divisorHigh = aligned.high, divisorLow = aligned.low;
        for (int index = shift; index >= 0; index--) {
            int highOrder = Long.compareUnsigned(remainingHigh, divisorHigh);
            if (highOrder > 0 || (highOrder == 0 && Long.compareUnsigned(remainingLow, divisorLow) >= 0)) {
                remainingHigh = remainingHigh - divisorHigh - (Long.compareUnsigned(remainingLow, divisorLow) < 0 ? 1 : 0);
                remainingLow -= divisorLow;
                if (index >= 64) high |= 1L << (index - 64);
                else low |= 1L << index;
            }
            divisorLow = (divisorLow >>> 1) | (divisorHigh << 63);
            divisorHigh >>>= 1;
        }
        return new WideDivision(new WideInteger(high, low), new WideInteger(remainingHigh, remainingLow));
    }
}
