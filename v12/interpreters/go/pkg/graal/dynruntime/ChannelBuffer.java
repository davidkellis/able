package able.prog;

/**
 * Payload slots of a buffered channel; BufferedChannel owns the positions and
 * the synchronization. A sender writes a free slot before it publishes the new
 * count, and a receiver clears a slot before it publishes that the slot is free,
 * so the two never touch one slot at the same time. `resize` runs with both
 * sides excluded.
 */
abstract class ChannelBuffer {
    /** Slots now allocated: storage starts small and grows up to the capacity. */
    int length;

    ChannelBuffer(int capacity) { length = Math.min(capacity, 16); }

    abstract void put(int slot, Object value);
    abstract Object take(int slot);
    /** Moves the `size` values from slot `head` on to the start of `next` slots. */
    abstract void resize(int head, int size, int next);

    final void copyRing(Object source, Object target, int head, int size) {
        int first = Math.min(size, length - head);
        System.arraycopy(source, head, target, 0, first);
        System.arraycopy(source, 0, target, first, size - first);
    }

    static ChannelBuffer create(int capacity, boolean integers) {
        return integers ? new Longs(capacity) : new Refs(capacity);
    }

    static final class Refs extends ChannelBuffer {
        private Object[] values;
        Refs(int capacity) {
            super(capacity);
            values = new Object[length];
        }
        void put(int slot, Object value) { values[slot] = value; }
        Object take(int slot) {
            Object value = values[slot];
            values[slot] = null;
            return value;
        }
        void resize(int head, int size, int next) {
            Object[] grown = new Object[next];
            copyRing(values, grown, head, size);
            values = grown;
            length = next;
        }
    }

    // Profile the first closed primitive shape, retaining general semantic
    // values in the same FIFO when widths, types or captured proofs differ.
    // Only senders create the shape, before publishing the first slot using it.
    static final class Fields extends ChannelBuffer {
        private Object[] values;
        private long[] numbers;
        private boolean[] truths;
        private Scalar scalar;

        Fields(int capacity) {
            super(capacity);
            values = new Object[length];
        }
        void put(int slot, Object value) {
            FieldValue leaf = (FieldValue) value;
            if (scalar == null && Scalar.eligible(leaf)) {
                numbers = new long[length];
                truths = new boolean[length];
                scalar = new Scalar(leaf);
            }
            if (scalar != null && scalar.accepts(leaf)) {
                numbers[slot] = scalar.bits(leaf.value);
                truths[slot] = leaf.truth;
                values[slot] = null;
            } else {
                values[slot] = leaf;
            }
        }
        Object take(int slot) {
            FieldValue result = (FieldValue) values[slot];
            if (result == null) return scalar.value(numbers[slot], truths[slot]);
            values[slot] = null;
            return result;
        }
        void resize(int head, int size, int next) {
            Object[] grown = new Object[next];
            copyRing(values, grown, head, size);
            if (scalar != null) {
                long[] numeric = new long[next];
                boolean[] truth = new boolean[next];
                copyRing(numbers, numeric, head, size);
                copyRing(truths, truth, head, size);
                numbers = numeric;
                truths = truth;
            }
            values = grown;
            length = next;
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
    static final class Longs extends ChannelBuffer {
        private long[] values;
        Longs(int capacity) {
            super(capacity);
            values = new long[length];
        }
        void put(int slot, Object value) { values[slot] = (Long) value; }
        Object take(int slot) { return Long.valueOf(values[slot]); }
        void resize(int head, int size, int next) {
            long[] grown = new long[next];
            copyRing(values, grown, head, size);
            values = grown;
            length = next;
        }
    }
}
