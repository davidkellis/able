package able.prog;

/**
 * An array of one element type seen as an array of anything. Every program has
 * a subclass, OpenArrays, for the array types it knows (open_array_view.go).
 * Array_FieldValue itself names none of them, so all loaded code shares it.
 * An array in a signature is an Object here for the same reason.
 */
public abstract class ArrayView {
    public final Object array;
    protected ArrayView(Object array) { this.array = array; }

    public abstract FieldValue get(long index);
    public abstract void set(long index, FieldValue value);
    public abstract Outcome set_result(long index, FieldValue value);
    public abstract long size();
    public abstract long len();
    public abstract long capacity();
    public abstract void push(FieldValue value);
    public abstract Outcome pop();
    public abstract Outcome first();
    public abstract Outcome last();
    public abstract Outcome get_option(long index);
    public abstract boolean is_empty();
    public abstract void clear();
    public abstract void push_all(Object other);
    public abstract void reserve(long count);
    public abstract Object clone_shallow();
    public abstract Object slice(long start, long end);
    public abstract FieldValue read_slot(long index);
    public abstract void write_slot(long index, FieldValue value);
    public abstract void refresh_metadata();
    public abstract void $set_capacity(long count);
    public abstract void $set_length(long count);
    /** A new array of anything with the same elements. */
    public abstract Object $snapshot();
}
