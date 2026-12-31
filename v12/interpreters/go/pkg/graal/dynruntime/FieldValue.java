package able.prog;

import java.math.BigInteger;

/** A snapshot crossing an open field boundary, with its semantic leaf type. */
public final class FieldValue {
    public final Object value;
    public final String identity;
    public final int kind;
    public final boolean unsigned;
    public final boolean truth;
    private final NominalFields owner;
    private final Object formatter;
    public interface TextView { String text(Object value); }
    public enum FunctionText implements TextView {
        VALUE; public String text(Object value) { return "<function>"; }
    }
    public interface ValueView {
        FieldValue observe(Object value);
        default boolean observes() { return true; }
        default boolean hasMember(String name) { return false; }
        default FieldValue field(FieldValue receiver, String name) { return null; }
        default FieldValue assignField(FieldValue receiver, String name, FieldValue value) { return null; }
        default FieldValue member(FieldValue receiver, String name) { return null; }
        default FieldValue fallbackMember(FieldValue receiver, String name) { return null; }
        default java.lang.invoke.MethodHandle callTarget(int arity) { return null; }
        default java.lang.invoke.MethodHandle prepareTarget(int arity) { return null; }
        default FieldValue get(FieldValue receiver, FieldValue key) {
            throw new KernelFailure("IndexError", "indexing requires an applicable Index implementation");
        }
        default FieldValue set(FieldValue receiver, FieldValue key, FieldValue value) {
            throw new KernelFailure("IndexError", "indexed mutation requires an applicable IndexMut implementation");
        }
        default FieldValue binary(String op, FieldValue receiver, FieldValue rhs) { return null; }
        default FieldValue unary(String op, FieldValue receiver) { return null; }
        default int compare(String op, FieldValue receiver, FieldValue rhs) { return 2; }
        // Iteration of a `for` loop: an Array offers count and element, a range
        // its parts (start, end, inclusive, step) and element, an Iterator next and
        // close, and any other Iterable the iterator it makes.
        default long count(FieldValue receiver) { return -1; }
        default long[] rangeBounds(FieldValue receiver) { return null; }
        default FieldValue element(FieldValue receiver, long index) { return null; }
        default boolean iterates() { return false; }
        default FieldValue iterator(FieldValue receiver) { return null; }
        default FieldValue next(FieldValue receiver) { return null; }
        default FieldValue close(FieldValue receiver) { return null; }
        default IndexRanges longArray(FieldValue receiver) { return null; }
    }
    /** Marker for generated capability views whose observes() is always false. */
    public interface NonObservingView extends ValueView {}
    private final boolean nonObserving;
    private final ValueView view;
    private final boolean outcome;
    private final Class<?> typeOwner;
    // The Error of an indexed write that failed; a stored Error is none.
    private final boolean failedWrite;

    NominalFields transportOwner() { return owner; }
    Class<?> typeOwner() { return typeOwner; }
    boolean plainScalarText() { return formatter == null || formatter == value; }
    boolean scalarTextUsesValue() { return formatter == value; }

    public Object capturedView() { return formatter instanceof TextView ? value : formatter; }

    public FieldValue(Object value, String identity, int kind, boolean unsigned,
                      boolean truth, NominalFields owner, Object formatter) {
        this(value, identity, kind, unsigned, truth, owner, formatter, null, false, null);
    }

    public FieldValue(Object value, String identity, int kind, boolean unsigned,
                      boolean truth, NominalFields owner, Object formatter, Class<?> typeOwner) {
        this(value, identity, kind, unsigned, truth, owner, formatter, null, false, typeOwner);
    }

    private FieldValue(Object value, String identity, int kind, boolean unsigned,
                      boolean truth, NominalFields owner, Object formatter, ValueView view, boolean outcome, Class<?> typeOwner) {
        this(value, identity, kind, unsigned, truth, owner, formatter, view, outcome, typeOwner, false);
    }

    private FieldValue(Object value, String identity, int kind, boolean unsigned, boolean truth, NominalFields owner,
                      Object formatter, ValueView view, boolean outcome, Class<?> typeOwner, boolean failedWrite) {
        this.value = value;
        this.identity = identity;
        this.kind = kind;
        this.unsigned = unsigned;
        this.truth = truth;
        this.owner = owner;
        this.formatter = formatter;
        this.view = view;
        this.nonObserving = view instanceof NonObservingView;
        this.outcome = outcome;
        this.typeOwner = typeOwner;
        this.failedWrite = failedWrite;
    }

    public FieldValue withValueView(ValueView view) {
        return new FieldValue(value, identity, kind, unsigned, truth, owner, formatter, view, outcome, typeOwner);
    }

    // A nominal class names its field views by key instead of linking them: a
    // view calls its Program, and a class that links one cannot be shared with
    // a dynamic package. The view resolves in the class's own loader, once.
    private static final ClassValue<java.util.concurrent.ConcurrentHashMap<String, ValueView>> namedViews =
        new ClassValue<>() {
            protected java.util.concurrent.ConcurrentHashMap<String, ValueView> computeValue(Class<?> owner) {
                return new java.util.concurrent.ConcurrentHashMap<>();
            }
        };

    private static final ValueView NO_VIEW = value -> { throw new AssertionError("no field view"); };

    public FieldValue withNamedView(String name) {
        ValueView named = namedViews.get(typeOwner).computeIfAbsent(name, key -> {
            String view = SemanticTextLinker.nominalView(typeOwner, key);
            if (view == null) return NO_VIEW; // The type has no capabilities in that program.
            try {
                return (ValueView) Class.forName(view, true, typeOwner.getClassLoader()).getField("INSTANCE").get(null);
            } catch (ReflectiveOperationException broken) {
                throw new IllegalStateException("missing field view " + view, broken);
            }
        });
        return named == NO_VIEW ? this : withValueView(named);
    }

    public boolean writeFailed() { return failedWrite; }
    public FieldValue asFailedWrite() {
        return new FieldValue(value, identity, kind, unsigned, truth, owner, formatter, view, outcome, typeOwner, true);
    }

    public FieldValue asOutcome() {
        return outcome && !failedWrite ? this : new FieldValue(value, identity, kind, unsigned, truth, owner, formatter, view, true, typeOwner);
    }

    public FieldValue outcomeValue() {
        FieldValue result = this;
        while (!result.outcome && !result.nonObserving && result.view != null && result.view.observes())
            result = result.view.observe(result.value);
        return result.outcome
            ? new FieldValue(result.value, result.identity, result.kind, result.unsigned, result.truth,
                             result.owner, result.formatter, result.view, false, result.typeOwner)
            : result;
    }

    ValueView operations() { return view; }
    boolean carriesOutcome() { return outcome; }
    public FieldValue valueView() {
        FieldValue result = this;
        while (!result.nonObserving && result.view != null && result.view.observes()) result = result.view.observe(result.value);
        return result;
    }
    boolean observing() { return !nonObserving && view != null && view.observes(); }
    // A required type first gets a chance to accept the raw handle. Observe
    // one layer on a miss so a nested Future can still match the next retry.
    public FieldValue observedLayer() {
        return !nonObserving && view != null && view.observes() ? view.observe(value) : null;
    }
    public boolean truthy() { return valueView().truth; }

    public FieldValue memberReceiver(String name) {
        return view != null && view.hasMember(name) ? this : valueView();
    }

    public FieldValue index(FieldValue key) {
        FieldValue receiver = valueView();
        if (receiver.view == null)
            throw new KernelFailure("IndexError", "indexing requires an applicable Index implementation");
        return receiver.view.get(receiver, key);
    }

    public static FieldValue assign(FieldValue value, FieldValue raw, FieldValue key) {
        FieldValue receiver = raw.valueView();
        if (receiver.view == null)
            throw new KernelFailure("IndexError", "indexed mutation requires an applicable IndexMut implementation");
        return receiver.view.set(receiver, key, value);
    }

    public static FieldValue binary(FieldValue raw, FieldValue rhs, String op) {
        FieldValue receiver = raw.valueView();
        FieldValue result = receiver.view == null ? null : receiver.view.binary(op, receiver, rhs);
        return result == null ? ForeignOperators.apply(op, receiver, rhs) : result;
    }

    public static FieldValue unary(FieldValue raw, String op) {
        FieldValue receiver = raw.valueView();
        FieldValue result = receiver.view == null ? null : receiver.view.unary(op, receiver);
        return result == null ? ForeignOperators.apply(op, receiver) : result;
    }

    public static int compare(FieldValue raw, FieldValue rhs, String op) {
        FieldValue receiver = raw.valueView();
        int result = receiver.view == null ? 2 : receiver.view.compare(op, receiver, rhs);
        return result == 2 ? ForeignOperators.compare(op, receiver, rhs) : result;
    }

    /** The number of elements of an Array, or -1. */
    long arrayLength() { return view == null ? -1 : view.count(this); }
    FieldValue arrayElement(long index) { return view.element(this, index); }

    public String text() {
        if (value instanceof java.util.concurrent.FutureTask<?>) return "[future]";
        if (formatter instanceof FieldText text) return text.$fieldText();
        if (formatter instanceof TextView text) return text.text(value);
        return switch (kind) {
            case 1 -> unsigned ? Long.toUnsignedString((Long)value) : Long.toString((Long)value);
            case 2 -> Numerics.format((Float)value);
            case 3 -> Numerics.format((Double)value);
            case 4 -> Boolean.toString((Boolean)value);
            case 5 -> (String)value;
            case 6 -> "nil";
            case 7 -> "void";
            case 8 -> Character.toString(((Long)value).intValue());
            case 9 -> WideInteger.format((WideInteger)value, unsigned);
            case 10 -> ((HostHandles.Handle)value).toString();
            default -> owner.$fieldText(value);
        };
    }

    public boolean integerEquals(String literal) {
        if (kind != 1 && kind != 9) return false;
        String number = kind == 9 ? WideInteger.format((WideInteger)value, unsigned)
            : unsigned ? Long.toUnsignedString((Long)value) : Long.toString((Long)value);
        return new BigInteger(number).equals(new BigInteger(literal));
    }

    /** An integer literal without a suffix takes a float's type, as in {@code value == 3}. */
    public boolean numberEquals(String literal) {
        if (kind == 2) return (Float)value == Float.parseFloat(literal);
        if (kind == 3) return (Double)value == Double.parseDouble(literal);
        return integerEquals(literal);
    }

    /** What the call `value.message()` or `value.cause()` calls: a field of that name
     *  that is not callable does not hide the method of an error. */
    public FieldValue errorMethod(String name, boolean safe, String messageType, String causeType,
            String errorType, String nilType, String stringType) {
        FieldValue called = OpenCalls.calledField(this,name), receiver = valueView();
        if (called == null && receiver.value instanceof Error)
            called = ErrorMembers.method(receiver,name,messageType,causeType,errorType,nilType,stringType);
        return called == null ? field(name,safe) : safe ? called.asOutcome() : called;
    }

    public FieldValue field(String name, boolean safe) {
        if (view != null && view.hasMember(name)) {
            FieldValue method = view.member(this, name);
            return safe ? method.asOutcome() : method;
        }
        FieldValue receiver = valueView();
        if (safe && receiver.kind == 6) {
            // Fresh nil snapshots keep the joined field result virtualizable.
            return new FieldValue(null, receiver.identity, receiver.kind, receiver.unsigned,
                                  receiver.truth, receiver.owner, receiver.formatter, receiver.typeOwner);
        }
        FieldValue projected = receiver.view == null ? null : receiver.view.field(receiver, name);
        if (projected != null) return safe ? projected.asOutcome() : projected;
        if (!(receiver.value instanceof NominalFields fields)) {
            // Native kernel capabilities are fallback members, not stored fields.
            // Keeping them out of storedField preserves the visible UFCS pool.
            FieldValue member = receiver.view == null ? null : receiver.view.fallbackMember(receiver, name);
            if (member != null) return safe ? member.asOutcome() : member;
            throw new KernelFailure("FieldError", "field access requires a struct");
        }
        FieldValue result = fields.$field(name);
        if (result == null) result = DynReferences.declaredMethod(receiver, name);
        if (result == null) result = DynReferences.implementationMethod(receiver, name, DynReferences.KERNEL);
        if (result == null) throw Dyn.missingField(receiver.value, name);
        return safe ? result.asOutcome() : result;
    }

    public static FieldValue assignField(FieldValue value, FieldValue raw, String name) {
        FieldValue receiver = raw.valueView();
        FieldValue assigned = receiver.view == null ? null : receiver.view.assignField(receiver, name, value);
        if (assigned != null) return assigned;
        if (!(receiver.value instanceof NominalFields fields))
            throw new KernelFailure("FieldError", "field assignment requires a struct");
        assigned = fields.$assignField(name, value);
        if (assigned == null)
            throw new KernelFailure("FieldError", "missing field '" + name + "'");
        return assigned;
    }

    // A known UFCS contract can accept the raw receiver (including a Future
    // handle). Probe its stored fields without forcing another interpretation.
    public FieldValue dataField(String name) {
        FieldValue projected = view == null ? null : view.field(this, name);
        if (projected != null) return projected;
        return value instanceof NominalFields fields ? fields.$field(name) : null;
    }

    public FieldValue storedField(String name) {
        if (view != null && view.hasMember(name)) return view.member(this, name);
        return dataField(name);
    }
}
