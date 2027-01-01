package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/** Checked primitive projections for already-evaluated open arguments. */
public final class DynValueArguments {
    private DynValueArguments() {}
    private static final String[] INTEGER_TAGS = {"i8", "u8", "i16", "u16", "i32", "u32", "i64", "u64", "i128", "u128"};

    static MethodHandle projector(String tag) {
        return projector(tag, false);
    }

    static MethodHandle resultProjector(String tag) {
        return projector(tag, true);
    }

    private static MethodHandle projector(String tag, boolean result) {
        String name;
        Class<?> carrier;
        switch (tag) {
            case "str" -> { name = "text"; carrier = String.class; }
            case "bool" -> { name = "bool"; carrier = boolean.class; }
            case "f32" -> { name = "single"; carrier = float.class; }
            case "f64" -> { name = "real"; carrier = double.class; }
            case "nil" -> { name = "nil"; carrier = Object.class; }
            case "i128", "u128" -> { name = "wide"; carrier = WideInteger.class; }
            case "char", "i8", "u8", "i16", "u16", "i32", "u32", "i64", "u64" -> {
                name = "integer"; carrier = long.class;
            }
            default -> { return null; }
        }
        try {
            MethodHandle method = MethodHandles.lookup().findStatic(DynValueArguments.class,
                name, MethodType.methodType(carrier, FieldValue.class, String.class, boolean.class));
            return MethodHandles.insertArguments(method, 1, tag, result);
        } catch (ReflectiveOperationException failure) {
            throw new ExceptionInInitializerError(failure);
        }
    }

    private static String tag(FieldValue value) {
        if (value.kind == 1 || value.kind == 9) {
            for (String type : INTEGER_TAGS)
                if (value.identity.endsWith(type)) return type;
        }
        return switch (value.kind) {
            case 2 -> "f32"; case 3 -> "f64"; case 4 -> "bool";
            case 5 -> "str"; case 6 -> "nil"; case 7 -> "unit"; case 8 -> "char";
            default -> "unsupported";
        };
    }

    private static FieldValue checked(FieldValue value, String expected, boolean result) {
        if (!DynScalars.assignable(tag(value), expected))
            throw new IllegalStateException(FieldValue.mismatch("dynamic " + (result ? "result" : "argument") + " does not match " + expected, expected.startsWith("future:") ? null : value, null));
        return value;
    }

    private static long integer(FieldValue value, String expected, boolean result) {
        return (Long)checked(value, expected, result).value;
    }
    private static WideInteger wide(FieldValue raw, String expected, boolean result) {
        FieldValue value = checked(raw, expected, result);
        return value.kind == 9 ? (WideInteger)value.value
            : WideInteger.fromLong((Long)value.value, value.unsigned);
    }
    private static float single(FieldValue value, String expected, boolean result) {
        return (Float)checked(value, expected, result).value;
    }
    private static double real(FieldValue raw, String expected, boolean result) {
        FieldValue value = checked(raw, expected, result);
        return value.kind == 2 ? (Float)value.value : (Double)value.value;
    }
    private static String text(FieldValue value, String expected, boolean result) {
        return (String)checked(value, expected, result).value;
    }
    private static boolean bool(FieldValue value, String expected, boolean result) {
        return (Boolean)checked(value, expected, result).value;
    }
    private static Object nil(FieldValue value, String expected, boolean result) {
        return checked(value, expected, result).value;
    }
}
