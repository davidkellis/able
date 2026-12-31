// The runtime classes as the JVM classes have them: every integer a long, a box
// for every optional or failing result, one array class per item type.
using System;
using System.Runtime.CompilerServices;

namespace J {
    class Outcome {
        public bool ok;
        public object error, value;
        public static Outcome optional(object v) { var o = new Outcome(); if (v != null) { o.ok = true; o.value = v; } return o; }
        public static object payload(Outcome o) => o.ok ? o.value : null;
    }
    sealed class Unit { public static readonly Unit INSTANCE = new(); }
    class IndexError { public long index, length; }
    class UnwrapError { }
    class MatchError { }
    class MessageError { public string message; }
    class Raised : Exception { public readonly object value; public Raised(object v) { value = v; } }
    class Cell_i64 { public long v; }

    static class Numerics {
        [MethodImpl(MethodImplOptions.NoInlining)] static void overflow() => throw new OverflowException("integer overflow");
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static long check(long v) { if ((int)v != v) overflow(); return v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long add32(long a, long b) => check(a + b);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long sub32(long a, long b) => check(a - b);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long mul32(long a, long b) => checked((int)a * (int)b);
        public static long truncatedQuotient(long v, long d) =>
            (ulong)(v + (1L << 52)) >> 53 == 0 ? v / d : (long)((double)v / d);
    }

    static class ArrayAccess {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static bool outside(long i, int size, int length) => (ulong)i >= (ulong)(uint)Math.Min(size, length);
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static ref T at<T>(T[] d, long i) =>
            ref Unsafe.Add(ref System.Runtime.InteropServices.MemoryMarshal.GetArrayDataReference(d), (nint)i);
        public static void negative() => throw new Raised(new MessageError { message = "String array index must be non-negative" });
    }

    sealed class Array_f64 {
        public double[] data; public int size;
        public Array_f64(int cap) { data = new double[cap]; }
        public long len() => size;
        public void push(double v) { if (size >= data.Length) grow(); data[size] = v; size++; }
        void grow() => Array.Resize(ref data, Math.Max(4, data.Length * 2));
        public Outcome get_option(long i) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) return new Outcome();
            object v = ArrayAccess.at(d, i);
            return new Outcome { ok = true, value = v };
        }
        public Outcome set(long i, double v) {
            long n = len();
            if (i < 0 || i >= n) return new Outcome { error = new IndexError { index = i, length = n } };
            write_slot(i, v);
            return new Outcome { ok = true, value = Unit.INSTANCE };
        }
        public Unit write_slot(long i, double v) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) beyond(i, v); else ArrayAccess.at(d, i) = v;
            return Unit.INSTANCE;
        }
        void beyond(long i, double v) => throw new NotSupportedException();
    }
    sealed class Array_Array_f64 {
        public Array_f64[] data; public int size;
        public Array_Array_f64(int cap) { data = new Array_f64[cap]; }
        public long len() => size;
        public void push(Array_f64 v) { if (size >= data.Length) grow(); data[size] = v; size++; }
        void grow() => Array.Resize(ref data, Math.Max(4, data.Length * 2));
        public Outcome get_option(long i) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) return new Outcome();
            return new Outcome { ok = true, value = ArrayAccess.at(d, i) };
        }
    }
    sealed class Array_i32 {
        public int[] data; public int size;
        public Array_i32(int cap) { data = new int[cap]; }
        public long len() => size;
        public void push(long v) { if (size >= data.Length) grow(); data[size] = (int)v; size++; }
        void grow() => Array.Resize(ref data, Math.Max(4, data.Length * 2));
        public long read_slot(long i) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) { if (i < 0) ArrayAccess.negative(); return 0; }
            return ArrayAccess.at(d, i);
        }
        public void write_slot(long i, long v) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) beyond(i, v); else ArrayAccess.at(d, i) = (int)v;
        }
        void beyond(long i, long v) => throw new NotSupportedException();
    }
    sealed class Array_u8 {
        public byte[] data; public int size;
        public Array_u8(int cap) { data = new byte[cap]; }
        public Array_u8(byte[] d) { data = d; size = d.Length; }
        public long len() => size;
        public void push(long v) { if (size >= data.Length) grow(); data[size] = (byte)v; size++; }
        void grow() => Array.Resize(ref data, Math.Max(4, data.Length * 2));
        public void push_all(Array_u8 o) {
            int n = size + o.size;
            if (n > data.Length) Array.Resize(ref data, Math.Max(n, data.Length * 2));
            Array.Copy(o.data, 0, data, size, o.size);
            size = n;
        }
        public long read_slot(long i) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) { if (i < 0) ArrayAccess.negative(); return 0; }
            return ArrayAccess.at(d, i);
        }
        public void write_slot(long i, long v) {
            var d = data;
            if (ArrayAccess.outside(i, size, d.Length)) throw new NotSupportedException(); else ArrayAccess.at(d, i) = (byte)v;
        }
    }
}
