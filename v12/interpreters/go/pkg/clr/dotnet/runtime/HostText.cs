using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Globalization;
using System.Text;
using able.net;

// able.text.string and able.numbers.parse: positions are bytes here, which the
// functions hide.

namespace able.net {
    /** Collects a text in UTF-8. */
    [Effect("none")]
    public sealed class TextBuffer {
        byte[] data = new byte[32];
        int used;
        void room(int more) { if (more > data.Length - used) Array.Resize(ref data, able.prog.Limits.arrayRoom((long)used + more, data.Length)); }
        public void add(ReadOnlySpan<byte> bytes) { room(bytes.Length); bytes.CopyTo(data.AsSpan(used)); used += bytes.Length; }
        public void add(byte b) { room(1); data[used++] = b; }
        public void add(Rune rune) { room(4); used += rune.EncodeToUtf8(data.AsSpan(used)); }
        public int length => used;
        public Str take() => new(data.AsSpan(0, used).ToArray());
    }
}

namespace able.host {
    [Effect("none")]
    public static class able_text_string {
        static bool space(int c) => c <= 32 ? c == 32 || c >= 9 && c <= 13
            : c >= 133 && (c == 133 || c == 160 || c == 5760 || c >= 8192 && c <= 8202 || c == 8232 || c == 8233 || c == 8239 || c == 8287 || c == 12288);
        static int first(ReadOnlySpan<byte> b) {
            int i = 0;
            while (i < b.Length) { Rune.DecodeFromUtf8(b[i..], out var c, out int n); if (!space(c.Value)) break; i += n; }
            return i;
        }
        static int last(ReadOnlySpan<byte> b) {
            int end = b.Length;
            while (end > 0) { Rune.DecodeLastFromUtf8(b[..end], out var c, out int n); if (!space(c.Value)) break; end -= n; }
            return end;
        }
        static long chars(ReadOnlySpan<byte> b) { long n = 0; foreach (byte x in b) if ((x & 0xc0) != 0x80) n++; return n; }

        public static long string_byte_length(Str value) => value.length;
        public static bool string_contains(Str value, Str needle) => value.bytes.IndexOf(needle.bytes) >= 0;
        public static bool string_starts_with(Str value, Str prefix) => value.bytes.StartsWith(prefix.bytes);
        public static bool string_ends_with(Str value, Str suffix) => value.bytes.EndsWith(suffix.bytes);
        public static Array<Str> string_split_nonempty(Str value, Str delimiter) {
            var b = value.bytes; var d = delimiter.bytes;
            int count = d.Length == 1 ? b.Count(d[0]) : b.Count(d);
            var parts = new Str[count + 1];
            int start = 0;
            for (int i = 0; i < count; i++) {
                int n = d.Length == 1 ? b[start..].IndexOf(d[0]) : b[start..].IndexOf(d);
                parts[i] = value.part(start, n);
                start += n + d.Length;
            }
            parts[count] = value.part(start, b.Length - start);
            return new Array<Str>(parts);
        }
        // A position in a String counts bytes here. Every String holds valid UTF-8 from
        // the moment it is made, so the first byte tells how many follow.
        [Effect("none natural")] public static int string_cursor_end(Str value) => value.length;
        [Effect("none natural"), MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static int string_cursor_at(Str value, int position) {
            var d = value.data;
            int i = value.start + position, c = d[i];
            if (c < 0x80) return c;
            // The bytes that follow are there: no more tests of the index.
            ref byte b = ref Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), i);
            int second = Unsafe.Add(ref b, 1) & 0x3f;
            if (c < 0xe0) return (c & 0x1f) << 6 | second;
            int third = Unsafe.Add(ref b, 2) & 0x3f;
            if (c < 0xf0) return (c & 0x0f) << 12 | second << 6 | third;
            return (c & 0x07) << 18 | second << 12 | third << 6 | Unsafe.Add(ref b, 3) & 0x3f;
        }
        [Effect("none natural"), MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static int string_cursor_width(int c) => c < 0x80 ? 1 : c < 0x800 ? 2 : c < 0x10000 ? 3 : 4;
        public static long string_cursor_count(Str value, int position, int limit) => chars(value.bytes[position..limit]);

        public static Str string_trim(Str value, bool leading, bool trailing) {
            int start = leading ? first(value.bytes) : 0;
            int end = trailing ? start + last(value.bytes[start..]) : value.length;
            return value.part(start, end - start);
        }
        public static bool string_is_blank(Str value) => first(value.bytes) == value.length;
        public static Maybe<Str> string_strip(Str value, Str affix, bool prefix) =>
            prefix ? value.bytes.StartsWith(affix.bytes) ? Maybe<Str>.success(value.part(affix.length, value.length - affix.length)) : default
                : value.bytes.EndsWith(affix.bytes) ? Maybe<Str>.success(value.part(0, value.length - affix.length)) : default;
        public static Str string_replace_first(Str value, Str old, Str replacement) {
            int at = old.length == 0 ? -1 : value.bytes.IndexOf(old.bytes);
            return at < 0 ? value : Ops.concat(value.part(0, at), replacement, value.part(at + old.length, value.length - at - old.length));
        }
        public static Str string_map_case(Str value, bool upper) {
            var to = new TextBuffer();
            bool same = true;
            foreach (var c in value.runes()) { var m = upper ? Rune.ToUpperInvariant(c) : Rune.ToLowerInvariant(c); same &= m == c; to.add(m); }
            return same ? value : to.take();
        }
        public static Str string_repeat(Str value, long count) {
            var to = new byte[able.prog.Limits.textLength(value.length * count)];
            for (int i = 0; i < count; i++) value.bytes.CopyTo(to.AsSpan(i * value.length));
            return new Str(to);
        }
        public static Str string_pad(Str value, long width, int fill, bool at_start) {
            long missing = width - chars(value.bytes);
            if (missing <= 0) return value;
            var to = new TextBuffer();
            if (!at_start) to.add(value.bytes);
            for (long i = 0; i < missing; i++) to.add(new Rune(fill));
            if (at_start) to.add(value.bytes);
            return to.take();
        }
        public static Array<Str> string_split_limit(Str value, Str delimiter, long max_parts) {
            var parts = new Array<Str>(0);
            int start = 0;
            while (parts.size < max_parts - 1) {
                int n = value.bytes[start..].IndexOf(delimiter.bytes);
                if (n < 0) break;
                parts.push(value.part(start, n));
                start += n + delimiter.length;
            }
            parts.push(value.part(start, value.length - start));
            return parts;
        }
        public static Array<Str> string_split_whitespace(Str value) {
            var parts = new Array<Str>(0);
            var b = value.bytes;
            int i = first(b);
            while (i < b.Length) {
                int start = i;
                while (i < b.Length) { Rune.DecodeFromUtf8(b[i..], out var c, out int n); if (space(c.Value)) break; i += n; }
                parts.push(value.part(start, i - start));
                i += first(b[i..]);
            }
            return parts;
        }
        public static Array<Str> string_lines(Str value) {
            var parts = new Array<Str>(0);
            var b = value.bytes;
            for (int start = 0; start < b.Length;) {
                int n = b[start..].IndexOf((byte)10);
                if (n < 0) { parts.push(value.part(start, b.Length - start)); break; }
                parts.push(value.part(start, n > 0 && b[start + n - 1] == 13 ? n - 1 : n));
                start += n + 1;
            }
            return parts;
        }
        public static bool __able_string_trim_matches(Str value, Str affix, bool leading, bool trailing, bool prefix) {
            var trimmed = string_trim(value, leading, trailing);
            return prefix ? trimmed.bytes.StartsWith(affix.bytes) : trimmed.bytes.EndsWith(affix.bytes);
        }
        static int find(Str value, Str needle, bool last) => last ? value.bytes.LastIndexOf(needle.bytes) : value.bytes.IndexOf(needle.bytes);
        public static long string_index_bytes(Str value, Str needle, bool last) => find(value, needle, last);
        public static long string_index_chars(Str value, Str needle, bool last) { int at = find(value, needle, last); return at < 0 ? -1 : chars(value.bytes[..at]); }
        static bool edge(Str value, long at) => at == value.length || at < value.length && (value.bytes[(int)at] & 0xc0) != 0x80;
        public static Maybe<Str> string_slice_bytes(Str value, long start, long length) {
            if (length < 0) length = Math.Max(0, value.length - start);
            return start <= value.length && length <= value.length - start && edge(value, start) && edge(value, start + length)
                ? Maybe<Str>.success(value.part((int)start, (int)length)) : default;
        }
        /** The byte after so many characters, or -1 behind the end. */
        static int after(ReadOnlySpan<byte> b, long count) {
            if (count > b.Length) return -1;
            int i = 0;
            for (; count > 0; count--) {
                if (i >= b.Length) return -1;
                i++;
                while (i < b.Length && (b[i] & 0xc0) == 0x80) i++;
            }
            return i;
        }
        public static Maybe<Str> string_slice_chars(Str value, long start, long length) {
            int from = after(value.bytes, start);
            if (from < 0) return default;
            int n = length < 0 ? value.length - from : after(value.bytes[from..], length);
            return n < 0 ? default : Maybe<Str>.success(value.part(from, n));
        }
    }

    [Effect("none")]
    public static class able_numbers_parse {
        static double nearest(string text, bool single) => single ? float.Parse(text, CultureInfo.InvariantCulture) : double.Parse(text, CultureInfo.InvariantCulture);
        public static double host_parse_float(Str text, bool single) => nearest(text.ToString(), single);
        /** The finite value of plain decimal text. */
        public static Option<double> host_parse_float_fast(Str text, bool single) {
            var b = text.bytes;
            int i = b.Length > 0 && b[0] is (byte)'+' or (byte)'-' ? 1 : 0;
            int digits(ReadOnlySpan<byte> b) { int from = i; while (i < b.Length && b[i] is >= (byte)'0' and <= (byte)'9') i++; return i - from; }
            int mantissa = digits(b);
            if (i < b.Length && b[i] == '.') { i++; mantissa += digits(b); }
            if (mantissa == 0) return default;
            if (i < b.Length && b[i] is (byte)'e' or (byte)'E') {
                i++;
                if (i < b.Length && b[i] is (byte)'+' or (byte)'-') i++;
                if (digits(b) == 0) return default;
            }
            if (i != b.Length) return default;
            double value = nearest(text.ToString(), single);
            return double.IsInfinity(value) ? default : Option<double>.success(value);
        }
        public static Option<long> host_parse_integer(Str text, int radix, long min, long max) {
            var b = text.bytes;
            if (b.Length == 0 || radix < 2 || radix > 36) return default;
            int i = 0;
            bool negative = b[0] == '-';
            if (b[0] == '+' || negative) {
                if (b.Length == 1 || negative && min >= 0) return default;
                i = 1;
            }
            // Counted below zero, so the least i64 is no special case.
            long limit = negative ? min : -max, cutoff = limit / radix, result = 0;
            for (; i < b.Length; i++) {
                int c = b[i];
                int digit = c >= '0' && c <= '9' ? c - '0' : c >= 'a' && c <= 'z' ? c - 'a' + 10 : c >= 'A' && c <= 'Z' ? c - 'A' + 10 : 99;
                if (digit >= radix || result < cutoff) return default;
                result *= radix;
                if (result < limit + digit) return default;
                result -= digit;
            }
            return Option<long>.success(negative ? result : -result);
        }
    }

    // The functions whose result is exact. The others (sin, pow, ...) are the
    // JVM's StrictMath, digit by digit, which .NET does not have.
    [Effect("none")]
    public static class able_math {
        public static double host_floor(double value) => Math.Floor(value);
        public static double host_ceil(double value) => Math.Ceiling(value);
        public static double host_trunc(double value) => Math.Truncate(value);
        public static double host_abs(double value) => Math.Abs(value);
        public static double host_min(double a, double b) => Math.Min(a, b);
        public static double host_max(double a, double b) => Math.Max(a, b);
        public static double host_copysign(double magnitude, double sign) => Math.CopySign(magnitude, sign);
        public static double host_fma(double a, double b, double c) => Math.FusedMultiplyAdd(a, b, c);
        /** To the next integer, halves away from zero. */
        public static double host_round(double value) => Math.Round(value, MidpointRounding.AwayFromZero);
    }
}
