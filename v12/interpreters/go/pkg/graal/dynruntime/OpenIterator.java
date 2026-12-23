package able.prog;

import java.util.concurrent.ConcurrentHashMap;

/**
 * The iteration of a `for` loop over a value whose type is known only at run
 * time. The code that made the value supplies its elements or its iterator.
 */
public final class OpenIterator {
    private enum Source { ARRAY, RANGE, ITERATOR }
    private final Source source;
    private final FieldValue receiver;
    private final FieldValue.ValueView view;
    private FieldValue element;
    private long position, limit, step;
    private boolean inclusive, unsigned, started, done;

    private OpenIterator(Source source, FieldValue receiver) {
        this.source = source;
        this.receiver = receiver;
        view = receiver.operations();
    }

    public static FieldValue open(FieldValue raw) {
        FieldValue value = raw.valueView();
        return new FieldValue(start(value), "open iterator", 0, false, true, null, null);
    }

    private static final ClassValue<ConcurrentHashMap<String,FieldValue.ValueView>> provided = new ClassValue<>() {
        protected ConcurrentHashMap<String,FieldValue.ValueView> computeValue(Class<?> type) { return new ConcurrentHashMap<>(); }
    };

    /** Records how the package that has a type's implementations iterates its values. */
    public static void provide(Class<?> type, String identity, FieldValue.ValueView view) {
        provided.get(type).putIfAbsent(identity, view);
    }

    private static OpenIterator start(FieldValue value) {
        OpenIterator own = start(value, value.operations());
        if (own != null) return own;
        if (value.value instanceof NominalFields) {
            FieldValue.ValueView known = provided.get(value.value.getClass()).get(value.identity);
            FieldValue plain = new FieldValue(value.value, value.identity, value.kind, value.unsigned, value.truth, null, value.value);
            if (known != null) return start(plain.withValueView(known), known);
        }
        throw new KernelFailure("TypeError", "for requires an Iterator or Iterable, got " + DynSemanticTypes.label(value));
    }

    private static OpenIterator start(FieldValue value, FieldValue.ValueView view) {
        if (view == null) return null;
        if (view.count(value) >= 0) return new OpenIterator(Source.ARRAY, value);
        long[] bounds = view.rangeBounds(value);
        if (bounds != null) return new OpenIterator(Source.RANGE, value).range(bounds);
        if (view.iterates()) return new OpenIterator(Source.ITERATOR, value);
        FieldValue iterator = view.iterator(value);
        return iterator == null ? null : start(iterator.valueView());
    }

    private OpenIterator range(long[] bounds) {
        position = bounds[0];
        limit = bounds[1];
        inclusive = bounds[2] != 0;
        unsigned = view.element(receiver, position).unsigned;
        step = compare() <= 0 ? 1 : -1;
        return this;
    }

    private int compare() {
        return unsigned ? Long.compareUnsigned(position, limit) : Long.compare(position, limit);
    }

    public static boolean next(FieldValue iterator) { return ((OpenIterator)iterator.value).advance(); }
    public static FieldValue element(FieldValue iterator) { return ((OpenIterator)iterator.value).element; }
    public static void close(FieldValue iterator) {
        OpenIterator open = (OpenIterator)iterator.value;
        if (open.source == Source.ITERATOR) open.view.close(open.receiver);
    }

    /** What an Iterator's next made, or null when it is IteratorEnd. */
    public static FieldValue step(FieldValue made, String end) { return made.identity.equals(end) ? null : made; }

    private boolean advance() {
        if (done) return false;
        switch (source) {
            case ARRAY -> {
                done = position >= view.count(receiver);
                if (!done) element = view.element(receiver, position++);
            }
            case RANGE -> {
                // Stop on the limit itself: the next step could leave the element type.
                if (started && compare() != 0) position += step;
                else done = started;
                started = true;
                done |= !inclusive && compare() == 0;
                if (!done) element = view.element(receiver, position);
            }
            case ITERATOR -> {
                element = view.next(receiver);
                done = element == null;
            }
        }
        return !done;
    }
}
