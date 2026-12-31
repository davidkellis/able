// The runtime as a lowering made for .NET would have it: machine integers of the
// declared width, value types for options and results, generic classes.
using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace N {
    /** ?T for a T that has no null of its own. */
    readonly struct Opt<T> {
        public readonly T value; public readonly bool ok;
        public Opt(T v) { value = v; ok = true; }
    }
    /** !T: an error, or a value. */
    readonly struct Res<T> {
        public readonly T value; public readonly object error;
        public Res(T v) { value = v; error = null; }
        public Res(object e, bool _) { value = default; error = e; }
    }
    sealed class IndexError { public long index, length; }
    sealed class UnwrapError { }
    sealed class Unit { public static readonly Unit it = new(); }
    sealed class Raised : Exception { public readonly object value; public Raised(object v) { value = v; } }

    static class Fail {
        public static void unwrap() => throw new Raised(new UnwrapError());
        public static void negative() => throw new Raised("String array index must be non-negative");
        public static void beyond() => throw new NotSupportedException();
        public static object index(long i, long n) => new IndexError { index = i, length = n };
    }

    sealed class Array<T> {
        public T[] data; public int size;
        public Array(int cap) { data = new T[cap]; }
        public Array(T[] d, int n) { data = d; size = n; }
        public long len() => size;
        public void push(T v) {
            var d = data; int n = size;
            if ((uint)n < (uint)d.Length) { d[n] = v; size = n + 1; } else grow(v);
        }
        [MethodImpl(MethodImplOptions.NoInlining)]
        void grow(T v) { Array.Resize(ref data, Math.Max(4, data.Length * 2)); data[size++] = v; }
        public void push_all(Array<T> o) {
            int n = size + o.size;
            if (n > data.Length) Array.Resize(ref data, Math.Max(n, data.Length * 2));
            o.data.AsSpan(0, o.size).CopyTo(data.AsSpan(size));
            size = n;
        }
        /** The items for a stretch of code that cannot change the array's size. */
        public Span<T> view() { var d = data; return new Span<T>(d, 0, Math.Min(size, d.Length)); }

        // Another task may change data and size, so both are checked, as on the JVM.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        bool inside(T[] d, long i) => (ulong)i < (ulong)(uint)size && (ulong)i < (ulong)(uint)d.Length;
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static ref T at(T[] d, long i) => ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)i);

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public Opt<T> get(long i) { var d = data; return inside(d, i) ? new Opt<T>(at(d, i)) : default; }
        // An index that is an i32 is compared as one: RyuJIT then drops its own check.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public Opt<T> get(int i) { var d = data; return (uint)i < (uint)size && (uint)i < (uint)d.Length ? new Opt<T>(d[i]) : default; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public object set(int i, T v) {
            var d = data;
            if ((uint)i >= (uint)size || (uint)i >= (uint)d.Length) return Fail.index(i, size);
            d[i] = v;
            return null;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(int i) {
            var d = data;
            if ((uint)i < (uint)size && (uint)i < (uint)d.Length) return d[i];
            if (i < 0) Fail.negative();
            return default;
        }
        /** The error of set, or null. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public object set(long i, T v) {
            var d = data;
            if (!inside(d, i)) return Fail.index(i, size);
            at(d, i) = v;
            return null;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public T read_slot(long i) {
            var d = data;
            if (inside(d, i)) return at(d, i);
            if (i < 0) Fail.negative();
            return default;
        }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public void write_slot(long i, T v) {
            var d = data;
            if (inside(d, i)) at(d, i) = v; else Fail.beyond();
        }
    }
}
