using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using able.net;

namespace able.net {
    /** A ?T or a !T as an object. */
    [Effect("none")] public interface Outcome { object content { get; } bool failed { get; } }

    /** A ?T. Its default value is nil. */
    [Effect("keeps 0")]
    public readonly struct Option<T> : Outcome {
        object Outcome.content => ok ? value : null;
        bool Outcome.failed => !ok;
        public readonly T value; public readonly bool ok;
        Option(T v) { value = v; ok = true; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Option<T> success(T v) => new(v);
        public static Option<T> nil() => default;
        /** Out of an object, which an await makes without knowing T. */
        public static Option<T> of(object o) => o is able.prog.Opened p ? p.ok ? success(Unboxed.to<T>(p.content)) : default : (Option<T>)o;
    }
    /**
     * A ?T whose T is an object or a String: null, and a String without bytes, are
     * nil. The reference alone, where an Option<T> has a word more.
     */
    [Effect("keeps 0")]
    public readonly struct Maybe<T> : Outcome {
        object Outcome.content => ok ? value : null;
        bool Outcome.failed => !ok;
        public readonly T value;
        internal bool ok => value is Str s ? s.data != null : value != null;
        Maybe(T v) => value = v;
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Maybe<T> success(T v) => new(v);
        public static Maybe<T> nil() => default;
        public static Maybe<T> of(object o) => o is able.prog.Opened p ? p.ok ? success(Unboxed.to<T>(p.content)) : default : (Maybe<T>)o;
    }
    static class Unboxed {
        /** An integer is an i64 in an object. */
        internal static T to<T>(object o) => o switch {
            T same => same,
            null => default,
            _ => (T)Convert.ChangeType(o, typeof(T)),
        };
    }
    /** A !T. */
    [Effect("keeps 0")]
    public readonly struct Result<T> : Outcome {
        object Outcome.content => ok ? value : error;
        bool Outcome.failed => !ok;
        public readonly T value; public readonly able.prog.Error error; public readonly bool ok;
        Result(T v) { value = v; error = null; ok = true; }
        Result(able.prog.Error e) { value = default; error = e; ok = false; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Result<T> success(T v) => new(v);
        public static Result<T> nil() => default;
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Result<T> failure(able.prog.Error e) => new(e);
    }

    /**
     * An Array T. Another task may change data and size while this one looks
     * (a data race, spec 12.1.1): whatever it sees, an access stays inside data.
     */
    [Effect("none")]
    public sealed class Array<T> : able.prog.Comparable {
        bool able.prog.Comparable.same(object other) => other is Array<T> o && able.prog.ArrayEquality.items(data, size, o.data, o.size);
        public T[] data; public int size;
        public Array(int size) { data = size == 0 ? [] : new T[size]; this.size = size; }
        [Effect("keeps 1")] public Array(T[] items) { data = items; size = items.Length; }

        /** The place of the first item, and how many a loop may use from there. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static ref T view(Array<T> array, out int size) {
            if (array == null) { size = 0; return ref Unsafe.NullRef<T>(); } // a variable not set yet
            return ref known(array, out size);
        }

        /** The same for an array that is there. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static ref T known(Array<T> array, out int size) {
            var d = array.data;
            size = Math.Min(array.size, d.Length);
            return ref MemoryMarshal.GetArrayDataReference(d);
        }

        /** What a test of an index looks at, and the access behind it (probe.go). */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static T[] storage(Array<T> array, out int size) { size = array.size; return array.data; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static ref T place(T[] d, int i) { if ((uint)i >= (uint)d.Length) gone(); return ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)(uint)i); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static ref T place(T[] d, long i) { if ((ulong)i >= (ulong)(uint)d.Length) gone(); return ref item(d, i); }

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool inside(T[] d, int size, int i) => (uint)i < (uint)size && (uint)i < (uint)d.Length;
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool inside(T[] d, int size, long i) => (ulong)i < (ulong)(uint)size && (ulong)i < (ulong)(uint)d.Length;
        // For an index that inside() has tested with the same d.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static ref T item(T[] d, long i) => ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)i);

        [MethodImpl(MethodImplOptions.AggressiveInlining)] public bool outside(int i) => !inside(data, size, i);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public bool outside(long i) => !inside(data, size, i);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T item(int i) => data[i];
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T item(long i) => data[i];
        // T is never a class below another, so a store needs no test of the type.
        [MethodImpl(MethodImplOptions.AggressiveInlining)] [Effect("stores 0 keeps 2")] public void put(int i, T v) { var d = data; if ((uint)i < (uint)d.Length) item(d, i) = v; else gone(); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] [Effect("stores 0 keeps 2")] public void put(long i, T v) { var d = data; if ((ulong)i < (ulong)(uint)d.Length) item(d, i) = v; else gone(); }

        [DoesNotReturn] static void gone() => throw new IndexOutOfRangeException();
        [DoesNotReturn] static void negative(Place at) => throw Trace.placed(new able.prog.Raised(new able.prog.MessageError { message_ = Str.of("array index must be non-negative") }), at);
        able.prog.IndexError missing(long i) => new() { index = i, length = len() };
        [DoesNotReturn] void raise(long i, Place at) => throw Trace.placed(new able.prog.Raised(missing(i)), at);

        [MethodImpl(MethodImplOptions.AggressiveInlining)] public int len() => Math.Min(size, data.Length);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T get(int i, Place at) { var d = data; if (!inside(d, size, i)) raise(i, at); return item(d, i); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T get(long i, Place at) { var d = data; if (!inside(d, size, i)) raise(i, at); return item(d, i); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] [Effect("stores 0 keeps 2")] public void set(int i, T v, Place at) { var d = data; if (!inside(d, size, i)) raise(i, at); item(d, i) = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] [Effect("stores 0 keeps 2")] public void set(long i, T v, Place at) { var d = data; if (!inside(d, size, i)) raise(i, at); item(d, i) = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        [Effect("stores 0 keeps 2")] public Result<able.prog.Unit> set_result(long i, T v) {
            var d = data;
            if (!inside(d, size, i)) return Result<able.prog.Unit>.failure(missing(i));
            item(d, i) = v;
            return Result<able.prog.Unit>.success(able.prog.Unit.INSTANCE);
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(int i, Place at) { var d = data; if (inside(d, size, i)) return item(d, i); if (i < 0) negative(at); return default; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(long i, Place at) { var d = data; if (inside(d, size, i)) return item(d, i); if (i < 0) negative(at); return default; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        [Effect("resizes 0 stores 0 keeps 2")] public void write_slot(int i, T v, Place at) { var d = data; if (inside(d, size, i)) item(d, i) = v; else beyond(i, v, at); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        [Effect("resizes 0 stores 0 keeps 2")] public void write_slot(long i, T v, Place at) { var d = data; if (inside(d, size, i)) item(d, i) = v; else beyond(i, v, at); }

        [MethodImpl(MethodImplOptions.NoInlining)]
        void beyond(long i, T v, Place at) {
            if (i < 0) negative(at);
            if (i >= able.prog.Limits.most) able.prog.Limits.arrayRoom(Math.Min(i, long.MaxValue - 1) + 1, 0);
            if (i >= data.Length) Array.Resize(ref data, able.prog.Limits.arrayRoom(i + 1, data.Length));
            if (i >= size) { data.AsSpan(size, (int)i - size).Clear(); size = (int)i + 1; }
            data[i] = v;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        [Effect("resizes 0 stores 0 keeps 1")] public void push(T v) {
            var d = data; int n = size;
            if ((uint)n < (uint)d.Length) { size = n + 1; d[n] = v; } else grow(v);
        }
        // The same in a loop that keeps storage and size in variables (fill.go).
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static T[] filling(Array<T> array, out int size) {
            if (array == null) { size = 0; return []; } // the push will say so
            size = array.size; return array.data;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static bool fits(T[] d, int size) => (uint)size < (uint)d.Length;
        /** The place behind the last item, where there is one. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static ref T free(T[] d, int size) => ref item(d, size);
        [MethodImpl(MethodImplOptions.NoInlining)]
        void grow(T v) {
            int n = size;
            var d = data;
            var to = new T[able.prog.Limits.arrayRoom((long)d.Length + 1, d.Length)];
            if (d.Length > 0) Array.Copy(d, to, d.Length);
            to[n] = v; data = to; size = n + 1;
        }
        [Effect("resizes 0 stores 0")] public Option<T> pop() {
            var d = data; int n = size - 1;
            if (!inside(d, d.Length, n)) return default;
            T last = d[n];
            d[n] = default; size = n;
            return Option<T>.success(last);
        }
        // What the program calls when its ?T is a Maybe (types.go).
        [Effect("resizes 0 stores 0")] public Maybe<T> pop_maybe() => maybe(pop());
        public Maybe<T> first_maybe() => maybe(first());
        public Maybe<T> last_maybe() => maybe(last());
        static Maybe<T> maybe(Option<T> o) => o.ok ? Maybe<T>.success(o.value) : default;
        public long capacity() => data.Length;
        /** What the JVM calls System.arraycopy. */
        public static void copy(T[] from, int at, T[] to, int there, int count) => Array.Copy(from, at, to, there, count);
        public int size_() => len();
        public Option<T> first() { var d = data; return inside(d, size, 0) ? Option<T>.success(d[0]) : default; }
        public Option<T> last() { var d = data; int n = size - 1; return inside(d, d.Length, n) ? Option<T>.success(d[n]) : default; }
        [Effect("resizes 0")] public void reserve(long asked) {
            if (asked < 0) throw new able.prog.Raised(new able.prog.MessageError { message_ = Str.of("array capacity must be a non-negative integer") });
            int room = able.prog.Limits.arrayCapacity(asked);
            if (room > data.Length) Array.Resize(ref data, room);
        }
        public Array<T> clone_shallow() {
            var d = data;
            var copy = new Array<T>(d.Length) { size = Math.Min(size, d.Length) };
            d.AsSpan(0, copy.size).CopyTo(copy.data);
            return copy;
        }
        [Effect("resizes 0 stores 0")] public void clear() {
            if (RuntimeHelpers.IsReferenceOrContainsReferences<T>()) Array.Clear(data, 0, Math.Min(size, data.Length));
            size = 0;
        }
        /** A write of the field `capacity`: it only ever makes room. */
        [Effect("resizes 0")] public void dollar_set_capacity(long asked) {
            if (asked < 0) throw negativeSize("capacity");
            int wanted = able.prog.Limits.arrayCapacity(asked);
            if (wanted <= data.Length) return;
            long room = Math.Max(data.Length, 4);
            while (room < wanted) room = room > 1073741823 ? wanted : Math.Min(2 * room, able.prog.Limits.most);
            Array.Resize(ref data, (int)room);
        }
        /** A write of the field `length`: new places hold the zero of the type. */
        [Effect("resizes 0 stores 0")] public void dollar_set_length(long asked) {
            if (asked < 0) throw negativeSize("length");
            dollar_set_capacity(asked);
            if (asked > size) Array.Clear(data, size, (int)asked - size);
            size = (int)asked;
        }
        static Exception negativeSize(string what) => new able.prog.Raised(new able.prog.MessageError { message_ = Str.of("array " + what + " must be a non-negative integer") });
        public bool is_empty() => size == 0;
    }
}

namespace able.prog {
    [Effect("calls")]
    public interface Error { Str message(); Maybe<Error> cause(); }

    [Effect("none")]
    public sealed class Unit { public static readonly Unit INSTANCE = new(); }

    /** An Error on its way to a rescue. */
    [Effect("keeps 1")]
    public class Raised : Exception, Placed {
        public readonly object value;
        public Place place { get; set; }
        public Raised(object value) { this.value = value; }
    }
    /** A failure of the runtime, which the caller turns into an Error. */
    [Effect("none")]
    public class KernelFailure : Exception {
        public readonly Str type, text;
        public KernelFailure(Str type, Str message) { this.type = type; text = message; }
    }
    /** One execution of a breakpoint that nested functions may leave. A rescue does not see it. */
    [Effect("none")]
    public sealed class BreakTarget : Exception {
        readonly Str label;
        readonly Fiber task = Fiber.current;
        bool active = true;
        public object value;
        public BreakTarget(Str label) { this.label = label; }
        public void exit() => active = false;
        [Effect("keeps 1")] public BreakTarget jump(object result) {
            if (Fiber.current != task) throw failure(" cannot leave its task");
            if (!active) throw failure(" after its breakpoint has exited");
            value = result;
            return this;
        }
        KernelFailure failure(string why) => new(Str.of("BreakError"), Str.of("break '" + label + why));
    }
    [Effect("none")]
    public sealed class IndexError : Error {
        public long index, length;
        public Str message() => Str.of("index " + index + " out of bounds for length " + length);
        public Maybe<Error> cause() => default;
    }
    [Effect("none")]
    public sealed class MessageError : Error {
        public Str message_ = Str.of("");
        public Str message() => message_;
        public Maybe<Error> cause() => default;
    }

    [Effect("none")]
    public static class Limits {
        public const int most = int.MaxValue - 7;
        /** The capacity to grow to for so many items: twice as many, at least 4. */
        public static int arrayRoom(long needed, int capacity) {
            if (needed > most) above(needed);
            return (int)Math.Min(most, Math.Max(needed, Math.Max(4L, 2L * capacity)));
        }
        public static int arrayCapacity(long asked) {
            if (asked < 0) throw new Raised(new MessageError { message_ = Str.of("capacity must be a non-negative integer") });
            if (asked > most) above(asked);
            return (int)asked;
        }
        internal static string arrayMessage(long asked) => "array size " + asked + " is above the limit of " + most;
        static void above(long asked) => throw new Raised(new MessageError { message_ = Str.of(arrayMessage(asked)) });
        internal static int textLength(long length) {
            if (length > most) throw new Raised(new MessageError { message_ = Str.of("string size " + length + " (UTF-16 code units) is above the limit of " + most) });
            return (int)length;
        }
        /** Able's answer to a text that could not be made; it has to fit in the heap here. */
        public static Str concat(Str a, Str b) {
            long length = (long)a.length + b.length;
            if (length > most) textLength(length);
            return Ops.concat(a, b);
        }
        public static java.lang.StringBuilder append(java.lang.StringBuilder text, Str part) {
            textLength((long)text.length() + part.length);
            return text.append(part);
        }
        public static Exception textFailure(OutOfMemoryException failure, long _) => throw failure;
    }
    [Effect("none")]
    public static class Sizes {
        public static long more(long length, Str part) => length + part.length;
        public static long more(long length, bool part) => length + (part ? 4 : 5);
        public static long more(long length, long part) => length + part.ToString().Length;
    }
}
