// The limit: the .NET shape after two rules a lowering of our own could apply. (1) Where a loop holds no
// call that may grow an array, it looks at the array once, before the loop (a Span). (2) No polls in
// loops: the scheduler starts another thread when a task does not let go (see features/Scheduler.cs).
// nbody is NBodySpans in NExpand.cs.
using System;
using System.Globalization;

namespace N {
    static class MatrixMultiplyOptimal {
        static double unwrap(Span<double> s, int i) { if ((uint)i >= (uint)s.Length) Fail.unwrap(); return s[i]; }
        static Array<double> row(Span<Array<double>> s, int i) { if ((uint)i >= (uint)s.Length) Fail.unwrap(); return s[i]; }

        static Array<Array<double>> build(int n) {
            double t = 1.0 / n / n;
            var m = new Array<Array<double>>(n);
            for (int i = 0; i < n; i++) {
                var r = new Array<double>(n);
                for (int j = 0; j < n; j++) r.push(t * checked(i - j) * checked(i + j));
                m.push(r);
            }
            return m;
        }
        static Array<Array<double>> matmul(Array<Array<double>> a, Array<Array<double>> b) {
            long n = a.len();
            var c = new Array<Array<double>>((int)n);
            for (int i = 0; i < n; i++) {
                var ci = new Array<double>((int)n);
                for (int j = 0; j < n; j++) {
                    var o = b.get(j);
                    if (!o.ok) Fail.unwrap();
                    var v = o.value.get(i);
                    if (!v.ok) Fail.unwrap();
                    ci.push(v.value);
                }
                c.push(ci);
            }
            var d = new Array<Array<double>>((int)n);
            for (int i = 0; i < n; i++) {
                var di = new Array<double>((int)n);
                var ai = row(a.view(), i);
                for (int j = 0; j < n; j++) {
                    double s = 0;
                    var cj = row(c.view(), j);
                    Span<double> x = ai.view(), y = cj.view();
                    for (int k = 0; k < n; k++) s += unwrap(x, k) * unwrap(y, k);
                    di.push(s);
                }
                d.push(di);
            }
            return d;
        }
        public static void main(string[] args) {
            int n = int.Parse(args[0]) / 2 * 2;
            var a = build(n); var b = build(n);
            var d = matmul(a, b);
            Out.line(unwrap(row(d.view(), n / 2).view(), n / 2).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    static class QuickSortOptimal {
        // Checked by the caller; with an i64 index RyuJIT would check again.
        static ref T at<T>(Span<T> s, long i) => ref System.Runtime.CompilerServices.Unsafe.Add(ref System.Runtime.InteropServices.MemoryMarshal.GetReference(s), (nint)i);
        static T slot<T>(Span<T> s, long i) {
            if ((ulong)i < (uint)s.Length) return at(s, i);
            if (i < 0) Fail.negative();
            return default;
        }
        static void put(Span<int> s, long i, int v) { if ((ulong)i < (uint)s.Length) at(s, i) = v; else Fail.beyond(); }

        static Array<int> parse_numbers(Array<byte> bytes) {
            long count = bytes.len();
            var nums = new Array<int>((int)checked(count / 2 + 1));
            int value = 0, i = 0;
            bool negative = false, in_number = false;
            var s = bytes.view();
            while (i < count) {
                byte b = slot(s, i);
                if (b == 45) { negative = true; in_number = true; }
                else if (b >= 48 && b <= 57) { value = checked(value * 10 + (b - 48)); in_number = true; }
                else if (in_number) {
                    if (negative) nums.push(checked(0 - value)); else nums.push(value);
                    value = 0; negative = false; in_number = false;
                }
                i = checked(i + 1);
            }
            if (in_number) { if (negative) nums.push(checked(0 - value)); else nums.push(value); }
            return nums;
        }
        static void quicksort(Array<int> arr, long lo, long hi) {
            Guard.check();
            if (lo >= hi) return;
            var s = arr.view();
            int pivot = slot(s, checked(lo + hi) / 2);
            long i = lo, j = hi;
            while (i <= j) {
                while (slot(s, i) < pivot) i = checked(i + 1);
                while (slot(s, j) > pivot) j = j - 1;
                if (i <= j) {
                    int tmp = slot(s, i);
                    put(s, i, slot(s, j)); put(s, j, tmp);
                    i = checked(i + 1); j = checked(j - 1);
                }
            }
            if (lo < j) quicksort(arr, lo, j);
            if (i < hi) quicksort(arr, i, hi);
        }
        public static void main(string[] a) {
            var file = System.IO.File.ReadAllBytes(a[0]);
            var nums = parse_numbers(new Array<byte>(file, file.Length));
            quicksort(nums, 0, nums.len() - 1);
            for (long i = 0; i < 10; i++) Out.line(nums.read_slot(i).ToString());
            for (long i = nums.len() - 10; i < nums.len(); i++) Out.line(nums.read_slot(i).ToString());
        }
    }
}
