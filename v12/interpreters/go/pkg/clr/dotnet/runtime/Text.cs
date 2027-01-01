using System;
using System.Text;

namespace able.net {
    /** A String: UTF-8 bytes that nobody changes. The default value stands for the JVM's null. */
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

    /** What translated code needs besides instructions. */
    public static class Ops {
        public static object box(Str s) => s.data == null ? null : s;
        public static Str unbox(object o) => o == null ? default : (Str)o;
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

        // The JVM's division: the least number by -1 is itself.
        public static long div(long a, long b) => b == -1 ? unchecked(-a) : a / b;
        public static int div(int a, int b) => b == -1 ? unchecked(-a) : a / b;
        public static long rem(long a, long b) => b == -1 ? 0 : a % b;
        public static int rem(int a, int b) => b == -1 ? 0 : a % b;

        /** Numerics.check: value, if it fits an integer of so many bits. */
        public static long check(long value, int bits, int unsigned) {
            if (bits == 64) return value;
            long min = unsigned != 0 ? 0 : -(1L << (bits - 1));
            long max = unsigned != 0 ? (1L << bits) - 1 : (1L << (bits - 1)) - 1;
            if (value < min || value > max) throw new OverflowException();
            return value;
        }
        public static long check(long value, int bits, bool unsigned) => check(value, bits, unsigned ? 1 : 0);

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
    public static class UnicodeFold {
        public static long fromCodepoint(long value) {
            if (value < 0 || value > 0x10ffff) throw new KernelFailure(Str.of("StringEncodingError"), Str.of("codepoint must be within Unicode range 0..0x10FFFF"));
            if (value >= 0xd800 && value <= 0xdfff) throw new KernelFailure(Str.of("StringEncodingError"), Str.of("invalid Unicode codepoint " + value));
            return value;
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
