package able.prog;

/**
 * Checked integer arithmetic of generated code in native executables. The
 * image builder decides by a method's size before it knows the arguments, so
 * the methods of Numerics, which serve every width, stay calls there. These
 * serve one case each.
 */
public final class NativeIntegers {
    private NativeIntegers() {}

    private static ArithmeticException overflow() { return new ArithmeticException("integer overflow"); }

    /** The value, when it fits i32. */
    public static long int32(long value) {
        if (NativeImage.rare(value != (int) value)) throw overflow();
        return value;
    }

    /** The value, when it lies between the bounds of its type. */
    public static long within(long value, long min, long max) {
        if (NativeImage.rare(value < min || value > max)) throw overflow();
        return value;
    }

    public static long addUnsigned(long a, long b) {
        long sum = a + b;
        if (NativeImage.rare(Long.compareUnsigned(sum, a) < 0)) throw overflow();
        return sum;
    }

    public static long subtractUnsigned(long a, long b) {
        if (NativeImage.rare(Long.compareUnsigned(a, b) < 0)) throw overflow();
        return a - b;
    }

    public static long multiplyUnsigned(long a, long b) {
        if (NativeImage.rare(Math.unsignedMultiplyHigh(a, b) != 0)) throw overflow();
        return a * b;
    }
}
