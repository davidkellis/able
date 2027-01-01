using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using able.net;

namespace able.net {
    /** A ?T. Its default value is nil. */
    public readonly struct Option<T> {
        public readonly T value; public readonly bool ok;
        Option(T v) { value = v; ok = true; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Option<T> success(T v) => new(v);
        public static Option<T> nil() => default;
    }
    /** A !T. */
    public readonly struct Result<T> {
        public readonly T value; public readonly able.prog.Error error; public readonly bool ok;
        Result(T v) { value = v; error = null; ok = true; }
        Result(able.prog.Error e) { value = default; error = e; ok = false; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Result<T> success(T v) => new(v);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static Result<T> failure(able.prog.Error e) => new(e);
    }

    /**
     * An Array T. Another task may change data and size while this one looks
     * (a data race, spec 12.1.1): whatever it sees, an access stays inside data.
     */
    public sealed class Array<T> {
        public T[] data; public int size;
        public Array(int size) { data = new T[size]; this.size = size; }
        public Array(T[] items) { data = items; size = items.Length; }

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

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool inside(T[] d, int size, int i) => (uint)i < (uint)size && (uint)i < (uint)d.Length;
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool inside(T[] d, int size, long i) => (ulong)i < (ulong)(uint)size && (ulong)i < (ulong)(uint)d.Length;
        // For an index that inside() has tested with the same d.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static ref T at(T[] d, long i) => ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)i);

        [MethodImpl(MethodImplOptions.AggressiveInlining)] public bool outside(int i) => !inside(data, size, i);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public bool outside(long i) => !inside(data, size, i);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T item(int i) => data[i];
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T item(long i) => data[i];
        // T is never a class below another, so a store needs no test of the type.
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public void put(int i, T v) { var d = data; if ((uint)i < (uint)d.Length) at(d, i) = v; else gone(); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public void put(long i, T v) { var d = data; if ((ulong)i < (ulong)(uint)d.Length) at(d, i) = v; else gone(); }

        [DoesNotReturn] static void gone() => throw new IndexOutOfRangeException();
        [DoesNotReturn] static void negative() => throw new able.prog.Raised(new able.prog.MessageError { message_ = Str.of("array index must be non-negative") });
        able.prog.IndexError missing(long i) => new() { index = i, length = len() };
        [DoesNotReturn] void raise(long i) => throw new able.prog.Raised(missing(i));

        [MethodImpl(MethodImplOptions.AggressiveInlining)] public int len() => Math.Min(size, data.Length);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T get(int i) { var d = data; if (!inside(d, size, i)) raise(i); return at(d, i); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public T get(long i) { var d = data; if (!inside(d, size, i)) raise(i); return at(d, i); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public void set(int i, T v) { var d = data; if (!inside(d, size, i)) raise(i); at(d, i) = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public void set(long i, T v) { var d = data; if (!inside(d, size, i)) raise(i); at(d, i) = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public Result<able.prog.Unit> set_result(long i, T v) {
            var d = data;
            if (!inside(d, size, i)) return Result<able.prog.Unit>.failure(missing(i));
            at(d, i) = v;
            return Result<able.prog.Unit>.success(able.prog.Unit.INSTANCE);
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(int i) { var d = data; if (inside(d, size, i)) return at(d, i); if (i < 0) negative(); return default; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(long i) { var d = data; if (inside(d, size, i)) return at(d, i); if (i < 0) negative(); return default; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public void write_slot(int i, T v) { var d = data; if (inside(d, size, i)) at(d, i) = v; else beyond(i, v); }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public void write_slot(long i, T v) { var d = data; if (inside(d, size, i)) at(d, i) = v; else beyond(i, v); }

        [MethodImpl(MethodImplOptions.NoInlining)]
        void beyond(long i, T v) {
            if (i < 0) negative();
            if (i >= able.prog.Limits.most) able.prog.Limits.arrayRoom(Math.Min(i, long.MaxValue - 1) + 1, 0);
            if (i >= data.Length) Array.Resize(ref data, able.prog.Limits.arrayRoom(i + 1, data.Length));
            if (i >= size) { data.AsSpan(size, (int)i - size).Clear(); size = (int)i + 1; }
            data[i] = v;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public void push(T v) {
            var d = data; int n = size;
            if ((uint)n < (uint)d.Length) { size = n + 1; d[n] = v; } else grow(v);
        }
        [MethodImpl(MethodImplOptions.NoInlining)]
        void grow(T v) {
            int n = size;
            Array.Resize(ref data, able.prog.Limits.arrayRoom((long)data.Length + 1, data.Length));
            data[n] = v; size = n + 1;
        }
        public Option<T> pop() {
            var d = data; int n = size - 1;
            if (!inside(d, d.Length, n)) return default;
            T last = d[n];
            d[n] = default; size = n;
            return Option<T>.success(last);
        }
        public void clear() => size = 0;
        public bool is_empty() => size == 0;
    }
}

namespace able.prog {
    public interface Error { Str message(); Option<Error> cause(); }

    public sealed class Unit { public static readonly Unit INSTANCE = new(); }

    /** An Error on its way to a rescue. */
    public class Raised : Exception {
        public readonly object value;
        public Raised(object value) { this.value = value; }
    }
    /** A failure of the runtime, which the caller turns into an Error. */
    public sealed class KernelFailure : Exception {
        public readonly Str type, text;
        public KernelFailure(Str type, Str message) { this.type = type; text = message; }
    }
    public sealed class IndexError : Error {
        public long index, length;
        public Str message() => Str.of("index " + index + " out of bounds for length " + length);
        public Option<Error> cause() => default;
    }
    public sealed class MessageError : Error {
        public Str message_ = Str.of("");
        public Str message() => message_;
        public Option<Error> cause() => default;
    }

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
        static void above(long asked) => throw new Raised(new MessageError { message_ = Str.of("array size " + asked + " is above the limit of " + most) });
        /** Able's answer to a text that could not be made; it has to fit in the heap here. */
        public static Exception textFailure(OutOfMemoryException failure, long _) => throw failure;
    }
    public static class Sizes {
        public static long more(long length, Str part) => length + part.length;
        public static long more(long length, long part) => length + part.ToString().Length;
    }
    public static class Numerics {
        /** As the JVM's: through a float when the value has more than 52 bits. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static long truncatedQuotient(long value, long divisor) =>
            (ulong)(value + (1L << 52)) >> 53 == 0 ? value / divisor : (long)((double)value / divisor);
        public static long castInteger(long value, int bits, bool unsigned) =>
            bits == 64 ? value : unsigned ? value & ((1L << bits) - 1) : value << (64 - bits) >> (64 - bits);
        public static long negate(long value, int bits, bool unsigned) {
            if (unsigned && value != 0) throw new OverflowException();
            return Ops.check(checked(-value), bits, unsigned ? 1 : 0);
        }
    }
}

namespace java.lang {
    public class IllegalStateException : Exception {
        public IllegalStateException(Str message) : base(message.ToString()) { }
    }
    public static class Throwable {
        public static Str getMessage(Exception self) => self is able.prog.KernelFailure f ? f.text : Str.of(self.Message);
    }
    public static class Math {
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static double sqrt(double x) => System.Math.Sqrt(x);
        public static long min(long a, long b) => System.Math.Min(a, b);
        public static long max(long a, long b) => System.Math.Max(a, b);
        public static double abs(double a) => System.Math.Abs(a);
    }
    public static class Long {
        public static int numberOfLeadingZeros(long n) => System.Numerics.BitOperations.LeadingZeroCount((ulong)n);
        public static long longValue(object self) => (long)self;
    }
}
