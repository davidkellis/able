package able.prog;

/**
 * Spec 14.1.5: {@code same(a, b)} is identity. Objects compare by reference;
 * numbers, bool, char, nil, void and String have no identity and compare by
 * value, floats by bit pattern. It never calls Able code.
 */
public final class Identity {
    private Identity() {}

    /** The object that an Error is, or the value that it views. */
    public static Object held(Object error) {
        return error instanceof InterfaceView view ? view.$payload() : error;
    }

    /** Whether an Error views a value of the type with that identity. */
    public static boolean holds(Object error, String identity) {
        return error instanceof InterfaceView view && view.$typeIdentity().equals(identity);
    }

    /** The Error that a view of an interface built on Error has. */
    public static Object errorOf(Object view) {
        return view instanceof java.util.function.Supplier<?> value ? value.get() : ((InterfaceView) view).$payload();
    }

    public static boolean same(Object left, Object right) {
        left = unwrap(left);
        right = unwrap(right);
        if (left == right) {
            return true;
        }
        if (left == null || right == null) {
            return false;
        }
        if (left instanceof Double l && right instanceof Double r) {
            return Double.doubleToRawLongBits(l) == Double.doubleToRawLongBits(r);
        }
        if (left instanceof Float l && right instanceof Float r) {
            return Float.floatToRawIntBits(l) == Float.floatToRawIntBits(r);
        }
        if (left instanceof Double || left instanceof Float || right instanceof Double || right instanceof Float) {
            return false;
        }
        if (left instanceof Number || left instanceof String || left instanceof Boolean || left instanceof Character) {
            return left.equals(right);
        }
        // A singleton struct has exactly one value; Graal may allocate it more
        // than once, so two instances of one fieldless class are the same.
        return left.getClass() == right.getClass() && SINGLETON.get(left.getClass());
    }

    private static final ClassValue<Boolean> SINGLETON = new ClassValue<>() {
        @Override
        protected Boolean computeValue(Class<?> type) {
            if (!type.getName().startsWith("able.")) {
                return false;
            }
            if (NativeImage.IMAGE) return Fieldless.NAMES.contains(type.getName());
            for (java.lang.reflect.Field field : type.getDeclaredFields()) {
                if (!java.lang.reflect.Modifier.isStatic(field.getModifiers())) {
                    return false;
                }
            }
            return true;
        }
    };

    // A native executable keeps no lists of fields to ask for; the compiler
    // names the classes that have none.
    private static final class Fieldless {
        static final java.util.Set<String> NAMES = names();

        private static java.util.Set<String> names() {
            try (var input = Identity.class.getResourceAsStream("/META-INF/native-able-fieldless")) {
                return java.util.Set.of(new String(input.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8).split("\n"));
            } catch (java.io.IOException failure) {
                throw new IllegalStateException(failure);
            }
        }
    }

    private static Object unwrap(Object value) {
        // Each upcast or optional wraps the object anew; the held value counts.
        while (true) {
            if (value instanceof FieldValue field) {
                value = field.value;
            } else if (value instanceof InterfaceView view) {
                value = view.$payload();
            } else if (value instanceof UnionView union) {
                value = union.$held();
            } else if (value instanceof Outcome outcome) {
                value = outcome.ok ? outcome.value : outcome.error;
            } else {
                return value;
            }
        }
    }
}
