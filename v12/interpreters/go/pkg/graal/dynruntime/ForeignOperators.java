package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodType;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * Operators and Display of a struct whose implementations the running package does not
 * see: they come from the package that declares the struct (spec 13.5).
 */
public final class ForeignOperators {
    private ForeignOperators() {}
    private static final Map<String, String> METHODS = Map.ofEntries(
        Map.entry("+", "add"), Map.entry("-", "sub"), Map.entry("*", "mul"), Map.entry("/", "div"), Map.entry("%", "rem"),
        Map.entry(".&", "bit_and"), Map.entry(".|", "bit_or"), Map.entry(".^", "bit_xor"), Map.entry(".<<", "shl"),
        Map.entry(".>>", "shr"), Map.entry("neg", "neg"), Map.entry("not", "not"));
    private static final ClassValue<ConcurrentHashMap<String, MethodHandle>> CALLS = new ClassValue<>() {
        protected ConcurrentHashMap<String, MethodHandle> computeValue(Class<?> type) { return new ConcurrentHashMap<>(); }
    };

    /** The result of the operator on receiver, or null when its package has no implementation. */
    static FieldValue apply(String op, FieldValue receiver, FieldValue... rhs) {
        String name = METHODS.get(op);
        return name == null ? null : call(name, receiver, rhs);
    }

    /** 0 or 1 for a comparison's result, or 2 when the package has no implementation. */
    static int compare(String op, FieldValue receiver, FieldValue rhs) {
        if (op.equals("==") || op.equals("!=")) {
            FieldValue equal = call("eq", receiver, rhs);
            return equal == null ? 2 : equal.truthy() == op.equals("==") ? 1 : 0;
        }
        FieldValue order = call("cmp", receiver, rhs);
        if (order == null) order = call("partial_cmp", receiver, rhs);
        if (order == null) return 2;
        FieldValue held = order.valueView();
        if (held.kind == 6) return 0; // nil: they cannot be compared
        String name = NominalClasses.localName(held.value.getClass());
        return switch (op) {
            case "<" -> name.equals("Less"); case "<=" -> !name.equals("Greater");
            case ">" -> name.equals("Greater"); default -> !name.equals("Less");
        } ? 1 : 0;
    }

    /** The text its Display gives the receiver, or null when its package has none. */
    public static String text(FieldValue receiver) {
        FieldValue text = call("to_string", receiver);
        return text != null && text.valueView().value instanceof String string ? string : null;
    }

    private static FieldValue call(String name, FieldValue receiver, FieldValue... rhs) {
        if (!(receiver.value instanceof NominalFields)) return null;
        FieldValue method = DynReferences.implementationMethod(receiver, name, DynReferences.KERNEL);
        if (method == null) return null;
        Class<?> type = receiver.value.getClass();
        var calls = CALLS.get(type);
        MethodHandle call = calls.get(name);
        if (call == null) {
            Class<?>[] parameters = new Class<?>[rhs.length + 1];
            java.util.Arrays.fill(parameters, FieldValue.class);
            call = OpenCalls.site(type, MethodType.methodType(FieldValue.class, parameters));
            calls.put(name, call);
        }
        try {
            return rhs.length == 0 ? (FieldValue)call.invokeExact(method) : (FieldValue)call.invokeExact(method, rhs[0]);
        } catch (Throwable raised) {
            throw ForeignOperators.<RuntimeException>unchecked(raised);
        }
    }

    @SuppressWarnings("unchecked")
    private static <T extends Throwable> T unchecked(Throwable raised) throws T { throw (T)raised; }
}
