package able.prog;

import java.nio.charset.StandardCharsets;
import java.util.Random;

/** Check the console writer against the JDK-based Display implementation. */
public final class FloatDisplayOracle {
    private static final int OFFSET = 7;
    private static final byte[] out = new byte[OFFSET + FloatDisplay.MAX_LENGTH];
    private static int checks;

    private static void verify(int end, String expected, String input) {
        String actual = new String(out, OFFSET, end - OFFSET, StandardCharsets.US_ASCII);
        if (out[OFFSET - 1] != 42 || !actual.equals(expected)) {
            throw new AssertionError(input + ": expected " + expected + ", got " + actual);
        }
        checks++;
    }

    private static void check(double x) {
        verify(FloatDisplay.write(x, out, OFFSET), Numerics.reference(x), Double.toHexString(x));
    }

    private static void check(float x) {
        verify(FloatDisplay.write(x, out, OFFSET), Numerics.reference(x), Float.toHexString(x));
    }

    public static void main(String[] args) {
        out[OFFSET - 1] = 42;
        // Exact powers of two have asymmetric rounding intervals.
        for (int e = -1022; e <= 1023; e++) {
            double x = Math.scalb(1.0, e);
            check(Math.nextDown(x));
            check(x);
            check(Math.nextUp(x));
        }
        for (int e = -126; e <= 127; e++) {
            float x = Math.scalb(1.0f, e);
            check(Math.nextDown(x));
            check(x);
            check(Math.nextUp(x));
        }
        for (double x : new double[]{1e-4, 1e16}) {
            check(Math.nextDown(x));
            check(x);
            check(Math.nextUp(x));
            check(Math.nextDown((float) x));
            check((float) x);
            check(Math.nextUp((float) x));
        }
        Random bits = new Random(42);
        for (int i = 0; i < 10000; i++) {
            check(Double.longBitsToDouble(bits.nextLong()));
            check(Float.intBitsToFloat(bits.nextInt()));
        }
        System.out.println("float display passed " + checks);
    }
}
