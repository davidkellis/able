package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

/** Select a primitive formatter once when a dynamic target is linked. */
public final class DynFormatting {
    private DynFormatting() {}

    // Called only after DynScalars has validated the parameter/result carriers.
    public static MethodHandle adapt(MethodHandle target, String shape) {
        Class<?> result = target.type().returnType();
        if (result == FieldValue.class) {
            try {
                return MethodHandles.filterReturnValue(target, MethodHandles.publicLookup().findVirtual(
                    FieldValue.class, "text", MethodType.methodType(String.class)));
            } catch (ReflectiveOperationException failure) {
                throw new ExceptionInInitializerError(failure);
            }
        }
        if (result == String.class) return target;
        if (result == java.util.concurrent.FutureTask.class) {
            MethodHandle text = MethodHandles.dropArguments(
                MethodHandles.constant(String.class, "[future]"), 0, result);
            return MethodHandles.filterReturnValue(target, text);
        }
        if (result == void.class) {
            return MethodHandles.filterReturnValue(target, MethodHandles.constant(String.class, "void"));
        }
        if (result == Object.class && shape != null && shape.endsWith(")->nil")) {
            MethodHandle text = MethodHandles.dropArguments(
                MethodHandles.constant(String.class, "nil"), 0, Object.class);
            return MethodHandles.filterReturnValue(target, text);
        }
        if (DynScalars.isUnit(result)) {
            MethodHandle text = MethodHandles.dropArguments(
                MethodHandles.constant(String.class, "void"), 0, result);
            return MethodHandles.filterReturnValue(target, text);
        }
        if (result == WideInteger.class) {
            if (shape == null) return null;
            String declared = shape.substring(shape.indexOf(")->") + 3);
            if (!declared.equals("i128") && !declared.equals("u128")) return null;
            try {
                MethodHandle formatter = MethodHandles.publicLookup().findStatic(WideInteger.class, "format",
                    MethodType.methodType(String.class, WideInteger.class, boolean.class));
                return MethodHandles.filterReturnValue(target,
                    MethodHandles.insertArguments(formatter, 1, declared.equals("u128")));
            } catch (ReflectiveOperationException exc) {
                throw new ExceptionInInitializerError(exc);
            }
        }
        Class<?> owner;
        String name;
        if (result == long.class) {
            owner = Long.class; name = "toString";
            if (shape != null) {
                String declared = shape.substring(shape.indexOf(")->") + 3);
                switch (declared) {
                    case "i8", "i16", "i32", "i64", "u8", "u16", "u32": break;
                    case "u64": name = "toUnsignedString"; break;
                    case "char": owner = DynFormatting.class; name = "character"; break;
                    default: return null;
                }
            }
        } else if (result == boolean.class) {
            owner = Boolean.class; name = "toString";
        } else if (result == float.class || result == double.class) {
            owner = Numerics.class; name = "format";
        } else {
            return null;
        }
        try {
            MethodHandle formatter = MethodHandles.publicLookup().findStatic(owner, name,
                MethodType.methodType(String.class, result));
            return MethodHandles.filterReturnValue(target, formatter);
        } catch (ReflectiveOperationException exc) {
            throw new ExceptionInInitializerError(exc);
        }
    }

    public static String character(long value) {
        return new String(Character.toChars(Math.toIntExact(value)));
    }
}
