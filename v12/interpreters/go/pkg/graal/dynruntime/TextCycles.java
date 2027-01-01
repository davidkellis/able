package able.prog;

import java.util.IdentityHashMap;

/**
 * The values whose default text the current thread is building (spec 6.12.0).
 * A value inside its own text is written as its number, {@code #1}. Which
 * values need one is known only when the whole text is built, so a text with a
 * circle is built a second time, with the numbers.
 */
public final class TextCycles {
    private static final ThreadLocal<TextCycles> current = new ThreadLocal<>();

    private final IdentityHashMap<Object, Boolean> open = new IdentityHashMap<>();
    private IdentityHashMap<Object, Integer> numbers; // the values found inside themselves; 0 is not printed yet
    private boolean numbering;
    private int last;

    private TextCycles() {}

    /** What stands for a value inside its own text; null when its text is to be built. */
    public static String enter(Object value) {
        TextCycles text = current.get();
        if (text == null) current.set(text = new TextCycles());
        if (text.open.put(value, Boolean.TRUE) != null) {
            if (text.numbers == null) text.numbers = new IdentityHashMap<>();
            if (text.numbering) return "#" + text.number(value);
            text.numbers.put(value, 0);
            return "#"; // this text is built again
        }
        if (text.numbering && text.numbers.containsKey(value)) text.number(value);
        return null;
    }

    /** The finished text, a number added at {@code at} if it has one; null when it is to be built again. */
    public static String leave(String built, Object value, int at) {
        TextCycles text = current.get();
        text.open.remove(value);
        if (text.open.isEmpty()) {
            if (text.numbers != null && !text.numbering) {
                text.numbering = true;
                enter(value);
                return null;
            }
            current.remove();
        }
        Integer number = text.numbering ? text.numbers.get(value) : null;
        return number == null ? built : built.substring(0, at) + "#" + number + " " + built.substring(at);
    }

    /** Building the text of a value failed. */
    public static void fail(Object value) {
        TextCycles text = current.get();
        text.open.remove(value);
        if (text.open.isEmpty()) current.remove();
    }

    private int number(Object value) {
        int number = numbers.getOrDefault(value, 0);
        if (number == 0) numbers.put(value, number = ++last);
        return number;
    }
}
