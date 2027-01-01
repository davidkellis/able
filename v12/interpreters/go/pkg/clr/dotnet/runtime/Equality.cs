using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Reflection;
using able.net;

namespace able.prog {
    /** A value of an interface type, and one of a union. */
    [Effect("calls")] // only a name
    public interface InterfaceView { object dollar_payload(); object dollar_carrier(); Str dollar_typeIdentity(); }
    [Effect("keeps 0")]
    public interface UnionView { object dollar_held(); }
    [Effect("calls")]
    public interface FieldText { Str dollar_fieldText(); }

    /** same(a, b), as Identity.java has it. */
    [Effect("calls")] // only to look inside a view
    public static class Identity {
        static readonly ConcurrentDictionary<Type, bool> fieldless = new();
        public static bool same(object a, object b) {
            a = unwrap(a);
            b = unwrap(b);
            if (ReferenceEquals(a, b)) return true;
            if (a == null || b == null) return false;
            if (a is double x && b is double y) return BitConverter.DoubleToInt64Bits(x) == BitConverter.DoubleToInt64Bits(y);
            if (a is float v && b is float w) return BitConverter.SingleToInt32Bits(v) == BitConverter.SingleToInt32Bits(w);
            if (a is ValueType or WideInteger) return a is not (double or float) && a.Equals(b);
            // A struct without fields has one value.
            return a.GetType() == b.GetType() && fieldless.GetOrAdd(a.GetType(), t => t.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic).Length == 0);
        }
        static object unwrap(object value) {
            while (true) {
                if (value is InterfaceView view) value = view.dollar_payload();
                else if (value is UnionView union) value = union.dollar_held();
                else if (value is Outcome o) value = o.content;
                else return value;
            }
        }
    }

    /** What compares by its items when it is the item of an array. */
    interface Comparable { bool same(object other); }

    /** Equality of arrays of numbers, Strings and such arrays. */
    [Effect("none")]
    public static class ArrayEquality {
        /** Of arrays of arrays. */
        public static bool equalNested(object[] a, int an, object[] b, int bn) {
            if (an != bn) return false;
            for (int i = 0; i < an; i++) if (a[i] is not Comparable x ? a[i] != b[i] : b[i] == null || !x.same(b[i])) return false;
            return true;
        }
        internal static bool items<T>(T[] a, int an, T[] b, int bn) {
            if (typeof(T) == typeof(double)) return equal((double[])(object)a, an, (double[])(object)b, bn);
            if (typeof(T) == typeof(float)) return equal((float[])(object)a, an, (float[])(object)b, bn);
            return a is object[] x ? equalNested(x, an, (object[])(object)b, bn) : same(a, an, b, bn);
        }
        static bool same<T>(T[] a, int an, T[] b, int bn) => an == bn && (a == b || a.AsSpan(0, an).SequenceEqual(b.AsSpan(0, bn)));
        public static bool equal(long[] a, int an, long[] b, int bn) => same(a, an, b, bn);
        public static bool equal(ulong[] a, int an, ulong[] b, int bn) => same(a, an, b, bn);
        public static bool equal(int[] a, int an, int[] b, int bn) => same(a, an, b, bn);
        public static bool equal(uint[] a, int an, uint[] b, int bn) => same(a, an, b, bn);
        public static bool equal(short[] a, int an, short[] b, int bn) => same(a, an, b, bn);
        public static bool equal(ushort[] a, int an, ushort[] b, int bn) => same(a, an, b, bn);
        public static bool equal(sbyte[] a, int an, sbyte[] b, int bn) => same(a, an, b, bn);
        public static bool equal(byte[] a, int an, byte[] b, int bn) => same(a, an, b, bn);
        public static bool equal(bool[] a, int an, bool[] b, int bn) => same(a, an, b, bn);
        public static bool equal(Str[] a, int an, Str[] b, int bn) => same(a, an, b, bn);
        // A float that is no number differs from itself.
        public static bool equal(double[] a, int an, double[] b, int bn) {
            if (an != bn) return false;
            for (int i = 0; i < an; i++) if (a[i] != b[i]) return false;
            return true;
        }
        public static bool equal(float[] a, int an, float[] b, int bn) {
            if (an != bn) return false;
            for (int i = 0; i < an; i++) if (a[i] != b[i]) return false;
            return true;
        }
    }

    /** The truth of a value in an object: false, nil and what holds them are not true. */
    [Effect("none")]
    public static class Truth {
        public static bool of(object value) => value switch {
            null => false,
            bool b => b,
            Outcome o => o.failed ? o.content != null : of(o.content),
            _ => true,
        };
    }

    [Effect("none")]
    public static class UnicodeOrder {
        // UTF-8 has the order of its characters.
        public static int compare(Str a, Str b) => Math.Sign(a.bytes.SequenceCompareTo(b.bytes));
    }
    [Effect("none")]
    public static class FloatOrder {
        public static int compare(double a, double b) => a < b ? -1 : a > b ? 1 : double.IsNaN(a).CompareTo(double.IsNaN(b));
    }

    /** The values whose default text this thread builds (TextCycles.java). */
    [Effect("none")]
    public sealed class TextCycles {
        [ThreadStatic] static TextCycles current;
        readonly HashSet<object> open = new(ReferenceEqualityComparer.Instance);
        Dictionary<object, int> numbers; // of the values inside themselves; 0 is not printed yet
        bool numbering;
        int last;

        public static Str enter(object value) {
            var text = current ??= new();
            if (!text.open.Add(value)) {
                text.numbers ??= new(ReferenceEqualityComparer.Instance);
                if (text.numbering) return Str.of("#" + text.number(value));
                text.numbers[value] = 0;
                return Str.of("#"); // this text is built again
            }
            if (text.numbering && text.numbers.ContainsKey(value)) text.number(value);
            return default;
        }
        public static Str leave(Str built, object value, int at) {
            var text = current;
            text.open.Remove(value);
            if (text.open.Count == 0) {
                if (text.numbers != null && !text.numbering) {
                    text.numbering = true;
                    enter(value);
                    return default;
                }
                current = null;
            }
            return !text.numbering || !text.numbers.TryGetValue(value, out int number) ? built
                : Ops.concat(built.part(0, at), Str.of("#" + number + " "), built.part(at, built.length - at));
        }
        public static void fail(object value) {
            var text = current;
            text.open.Remove(value);
            if (text.open.Count == 0) current = null;
        }
        int number(object value) {
            int n = numbers.GetValueOrDefault(value);
            return n != 0 ? n : numbers[value] = ++last;
        }
    }
}
