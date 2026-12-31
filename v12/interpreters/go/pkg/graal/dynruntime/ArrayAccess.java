package able.prog;

import jdk.internal.misc.Unsafe;

/**
 * Element access for growable primitive arrays with one bounds check.
 *
 * An array holds `size` elements in a backing Java array that may be longer.
 * Checking the index against `size` and letting the JVM check it against the
 * backing array's length doubles the checks. Callers load the backing array
 * once, test {@link #outside} with that array's own length, and then use
 * {@code get} or {@code set} on the same reference: the length of a Java array
 * never changes, so this stays memory-safe whatever other threads do.
 */
public final class ArrayAccess {
    /** Null, and every access an ordinary one, where the JDK package is not exported (a jar used as a library). */
    private static final Unsafe UNSAFE = unsafe();
    private static Unsafe unsafe() {
        try { return Unsafe.getUnsafe(); }
        catch (IllegalAccessError hidden) { return null; }
    }
    private ArrayAccess() {}

    /** The number of elements: never negative, which the mask tells the JIT. */
    public static long length(int size, int length) {
        return Math.min(size & Integer.MAX_VALUE, length);
    }

    /** Whether index is negative, or not below both size and length. */
    public static boolean outside(long index, int size, int length) {
        boolean outside = Long.compareUnsigned(index, length(size, length)) >= 0;
        return NativeImage.IMAGE ? NativeImage.rare(outside) : outside;
    }

    private static final long BASE_BYTE = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(byte[].class);
    public static byte get(byte[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getByte(data, BASE_BYTE + index);
    }
    public static void set(byte[] data, long index, byte value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putByte(data, BASE_BYTE + index, value);
    }

    private static final long BASE_BOOLEAN = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(boolean[].class);
    public static boolean get(boolean[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getBoolean(data, BASE_BOOLEAN + index);
    }
    public static void set(boolean[] data, long index, boolean value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putBoolean(data, BASE_BOOLEAN + index, value);
    }

    private static final long BASE_SHORT = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(short[].class);
    public static short get(short[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getShort(data, BASE_SHORT + (index << 1));
    }
    public static void set(short[] data, long index, short value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putShort(data, BASE_SHORT + (index << 1), value);
    }

    private static final long BASE_INT = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(int[].class);
    public static int get(int[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getInt(data, BASE_INT + (index << 2));
    }
    public static void set(int[] data, long index, int value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putInt(data, BASE_INT + (index << 2), value);
    }

    private static final long BASE_FLOAT = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(float[].class);
    public static float get(float[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getFloat(data, BASE_FLOAT + (index << 2));
    }
    public static void set(float[] data, long index, float value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putFloat(data, BASE_FLOAT + (index << 2), value);
    }

    private static final long BASE_LONG = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(long[].class);
    public static long get(long[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getLong(data, BASE_LONG + (index << 3));
    }
    public static void set(long[] data, long index, long value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putLong(data, BASE_LONG + (index << 3), value);
    }

    private static final long BASE_DOUBLE = UNSAFE == null ? 0 : UNSAFE.arrayBaseOffset(double[].class);
    public static double get(double[] data, long index) {
        return UNSAFE == null ? data[(int) index] : UNSAFE.getDouble(data, BASE_DOUBLE + (index << 3));
    }
    public static void set(double[] data, long index, double value) {
        if (UNSAFE == null) data[(int) index] = value;
        else UNSAFE.putDouble(data, BASE_DOUBLE + (index << 3), value);
    }
}
