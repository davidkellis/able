package able.prog;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.util.Random;

public final class RatioOracle {
    private static int checks;
    private static void check(double value) {
        checks++;
        BigInteger numerator = null, denominator = null;
        boolean fits = Double.isFinite(value);
        if (fits) {
            BigDecimal exact = new BigDecimal(value);
            numerator = exact.unscaledValue();
            denominator = BigInteger.ONE;
            if (exact.scale() > 0) denominator = BigInteger.TEN.pow(exact.scale());
            else numerator = numerator.multiply(BigInteger.TEN.pow(-exact.scale()));
            BigInteger gcd = numerator.abs().gcd(denominator);
            numerator = numerator.divide(gcd);
            denominator = denominator.divide(gcd);
            fits = numerator.compareTo(BigInteger.valueOf(Long.MIN_VALUE)) >= 0
                && numerator.compareTo(BigInteger.valueOf(Long.MAX_VALUE)) <= 0
                && denominator.compareTo(BigInteger.valueOf(Long.MAX_VALUE)) <= 0;
        }
        try {
            long[] actual = Numerics.ratioParts(value);
            if (!fits || actual.length != 2 || actual[0] != numerator.longValueExact()
                || actual[1] != denominator.longValueExact()) throw new AssertionError("ratio " + value);
        } catch (ArithmeticException overflow) {
            if (fits) throw new AssertionError("unexpected overflow for " + value, overflow);
        }
    }
    public static void main(String[] args) {
        for (double value : new double[] {0, -0.0, 0.1, 0.5, -0.5, 1.5, Double.MIN_VALUE,
                Double.MIN_NORMAL, Double.MAX_VALUE, Double.NaN, Double.POSITIVE_INFINITY,
                Double.NEGATIVE_INFINITY, 0x1p63, -0x1p63}) check(value);
        for (int exponent = -1075; exponent <= 1024; exponent++) {
            double value = Math.scalb(1.0, exponent);
            check(value); check(-value); check(Math.nextDown(value)); check(Math.nextUp(value));
        }
        Random random = new Random(0x726174696fL);
        for (int index = 0; index < 12000; index++) check(Double.longBitsToDouble(random.nextLong()));
        System.out.println("ratio oracle passed " + checks + " checks");
    }
}
