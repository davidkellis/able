using System;
using System.Numerics;
using System.Runtime.CompilerServices;
using able.net;

// The methods of Java's own classes that the code of a program calls.

namespace java.nio.charset {
    [Effect("none")]
    public sealed class Charset { }
    [Effect("none")]
    public static class StandardCharsets { public static readonly Charset UTF_8 = new(); }
}

namespace java.lang {
    /** Methods of java.lang.String, for an Able String. */
    [Effect("none")]
    public static class String {
        public static bool equals(Str self, Str other) => self.Equals(other);
        public static bool equals(Str self, object other) => other is Str s && self.Equals(s);
        public static byte[] getBytes(Str self, java.nio.charset.Charset _) => self.bytes.ToArray();
        public static bool isEmpty(Str self) => self.length == 0;
        public static Str concat(Str self, Str other) => Ops.concat(self, other);
        public static Str valueOf(object value) => value == null ? Str.of("null") : Object.toString(value);
        public static Str toString(Str self) => self;
        public static int hashCode(Str self) => self.GetHashCode();
    }
    /** Collects a text in UTF-8. */
    [Effect("none")]
    public sealed class StringBuilder {
        readonly TextBuffer text = new();
        public StringBuilder() { }
        public StringBuilder(Str start) { append(start); }
        public StringBuilder append(Str s) { text.add(s.data == null ? "null"u8 : s.bytes); return this; }
        public StringBuilder append(long n) { text.add(Ops.text(n).bytes); return this; }
        public StringBuilder append(bool b) { text.add(b ? "true"u8 : "false"u8); return this; }
        public int length() => text.length;
        public Str toString() => text.take();
    }
    [Effect("none")]
    public static class Object {
        public static Str toString(object self) => self is Str s ? s : self is bool b ? Ops.text(b) : Str.of(self.ToString());
        public static bool equals(object self, object other) => self.Equals(other);
    }
    [Effect("none")]
    public class IllegalStateException : Exception {
        public IllegalStateException(Str message) : base(message.ToString()) { }
    }
    [Effect("none")]
    public static class Throwable {
        public static Str getMessage(Exception self) => self is able.prog.KernelFailure f ? f.text
            : Str.of(self is DivideByZeroException ? "/ by zero" : self is OverflowException && self.Message != "ratio overflow" ? "integer overflow" : self.Message);
    }
    [Effect("none")]
    public static class Math {
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static double sqrt(double x) => System.Math.Sqrt(x);
        public static long min(long a, long b) => System.Math.Min(a, b);
        public static long max(long a, long b) => System.Math.Max(a, b);
        public static int min(int a, int b) => System.Math.Min(a, b);
        public static int max(int a, int b) => System.Math.Max(a, b);
        public static double min(double a, double b) => System.Math.Min(a, b);
        public static double max(double a, double b) => System.Math.Max(a, b);
        public static double abs(double a) => System.Math.Abs(a);
        public static float abs(float a) => System.Math.Abs(a);
        public static long abs(long a) => a < 0 ? unchecked(-a) : a;
        public static double floor(double a) => System.Math.Floor(a);
        public static double ceil(double a) => System.Math.Ceiling(a);
        public static double rint(double a) => System.Math.Round(a);
        public static long floorDiv(long a, long b, Place at) { long q = Ops.div(a, b, at); return (a ^ b) < 0 && q * b != a ? q - 1 : q; }
        public static long floorMod(long a, long b, Place at) { long r = Ops.rem(a, b, at); return r != 0 && (r ^ b) < 0 ? r + b : r; }
        public static long negateExact(long a, Place at) { if (a == long.MinValue) Trace.overflow(at); return -a; }
        public static int negateExact(int a, Place at) { if (a == int.MinValue) Trace.overflow(at); return -a; }
        public static long absExact(long a, Place at) { if (a == long.MinValue) Trace.overflow(at); return System.Math.Abs(a); }
        public static int toIntExact(long a, Place at) { if (a != (int)a) Trace.overflow(at); return (int)a; }
        public static long multiplyHigh(long a, long b) => System.Math.BigMul(a, b, out _);
        public static long unsignedMultiplyHigh(long a, long b) => (long)System.Math.BigMul((ulong)a, (ulong)b, out _);
    }
    [Effect("none")]
    public static class Long {
        public static int numberOfLeadingZeros(long n) => BitOperations.LeadingZeroCount((ulong)n);
        public static int numberOfTrailingZeros(long n) => BitOperations.TrailingZeroCount(n);
        public static int bitCount(long n) => BitOperations.PopCount((ulong)n);
        public static long divideUnsigned(long a, long b) => (long)((ulong)a / (ulong)b);
        public static long remainderUnsigned(long a, long b) => (long)((ulong)a % (ulong)b);
        public static Str toUnsignedString(long n) => Str.of(((ulong)n).ToString(System.Globalization.CultureInfo.InvariantCulture));
        public static Str toString(long n) => Ops.text(n);
        public static int compare(long a, long b) => Ops.compare(a, b);
        public static long rotateLeft(long n, int by) => (long)BitOperations.RotateLeft((ulong)n, by);
        public static long rotateRight(long n, int by) => (long)BitOperations.RotateRight((ulong)n, by);
        public static long reverseBytes(long n) => System.Buffers.Binary.BinaryPrimitives.ReverseEndianness(n);
        public static int signum(long n) => System.Math.Sign(n);
    }
    [Effect("none")]
    public static class Integer {
        public static int compare(int a, int b) => Ops.compare(a, b);
        public static int highestOneBit(int n) => n == 0 ? 0 : (int)(1u << 31 >> BitOperations.LeadingZeroCount((uint)n));
        public static int bitCount(int n) => BitOperations.PopCount((uint)n);
        public static int numberOfLeadingZeros(int n) => BitOperations.LeadingZeroCount((uint)n);
        public static int numberOfTrailingZeros(int n) => BitOperations.TrailingZeroCount(n);
    }
    [Effect("none")]
    public static class Character {
        public static Str toString(int codepoint) { Span<byte> to = stackalloc byte[4]; return new Str(to[..new System.Text.Rune(codepoint).EncodeToUtf8(to)].ToArray()); }
    }
    [Effect("none")]
    public static class Boolean { public static Str toString(bool b) => Ops.text(b); }
    [Effect("none")]
    public static class Double {
        // The JVM keeps the bits of a number that is none here too.
        public static long doubleToRawLongBits(double d) => BitConverter.DoubleToInt64Bits(d);
        public static double longBitsToDouble(long n) => BitConverter.Int64BitsToDouble(n);
        public static bool isNaN(double d) => double.IsNaN(d);
        public static bool isFinite(double d) => double.IsFinite(d);
        public static bool isInfinite(double d) => double.IsInfinity(d);
        public static int compare(double a, double b) => a < b ? -1 : a > b ? 1 : Ops.compare(bits(a), bits(b));
        static long bits(double d) => double.IsNaN(d) ? 0x7ff8000000000000 : BitConverter.DoubleToInt64Bits(d);
    }
    [Effect("none")]
    public static class Float {
        public static int floatToRawIntBits(float f) => BitConverter.SingleToInt32Bits(f);
        public static float intBitsToFloat(int n) => BitConverter.Int32BitsToSingle(n);
        public static bool isNaN(float f) => float.IsNaN(f);
        public static bool isFinite(float f) => float.IsFinite(f);
        public static bool isInfinite(float f) => float.IsInfinity(f);
    }
}
