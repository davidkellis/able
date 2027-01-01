using System;
using System.Numerics;
using System.Runtime.CompilerServices;
using able.net;

namespace able.prog {
    [Effect("none")]
    public static class Numerics {
        public static long check(long value, int bits, bool unsigned, Place at) => Ops.check(value, bits, unsigned ? 1 : 0, at);
        public static long shiftErrorCount(long count) => count != (int)count ? 0 : count;
        public static long shiftErrorCount(long left, long count) => shiftErrorCount(count);
        public static long shiftErrorCountText(Str count) => long.TryParse(count.ToString(), System.Globalization.NumberStyles.AllowLeadingSign, null, out long n) ? shiftErrorCount(n) : 0;
        public static Str shiftErrorMessage(long shift) => Str.of("shift " + shift + " out of range");
        public static Str overflowOperation(ArithmeticException error) => Str.of(error.Message == "ratio overflow" ? "ratio overflow" : "integer overflow");

        public static long castInteger(long value, int bits, bool unsigned) =>
            bits == 64 ? value : unsigned ? value & ((1L << bits) - 1) : value << (64 - bits) >> (64 - bits);
        public static long add(long a, long b, int bits, bool unsigned, Place at) =>
            bits != 64 ? check(a + b, bits, unsigned, at) : unsigned ? Ops.addUnsigned(a, b, at) : Ops.add(a, b, at);
        public static long subtract(long a, long b, int bits, bool unsigned, Place at) =>
            bits != 64 ? check(a - b, bits, unsigned, at) : unsigned ? Ops.subUnsigned(a, b, at) : Ops.sub(a, b, at);
        public static long multiply(long a, long b, int bits, bool unsigned, Place at) =>
            bits != 64 ? check(a * b, bits, unsigned, at) : unsigned ? Ops.mulUnsigned(a, b, at) : Ops.mul(a, b, at);
        /** As the JVM's: through a float when the value has more than 52 bits. */
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        public static long truncatedQuotient(long value, long divisor) =>
            (ulong)(value + (1L << 52)) >> 53 == 0 ? value / divisor : saturated((double)value / divisor);
        static long saturated(double value) => double.IsNaN(value) ? 0 : value >= 9223372036854775808.0 ? long.MaxValue : value <= -9223372036854775808.0 ? long.MinValue : (long)value;
        public static long negate(long value, int bits, bool unsigned, Place at) {
            if (unsigned ? value != 0 : value == long.MinValue) Trace.overflow(at);
            return check(-value, bits, unsigned, at);
        }
        public static long wrapping(long a, long b, int bits, bool unsigned, int op) => castInteger(op == 0 ? a + b : op == 1 ? a - b : a * b, bits, unsigned);
        static long exact(long a, long b, int bits, bool unsigned, int op) =>
            op == 0 ? add(a, b, bits, unsigned, 0) : op == 1 ? subtract(a, b, bits, unsigned, 0) : multiply(a, b, bits, unsigned, 0);
        /** An object with the number, or null. */
        public static object @checked(long a, long b, int bits, bool unsigned, int op) {
            try { return exact(a, b, bits, unsigned, op); } catch (OverflowException) { return null; }
        }
        public static long saturating(long a, long b, int bits, bool unsigned, int op) {
            try { return exact(a, b, bits, unsigned, op); } catch (OverflowException) {
                if (unsigned) return op == 1 ? 0 : bits == 64 ? -1L : (1L << bits) - 1;
                bool negative = op == 2 ? a < 0 != b < 0 : a < 0;
                return negative ? bits == 64 ? long.MinValue : -(1L << (bits - 1)) : bits == 64 ? long.MaxValue : (1L << (bits - 1)) - 1;
            }
        }
        public static double unsignedDouble(long value) => value >= 0 ? value : (double)(value >>> 1) * 2 + (value & 1);
        public static long[] ratioParts(double value) {
            if (!double.IsFinite(value)) throw new ArithmeticException("cannot convert non-finite float to Ratio");
            long raw = BitConverter.DoubleToInt64Bits(value);
            int encoded = (int)((raw >>> 52) & 2047);
            long magnitude = raw & ((1L << 52) - 1);
            if (encoded != 0) magnitude |= 1L << 52;
            if (magnitude == 0) return [0, 1];
            int exponent = (encoded == 0 ? -1022 : encoded - 1023) - 52, factors = BitOperations.TrailingZeroCount(magnitude);
            magnitude >>>= factors;
            exponent += factors;
            bool negative = raw < 0;
            if (exponent >= 0) {
                int width = 64 - BitOperations.LeadingZeroCount((ulong)magnitude) + exponent;
                if (width > 63 && !(negative && magnitude == 1 && exponent == 63)) throw new OverflowException("ratio overflow");
                long numerator = magnitude << exponent;
                return [negative ? -numerator : numerator, 1];
            }
            if (-exponent >= 63) throw new OverflowException("ratio overflow");
            return [negative ? -magnitude : magnitude, 1L << -exponent];
        }
        public static long floatToUnsigned(double value, Place at) {
            double whole = Math.Truncate(value);
            if (!double.IsFinite(value) || whole < 0 || whole >= 18446744073709551616.0) Trace.overflow(at);
            return (long)(ulong)whole;
        }
        public static long charPlace(long point) => point < 0xD800 ? point : point - 0x800;
        public static long charAt(long place) => place < 0xD800 ? place : place + 0x800;
        public static long charBefore(long point) => point == 0xE000 ? 0xD7FF : point - 1;
        public static long charPartEnd(long start, long end, bool descending) => start < 0xD800 == end < 0xD800 ? end : descending ? 0xE000 : 0xD7FF;
        public static bool rangeEmpty(long start, long end, bool inclusive, long step, bool unsigned) {
            int order = unsigned ? Ops.compareUnsigned(start, end) : Ops.compare(start, end);
            if (step < 0) order = -order;
            return step == 0 || (inclusive ? order > 0 : order >= 0);
        }
        public static long rangeLast(long start, long end, bool inclusive, long step) {
            long distance = step > 0 ? end - start : start - end;
            if (!inclusive) distance--;
            if (step != 1 && step != -1) distance -= (long)((ulong)distance % (ulong)(step < 0 ? -step : step));
            return step > 0 ? start + distance : start - distance;
        }
        public static long shiftRight(long value, long count, int bits, bool unsigned) => unsigned ? value >>> (int)count : value >> (int)count;
        public static long shiftLeft(long value, long count, int bits, bool unsigned) => castInteger(value << (int)count, bits, unsigned);
        public static Str format(double value) => FloatDisplay.format(value);
        public static Str format(float value) => FloatDisplay.format(value);
    }

    /** 128 bits; whether they have a sign is a matter of Able's type. */
    [Effect("none")]
    public sealed class WideInteger(long high, long low) : IEquatable<WideInteger> {
        public readonly long high = high, low = low;
        public static readonly WideInteger ZERO = new(0, 0), ONE = new(0, 1), MIN = new(long.MinValue, 0), MAX = new(long.MaxValue, -1), UMAX = new(-1, -1);
        Int128 signed => new((ulong)high, (ulong)low);
        UInt128 bits => new((ulong)high, (ulong)low);
        static WideInteger of(Int128 v) => new((long)(v >> 64), (long)(ulong)v);
        static WideInteger of(UInt128 v) => new((long)(ulong)(v >> 64), (long)(ulong)v);
        public bool Equals(WideInteger other) => other != null && high == other.high && low == other.low;
        public override bool Equals(object other) => other is WideInteger w && Equals(w);
        public override int GetHashCode() => HashCode.Combine(high, low);

        public static WideInteger of(long high, long low) => new(high, low);
        public static WideInteger fromLong(long value, bool unsigned) => new(unsigned ? 0 : value >> 63, value);
        public static bool zero(WideInteger value) => (value.high | value.low) == 0;
        public static int compare(WideInteger a, WideInteger b, bool unsigned) => unsigned ? a.bits.CompareTo(b.bits) : a.signed.CompareTo(b.signed);
        public static int compareMixed(WideInteger a, WideInteger b, bool leftUnsigned) => (leftUnsigned ? b.high < 0 : a.high < 0) ? leftUnsigned ? 1 : -1 : compare(a, b, true);
        public static WideInteger add(WideInteger a, WideInteger b, bool unsigned) => unsigned ? of(checked(a.bits + b.bits)) : of(checked(a.signed + b.signed));
        public static WideInteger subtract(WideInteger a, WideInteger b, bool unsigned) => unsigned ? of(checked(a.bits - b.bits)) : of(checked(a.signed - b.signed));
        public static WideInteger multiply(WideInteger a, WideInteger b, bool unsigned) => unsigned ? of(checked(a.bits * b.bits)) : of(checked(a.signed * b.signed));
        public static WideInteger negateBits(WideInteger value) => of(unchecked(-value.signed));
        public static WideInteger negate(WideInteger value, bool unsigned) {
            if (unsigned ? !zero(value) : value.signed == Int128.MinValue) throw new OverflowException();
            return negateBits(value);
        }
        public static WideInteger wrapping(WideInteger a, WideInteger b, int operation) =>
            of(unchecked(operation == 0 ? a.bits + b.bits : operation == 1 ? a.bits - b.bits : a.bits * b.bits));
        static WideInteger exact(WideInteger a, WideInteger b, bool unsigned, int operation) =>
            operation == 0 ? add(a, b, unsigned) : operation == 1 ? subtract(a, b, unsigned) : multiply(a, b, unsigned);
        public static WideInteger @checked(WideInteger a, WideInteger b, bool unsigned, int operation) {
            try { return exact(a, b, unsigned, operation); } catch (OverflowException) { return null; }
        }
        public static WideInteger saturating(WideInteger a, WideInteger b, bool unsigned, int operation) {
            try { return exact(a, b, unsigned, operation); } catch (OverflowException) {
                if (unsigned) return operation == 1 ? ZERO : UMAX;
                return (operation == 2 ? a.high < 0 != b.high < 0 : a.high < 0) ? MIN : MAX;
            }
        }
        public static WideInteger and(WideInteger a, WideInteger b) => new(a.high & b.high, a.low & b.low);
        public static WideInteger or(WideInteger a, WideInteger b) => new(a.high | b.high, a.low | b.low);
        public static WideInteger xor(WideInteger a, WideInteger b) => new(a.high ^ b.high, a.low ^ b.low);
        public static WideInteger not(WideInteger value) => new(~value.high, ~value.low);
        static KernelFailure badShift(long count) => new(Str.of("ShiftOutOfRangeError"), Ops.text(count));
        public static int shiftCount(WideInteger value) {
            if (value.high != 0 || (ulong)value.low >= 128) throw badShift(value.high == value.low >> 63 ? value.low : 0);
            return (int)value.low;
        }
        public static WideInteger shiftRight(WideInteger value, long count, bool unsigned) {
            if (count < 0 || count >= 128) throw badShift(count);
            return unsigned ? of(value.bits >> (int)count) : of(value.signed >> (int)count);
        }
        public static WideInteger shiftLeft(WideInteger value, long count, bool unsigned) {
            if (count < 0 || count >= 128) throw badShift(count);
            return of(value.bits << (int)count);
        }
        public static long exponent(long value) => value >= 0 ? value : long.MaxValue - 1 | value & 1;
        public static long exponent(WideInteger value, bool unsigned) =>
            !unsigned && value.high < 0 ? -1 : value.high == 0 ? exponent(value.low) : long.MaxValue - 1 | value.low & 1;
        public static long powUnsigned(long value, long exponent) {
            var result = pow(new WideInteger(0, value), exponent, true);
            if (result.high != 0) throw new OverflowException();
            return result.low;
        }
        public static WideInteger pow(WideInteger value, long exponent, bool unsigned) {
            if (exponent < 0) throw new KernelFailure(Str.of("NegativeExponentError"), Str.of("negative exponent"));
            if (exponent == 0) return ONE;
            if (zero(value)) return ZERO;
            if (value.high == 0 && value.low == 1) return ONE;
            if (!unsigned && value.high == -1 && value.low == -1) return (exponent & 1) == 0 ? ONE : value;
            WideInteger result = ONE, power = value;
            while (true) {
                if ((exponent & 1) != 0) result = multiply(result, power, unsigned);
                exponent >>>= 1;
                if (exponent == 0) return result;
                power = multiply(power, power, unsigned);
            }
        }
        public static Str format(WideInteger value, bool unsigned) => Str.of(unsigned ? value.bits.ToString() : value.signed.ToString());
        public static WideInteger fromFloat(double value, bool unsigned, Place at) {
            double whole = Math.Truncate(value), limit = unsigned ? 340282366920938463463374607431768211456.0 : 170141183460469231731687303715884105728.0;
            if (!(whole < limit && whole >= (unsigned ? 0 : -limit))) Trace.overflow(at);
            return unsigned ? of((UInt128)whole) : of((Int128)whole);
        }
        /** Rounded once; .NET goes through a double to a float. */
        static double rounded(WideInteger value, bool unsigned, int precision) {
            bool negative = !unsigned && value.high < 0;
            var n = negative ? (UInt128)(-value.signed) : value.bits;
            int shift = 128 - (int)UInt128.LeadingZeroCount(n) - precision;
            double result = (double)(ulong)n;
            if (shift > 0) {
                ulong mantissa = (ulong)(n >> shift);
                UInt128 half = UInt128.One << (shift - 1), rest = n & ((half << 1) - 1);
                if (rest > half || rest == half && (mantissa & 1) != 0) mantissa++;
                result = Math.ScaleB(mantissa, shift);
            }
            return negative ? -result : result;
        }
        public static double toDouble(WideInteger value, bool unsigned) => rounded(value, unsigned, 53);
        public static float toFloat(WideInteger value, bool unsigned) => (float)rounded(value, unsigned, 24);

        /** Euclidean: the remainder is never negative. */
        internal static (WideInteger, WideInteger) divide(WideInteger a, WideInteger b, bool unsigned, bool quotient) {
            if (zero(b)) throw new KernelFailure(Str.of("DivisionByZeroError"), Str.of("division by zero"));
            if (unsigned) { var (p, s) = UInt128.DivRem(a.bits, b.bits); return (of(p), of(s)); }
            if (b.signed == -1) {
                if (quotient && a.signed == Int128.MinValue) throw new OverflowException();
                return (negateBits(a), ZERO);
            }
            var (q, r) = Int128.DivRem(a.signed, b.signed);
            if (r < 0) { if (b.signed > 0) { q -= 1; r += b.signed; } else { q += 1; r -= b.signed; } }
            return (of(q), of(r));
        }
    }

    [Effect("none")]
    public sealed class WideDivision {
        public readonly WideInteger quotient_, remainder_;
        WideDivision((WideInteger, WideInteger) pair) { (quotient_, remainder_) = pair; }
        public static WideDivision divide(WideInteger dividend, WideInteger divisor, bool unsigned) => new(WideInteger.divide(dividend, divisor, unsigned, true));
        public static WideInteger quotient(WideInteger dividend, WideInteger divisor, bool unsigned) => WideInteger.divide(dividend, divisor, unsigned, true).Item1;
        public static WideInteger remainder(WideInteger dividend, WideInteger divisor, bool unsigned) => WideInteger.divide(dividend, divisor, unsigned, false).Item2;
    }
}
