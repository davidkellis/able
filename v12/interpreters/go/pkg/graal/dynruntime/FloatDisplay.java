package able.prog;

/**
 * Float Display (spec §14.1.7) written straight into a byte buffer: the
 * shortest digits that read back as the same value of the float's own type,
 * the closest of those, ties to an even digit (as Go's strconv and the JDK).
 * Plain decimal with a fractional part when the magnitude is zero or in
 * [1e-4, 1e16) (f32 bounds compared in f32), otherwise d.ddde-x; inf, -inf
 * and NaN.
 *
 * The digits come from R. Giulietti's Schubfach ("The Schubfach way to render
 * doubles", 2020): one 126-bit power of ten (FloatPowers) per value and three
 * round-to-odd products give the decimal interval that rounds to the value;
 * at most two candidates need checking. An f32 uses the same table, which is
 * finer than its precision needs. Subnormals, where the shortest digits may be
 * a single digit the method does not consider, take Numerics' slower path.
 */
public final class FloatDisplay {
    private FloatDisplay() {}

    /** Longest output: "-1.2345678901234567e-308" and the plain forms are shorter than this. */
    public static final int MAX_LENGTH = 32;

    private static final long C_MIN = 1L << 52;
    private static final int Q_MIN = -1074;
    private static final int F_C_MIN = 1 << 23;
    private static final int F_Q_MIN = -149;
    private static final long MASK_63 = (1L << 63) - 1;

    public static String format(double value) {
        byte[] out = new byte[MAX_LENGTH];
        int end = write(value, out, 0);
        return latin1(out, end);
    }

    public static String format(float value) {
        byte[] out = new byte[MAX_LENGTH];
        int end = write(value, out, 0);
        return latin1(out, end);
    }

    // The JDK keeps the bytes as a compact String without decoding them.
    @SuppressWarnings("deprecation")
    private static String latin1(byte[] out, int end) {
        return new String(out, 0, 0, end);
    }

    /** Writes value's Display text at out[at..] (MAX_LENGTH bytes must fit) and returns the end. */
    public static int write(double value, byte[] out, int at) {
        long bits = Double.doubleToRawLongBits(value);
        int bq = (int) (bits >>> 52) & 0x7ff;
        long t = bits & (C_MIN - 1);
        if (bq == 0x7ff) return special(t != 0, bits < 0, out, at);
        if (bq == 0) {
            if (t == 0) return zero(bits < 0, out, at);
            return ascii(Numerics.reference(value), out, at);
        }
        if (bits < 0) out[at++] = '-';
        double abs = Math.abs(value);
        boolean plain = abs >= 1e-4 && abs < 1e16;
        long c = C_MIN | t;
        int mq = 1075 - bq;
        if (0 < mq && mq < 53) {
            long integer = c >> mq;
            if (integer << mq == c) return layout(integer, 0, plain, out, at);
        }
        return digits(-mq, c, c == C_MIN && bq != 1, plain, out, at);
    }

    public static int write(float value, byte[] out, int at) {
        int bits = Float.floatToRawIntBits(value);
        int bq = (bits >>> 23) & 0xff;
        int t = bits & (F_C_MIN - 1);
        if (bq == 0xff) return special(t != 0, bits < 0, out, at);
        if (bq == 0) {
            if (t == 0) return zero(bits < 0, out, at);
            return ascii(Numerics.reference(value), out, at);
        }
        if (bits < 0) out[at++] = '-';
        float abs = Math.abs(value);
        boolean plain = abs >= 1e-4f && abs < 1e16f;
        int c = F_C_MIN | t;
        int mq = 150 - bq;
        if (0 < mq && mq < 24) {
            int integer = c >> mq;
            if (integer << mq == c) return layout(integer, 0, plain, out, at);
        }
        return digits(-mq, c, c == F_C_MIN && bq != 1, plain, out, at);
    }

    /*
     * The value is c 2^q; `lowerHalf` marks the boundary case of an even power
     * of two above the least normal, whose lower neighbour is half as far.
     * Finds the shortest decimal in the rounding interval, then lays it out.
     */
    private static int digits(int q, long c, boolean lowerHalf, boolean plain, byte[] out, int at) {
        int open = (int) c & 1;
        long cb = c << 2;
        long cbr = cb + 2;
        long cbl;
        int k;
        if (!lowerHalf) {
            cbl = cb - 2;
            k = flog10pow2(q);
        } else {
            cbl = cb - 1;
            k = flog10ThreeQuartersPow2(q);
        }
        int h = q + flog2pow10(-k) + 2;
        int index = (k - FloatPowers.K_MIN) << 1;
        long g1 = FloatPowers.G[index];
        long g0 = FloatPowers.G[index + 1];
        long vb = rop(g1, g0, cb << h);
        long vbl = rop(g1, g0, cbl << h);
        long vbr = rop(g1, g0, cbr << h);
        long s = vb >> 2;
        if (s >= 100) {
            long sp10 = s / 10 * 10;
            long tp10 = sp10 + 10;
            boolean upin = vbl + open <= sp10 << 2;
            boolean wpin = (tp10 << 2) + open <= vbr;
            if (upin != wpin) return layout(upin ? sp10 : tp10, k, plain, out, at);
        }
        long t = s + 1;
        boolean uin = vbl + open <= s << 2;
        boolean win = (t << 2) + open <= vbr;
        if (uin != win) return layout(uin ? s : t, k, plain, out, at);
        long cmp = vb - ((s + t) << 1);
        return layout(cmp < 0 || cmp == 0 && (s & 1) == 0 ? s : t, k, plain, out, at);
    }

    // Round to odd of g cp / 2^127, with g = g1 2^63 + g0.
    private static long rop(long g1, long g0, long cp) {
        long x1 = Math.multiplyHigh(g0, cp);
        long y0 = g1 * cp;
        long y1 = Math.multiplyHigh(g1, cp);
        long z = (y0 >>> 1) + x1;
        long vbp = y1 + (z >>> 63);
        return vbp | ((z & MASK_63) + MASK_63) >>> 63;
    }

    // floor(q log10(2)), floor(log10(3/4 2^q)) and floor(e log2(10)) over the
    // exponent ranges used (checked against exact values).
    static int flog10pow2(int q) { return (int) (q * 661_971_961_083L >> 41); }
    static int flog10ThreeQuartersPow2(int q) { return (int) (q * 661_971_961_083L + -274_743_187_321L >> 41); }
    static int flog2pow10(int e) { return (int) (e * 913_124_641_741L >> 38); }

    private static final long[] POW10 = {
        1L, 10L, 100L, 1_000L, 10_000L, 100_000L, 1_000_000L, 10_000_000L, 100_000_000L, 1_000_000_000L,
        10_000_000_000L, 100_000_000_000L, 1_000_000_000_000L, 10_000_000_000_000L, 100_000_000_000_000L,
        1_000_000_000_000_000L, 10_000_000_000_000_000L, 100_000_000_000_000_000L, 1_000_000_000_000_000_000L,
    };

    // "00".."99"
    private static final byte[] PAIRS = new byte[200];
    static {
        for (int i = 0; i < 100; i++) {
            PAIRS[2 * i] = (byte) ('0' + i / 10);
            PAIRS[2 * i + 1] = (byte) ('0' + i % 10);
        }
    }

    /* Writes f 10^e (0 < f < 10^18) by the Display layout. */
    private static int layout(long f, int e, boolean plain, byte[] out, int at) {
        int n = ((63 - Long.numberOfLeadingZeros(f)) * 1233 >>> 12) + 1;
        if (f < POW10[n - 1]) n--;
        else if (n < 19 && f >= POW10[n]) n++;
        int exponent = e + n - 1;
        if (!plain) {
            // d[.ddd]e[-]x: the digits go one place right, then the lead moves left.
            putDigits(f, n, out, at + 1);
            out[at] = out[at + 1];
            out[at + 1] = '.';
            int end = trimZeros(out, at + 2, at + n + 1);
            if (end == at + 2) end = at + 1;
            out[end++] = 'e';
            if (exponent < 0) {
                out[end++] = '-';
                exponent = -exponent;
            }
            if (exponent >= 100) {
                out[end++] = (byte) ('0' + exponent / 100);
                exponent %= 100;
                out[end++] = PAIRS[2 * exponent];
                out[end++] = PAIRS[2 * exponent + 1];
            } else if (exponent >= 10) {
                out[end++] = PAIRS[2 * exponent];
                out[end++] = PAIRS[2 * exponent + 1];
            } else {
                out[end++] = (byte) ('0' + exponent);
            }
            return end;
        }
        if (exponent < 0) {
            out[at++] = '0';
            out[at++] = '.';
            for (int k = -1; k > exponent; k--) out[at++] = '0';
            putDigits(f, n, out, at);
            return trimZeros(out, at + 1, at + n);
        }
        if (n <= exponent + 1) {
            putDigits(f, n, out, at);
            at += n;
            for (int k = n; k <= exponent; k++) out[at++] = '0';
            out[at++] = '.';
            out[at++] = '0';
            return at;
        }
        // Integer digits, then the fraction one place right of where they were written.
        putDigits(f, n, out, at + 1);
        int point = at + exponent + 1;
        System.arraycopy(out, at + 1, out, at, exponent + 1);
        out[point] = '.';
        return trimZeros(out, point + 2, at + n + 1);
    }

    // The end of out[from..end) without trailing '0's, keeping out[..from).
    private static int trimZeros(byte[] out, int from, int end) {
        while (end > from && out[end - 1] == '0') end--;
        return end;
    }

    // Writes exactly `count` (at most 19) decimal digits of value, zero-padded, at out[at..].
    private static void putDigits(long value, int count, byte[] out, int at) {
        int end = at + count;
        while (count > 8) {
            long next = value / 100_000_000L;
            put8((int) (value - next * 100_000_000L), out, end - 8);
            value = next;
            end -= 8;
            count -= 8;
        }
        int rest = (int) value;
        while (count >= 2) {
            int next = rest / 100;
            int pair = (rest - next * 100) << 1;
            out[end - 2] = PAIRS[pair];
            out[end - 1] = PAIRS[pair + 1];
            rest = next;
            end -= 2;
            count -= 2;
        }
        if (count == 1) out[end - 1] = (byte) ('0' + rest);
    }

    private static void put8(int value, byte[] out, int at) {
        int high = value / 10_000;
        int low = value - high * 10_000;
        int a = high / 100, b = high - a * 100, c = low / 100, d = low - c * 100;
        out[at] = PAIRS[a << 1];
        out[at + 1] = PAIRS[(a << 1) + 1];
        out[at + 2] = PAIRS[b << 1];
        out[at + 3] = PAIRS[(b << 1) + 1];
        out[at + 4] = PAIRS[c << 1];
        out[at + 5] = PAIRS[(c << 1) + 1];
        out[at + 6] = PAIRS[d << 1];
        out[at + 7] = PAIRS[(d << 1) + 1];
    }

    private static int special(boolean nan, boolean negative, byte[] out, int at) {
        if (nan) return ascii("NaN", out, at);
        return ascii(negative ? "-inf" : "inf", out, at);
    }

    private static int zero(boolean negative, byte[] out, int at) {
        return ascii(negative ? "-0.0" : "0.0", out, at);
    }

    private static int ascii(String text, byte[] out, int at) {
        for (int i = 0; i < text.length(); i++) out[at++] = (byte) text.charAt(i);
        return at;
    }
}
