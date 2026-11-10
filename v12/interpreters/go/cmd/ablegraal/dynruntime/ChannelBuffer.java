package able.prog;

import java.util.ArrayDeque;

/** Payload storage only; all access is protected by the channel state lock. */
interface ChannelBuffer {
    int size();
    boolean isEmpty();
    void add(Object value);
    Object remove();

    static ChannelBuffer create(int capacity, boolean integers) {
        return integers ? new Longs(capacity) : new Refs(capacity);
    }

    final class Refs implements ChannelBuffer {
        private static final Object nilPayload = new Object();
        private final ArrayDeque<Object> values;
        Refs(int capacity) { values = new ArrayDeque<>(Math.min(capacity, 16)); }
        public int size() { return values.size(); }
        public boolean isEmpty() { return values.isEmpty(); }
        public void add(Object value) { values.addLast(value == null ? nilPayload : value); }
        public Object remove() {
            Object value = values.removeFirst();
            return value == nilPayload ? null : value;
        }
    }

    // Profile the first closed primitive shape, retaining general semantic
    // values in the same FIFO when widths, types or captured proofs differ.
    // All state is accessed under Chan.lock; no payload ownership is copied.
    final class Fields implements ChannelBuffer {
        private final int limit;
        private Object[] values;
        private long[] numbers;
        private boolean[] truths;
        private Scalar scalar;
        private int head, size;

        Fields(int capacity) {
            limit = capacity;
            values = new Object[Math.min(capacity, 16)];
        }
        public int size() { return size; }
        public boolean isEmpty() { return size == 0; }
        public void add(Object value) {
            FieldValue leaf = (FieldValue) value;
            if (size == values.length) grow();
            if (scalar == null && Scalar.eligible(leaf)) {
                scalar = new Scalar(leaf);
                numbers = new long[values.length];
                truths = new boolean[values.length];
            }
            int remainder = values.length - head;
            int tail = size < remainder ? head + size : size - remainder;
            if (scalar != null && scalar.accepts(leaf)) {
                numbers[tail] = scalar.bits(leaf.value);
                truths[tail] = leaf.truth;
                values[tail] = null;
            } else {
                values[tail] = leaf;
            }
            size++;
        }
        public Object remove() {
            FieldValue result = (FieldValue) values[head];
            if (result == null) result = scalar.value(numbers[head], truths[head]);
            values[head] = null;
            if (++head == values.length) head = 0;
            size--;
            return result;
        }
        private void copyRing(Object source, Object target) {
            int first = Math.min(size, values.length - head);
            System.arraycopy(source, head, target, 0, first);
            System.arraycopy(source, 0, target, first, size - first);
        }
        private void grow() {
            int capacity = (int) Math.min(limit, 2L * values.length);
            if (capacity <= values.length) throw new IllegalStateException("channel buffer is full");
            Object[] next = new Object[capacity];
            copyRing(values, next);
            if (numbers != null) {
                long[] numeric = new long[capacity];
                boolean[] truth = new boolean[capacity];
                copyRing(numbers, numeric);
                copyRing(truths, truth);
                numbers = numeric;
                truths = truth;
            }
            values = next;
            head = 0;
        }

        private static final class Scalar {
            final String identity;
            final int kind;
            final boolean unsigned;
            final NominalFields owner;
            final boolean valueText;
            Scalar(FieldValue leaf) {
                identity = leaf.identity;
                kind = leaf.kind;
                unsigned = leaf.unsigned;
                owner = leaf.transportOwner();
                valueText = leaf.scalarTextUsesValue();
            }
            static boolean eligible(FieldValue leaf) {
                return (leaf.kind >= 1 && leaf.kind <= 4 || leaf.kind == 8) && leaf.plainScalarText();
            }
            boolean accepts(FieldValue leaf) {
                return leaf.kind == kind && leaf.unsigned == unsigned && identity.equals(leaf.identity)
                    && leaf.transportOwner() == owner && leaf.plainScalarText()
                    && leaf.scalarTextUsesValue() == valueText;
            }
            long bits(Object value) {
                return switch (kind) {
                    case 1, 8 -> (Long) value;
                    case 2 -> Float.floatToRawIntBits((Float) value);
                    case 3 -> Double.doubleToRawLongBits((Double) value);
                    case 4 -> (Boolean) value ? 1 : 0;
                    default -> throw new AssertionError("invalid primitive channel shape");
                };
            }
            FieldValue value(long bits, boolean truth) {
                Object value = switch (kind) {
                    case 1, 8 -> Long.valueOf(bits);
                    case 2 -> Float.valueOf(Float.intBitsToFloat((int) bits));
                    case 3 -> Double.valueOf(Double.longBitsToDouble(bits));
                    case 4 -> Boolean.valueOf(bits != 0);
                    default -> throw new AssertionError("invalid primitive channel shape");
                };
                return new FieldValue(value, identity, kind, unsigned, truth, owner, valueText ? value : null);
            }
        }
    }

    // All <=64-bit integer and char primitives share the JVM long carrier.
    // Nominal values and optional/result payloads retain ordinary reference
    // storage. Boxes at the method boundary can disappear after JIT inlining.
    final class Longs implements ChannelBuffer {
        private final int limit;
        private long[] values;
        private int head, size;
        Longs(int capacity) {
            limit = capacity;
            values = new long[Math.min(capacity, 16)];
        }
        public int size() { return size; }
        public boolean isEmpty() { return size == 0; }
        public void add(Object value) {
            long primitive = (Long) value;
            if (size == values.length) grow();
            int remainder = values.length - head;
            int tail = size < remainder ? head + size : size - remainder;
            values[tail] = primitive;
            size++;
        }
        public Object remove() {
            long value = values[head];
            if (++head == values.length) head = 0;
            size--;
            return Long.valueOf(value);
        }
        private void grow() {
            int capacity = (int) Math.min(limit, 2L * values.length);
            if (capacity <= values.length) throw new IllegalStateException("channel buffer is full");
            long[] next = new long[capacity];
            int first = Math.min(size, values.length - head);
            System.arraycopy(values, head, next, 0, first);
            System.arraycopy(values, 0, next, first, size - first);
            values = next;
            head = 0;
        }
    }
}
