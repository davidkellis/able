package able.prog;

import java.util.Arrays;

/**
 * Spec 14.1.5: element-wise equality of arrays whose elements Graal stores as
 * JVM primitives or strings. Integer, bool and String elements implement Eq,
 * so identical arrays are equal at once; float elements are only PartialEq
 * and compare with IEEE {@code ==} (NaN differs from itself; 0.0 equals -0.0).
 */
public final class ArrayEquality {
    private ArrayEquality() {}

    public static boolean equal(long[] a, int an, long[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(int[] a, int an, int[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(short[] a, int an, short[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(byte[] a, int an, byte[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(boolean[] a, int an, boolean[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(Object[] a, int an, Object[] b, int bn) {
        return (a == b && an == bn) || an == bn && Arrays.equals(a, 0, an, b, 0, bn);
    }

    public static boolean equal(double[] a, int an, double[] b, int bn) {
        if (an != bn) {
            return false;
        }
        for (int i = 0; i < an; i++) {
            if (a[i] != b[i]) {
                return false;
            }
        }
        return true;
    }

    public static boolean equal(float[] a, int an, float[] b, int bn) {
        if (an != bn) {
            return false;
        }
        for (int i = 0; i < an; i++) {
            if (a[i] != b[i]) {
                return false;
            }
        }
        return true;
    }

    /**
     * Elements are strings or nested Graal arrays (classes with {@code data}
     * and {@code size} fields) whose innermost elements are primitives or
     * strings. Nested arrays compare recursively; float storage uses IEEE
     * {@code ==} and skips the identity shortcut.
     */
    public static boolean equalNested(Object[] a, int an, Object[] b, int bn) {
        if (an != bn) {
            return false;
        }
        for (int i = 0; i < an; i++) {
            if (!equalElement(a[i], b[i])) {
                return false;
            }
        }
        return true;
    }

    private static boolean equalElement(Object x, Object y) {
        if (x instanceof String || y instanceof String) {
            return x != null && x.equals(y);
        }
        if (x == null || y == null || x.getClass() != y.getClass()) {
            return x == y;
        }
        Storage storage = STORAGE.get(x.getClass());
        if (storage == null) {
            return x == y;
        }
        try {
            Object xd = storage.data.get(x);
            Object yd = storage.data.get(y);
            int xn = storage.size.getInt(x);
            int yn = storage.size.getInt(y);
            if (xd instanceof double[] xs) {
                return equal(xs, xn, (double[]) yd, yn);
            }
            if (xd instanceof float[] xs) {
                return equal(xs, xn, (float[]) yd, yn);
            }
            if (x == y) {
                return true;
            }
            if (xd instanceof long[] xs) {
                return equal(xs, xn, (long[]) yd, yn);
            }
            if (xd instanceof int[] xs) {
                return equal(xs, xn, (int[]) yd, yn);
            }
            if (xd instanceof short[] xs) {
                return equal(xs, xn, (short[]) yd, yn);
            }
            if (xd instanceof byte[] xs) {
                return equal(xs, xn, (byte[]) yd, yn);
            }
            if (xd instanceof boolean[] xs) {
                return equal(xs, xn, (boolean[]) yd, yn);
            }
            return equalNested((Object[]) xd, xn, (Object[]) yd, yn);
        } catch (IllegalAccessException e) {
            throw new IllegalStateException(e);
        }
    }

    private record Storage(java.lang.reflect.Field data, java.lang.reflect.Field size) {}

    private static final ClassValue<Storage> STORAGE = new ClassValue<>() {
        @Override
        protected Storage computeValue(Class<?> type) {
            if (!type.getName().startsWith("able.prog.Array_")) {
                return null;
            }
            try {
                return new Storage(type.getField("data"), type.getField("size"));
            } catch (NoSuchFieldException e) {
                return null;
            }
        }
    };
}
