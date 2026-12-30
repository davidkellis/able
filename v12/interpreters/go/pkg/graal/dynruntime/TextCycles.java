package able.prog;

import java.util.IdentityHashMap;

/** The values whose default text the current thread is building (spec 6.12.0). */
public final class TextCycles {
    private static final ThreadLocal<IdentityHashMap<Object, Boolean>> open = new ThreadLocal<>();

    private TextCycles() {}

    /** False when the text of {@code value} is being built already. */
    public static boolean enter(Object value) {
        IdentityHashMap<Object, Boolean> values = open.get();
        if (values == null) open.set(values = new IdentityHashMap<>());
        return values.put(value, Boolean.TRUE) == null;
    }

    public static void leave(Object value) {
        IdentityHashMap<Object, Boolean> values = open.get();
        values.remove(value);
        if (values.isEmpty()) open.remove();
    }
}
