using System;
using System.Runtime.CompilerServices;
using System.Text;

namespace able.net {
    /** A String: UTF-8 bytes that nobody changes. The default value stands for the JVM's null. */
    [Effect("none")]
    public readonly struct Str : IEquatable<Str> {
        public readonly byte[] data;
        public readonly int start, length;
        public Str(byte[] data, int start, int length) { this.data = data; this.start = start; this.length = length; }
        public Str(byte[] data) : this(data, 0, data.Length) { }
        public static Str of(string text) => new(Encoding.UTF8.GetBytes(text));
        /** A part of it, which is a character's first byte to another's last. */
        public Str part(int from, int count) => new(data, start + from, count);
        internal StringRuneEnumeration runes() => new(this);
        public ReadOnlySpan<byte> bytes => new(data, start, length);
        public bool Equals(Str other) => bytes.SequenceEqual(other.bytes) && data == null == (other.data == null);
        public override bool Equals(object other) => other is Str s && Equals(s);
        public override int GetHashCode() { var h = new HashCode(); h.AddBytes(bytes); return h.ToHashCode(); }
        public override string ToString() => data == null ? "null" : Encoding.UTF8.GetString(bytes);
    }

    /** The characters of a text. */
    struct StringRuneEnumeration(Str text) {
        readonly Str text = text; int at; Rune current;
        public readonly StringRuneEnumeration GetEnumerator() => this;
        public readonly Rune Current => current;
        public bool MoveNext() {
            if (at >= text.length) return false;
            Rune.DecodeFromUtf8(text.bytes[at..], out current, out int n);
            at += n;
            return true;
        }
    }

    /** What a union has for a value if it is a number: the mark of the member (unions.go). */
    public static class Marks {
        public static readonly object m0 = new(), m1 = new(), m2 = new(), m3 = new(), m4 = new(), m5 = new(), m6 = new(), m7 = new(),
            m8 = new(), m9 = new(), m10 = new(), m11 = new(), m12 = new(), m13 = new(), m14 = new(), m15 = new();
    }

    /** What translated code needs besides instructions. */
    [Effect("none")]
    public static class Ops {
        public static object box(Str s) => s.data == null ? null : s;
        public static Str unbox(object o) => o == null ? default : (Str)o;
        // The two words of a union (unions.go).
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static object dataOf(Str s) => s.data;
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long bitsOf(Str s) => s.data == null ? long.MinValue : (long)s.length << 32 | (uint)s.start;
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long bitsOf(double d) => BitConverter.DoubleToInt64Bits(d);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long bitsOf(float f) => BitConverter.SingleToInt32Bits(f);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static double doubleOf(long bits) => BitConverter.Int64BitsToDouble(bits);
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static float floatOf(long bits) => BitConverter.Int32BitsToSingle((int)bits);
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static Str textOf(object value, long bits) => bits >= 0 && value is byte[] data ? new Str(data, (int)bits, (int)(bits >> 32)) : unbox(value);
        public static object objectOf(object value, long bits) => bits >= 0 && value is byte[] ? box(textOf(value, bits)) : value;
        public static bool present(Str s) => s.data != null;
        public static void noMethod(Str name) => throw new MissingMethodException(name.ToString());

        public static int compare(int a, int b) => a < b ? -1 : a == b ? 0 : 1;
        public static int compare(long a, long b) => a < b ? -1 : a == b ? 0 : 1;
        public static int compareUnsigned(int a, int b) => compare((long)(uint)a, (uint)b);
        public static int compareUnsigned(long a, long b) => (ulong)a < (ulong)b ? -1 : a == b ? 0 : 1;
        /** Of numbers that cannot be compared: less; compareG: more. */
        public static int compare(double a, double b) => a > b ? 1 : a == b ? 0 : -1;
        public static int compare(float a, float b) => a > b ? 1 : a == b ? 0 : -1;
        public static int compareG(double a, double b) => a < b ? -1 : a == b ? 0 : 1;
        public static int compareG(float a, float b) => a < b ? -1 : a == b ? 0 : 1;

        /** The upper half of the product of two numbers without a sign. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long high(long a, long b) => (long)Math.BigMul((ulong)a, (ulong)b, out _);

        /** What d = 2^k - 1 leaves of a number that is not negative (foldOf in divide.go says of which). */
        [MethodImpl(MethodImplOptions.AggressiveInlining)] public static long fold(long n, long d, int k) { long p = (n >> k) + (n & d); return p < d ? p : p - d; }

        // The JVM's division: the least number by -1 is itself.
        public static long div(long a, long b, Place at) { if (b == 0) Trace.zero(at); return b == -1 ? unchecked(-a) : a / b; }
        public static int div(int a, int b, Place at) { if (b == 0) Trace.zero(at); return b == -1 ? unchecked(-a) : a / b; }
        public static long rem(long a, long b, Place at) { if (b == 0) Trace.zero(at); return b == -1 ? 0 : a % b; }
        public static int rem(int a, int b, Place at) { if (b == 0) Trace.zero(at); return b == -1 ? 0 : a % b; }

        // Arithmetic that says where it overflows. addUp and addDown are for a
        // constant b that is not less than 0, or not more. RyuJIT leaves out the
        // test of an i32 if it knows the range of a; an i64 is compared with a,
        // because there is no instruction with a constant of 64 bits.
        const MethodImplOptions Inline = MethodImplOptions.AggressiveInlining;
        [MethodImpl(Inline)] public static int addUp(int a, int b, Place at) { if (a > int.MaxValue - b) Trace.overflow(at); return a + b; }
        [MethodImpl(Inline)] public static int addDown(int a, int b, Place at) { if (a < int.MinValue - b) Trace.overflow(at); return a + b; }
        [MethodImpl(Inline)] public static long addUp(long a, long b, Place at) { long r = unchecked(a + b); if (r < a) Trace.overflow(at); return r; }
        [MethodImpl(Inline)] public static long addDown(long a, long b, Place at) { long r = unchecked(a + b); if (r > a) Trace.overflow(at); return r; }
        [MethodImpl(Inline)] public static int add(int a, int b, Place at) => narrow((long)a + b, at);
        [MethodImpl(Inline)] public static int sub(int a, int b, Place at) => narrow((long)a - b, at);
        [MethodImpl(Inline)] public static int mul(int a, int b, Place at) => narrow((long)a * b, at);
        [MethodImpl(Inline)] static int narrow(long n, Place at) { if (n != (int)n) Trace.overflow(at); return (int)n; }
        [MethodImpl(Inline)] public static long add(long a, long b, Place at) { long r = unchecked(a + b); if (((a ^ r) & (b ^ r)) < 0) Trace.overflow(at); return r; }
        [MethodImpl(Inline)] public static long sub(long a, long b, Place at) { long r = unchecked(a - b); if (((a ^ b) & (a ^ r)) < 0) Trace.overflow(at); return r; }
        [MethodImpl(Inline)] public static long mul(long a, long b, Place at) { long high = Math.BigMul(a, b, out long low); if (high != low >> 63) Trace.overflow(at); return low; }
        [MethodImpl(Inline)] public static long addUnsigned(long a, long b, Place at) { long r = unchecked(a + b); if ((ulong)r < (ulong)a) Trace.overflow(at); return r; }
        [MethodImpl(Inline)] public static long subUnsigned(long a, long b, Place at) { if ((ulong)a < (ulong)b) Trace.overflow(at); return unchecked(a - b); }
        [MethodImpl(Inline)] public static long mulUnsigned(long a, long b, Place at) { if (Math.BigMul((ulong)a, (ulong)b, out ulong low) != 0) Trace.overflow(at); return (long)low; }

        /** Numerics.check: value, if it fits an integer of so many bits. */
        [MethodImpl(Inline)]
        public static long check(long value, int bits, int unsigned, Place at) {
            if (bits == 64) return value;
            long min = unsigned != 0 ? 0 : -(1L << (bits - 1));
            long max = unsigned != 0 ? (1L << bits) - 1 : (1L << (bits - 1)) - 1;
            if (value < min || value > max) Trace.overflow(at);
            return value;
        }

        public static Str text(long value) => Str.of(value.ToString(System.Globalization.CultureInfo.InvariantCulture));
        /** Of a bool. */
        public static Str text(bool value) => Str.of(value ? "true" : "false");

        static readonly Str nullText = Str.of("null");
        static void add(byte[] to, ref int at, Str part) { part.bytes.CopyTo(to.AsSpan(at)); at += part.length; }
        static Str shown(Str s) => s.data == null ? nullText : s;
        public static Str concat(Str a, Str b) => concat(a, b, Empty, Empty);
        public static Str concat(Str a, Str b, Str c) => concat(a, b, c, Empty);
        static readonly Str Empty = new(Array.Empty<byte>());
        public static Str concat(Str a, Str b, Str c, Str d) {
            a = shown(a); b = shown(b); c = shown(c); d = shown(d);
            byte[] to = new byte[checked(a.length + b.length + c.length + d.length)];
            int at = 0;
            add(to, ref at, a); add(to, ref at, b); add(to, ref at, c); add(to, ref at, d);
            return new Str(to);
        }
    }
}

namespace able.prog {
    using able.net;
    [Effect("none")]
    public static class UnicodeFold {
        // The errors are made elsewhere: RyuJIT expands this one into its callers.
        public static long fromCodepoint(long value) => (ulong)value <= 0x10ffff && (ulong)(value - 0xd800) > 0x7ff ? value : notChar(value);
        static long notChar(long value) => throw new KernelFailure(Str.of("StringEncodingError"),
            Str.of(value < 0 || value > 0x10ffff ? "codepoint must be within Unicode range 0..0x10FFFF" : "invalid Unicode codepoint " + value));
        /** The next character that differs only in case, round to the first again. */
        public static long next(long value) {
            int i = Array.BinarySearch(UnicodeFoldData.Mappings, value << 21);
            if (i < 0) i = ~i;
            return i < UnicodeFoldData.Mappings.Length && UnicodeFoldData.Mappings[i] >> 21 == value ? UnicodeFoldData.Mappings[i] & 0x1fffff : value;
        }
        /** The String of valid UTF-8 bytes. */
        public static Str decode(byte[] bytes, int size) {
            int bad = System.Text.Unicode.Utf8.IsValid(bytes.AsSpan(0, size)) ? -1 : 0;
            if (bad < 0) return new Str(bytes.AsSpan(0, size).ToArray());
            var left = bytes.AsSpan(0, size);
            while (Rune.DecodeFromUtf8(left, out _, out int used) == System.Buffers.OperationStatus.Done) { left = left[used..]; bad += used; }
            throw new KernelFailure(Str.of("StringEncodingError"), Str.of("invalid UTF-8 at byte " + bad));
        }
    }
}
