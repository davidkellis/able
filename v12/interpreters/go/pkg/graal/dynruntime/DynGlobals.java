package able.prog;

import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodHandle;
import java.lang.invoke.MutableCallSite;
import java.util.HashMap;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/** Namespace-owned native locations. Registry work happens only during linking. */
public final class DynGlobals {
    private DynGlobals() {}
    public abstract static class Slot {
        public final String name;
        final String contract;
        public boolean defined;
        Slot(String name, String contract) { this.name = name; this.contract = contract; }
    }
    public static final class LongSlot extends Slot {
        public long value;
        LongSlot(String name, String contract) { super(name, contract); }
        private boolean generic;
        private final MutableCallSite reads = new MutableCallSite(MethodHandles.constant(long.class, 0L));
        private final MethodHandle reader = reads.dynamicInvoker();
        private long current() {return value;}
        private static final MethodHandle current;
        static {
            try {current = MethodHandles.lookup().findVirtual(LongSlot.class,"current",java.lang.invoke.MethodType.methodType(long.class));}
            catch (ReflectiveOperationException failure) {throw new ExceptionInInitializerError(failure);}
        }
    }
    public static final class FloatSlot extends Slot {
        public float value;
        FloatSlot(String name, String contract) { super(name, contract); }
        private boolean generic;
        private final MutableCallSite reads = new MutableCallSite(MethodHandles.constant(float.class, 0.0f));
        private final MethodHandle reader = reads.dynamicInvoker();
        private float current() {return value;}
        private static final MethodHandle current;
        static {
            try {current = MethodHandles.lookup().findVirtual(FloatSlot.class,"current",java.lang.invoke.MethodType.methodType(float.class));}
            catch (ReflectiveOperationException failure) {throw new ExceptionInInitializerError(failure);}
        }
    }
    public static final class DoubleSlot extends Slot {
        public double value;
        DoubleSlot(String name, String contract) { super(name, contract); }
        private boolean generic;
        private final MutableCallSite reads = new MutableCallSite(MethodHandles.constant(double.class, 0.0d));
        private final MethodHandle reader = reads.dynamicInvoker();
        private double current() {return value;}
        private static final MethodHandle current;
        static {
            try {current = MethodHandles.lookup().findVirtual(DoubleSlot.class,"current",java.lang.invoke.MethodType.methodType(double.class));}
            catch (ReflectiveOperationException failure) {throw new ExceptionInInitializerError(failure);}
        }
    }
    public static final class BoolSlot extends Slot {
        public boolean value;
        BoolSlot(String name, String contract) { super(name, contract); }
        private boolean generic;
        private final MutableCallSite reads = new MutableCallSite(MethodHandles.constant(boolean.class, false));
        private final MethodHandle reader = reads.dynamicInvoker();
        private boolean current() {return value;}
        private static final MethodHandle current;
        static {
            try {current = MethodHandles.lookup().findVirtual(BoolSlot.class,"current",java.lang.invoke.MethodType.methodType(boolean.class));}
            catch (ReflectiveOperationException failure) {throw new ExceptionInInitializerError(failure);}
        }
    }
    public static final class RefSlot extends Slot {
        public Object value;
        // The initial reference is a JIT constant until the first rebinding.
        // After that transition, reads and writes use the ordinary native field.
        private boolean generic;
        private final MutableCallSite reads = new MutableCallSite(MethodHandles.constant(Object.class, null));
        private final MethodHandle reader = reads.dynamicInvoker();
        RefSlot(String name, String contract) { super(name, contract); }
        private Object current() { return value; }
        private static final MethodHandle current;
        static {
            try { current = MethodHandles.lookup().findVirtual(RefSlot.class, "current", java.lang.invoke.MethodType.methodType(Object.class)); }
            catch (ReflectiveOperationException exc) { throw new ExceptionInInitializerError(exc); }
        }
    }
    public static Object read(RefSlot slot) throws Throwable { return (Object)slot.reader.invokeExact(); }
    // Able reference stores must pass here so optimized readers observe rebinding.
    // The language requires data-race-free access; no synchronization is added to
    // ordinary field mutations through the referenced object.
    public static void write(RefSlot slot, Object value) {
        slot.value = value;
        if (slot.generic) return;
        if (slot.defined) {
            slot.generic = true;
            slot.reads.setTarget(RefSlot.current.bindTo(slot));
        } else slot.reads.setTarget(MethodHandles.constant(Object.class, value));
        MutableCallSite.syncAll(new MutableCallSite[]{slot.reads});
    }
    public static long read(LongSlot slot) throws Throwable {return (long)slot.reader.invokeExact();}
    public static void write(LongSlot slot, long value) {
        slot.value=value;
        if(slot.generic)return;
        if(slot.defined) {slot.generic=true;slot.reads.setTarget(LongSlot.current.bindTo(slot));}
        else slot.reads.setTarget(MethodHandles.constant(long.class,value));
        MutableCallSite.syncAll(new MutableCallSite[]{slot.reads});
    }
    public static float read(FloatSlot slot) throws Throwable {return (float)slot.reader.invokeExact();}
    public static void write(FloatSlot slot, float value) {
        slot.value=value;
        if(slot.generic)return;
        if(slot.defined) {slot.generic=true;slot.reads.setTarget(FloatSlot.current.bindTo(slot));}
        else slot.reads.setTarget(MethodHandles.constant(float.class,value));
        MutableCallSite.syncAll(new MutableCallSite[]{slot.reads});
    }
    public static double read(DoubleSlot slot) throws Throwable {return (double)slot.reader.invokeExact();}
    public static void write(DoubleSlot slot, double value) {
        slot.value=value;
        if(slot.generic)return;
        if(slot.defined) {slot.generic=true;slot.reads.setTarget(DoubleSlot.current.bindTo(slot));}
        else slot.reads.setTarget(MethodHandles.constant(double.class,value));
        MutableCallSite.syncAll(new MutableCallSite[]{slot.reads});
    }
    public static boolean read(BoolSlot slot) throws Throwable {return (boolean)slot.reader.invokeExact();}
    public static void write(BoolSlot slot, boolean value) {
        slot.value=value;
        if(slot.generic)return;
        if(slot.defined) {slot.generic=true;slot.reads.setTarget(BoolSlot.current.bindTo(slot));}
        else slot.reads.setTarget(MethodHandles.constant(boolean.class,value));
        MutableCallSite.syncAll(new MutableCallSite[]{slot.reads});
    }
    static final Map<String, Slot> slots = new ConcurrentHashMap<>();
    private static final ThreadLocal<Transaction> transactions = new ThreadLocal<>();

    public static Slot slot(String key, String contract, String carrier, String name, Class<?> representation) {
        Transaction transaction = transactions.get();
        Map<String, Slot> slots = transaction == null ? DynGlobals.slots : transaction.slots;
        Slot value = slots.get(key);
        if (value == null && transaction != null) value = transaction.pending.get(key);
        if (value == null) {
            value = switch (carrier) {
                case "J" -> new LongSlot(name, contract);
                case "F" -> new FloatSlot(name, contract);
                case "D" -> new DoubleSlot(name, contract);
                case "Z" -> new BoolSlot(name, contract);
                case "Ljava/lang/Object;" -> new RefSlot(name, contract);
                default -> throw new IllegalStateException("invalid dynamic global carrier");
            };
            if (transaction != null) transaction.pending.put(key, value);
            else {
                Slot prior = slots.putIfAbsent(key, value);
                if (prior != null) value = prior;
            }
        }
        if (!value.contract.equals(contract)) throw new IllegalStateException("dynamic global type changed: " + name);
        if (value.defined && value instanceof RefSlot reference && reference.value != null
                && !representation.isInstance(reference.value))
            throw new IllegalStateException("retained global representation cannot be shared: " + name);
        return value;
    }

    static Transaction begin(DynSpace space) { return new Transaction(space.slots); }
    public static final class Transaction implements AutoCloseable {
        private final Transaction previous = transactions.get();
        private final Map<String, Slot> pending = new HashMap<>();
        private final Map<String, Slot> slots;
        private Transaction(Map<String, Slot> slots) { this.slots = slots; transactions.set(this); }
        public void commit() {
            synchronized (slots) {
                for (var entry : pending.entrySet()) {
                    Slot prior = slots.get(entry.getKey());
                    if (prior != null && prior != entry.getValue())
                        throw new IllegalStateException("concurrent dynamic global publication");
                }
                slots.putAll(pending);
            }
        }
        public void close() { transactions.set(previous); }
    }
    static void release(Map<String, Slot> slots, Set<String> previous, Set<String> current) {
        for (String key : previous) if (!current.contains(key)) slots.remove(key);
    }
}
