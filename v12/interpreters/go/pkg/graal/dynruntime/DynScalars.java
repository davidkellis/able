package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.Arrays;

/** Validate Able scalar types once, before installing a primitive call target. */
public final class DynScalars {
    private DynScalars() {}

    public static MethodHandle adapt(MethodHandle target, String declaration,
            MethodType site, String mode, Class<?> caller, Class<?> owner) {
        return adapt(target, declaration, site, mode, caller, owner, null);
    }

    public static MethodHandle adapt(MethodHandle target, String declaration,
            MethodType site, String mode, Class<?> caller, Class<?> owner, MethodHandle[] projections) {
        MethodType actual = target.type();
        if (actual.parameterCount() != site.parameterCount()) return null;
        String[] expected = suppliedShape(mode, site);
        if (expected == null) return null;
        if (mode.startsWith("$able$")) {
            String[] fields = mode.split("\\$", -1);
            mode = fields[2];
        }
        String[] declared = declaredShape(declaration, actual);
        MethodType validated = actual;
        if (declared == null || declared.length != actual.parameterCount() + 1) return null;
        if (projections != null) {
            if (projections.length != site.parameterCount()) return null;
            for (int i = 0; i < projections.length; i++) {
                if (projections[i] == null) continue;
                if (!projections[i].type().equals(
                        MethodType.methodType(actual.parameterType(i), site.parameterType(i)))) return null;
                declared[i] = expected[i];
                validated = validated.changeParameterType(i, site.parameterType(i));
            }
        }
        if (declared == null || !validCarriers(expected, site, true)
                || !validCarriers(declared, validated, false)) return null;
        int result = site.parameterCount();
        // Each outer filter executes before the filters already installed.
        // Compose in reverse so Future value observations stay left to right.
        for (int i = result - 1; i >= 0; i--) {
            if (projections != null && projections[i] != null) {
                target = MethodHandles.filterArguments(target, i, projections[i]);
                continue;
            }
            String supplied = expected[i];
            if (supplied.equals("encoded") && !declared[i].equals("encoded")) {
                MethodHandle projection = declared[i].equals("unit")
                    ? discardToUnit(FieldValue.class) : DynValueArguments.projector(declared[i]);
                if (projection == null || projection.type().returnType() != actual.parameterType(i)) return null;
                target = MethodHandles.filterArguments(target, i, projection);
                continue;
            }
            Class<?> source = site.parameterType(i);
            MethodHandle observer = null;
            if (supplied.startsWith("future:") && !declared[i].startsWith("future:") && !declared[i].equals("unit")) {
                supplied = DynFutures.valueTag(supplied);
                observer = DynFutures.observer(expected[i], caller, carrier(supplied));
                if (observer == null) return null;
                source = observer.type().returnType();
            } else if (!declared[i].equals("unit") && !DynFutures.compatible(supplied, declared[i], caller, owner)) return null;
            if (!assignable(supplied, declared[i])) return null;
            if (declared[i].equals("unit") && source != actual.parameterType(i)) {
                target = MethodHandles.filterArguments(target, i, discardToUnit(source));
            } else if (source == long.class && actual.parameterType(i) == WideInteger.class) {
                target = MethodHandles.filterArguments(target, i, widen(supplied));
            } else if (source != actual.parameterType(i)) {
                target = target.asType(target.type().changeParameterType(i, source));
            }
            if (observer != null) target = MethodHandles.filterArguments(target, i, observer);
        }
        if (mode.equals("discard") && site.returnType() == void.class) {
            return target.asType(site);
        }
        if (carrier(declared[result]) != actual.returnType()) return null;
        if (mode.equals("truth") && site.returnType() == boolean.class) {
            if (actual.returnType() == boolean.class) return target;
            if (actual.returnType() == FieldValue.class) {
                try {
                    return MethodHandles.filterReturnValue(target, MethodHandles.publicLookup().findVirtual(
                        FieldValue.class, "truthy", MethodType.methodType(boolean.class)));
                } catch (ReflectiveOperationException failure) {
                    throw new ExceptionInInitializerError(failure);
                }
            }
            if (declared[result].startsWith("future:")) {
                MethodHandle truth = DynFutures.truthObserver(declared[result], owner);
                return truth == null ? null : MethodHandles.filterReturnValue(target, truth);
            }
            MethodHandle truth = MethodHandles.constant(boolean.class, !declared[result].equals("nil"));
            if (actual.returnType() != void.class) {
                truth = MethodHandles.dropArguments(truth, 0, actual.returnType());
            }
            return MethodHandles.filterReturnValue(target, truth);
        }
        if (mode.equals("format") && site.returnType() == String.class) {
            return DynFormatting.adapt(target, declaration);
        }
        if (mode.equals("call") && declared[result].startsWith("future:")
                && !expected[result].startsWith("future:") && !expected[result].equals("unit")) {
            String value = DynFutures.valueTag(declared[result]);
            Class<?> payload = carrier(value);
            if (payload == null) {
                MethodHandle encoded = DynResults.encodeFuture(target, declared[result], owner);
                MethodHandle projection = DynValueArguments.resultProjector(expected[result]);
                if (encoded != null && projection != null && projection.type().returnType() == site.returnType())
                    return MethodHandles.filterReturnValue(encoded, projection).asType(site);
                return rejectResult(target, site, declared[result], expected[result]);
            }
            MethodHandle observer = DynFutures.observer(declared[result], owner, payload);
            if (observer == null) return null;
            target = MethodHandles.filterReturnValue(target, observer);
            declared[result] = value;
            actual = target.type();
        }
        if (mode.equals("call") && declared[result].equals("encoded") && !expected[result].equals("encoded")
                && !expected[result].equals("unit")) {
            MethodHandle projection = DynValueArguments.resultProjector(expected[result]);
            if (projection != null && projection.type().returnType() == site.returnType())
                return MethodHandles.filterReturnValue(target, projection).asType(site);
        }
        if (mode.equals("call") && assignable(declared[result], expected[result])) {
            if (!expected[result].equals("unit") && !DynFutures.compatible(declared[result], expected[result], caller, owner))
                return rejectResult(target, site, declared[result], expected[result]);
            if (expected[result].equals("unit") && actual.returnType() != unitClass()) {
                target = MethodHandles.filterReturnValue(target, discardToUnit(actual.returnType()));
            }
            if (actual.returnType() == long.class && site.returnType() == WideInteger.class) {
                target = MethodHandles.filterReturnValue(target, widen(declared[result]));
            }
            return target.asType(site);
        }
        if (mode.equals("call")) return rejectResult(target, site, declared[result], expected[result]);
        return null;
    }

    // Argument checks precede the body; an incompatible result follows it.
    // Create the exception on invocation so each call retains its own trace.
    private static MethodHandle rejectResult(MethodHandle target, MethodType site, String actual, String expected) {
        try {
            MethodHandle failure = MethodHandles.lookup().findStatic(DynScalars.class, "resultFailure",
                MethodType.methodType(Object.class, String.class));
            failure = MethodHandles.insertArguments(failure, 0,
                "dynamic result has incompatible shape: expected " + expected + ", got " + actual)
                .asType(MethodType.methodType(site.returnType()));
            if (target.type().returnType() != void.class)
                failure = MethodHandles.dropArguments(failure, 0, target.type().returnType());
            return MethodHandles.filterReturnValue(target, failure).asType(site);
        } catch (ReflectiveOperationException failure) { throw new ExceptionInInitializerError(failure); }
    }

    private static Object resultFailure(String message) { throw new IllegalStateException(message); }

    private static boolean validCarriers(String[] shape, MethodType type, boolean result) {
        if (shape.length != type.parameterCount() + 1) return false;
        for (int i = 0; i < type.parameterCount(); i++) {
            if (carrier(shape[i]) != type.parameterType(i)) return false;
        }
        return !result || carrier(shape[type.parameterCount()]) == type.returnType();
    }

    // The first scalar argument whose supplied type cannot widen to its
    // declared parameter, as a message, or null.
    static String argumentMismatch(String mode, MethodType site, String declaration, MethodType actual,
            java.util.function.IntFunction<String> names) {
        String[] expected = suppliedShape(mode, site), declared = declaredShape(declaration, actual);
        if (expected == null || declared == null || declared.length != expected.length) return null;
        for (int i = 0; i < site.parameterCount(); i++) {
            String from = expected[i], to = declared[i];
            if (carrier(from) == null || carrier(to) == null || from.equals("encoded") || to.equals("encoded")
                    || to.equals("unit") || from.startsWith("future:") || to.startsWith("future:")) continue;
            if (!assignable(from, to)) {
                String named = names.apply(i);
                return "Parameter type mismatch for " + (named == null ? "argument " + (i + 1) : "'" + named + "'")
                    + ": expected " + label(to) + ", got " + label(from);
            }
        }
        return null;
    }

    private static String label(String tag) {
        return tag.equals("str") ? "String" : tag.equals("unit") ? "void" : tag;
    }

    static String[] suppliedShape(String mode, MethodType type) {
        if (!mode.startsWith("$able$")) return physicalShape(type);
        String[] fields = mode.split("\\$", -1);
        return fields.length == type.parameterCount() + 4 ? Arrays.copyOfRange(fields, 3, fields.length) : null;
    }

    static String[] declaredShape(String metadata, MethodType type) {
        if (metadata == null) return physicalShape(type);
        int end = metadata.indexOf(")->");
        if (!metadata.startsWith("(") || end < 1) return null;
        String parameters = metadata.substring(1, end);
        String[] arguments = parameters.isEmpty() ? new String[0] : parameters.split(",", -1);
        String[] fields = Arrays.copyOf(arguments, arguments.length + 1);
        fields[fields.length - 1] = metadata.substring(end + 3);
        for (int i = 0; i < fields.length; i++) {
            fields[i] = switch (fields[i]) {
                case "Z" -> "bool";
                case "Ljava/lang/String;" -> "str";
                case "V" -> "void";
                case "Lable/prog/Unit;" -> "unit";
                default -> fields[i];
            };
        }
        return fields;
    }

    private static String[] physicalShape(MethodType type) {
        String[] result = new String[type.parameterCount() + 1];
        for (int i = 0; i < type.parameterCount(); i++) result[i] = tag(type.parameterType(i));
        result[type.parameterCount()] = tag(type.returnType());
        return result;
    }

    private static String tag(Class<?> type) {
        if (type == long.class) return "i64";
        if (type == String.class) return "str";
        if (type == FieldValue.class) return "encoded";
        if (type == boolean.class) return "bool";
        if (type == float.class) return "f32";
        if (type == double.class) return "f64";
        if (type == void.class) return "void";
        if (type.getName().equals("able.prog.Unit") && type == unitClass()) return "unit";
        return "unsupported";
    }

    private static Class<?> carrier(String type) {
        if (type.startsWith("future:")) return java.util.concurrent.FutureTask.class;
        if (width(type) == 128) return WideInteger.class;
        if (width(type) != 0 || type.equals("char")) return long.class;
        return switch (type) {
            case "str" -> String.class;
            case "encoded" -> FieldValue.class;
            case "bool" -> boolean.class;
            case "f32" -> float.class;
            case "f64" -> double.class;
            case "void" -> void.class;
            case "unit" -> unitClass();
            case "nil" -> Object.class;
            default -> null;
        };
    }

    // Mirrors integerWidening: every value of the source type must fit. Char
    // remains a distinct scalar; an individual small value never permits a cast.
    static boolean assignable(String from, String to) {
        if (from.equals(to)) return true;
        if (from.equals("f32") && to.equals("f64")) return true;
        if (to.equals("unit")) return carrier(from) != null;
        int source = width(from), destination = width(to);
        if (source == 0 || destination == 0) return false;
        return from.charAt(0) == to.charAt(0) ? source <= destination
            : from.charAt(0) == 'u' && source < destination;
    }

    private static int width(String type) {
        return switch (type) {
            case "i8", "u8" -> 8;
            case "i16", "u16" -> 16;
            case "i32", "u32" -> 32;
            case "i64", "u64" -> 64;
            case "i128", "u128" -> 128;
            default -> 0;
        };
    }

    // The compiler emits Unit; resolve its shared runtime identity only when
    // linking a unit lane. Stable calls use the bound singleton directly.
    private static final class UnitIdentity {
        static final Class<?> TYPE;
        static final Object VALUE;
        static {
            try {
                TYPE = Class.forName("able.prog.Unit", true, DynScalars.class.getClassLoader());
                VALUE = TYPE.getField("INSTANCE").get(null);
            } catch (ReflectiveOperationException exc) {
                throw new ExceptionInInitializerError(exc);
            }
        }
    }

    private static Class<?> unitClass() { return UnitIdentity.TYPE; }
    private static Object unitValue() { return UnitIdentity.VALUE; }

    private static MethodHandle discardToUnit(Class<?> consumed) {
        MethodHandle unit = MethodHandles.constant(unitClass(), unitValue());
        return consumed == void.class ? unit : MethodHandles.dropArguments(unit, 0, consumed);
    }

    static boolean isUnit(Class<?> type) {
        return type.getName().equals("able.prog.Unit") && type == unitClass();
    }

    // Bind the source signedness once; the hot conversion is the same two-word
    // primitive construction used by static integer widening.
    private static MethodHandle widen(String source) {
        try {
            MethodHandle method = MethodHandles.publicLookup().findStatic(WideInteger.class, "fromLong",
                MethodType.methodType(WideInteger.class, long.class, boolean.class));
            return MethodHandles.insertArguments(method, 1, source.charAt(0) == 'u');
        } catch (ReflectiveOperationException exc) {
            throw new ExceptionInInitializerError(exc);
        }
    }
}
