using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Runtime.CompilerServices;
using System.Runtime.ExceptionServices;
using System.Threading;
using able.net;

namespace able.net {
    /** Starts a program. */
    public static class Launch {
        // As much as the JVM version gives main (deep recursion is ordinary in Able).
        const int Stack = 1 << 30;

        public static int run(string[] args, Action initialize, Action main) {
            able.prog.ProcessState.install(args);
            int code = 0;
            var thread = new Thread(() => {
                try { initialize(); main(); }
                catch (Exception error) { code = able.prog.Diagnostics.uncaught(error); }
            }, Stack);
            thread.Start();
            thread.Join();
            able.prog.Console.flush();
            return code;
        }
    }
}

namespace able.prog {
    public static class ProcessState {
        static Str[] args = [];
        internal static void install(string[] given) => args = Array.ConvertAll(given, Str.of);
        public static Str[] arguments() => (Str[])args.Clone();
    }

    public static class Diagnostics {
        /** Reports what no rescue caught, and returns the program's exit code. */
        internal static int uncaught(Exception error) {
            Console.flush();
            var output = System.Console.Error;
            object value = (error as Raised)?.value;
            if (value is Error raised) {
                output.WriteLine("runtime: " + raised.message());
                var seen = new HashSet<object>(ReferenceEqualityComparer.Instance) { raised };
                for (var next = raised.cause(); next.ok && seen.Add(next.value); next = next.value.cause())
                    output.WriteLine("caused by: " + next.value.message());
            } else if (error is DivideByZeroException) output.WriteLine("runtime: division by zero");
            else if (error is OverflowException) output.WriteLine("runtime: integer overflow");
            else output.WriteLine(error);
            return 1;
        }
    }

    /**
     * Standard output. Lines wait in a buffer, but not longer than about 200 ms;
     * a terminal gets each at once.
     */
    public static class Console {
        static readonly Stream stdout = System.Console.OpenStandardOutput();
        static readonly byte[] buffer = new byte[1 << 15];
        static readonly object door = new();
        static readonly bool terminal = !System.Console.IsOutputRedirected;
        static readonly Timer flusher = new(_ => flush());
        static int used;
        static bool waiting;

        public static void flush() { lock (door) { drain(); waiting = false; } }
        static void drain() {
            int n = used;
            used = 0;
            if (n > 0) try { stdout.Write(buffer, 0, n); } catch (IOException) { }
        }
        static void settle() {
            if (terminal) drain();
            else if (!waiting) { waiting = true; flusher.Change(200, Timeout.Infinite); }
        }
        /** What a program writes to its standard output as a stream. */
        internal static void write(ReadOnlySpan<byte> bytes) {
            lock (door) {
                if (bytes.Length > buffer.Length - used) drain();
                if (bytes.Length > buffer.Length) stdout.Write(bytes);
                else { bytes.CopyTo(buffer.AsSpan(used)); used += bytes.Length; settle(); }
            }
        }
        static void line(ReadOnlySpan<byte> text) {
            lock (door) {
                if (text.Length >= buffer.Length - used) drain();
                if (text.Length >= buffer.Length) {
                    try { stdout.Write(text); } catch (IOException) { }
                } else {
                    text.CopyTo(buffer.AsSpan(used));
                    used += text.Length;
                }
                if (used == buffer.Length) drain();
                buffer[used++] = (byte)'\n';
                settle();
            }
        }
        public static void println(Str text) => line(text.bytes);
        public static void println(long value) {
            Span<byte> text = stackalloc byte[24];
            value.TryFormat(text, out int n, default, CultureInfo.InvariantCulture);
            line(text[..n]);
        }
        public static void println(double value) {
            Span<byte> text = stackalloc byte[FloatDisplay.Most];
            line(text[..FloatDisplay.write(value, text)]);
        }
        public static void println(float value) {
            Span<byte> text = stackalloc byte[FloatDisplay.Most];
            line(text[..FloatDisplay.write(value, text)]);
        }
        public static void println(bool value) => line(value ? "true"u8 : "false"u8);
    }

    /**
     * The Display of floats (spec 14.1.7): the shortest digits that read back as
     * the same value, plain with a fraction from 1e-4 up to 1e16, otherwise d.ddde-x.
     */
    public static class FloatDisplay {
        internal const int Most = 40;
        public static Str format(double value) { Span<byte> t = stackalloc byte[Most]; return new Str(t[..write(value, t)].ToArray()); }
        public static Str format(float value) { Span<byte> t = stackalloc byte[Most]; return new Str(t[..write(value, t)].ToArray()); }

        internal static int write(double value, Span<byte> to) {
            if (special(value, to, out int n)) return n;
            Span<byte> text = stackalloc byte[32];
            double abs = double.Abs(value);
            // "R" gives the shortest digits; its layout changes with the size.
            abs.TryFormat(text, out int length, "R", CultureInfo.InvariantCulture);
            return layout(value < 0, text[..length], abs >= 1e-4 && abs < 1e16, to);
        }
        internal static int write(float value, Span<byte> to) {
            if (special(value, to, out int n)) return n;
            Span<byte> text = stackalloc byte[32];
            float abs = float.Abs(value);
            abs.TryFormat(text, out int length, "R", CultureInfo.InvariantCulture);
            return layout(value < 0, text[..length], abs >= 1e-4f && abs < 1e16f, to);
        }
        static bool special(double value, Span<byte> to, out int n) {
            ReadOnlySpan<byte> text = double.IsNaN(value) ? "NaN"u8 : double.IsInfinity(value) ? value < 0 ? "-inf"u8 : "inf"u8
                : value == 0 ? double.IsNegative(value) ? "-0.0"u8 : "0.0"u8 : default;
            text.CopyTo(to);
            n = text.Length;
            return n > 0;
        }

        /** Lays out digits that came as "123.45", "0.0012" or "1.2E-05". */
        static int layout(bool negative, ReadOnlySpan<byte> text, bool plain, Span<byte> to) {
            Span<byte> digits = stackalloc byte[32];
            int count = 0, point = 0, exponent = 0;
            bool fraction = false;
            for (int i = 0; i < text.Length; i++) {
                byte c = text[i];
                if (c == '.') fraction = true;
                else if (c == 'E') { exponent = int.Parse(text[(i + 1)..], NumberStyles.AllowLeadingSign, CultureInfo.InvariantCulture); break; }
                else if (count == 0 && c == '0') { if (fraction) point--; }
                else { digits[count++] = c; if (!fraction) point++; }
            }
            while (count > 1 && digits[count - 1] == '0') count--;
            exponent += point - 1; // of the first digit
            int at = 0;
            if (negative) to[at++] = (byte)'-';
            if (!plain) {
                to[at++] = digits[0];
                if (count > 1) { to[at++] = (byte)'.'; digits[1..count].CopyTo(to[at..]); at += count - 1; }
                to[at++] = (byte)'e';
                exponent.TryFormat(to[at..], out int n, default, CultureInfo.InvariantCulture);
                return at + n;
            }
            if (exponent < 0) {
                to[at++] = (byte)'0'; to[at++] = (byte)'.';
                for (int k = -1; k > exponent; k--) to[at++] = (byte)'0';
                digits[..count].CopyTo(to[at..]);
                return at + count;
            }
            for (int k = 0; k <= exponent; k++) to[at++] = k < count ? digits[k] : (byte)'0';
            to[at++] = (byte)'.';
            if (count <= exponent + 1) { to[at++] = (byte)'0'; return at; }
            digits[(exponent + 1)..count].CopyTo(to[at..]);
            return at + count - exponent - 1;
        }
    }
}
