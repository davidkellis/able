package able.prog;

/** Primitive numeric display, shared by print and string interpolation. */
public final class Numerics {
    private Numerics() {}

    public static long check(long value, int bits, boolean unsigned) {
        if (bits == 64) {
            // Unsigned values already use all 64 carrier bits. Signed values
            // enter this function only from a signed carrier operation.
            return value;
        }
        // A range comparison: testing value != (int) value instead looks
        // cheaper, but made sudoku execute 30% more instructions.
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

    public static String shiftErrorMessage(long shift) { return "shift " + shift + " out of range"; }

    /** OverflowError.operation for a host overflow caught by rescue. */
    public static String overflowOperation(ArithmeticException error) {
        return "ratio overflow".equals(error.getMessage()) ? "ratio overflow" : "integer overflow";
    }

    public static long castInteger(long value, int bits, boolean unsigned) {
        return wrapping(value, 0, bits, unsigned, 0);
    }

    // Operands of fewer than 64 bits lie within their type's range, so their
    // sum, difference and signed product fit the carrier: only the result
    // needs a check. An i32 product uses the 32-bit exact operation; doing
    // the same for sums made sudoku take 6% more cycles.
    public static long add(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            long value = a + b;
            if (Long.compareUnsigned(value, a) < 0) throw new ArithmeticException("integer overflow");
            return value;
        }
        return bits == 64 ? Math.addExact(a, b) : check(a + b, bits, unsigned);
    }

    public static long subtract(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            if (Long.compareUnsigned(a, b) < 0) throw new ArithmeticException("integer overflow");
            return a - b;
        }
        return bits == 64 ? Math.subtractExact(a, b) : check(a - b, bits, unsigned);
    }

    public static long multiply(long a, long b, int bits, boolean unsigned) {
        if (bits == 64 && unsigned) {
            if (Math.unsignedMultiplyHigh(a, b) != 0) throw new ArithmeticException("integer overflow");
            return a * b;
        }
        if (bits == 32 && !unsigned) return Math.multiplyExact((int) a, (int) b);
        return bits == 64 || unsigned ? check(Math.multiplyExact(a, b), bits, unsigned) : check(a * b, bits, false);
    }

    /**
     * (long) ((double) value / divisor) for a divisor of at least 2. Up to
     * 2^52 in magnitude it is the integer quotient: both operands are exact,
     * and when the true quotient lies below an integer n it does so by at
     * least 1/divisor, which exceeds half the spacing of doubles below n
     * (at most n * 2^-53), so it does not round up to n.
     */
    public static long truncatedQuotient(long value, long divisor) {
        if ((value + (1L << 52)) >>> 53 == 0) return value / divisor;
        return (long) ((double) value / divisor);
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

    /** Whether the range from start to end, step apart, has no element. */
    /** The place of a character among all characters: surrogates are none. */
    public static long charPlace(long point) { return point < 0xD800 ? point : point - 0x800; }

    public static long charAt(long place) { return place < 0xD800 ? place : place + 0x800; }

    public static long charBefore(long point) { return point == 0xE000 ? 0xD7FF : point - 1; }

    /** The end of the part of a range of characters that lies on start's side of the surrogates. */
    public static long charPartEnd(long start, long end, boolean descending) {
        if (start < 0xD800 == end < 0xD800) return end;
        return descending ? 0xE000 : 0xD7FF;
    }

    public static boolean rangeEmpty(long start, long end, boolean inclusive, long step, boolean unsigned) {
        int order = unsigned ? Long.compareUnsigned(start, end) : Long.compare(start, end);
        if (step < 0) order = -order;
        return step == 0 || (inclusive ? order > 0 : order >= 0);
    }

    /** The last element of a range that has one. A loop that stops on it cannot
        leave the element type; the distance is exact as an unsigned long. */
    public static long rangeLast(long start, long end, boolean inclusive, long step) {
        long distance = step > 0 ? end - start : start - end;
        if (!inclusive) distance--;
        if (step != 1 && step != -1) distance -= Long.remainderUnsigned(distance, Math.abs(step));
        return step > 0 ? start + distance : start - distance;
    }

    public static long shiftRight(long value, long count, int bits, boolean unsigned) {
        return unsigned ? value >>> (int) count : value >> (int) count;
    }

    // Left shift discards the bits shifted out of the type's width: the
    // result is truncated to `bits` and sign- or zero-extended back to long.
    public static long shiftLeft(long value, long count, int bits, boolean unsigned) {
        long shifted = value << (int) count;
        if (bits == 64) return shifted;
        if (unsigned) return shifted & ((1L << bits) - 1);
        int pad = 64 - bits;
        return (shifted << pad) >> pad;
    }

    /*
     * Float Display (spec §14.1.7): the shortest digits that read back as
     * the same value of the float's own type, plain with a fractional part
     * when the magnitude is zero or in [1e-4, 1e16), otherwise d.ddde-x;
     * inf, -inf and NaN. This is Rust's {:?}. The JDK's Double.toString and
     * Float.toString (JDK 19+) give the shortest digits and already use this
     * plain layout in [1e-3, 1e7), so that range returns the JDK's string
     * unchanged; other values are rewritten from its d.dddEx form.
     */
    public static String format(double value) {
        return FloatDisplay.format(value);
    }

    public static String format(float value) {
        return FloatDisplay.format(value);
    }

    /**
     * The same rule by rewriting the JDK's text, for subnormals (whose
     * shortest form may be one digit, which FloatDisplay does not search)
     * and as the reference FloatDisplay is checked against.
     */
    static String reference(double value) {
        double abs = Math.abs(value);
        if (abs >= 1e-3 && abs < 1e7) return Double.toString(value);
        if (abs == 0) return Double.doubleToRawLongBits(value) < 0 ? "-0.0" : "0.0";
        if (value != value) return "NaN";
        if (abs == Double.POSITIVE_INFINITY) return value < 0 ? "-inf" : "inf";
        return display(Double.toString(value), abs >= 1e-4 && abs < 1e16,
            abs < Double.MIN_NORMAL, value, false);
    }

    static String reference(float value) {
        float abs = Math.abs(value);
        if (abs >= 1e-3f && abs < 1e7f) return Float.toString(value);
        if (abs == 0) return Float.floatToRawIntBits(value) < 0 ? "-0.0" : "0.0";
        if (value != value) return "NaN";
        if (abs == Float.POSITIVE_INFINITY) return value < 0 ? "-inf" : "inf";
        return display(Float.toString(value), abs >= 1e-4f && abs < 1e16f,
            abs < Float.MIN_NORMAL, value, true);
    }

    /* Rewrites the JDK's "[-]d.dddE[-]x" text. */
    private static String display(String text, boolean plain, boolean subnormal, double value, boolean single) {
        int start = text.charAt(0) == '-' ? 1 : 0;
        int mark = text.indexOf('E');
        int exponent = Integer.parseInt(text, mark + 1, text.length(), 10);
        int end = mark;
        while (end > start + 2 && text.charAt(end - 1) == '0') end--;
        // Digit k of the significand is text[start] for k = 0, else
        // text[start + 1 + k]; there are `count` of them.
        int count = end - start - 1;
        char[] out = new char[40];
        int n = 0;
        if (start == 1) out[n++] = '-';
        if (count == 2 && subnormal) {
            // The JDK never writes fewer than two digits; one may suffice.
            char lead = text.charAt(start);
            char next = text.charAt(start + 2);
            boolean down = readsBack(lead, exponent, value, single);
            char upLead = lead == '9' ? '1' : (char) (lead + 1);
            int upExponent = lead == '9' ? exponent + 1 : exponent;
            boolean up = readsBack(upLead, upExponent, value, single);
            if (down && up) {
                if (next > '5' || (next == '5' && ((lead - '0') & 1) == 1)) down = false;
                else up = false;
            }
            if (down || up) {
                out[n++] = down ? lead : upLead;
                return exponentText(out, n, down ? exponent : upExponent);
            }
        }
        if (!plain) {
            out[n++] = text.charAt(start);
            if (count > 1) {
                out[n++] = '.';
                for (int k = 1; k < count; k++) out[n++] = text.charAt(start + 1 + k);
            }
            return exponentText(out, n, exponent);
        }
        if (exponent < 0) {
            out[n++] = '0';
            out[n++] = '.';
            for (int k = -1; k > exponent; k--) out[n++] = '0';
            for (int k = 0; k < count; k++) out[n++] = text.charAt(k == 0 ? start : start + 1 + k);
            return new String(out, 0, n);
        }
        for (int k = 0; k <= exponent; k++) {
            out[n++] = k >= count ? '0' : text.charAt(k == 0 ? start : start + 1 + k);
        }
        out[n++] = '.';
        if (count <= exponent + 1) {
            out[n++] = '0';
        } else {
            for (int k = exponent + 1; k < count; k++) out[n++] = text.charAt(start + 1 + k);
        }
        return new String(out, 0, n);
    }

    private static String exponentText(char[] out, int n, int exponent) {
        out[n++] = 'e';
        if (exponent < 0) {
            out[n++] = '-';
            exponent = -exponent;
        }
        if (exponent >= 100) out[n++] = (char) ('0' + exponent / 100);
        if (exponent >= 10) out[n++] = (char) ('0' + exponent / 10 % 10);
        out[n++] = (char) ('0' + exponent % 10);
        return new String(out, 0, n);
    }

    private static boolean readsBack(char digit, int exponent, double value, boolean single) {
        String candidate = (value < 0 ? "-" : "") + digit + "E" + exponent;
        return single ? Float.parseFloat(candidate) == (float) value : Double.parseDouble(candidate) == value;
    }
}
