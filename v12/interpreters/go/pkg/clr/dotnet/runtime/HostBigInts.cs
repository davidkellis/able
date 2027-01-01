using System;
using System.Numerics;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using able.net;

// able.numbers.bigint_native: the numbers of bigint_native.able.

namespace able.host {
    static class BigIntNative {
      static readonly object Lock = new();
      static long abs(long value) => value < 0 ? unchecked(-value) : value;

      static Magnitude[] values = new Magnitude[16];
      static int next = 1;

      static int alloc(Magnitude value) {
        int id = next++;
        if (id <= 0) throw new InvalidOperationException("BigIntRef id overflow");
        if (id >= values.Length) Array.Resize(ref values, Math.Max(id + 1, values.Length * 2));
        values[id] = value;
        return id;
      }

      static Magnitude get(int id) {
        Magnitude value = id > 0 && id < values.Length ? values[id] : null;
        if (value == null) throw new InvalidOperationException("invalid BigIntRef id " + id);
        return value;
      }

      public static int create(long value) {
        lock (Lock) {
          Magnitude result = new Magnitude();
          result.setWord(Math.Sign(value), abs(value));
          return alloc(result);
        }
      }

      public static int copy(int src) {
        lock (Lock) {
          Magnitude value = get(src);
          Magnitude result = new Magnitude();
          result.set(value, value.sign);
          return alloc(result);
        }
      }

      public static void dispose(int id) {
        lock (Lock) {
          if (id > 0 && id < values.Length) values[id] = null;
        }
      }

      public static void set(int dst, long value) {
        lock (Lock) {
          get(dst).setWord(Math.Sign(value), abs(value));
        }
      }

      public static void add(int dst, int lhs, int rhs, bool subtract) {
        lock (Lock) {
          Magnitude a = get(lhs);
          Magnitude b = get(rhs);
          get(dst).add(a, b, subtract ? -b.sign : b.sign);
        }
      }

      public static void mul(int dst, int lhs, int rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          Magnitude b = get(rhs);
          Magnitude to = get(dst);
          if (b.length <= 1) {
            to.multiplyWord(a, a.sign * b.sign, b.words[0]);
          } else if (a.length <= 1) {
            to.multiplyWord(b, a.sign * b.sign, a.words[0]);
          } else {
            to.setBigInteger(a.bigInteger() * b.bigInteger());
          }
        }
      }

      public static void mulWord(int dst, int lhs, long rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          get(dst).multiplyWord(a, a.sign * Math.Sign(rhs), abs(rhs));
        }
      }

      public static void shift(int dst, int lhs, int bits) {
        lock (Lock) {
          if (bits < 0) throw new ArgumentException("negative BigIntRef shift");
          Magnitude a = get(lhs);
          if ((long) a.bitLength() + bits > int.MaxValue && a.sign != 0) {
            throw new ArithmeticException("BigInteger would overflow supported range");
          }
          get(dst).shift(a, bits);
        }
      }

      public static void div(int dst, int lhs, int rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          Magnitude b = get(rhs);
          if (b.sign == 0) throw new ArithmeticException("BigInteger divide by zero");
          get(dst).divide(a, b);
        }
      }

      public static void divWord(int dst, int lhs, long rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          if (rhs == 0) throw new ArithmeticException("BigInteger divide by zero");
          Magnitude to = get(dst);
          if (a.length <= 1) {
            to.setWord(a.sign * Math.Sign(rhs), (long)((ulong)a.words[0] / (ulong)abs(rhs)));
          } else {
            to.setBigInteger(a.bigInteger() / new BigInteger(rhs));
          }
        }
      }

      public static int compare(int lhs, int rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          Magnitude b = get(rhs);
          return a.sign != b.sign ? Ops.compare(a.sign, b.sign) : a.sign * a.compare(b);
        }
      }

      public static int compareWord(int lhs, long rhs) {
        lock (Lock) {
          Magnitude a = get(lhs);
          int sign = Math.Sign(rhs);
          if (a.sign != sign) return Ops.compare(a.sign, sign);
          return sign * (a.length > 1 ? 1 : Ops.compareUnsigned(a.words[0], abs(rhs)));
        }
      }

      public static long toLong(int id) {
        lock (Lock) {
          Magnitude a = get(id);
          return a.sign < 0 ? -a.words[0] : a.words[0];
        }
      }

      public static Str toDecimal(int id) {
        lock (Lock) {
          return Str.of(get(id).bigInteger().ToString(System.Globalization.CultureInfo.InvariantCulture));
        }
      }

      // Little-endian unsigned words with a logical length. The handle lock covers
      // reads and writes so an operation can reuse its destination even when it aliases an input.
      sealed class Magnitude {
        const int MAX_WORDS = int.MaxValue / 64 + 1;

        internal long[] words = new long[1];
        internal int length;
        internal int sign;

        internal void reserve(int count) {
          if (count > words.Length) Array.Resize(ref words, Math.Max(count, words.Length * 2));
        }

        internal void finish(int newSign, int count) {
          while (count > 0 && words[count - 1] == 0) count--;
          length = count;
          sign = count == 0 ? 0 : newSign;
          if (count == 0) words[0] = 0;
        }

        internal void setWord(int newSign, long word) {
          words[0] = word;
          finish(newSign, 1);
        }

        internal void set(Magnitude src, int newSign) {
          int count = src.length;
          if (this != src) {
            reserve(count);
            Array.Copy(src.words, 0, words, 0, count);
          }
          finish(newSign, count);
        }

        internal int compare(Magnitude b) {
          if (length != b.length) return Ops.compare(length, b.length);
          for (int i = length - 1; i >= 0; i--) {
            int cmp = Ops.compareUnsigned(words[i], b.words[i]);
            if (cmp != 0) return cmp;
          }
          return 0;
        }

        internal void add(Magnitude a, Magnitude b, int bSign) {
          int aSign = a.sign;
          if (aSign == 0) {
            set(b, bSign);
          } else if (bSign == 0) {
            set(a, aSign);
          } else if (aSign == bSign) {
            if (a.length < b.length) addMagnitude(b, a, aSign);
            else addMagnitude(a, b, aSign);
          } else {
            int order = a.compare(b);
            if (order > 0) subtractMagnitude(a, b, aSign);
            else if (order < 0) subtractMagnitude(b, a, bSign);
            else setWord(0, 0);
          }
        }

        internal void addMagnitude(Magnitude a, Magnitude b, int newSign) {
          int count = a.length;
          if (count == MAX_WORDS) {
            BigInteger sum = BigInteger.Abs(a.bigInteger()) + BigInteger.Abs(b.bigInteger());
            setBigInteger(newSign < 0 ? -sum : sum);
            return;
          }
          reserve(count + 1);
          int i = b.length;
          long carry = plus(a.words.AsSpan(0, count), b.words.AsSpan(0, i), words.AsSpan(0, count));
          for (; i < count && carry != 0; i++) {
            long sum = a.words[i] + 1;
            words[i] = sum;
            carry = sum == 0 ? 1 : 0;
          }
          if (this != a && i < count) Array.Copy(a.words, i, words, i, count - i);
          words[count] = carry;
          finish(newSign, count + 1);
        }

        internal void subtractMagnitude(Magnitude a, Magnitude b, int newSign) {
          int count = a.length;
          reserve(count);
          int i = b.length;
          long borrow = minus(a.words.AsSpan(0, count), b.words.AsSpan(0, i), words.AsSpan(0, count));
          for (; i < count && borrow != 0; i++) {
            long x = a.words[i];
            words[i] = x - 1;
            borrow = x == 0 ? 1 : 0;
          }
          if (this != a && i < count) Array.Copy(a.words, i, words, i, count - i);
          finish(newSign, count);
        }

        // The loops over words are functions of their own: inside a longer one RyuJIT
        // keeps the carry on the stack, and each word waits for it there.
        [MethodImpl(MethodImplOptions.NoInlining)]
        static long times(ReadOnlySpan<long> xs, ulong by, Span<long> to) {
          ulong carry = 0;
          for (int i = 0; i < xs.Length && i < to.Length; i++) {
            ulong high = Math.BigMul((ulong)xs[i], by, out ulong low), sum = low + carry;
            to[i] = (long)sum;
            carry = high + (sum < low ? 1UL : 0);
          }
          return (long)carry;
        }
        [MethodImpl(MethodImplOptions.NoInlining)]
        static long plus(ReadOnlySpan<long> xs, ReadOnlySpan<long> ys, Span<long> to) {
          long carry = 0;
          for (int i = 0; i < ys.Length && i < xs.Length && i < to.Length; i++) {
            long x = xs[i], y = ys[i];
            long sum = x + y + carry;
            to[i] = sum;
            carry = ((x & y) | ((x | y) & ~sum)) >>> 63;
          }
          return carry;
        }
        [MethodImpl(MethodImplOptions.NoInlining)]
        static long minus(ReadOnlySpan<long> xs, ReadOnlySpan<long> ys, Span<long> to) {
          long borrow = 0;
          for (int i = 0; i < ys.Length && i < xs.Length && i < to.Length; i++) {
            long x = xs[i], y = ys[i];
            long diff = x - y - borrow;
            to[i] = diff;
            borrow = ((~x & y) | ((~x | y) & diff)) >>> 63;
          }
          return borrow;
        }

        internal void multiplyWord(Magnitude a, int newSign, long factor) {
          if (newSign == 0) {
            setWord(0, 0);
            return;
          }
          if (factor == 1) {
            set(a, newSign);
            return;
          }
          int count = a.length;
          if (count >= MAX_WORDS - 1) {
            BigInteger multiplier = new BigInteger((ulong)factor);
            BigInteger product = BigInteger.Abs(a.bigInteger()) * multiplier;
            setBigInteger(newSign < 0 ? -product : product);
            return;
          }
          reserve(count + 1);
          words[count] = times(a.words.AsSpan(0, count), (ulong)factor, words.AsSpan(0, count));
          finish(newSign, count + 1);
        }

        internal void shift(Magnitude a, int bits) {
          if (a.length == 0 || bits == 0) {
            set(a, a.sign);
            return;
          }
          int offset = bits >>> 6;
          int shift = bits & 63;
          int count = a.length + offset;
          reserve(count + (shift == 0 ? 0 : 1));
          if (shift == 0) {
            Array.Copy(a.words, 0, words, offset, a.length);
          } else {
            long high = 0;
            var from = a.words.AsSpan(0, a.length);
            var to = words.AsSpan(offset + 1, from.Length);
            for (int i = from.Length - 1; (uint)i < (uint)from.Length && (uint)i < (uint)to.Length; i--) {
              long word = from[i];
              to[i] = high | (word >>> (64 - shift));
              high = word << shift;
            }
            words[offset] = high;
            count++;
          }
          Array.Clear(words, 0, offset);
          finish(a.sign, count);
        }

        internal void divide(Magnitude a, Magnitude b) {
          int newSign = a.sign * b.sign;
          if (a.length <= 1 && b.length == 1) {
            setWord(newSign, (long)((ulong)a.words[0] / (ulong)b.words[0]));
            return;
          }
          int aBits = a.bitLength(), bBits = b.bitLength();
          if (aBits < bBits) {
            setWord(0, 0);
          } else if (bBits >= 32 && aBits - bBits <= 30) {
            int shift = bBits - 32;
            long aTop = a.shiftedWord(shift), bTop = b.shiftedWord(shift);
            // The discarded tails bound the quotient between these two divisions.
            // The prefixes make the bounds at most one apart.
            long upper = aTop / bTop;
            long lower = aTop / (bTop + 1);
            if (upper != lower && a.lessThanProduct(b, upper)) upper--;
            setWord(newSign, upper);
          } else {
            setBigInteger(a.bigInteger() / b.bigInteger());
          }
        }

        internal int bitLength() {
          if (length == 0) return 0;
          return (length - 1) * 64 + (64 - BitOperations.LeadingZeroCount((ulong)words[length - 1]));
        }

        internal long shiftedWord(int bits) {
          int offset = bits >>> 6;
          int shift = bits & 63;
          long low = words[offset] >>> shift;
          return shift == 0 || offset + 1 == length ? low : low | (words[offset + 1] << (64 - shift));
        }

        // Test a < b * factor by tracking the final borrow without storing the product.
        internal bool lessThanProduct(Magnitude b, long factor) {
          long carry = 0, borrow = 0;
          var ys = b.words.AsSpan(0, b.length);
          var xs = words.AsSpan(0, b.length);
          for (int i = 0; i < ys.Length && i < xs.Length; i++) {
            long high = (long)Math.BigMul((ulong)ys[i], (ulong)factor, out ulong low);
            long product = (long)low + carry;
            carry = high + ((ulong)product < low ? 1 : 0);
            long x = xs[i];
            long diff = x - product - borrow;
            borrow = ((~x & product) | ((~x | product) & diff)) >>> 63;
          }
          if (length == b.length) return carry != 0 || borrow != 0;
          if (length > b.length + 1) return false;
          return Ops.compareUnsigned(words[b.length], carry + borrow) < 0;
        }

        // .NET's numbers have the same words.
        internal BigInteger bigInteger() {
          var value = new BigInteger(MemoryMarshal.AsBytes(words.AsSpan(0, length)), isUnsigned: true);
          return sign < 0 ? -value : value;
        }

        internal void setBigInteger(BigInteger value) {
          var size = BigInteger.Abs(value);
          int count = (size.GetByteCount(isUnsigned: true) + 7) / 8;
          reserve(count);
          Array.Clear(words, 0, count);
          size.TryWriteBytes(MemoryMarshal.AsBytes(words.AsSpan(0, count)), out _, isUnsigned: true);
          finish(value.Sign, count);
        }
      }
    }
    [Effect("none")]
    public static class able_numbers_bigint_native {
        public static int bigint_native_new_i64(long value) => BigIntNative.create(value);
        public static int bigint_native_clone(int src) => BigIntNative.copy(src);
        public static int bigint_native_dispose(int id) { BigIntNative.dispose(id); return 0; }
        public static int bigint_native_set_i64(int dst, long value) { BigIntNative.set(dst, value); return 0; }
        public static int bigint_native_add(int dst, int lhs, int rhs) { BigIntNative.add(dst, lhs, rhs, false); return 0; }
        public static int bigint_native_sub(int dst, int lhs, int rhs) { BigIntNative.add(dst, lhs, rhs, true); return 0; }
        public static int bigint_native_mul(int dst, int lhs, int rhs) { BigIntNative.mul(dst, lhs, rhs); return 0; }
        public static int bigint_native_mul_i64(int dst, int lhs, long rhs) { BigIntNative.mulWord(dst, lhs, rhs); return 0; }
        public static int bigint_native_lsh(int dst, int lhs, int shift) { BigIntNative.shift(dst, lhs, shift); return 0; }
        public static int bigint_native_div(int dst, int lhs, int rhs) { BigIntNative.div(dst, lhs, rhs); return 0; }
        public static int bigint_native_div_i64(int dst, int lhs, long rhs) { BigIntNative.divWord(dst, lhs, rhs); return 0; }
        public static int bigint_native_cmp(int lhs, int rhs) => BigIntNative.compare(lhs, rhs);
        public static int bigint_native_cmp_i64(int lhs, long rhs) => BigIntNative.compareWord(lhs, rhs);
        public static long bigint_native_to_i64(int value) => BigIntNative.toLong(value);
        public static Str bigint_native_to_string(int value) => BigIntNative.toDecimal(value);
    }
}
