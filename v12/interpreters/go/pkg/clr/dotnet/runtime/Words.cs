using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Runtime.Intrinsics;
using System.Runtime.Intrinsics.X86;

namespace able.host {
    /**
     * Long numbers as words, the lowest first. Each is a function of its own: inside
     * a longer one RyuJIT keeps the carry on the stack, and each word waits for it.
     * Where the input is the output too, they begin at the same word.
     */
    static class Words {
        /** to = xs * by; returns what is above. */
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static long times(ReadOnlySpan<long> xs, ulong by, Span<long> to) {
            nint n = Math.Min(xs.Length, to.Length), i = 0;
            ref long x = ref MemoryMarshal.GetReference(xs), t = ref MemoryMarshal.GetReference(to);
            ulong above = 0, carry = 0;
            for (; i <= n - 4; i += 4) {
                word(ref x, ref t, i, by, ref above, ref carry);
                word(ref x, ref t, i + 1, by, ref above, ref carry);
                word(ref x, ref t, i + 2, by, ref above, ref carry);
                word(ref x, ref t, i + 3, by, ref above, ref carry);
            }
            for (; i < n; i++) word(ref x, ref t, i, by, ref above, ref carry);
            return (long)(above + carry);
        }
        // The lower half of a product and the upper one before it are added first: whether that
        // overflows does not depend on the carry, so no word waits for the one before. Only
        // a sum of ones alone passes the carry on, and then it did not overflow itself.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static void word(ref long x, ref long t, nint i, ulong by, ref ulong above, ref ulong carry) {
            ulong v = (ulong)Unsafe.Add(ref x, i), low = v * by, sum = low + above;
            Unsafe.Add(ref t, i) = (long)(sum + carry);
            above = upper(by, v);
            if (sum != ulong.MaxValue) carry = sum < low ? 1UL : 0;
        }
        // Two multiplications, but without the fixed registers of the one that gives both halves.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static ulong upper(ulong a, ulong b) => Bmi2.X64.IsSupported ? Bmi2.X64.MultiplyNoFlags(a, b) : Math.BigMul(a, b, out _);

        // Four words are added at once. A word that is above its first addend has a
        // carry for the next; one of only ones passes a carry on. As numbers of four
        // bits, the carries run through the second by an addition.
        static readonly Vector256<long>[] ones = made();
        static Vector256<long>[] made() {
            var all = new Vector256<long>[16];
            for (int i = 0; i < 16; i++) all[i] = Vector256.Create(-(long)(i & 1), -(long)(i >> 1 & 1), -(long)(i >> 2 & 1), -(long)(i >> 3));
            return all;
        }

        /** to = xs + ys, as many words as ys has; returns the carry. */
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static long plus(ReadOnlySpan<long> xs, ReadOnlySpan<long> ys, Span<long> to) {
            int n = Math.Min(ys.Length, Math.Min(xs.Length, to.Length)), i = 0;
            ref long x = ref MemoryMarshal.GetReference(xs), y = ref MemoryMarshal.GetReference(ys), t = ref MemoryMarshal.GetReference(to);
            ref var one = ref MemoryMarshal.GetArrayDataReference(ones);
            uint carry = 0;
            if (Vector256.IsHardwareAccelerated)
                for (; i <= n - 4; i += 4) {
                    var a = Vector256.LoadUnsafe(ref x, (nuint)i);
                    var sum = a + Vector256.LoadUnsafe(ref y, (nuint)i);
                    uint passes = Vector256.Equals(sum, Vector256<long>.AllBitsSet).ExtractMostSignificantBits();
                    uint all = (Vector256.LessThan(sum.AsUInt64(), a.AsUInt64()).ExtractMostSignificantBits() << 1 | carry) + passes;
                    (sum - Unsafe.Add(ref one, (nint)((all ^ passes) & 15))).StoreUnsafe(ref t, (nuint)i);
                    carry = all >> 4;
                }
            for (; i < n; i++) {
                long a = Unsafe.Add(ref x, i), sum = a + Unsafe.Add(ref y, i), whole = sum + carry;
                Unsafe.Add(ref t, i) = whole;
                carry = ((ulong)sum < (ulong)a ? 1u : 0) | ((ulong)whole < (ulong)sum ? 1u : 0);
            }
            return carry;
        }
        /** to = xs - ys, as many words as ys has; returns what was borrowed. */
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static long minus(ReadOnlySpan<long> xs, ReadOnlySpan<long> ys, Span<long> to) {
            int n = Math.Min(ys.Length, Math.Min(xs.Length, to.Length)), i = 0;
            ref long x = ref MemoryMarshal.GetReference(xs), y = ref MemoryMarshal.GetReference(ys), t = ref MemoryMarshal.GetReference(to);
            ref var one = ref MemoryMarshal.GetArrayDataReference(ones);
            uint borrow = 0;
            if (Vector256.IsHardwareAccelerated)
                for (; i <= n - 4; i += 4) {
                    Vector256<long> a = Vector256.LoadUnsafe(ref x, (nuint)i), b = Vector256.LoadUnsafe(ref y, (nuint)i), rest = a - b;
                    uint passes = Vector256.Equals(a, b).ExtractMostSignificantBits();
                    uint all = (Vector256.LessThan(a.AsUInt64(), b.AsUInt64()).ExtractMostSignificantBits() << 1 | borrow) + passes;
                    (rest + Unsafe.Add(ref one, (nint)((all ^ passes) & 15))).StoreUnsafe(ref t, (nuint)i);
                    borrow = all >> 4;
                }
            for (; i < n; i++) {
                long a = Unsafe.Add(ref x, i), b = Unsafe.Add(ref y, i), rest = a - b;
                Unsafe.Add(ref t, i) = rest - borrow;
                borrow = ((ulong)a < (ulong)b ? 1u : 0) | ((ulong)rest < borrow ? 1u : 0);
            }
            return borrow;
        }

        /**
         * Moves words up by 1 to 63 bits: to[i] gets the upper bits of xs[i] and the
         * lower ones of xs[i + 1]; returns the lower bits of xs[0], for the word before
         * to. It goes from the top down, so to may be xs one word or more up.
         */
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static long up(ReadOnlySpan<long> xs, int bits, Span<long> to) {
            int n = Math.Min(xs.Length, to.Length), i = n - 1;
            if (n == 0) return 0;
            ref long x = ref MemoryMarshal.GetReference(xs), t = ref MemoryMarshal.GetReference(to);
            long first = x;
            Unsafe.Add(ref t, i) = Unsafe.Add(ref x, i) >>> (64 - bits);
            if (Vector256.IsHardwareAccelerated)
                for (; i >= 4; i -= 4)
                    (Vector256.ShiftLeft(Vector256.LoadUnsafe(ref x, (nuint)(i - 3)), bits)
                        | Vector256.ShiftRightLogical(Vector256.LoadUnsafe(ref x, (nuint)(i - 4)), 64 - bits)).StoreUnsafe(ref t, (nuint)(i - 4));
            for (; i > 0; i--) Unsafe.Add(ref t, i - 1) = Unsafe.Add(ref x, i) << bits | Unsafe.Add(ref x, i - 1) >>> (64 - bits);
            return first << bits;
        }
    }
}
