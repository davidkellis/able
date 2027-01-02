using System;
using System.Collections;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Numerics;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Threading;
using System.Threading.Tasks;
using able.net;
using able.prog;

// The functions of the library that have one body for each platform: time, the
// process, codings, hashes, numbers as text and atomic cells. Files are in
// HostFiles.cs and HostDirectories.cs, Strings in HostText.cs.
namespace able.host {
    [Effect("none")]
    public static class able_time {
        static readonly double tick = 1e9 / System.Diagnostics.Stopwatch.Frequency;
        public static long host_monotonic_nanos() => tick == 1 ? System.Diagnostics.Stopwatch.GetTimestamp() : (long)(System.Diagnostics.Stopwatch.GetTimestamp() * tick);
        public static long host_wall_nanos() => (DateTime.UtcNow - DateTime.UnixEpoch).Ticks * 100;
        /** A cancelled task returns early. */
        public static async Task host_sleep_nanos(long nanos) {
            if (nanos <= 0) return;
            long end = host_monotonic_nanos() + nanos;
            var self = Fiber.current;
            for (long left = nanos; left > 0 && !self.interrupted; left = end - host_monotonic_nanos())
                await Fiber.park(TimeSpan.FromMilliseconds(Math.Min(Math.Ceiling(left / 1e6), 1e9)));
        }
    }

    [Effect("none")]
    public static class able_os {
        // As on the JVM the changes stay in the program: "" is no such value.
        static readonly Dictionary<string, string> changed = [];
        static string environment(string name) {
            lock (changed) return changed.TryGetValue(name, out string value) ? value : Environment.GetEnvironmentVariable(name);
        }
        static Maybe<Str> text(string value) => value == null ? Maybe<Str>.nil() : Maybe<Str>.success(Str.of(value));
        static string temporary => environment("TMPDIR") is { Length: > 0 } value ? value : "/tmp";
        internal static Dictionary<string, string> all() {
            var values = new Dictionary<string, string>();
            foreach (DictionaryEntry entry in Environment.GetEnvironmentVariables()) values[(string)entry.Key] = (string)entry.Value;
            lock (changed) foreach (var (name, value) in changed) if (value == null) values.Remove(name); else values[name] = value;
            return values;
        }
        static Array<Str> change(Str name, string value) {
            string n = name.ToString();
            if (n.Length == 0 || n.Contains('=') || n.Contains('\0') || value != null && value.Contains('\0')) return Status.of("InvalidInput", "invalid environment variable", n);
            lock (changed) changed[n] = value;
            return Status.done;
        }
        internal static string temporaryDirectory => temporary;
        public static Maybe<Str> os_env(Str name) => text(environment(name.ToString()));
        public static Maybe<Str> os_home_dir() => text(environment("HOME") is { Length: > 0 } home ? home : null);
        public static Str os_temp_dir() => Str.of(temporary);
        public static Array<Str> os_java_set_env(Str name, Str value) => change(name, value.ToString());
        public static Array<Str> os_java_unset_env(Str name) => change(name, null);
        public static Array<Str> os_env_pairs() => new(all().OrderBy(e => e.Key, StringComparer.Ordinal).Select(e => Str.of(e.Key + "=" + e.Value)).ToArray());
        public static Array<Str> os_java_cwd() => Status.attempt(null, () => Str.of(Paths.real(Paths.directory)));
        public static Array<Str> os_java_chdir(Str path) => Status.attempt(path.ToString(), () => {
            if (path.length == 0) throw new HostFailure("NotFound", "no such file or directory");
            string next = Paths.real(Paths.resolve(path.ToString()));
            if (!Directory.Exists(next)) throw new HostFailure("NotADirectory", path + ": not a directory");
            if (access(next, 1) != 0) throw new HostFailure("PermissionDenied", path + ": permission denied");
            Paths.directory = next;
            return Str.of("");
        });
        [System.Runtime.InteropServices.DllImport("libc")] static extern int access(string path, int mode);
    }

    [Effect("none")]
    public static class able_encoding_base64 {
        public static Str encode(Array<byte> bytes) => Str.of(Convert.ToBase64String(Bytes.of(bytes)));
        public static Array<byte> encode_bytes(Array<byte> bytes) => new(encode(bytes).bytes.ToArray());
        public static Str encode_url(Array<byte> bytes) => Str.of(Convert.ToBase64String(Bytes.of(bytes)).Replace('+', '-').Replace('/', '_'));
        public static Str encode_url_unpadded(Array<byte> bytes) => Str.of(Convert.ToBase64String(Bytes.of(bytes)).Replace('+', '-').Replace('/', '_').TrimEnd('='));
    }
    [Effect("none")]
    public static class able_encoding_hex {
        public static Str encode(Array<byte> bytes) => Bytes.hex(Bytes.of(bytes));
        public static Str encode_upper(Array<byte> bytes) => Str.of(Convert.ToHexString(Bytes.of(bytes)));
    }
    [Effect("none")]
    public static class able_encoding_binary {
        public static long f64_bits(double value) => BitConverter.DoubleToInt64Bits(value);
        public static double f64_of_bits(long bits) => BitConverter.Int64BitsToDouble(bits);
        public static int f32_bits(float value) => BitConverter.SingleToInt32Bits(value);
        public static float f32_of_bits(int bits) => BitConverter.Int32BitsToSingle(bits);
    }
    static class Bytes {
        internal static ReadOnlySpan<byte> of(Array<byte> bytes) => bytes.data.AsSpan(0, bytes.len());
        internal static Str hex(ReadOnlySpan<byte> bytes) => Str.of(Convert.ToHexStringLower(bytes));
    }
    [Effect("none")]
    public static class able_hash_crc32 {
        static readonly uint[] table = Enumerable.Range(0, 256).Select(i => { uint c = (uint)i; for (int k = 0; k < 8; k++) c = (c & 1) != 0 ? 0xedb88320 ^ c >> 1 : c >> 1; return c; }).ToArray();
        public static uint checksum(Array<byte> bytes) {
            uint c = ~0u;
            foreach (byte b in Bytes.of(bytes)) c = table[(byte)(c ^ b)] ^ c >> 8;
            return ~c;
        }
    }
    [Effect("none")]
    public static class able_crypto_md5 {
        public static Str hex(Array<byte> bytes) => Bytes.hex(MD5.HashData(Bytes.of(bytes)));
        public static Str hex_string(Str value) => Bytes.hex(MD5.HashData(value.bytes));
    }
    [Effect("none")]
    public static class able_crypto_sha1 {
        public static Array<byte> digest(Array<byte> bytes) => new(SHA1.HashData(Bytes.of(bytes)));
        public static Array<byte> digest_string(Str value) => new(SHA1.HashData(value.bytes));
        public static Str hex(Array<byte> bytes) => Bytes.hex(SHA1.HashData(Bytes.of(bytes)));
        public static Str hex_string(Str value) => Bytes.hex(SHA1.HashData(value.bytes));
    }
    [Effect("none")]
    public static class able_crypto_sha256 {
        public static Array<byte> digest(Array<byte> bytes) => new(SHA256.HashData(Bytes.of(bytes)));
        public static Array<byte> digest_string(Str value) => new(SHA256.HashData(value.bytes));
        public static Str hex(Array<byte> bytes) => Bytes.hex(SHA256.HashData(Bytes.of(bytes)));
        public static Str hex_string(Str value) => Bytes.hex(SHA256.HashData(value.bytes));
    }
    [Effect("none")]
    public static class able_crypto_sha512 {
        public static Array<byte> digest(Array<byte> bytes) => new(SHA512.HashData(Bytes.of(bytes)));
        public static Array<byte> digest_string(Str value) => new(SHA512.HashData(value.bytes));
        public static Str hex(Array<byte> bytes) => Bytes.hex(SHA512.HashData(Bytes.of(bytes)));
        public static Str hex_string(Str value) => Bytes.hex(SHA512.HashData(value.bytes));
    }
    [Effect("none")]
    public static class able_crypto_hmac {
        public static Array<byte> sha256(Array<byte> key, Array<byte> message) => new(HMACSHA256.HashData(Bytes.of(key), Bytes.of(message)));
        public static Str sha256_hex(Array<byte> key, Array<byte> message) => Bytes.hex(HMACSHA256.HashData(Bytes.of(key), Bytes.of(message)));
        public static Array<byte> sha1(Array<byte> key, Array<byte> message) => new(HMACSHA1.HashData(Bytes.of(key), Bytes.of(message)));
        public static Array<byte> sha512(Array<byte> key, Array<byte> message) => new(HMACSHA512.HashData(Bytes.of(key), Bytes.of(message)));
        public static bool equal_bytes(Array<byte> a, Array<byte> b) => CryptographicOperations.FixedTimeEquals(Bytes.of(a), Bytes.of(b));
    }

    [Effect("none")]
    public static class able_text_format {
        // A float is m * 2^e, so its decimal digits are exact; a tie goes to even.
        static BigInteger scaled(double value, int power) {
            long bits = BitConverter.DoubleToInt64Bits(Math.Abs(value));
            int e = (int)(bits >> 52);
            BigInteger up = (bits & (1L << 52) - 1) | (e == 0 ? 0 : 1L << 52), down = BigInteger.One;
            e = Math.Max(e, 1) - 1075;
            if (e > 0) up <<= e; else down <<= -e;
            if (power > 0) up *= BigInteger.Pow(10, power); else down *= BigInteger.Pow(10, -power);
            var whole = BigInteger.DivRem(up, down, out var rest);
            int half = (rest * 2).CompareTo(down);
            return half > 0 || half == 0 && !whole.IsEven ? whole + 1 : whole;
        }
        public static Str float_fixed_digits(double value, int digits) {
            var whole = scaled(value, digits);
            string text = whole.ToString(CultureInfo.InvariantCulture).PadLeft(digits + 1, '0');
            if (digits > 0) text = text[..^digits] + "." + text[^digits..];
            return Str.of(value < 0 && !whole.IsZero ? "-" + text : text);
        }
        public static Str float_exponent_digits(double value, int digits) {
            int exponent = 0;
            string text = new('0', digits + 1);
            if (value != 0) {
                exponent = (int)Math.Floor(Math.Log10(Math.Abs(value)));
                while (true) {
                    text = scaled(value, digits - exponent).ToString(CultureInfo.InvariantCulture);
                    if (text.Length == digits + 1) break;
                    exponent += text.Length > digits + 1 ? 1 : -1;
                }
            }
            string mantissa = digits > 0 ? text[0] + "." + text[1..] : text;
            return Str.of((value < 0 ? "-" : "") + mantissa + "e" + (exponent < 0 ? "-" : "+") + Math.Abs(exponent).ToString("00", CultureInfo.InvariantCulture));
        }
    }

    // What a task wrote before is there for those that read the cell.
    [Effect("waits")]
    public static partial class able_concurrency {
        /** A cell alone on its cache lines. */
        [StructLayout(LayoutKind.Explicit, Size = 192)] struct Lonely { [FieldOffset(64)] public long value; }
        sealed class Cell(long value) : HostHandles.IoHandle { internal Lonely at = new() { value = value }; }
        static ref long of(HostHandles.IoHandle cell) => ref ((Cell)cell).at.value;
        static long number(bool b) => b ? 1 : 0;
        public static HostHandles.IoHandle atomic_i64_new(long value) => new Cell(value);
        public static long atomic_i64_load(HostHandles.IoHandle cell) => Volatile.Read(ref of(cell));
        public static void atomic_i64_store(HostHandles.IoHandle cell, long value) => Interlocked.Exchange(ref of(cell), value);
        public static long atomic_i64_swap(HostHandles.IoHandle cell, long value) => Interlocked.Exchange(ref of(cell), value);
        public static bool atomic_i64_cas(HostHandles.IoHandle cell, long expected, long next) => Interlocked.CompareExchange(ref of(cell), next, expected) == expected;
        public static long atomic_i64_fetch_add(HostHandles.IoHandle cell, long delta) => Interlocked.Add(ref of(cell), delta) - delta;
        public static HostHandles.IoHandle atomic_bool_new(bool value) => new Cell(number(value));
        public static bool atomic_bool_load(HostHandles.IoHandle cell) => atomic_i64_load(cell) != 0;
        public static void atomic_bool_store(HostHandles.IoHandle cell, bool value) => atomic_i64_store(cell, number(value));
        public static bool atomic_bool_swap(HostHandles.IoHandle cell, bool value) => atomic_i64_swap(cell, number(value)) != 0;
        public static bool atomic_bool_cas(HostHandles.IoHandle cell, bool expected, bool next) => atomic_i64_cas(cell, number(expected), number(next));
        public static bool take_cancellation() => Fiber.current.takeInterrupt();
        public static void restore_cancellation() => Fiber.current.interrupt();
    }
}
