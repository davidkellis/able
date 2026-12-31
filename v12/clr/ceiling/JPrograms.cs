// fib, binarytrees, nbody, matrixmultiply and quicksort in the shape of Able's JVM classes.
using System;
using System.Globalization;
using System.Threading;

namespace J {
    static class Fib {
        static long fib(long n) {
            Guard.check();
            if (n <= 2) return 1;
            return Numerics.add32(fib(Numerics.sub32(n, 1)), fib(Numerics.sub32(n, 2)));
        }
        public static void main(string[] a) => Out.line(fib(long.Parse(a[0])).ToString());
    }

    static class BinaryTrees {
        sealed class S_Node { public S_Node left, right; }
        sealed class S_DepthResult { public long iterations, depth, check; }

        static S_Node make_tree(long depth) {
            Guard.check();
            if (depth <= 0) {
                Outcome l = new Outcome(), r = new Outcome();
                return new S_Node { left = (S_Node)Outcome.payload(l), right = (S_Node)Outcome.payload(r) };
            }
            var a = new Outcome { ok = true, value = make_tree(Numerics.sub32(depth, 1)) };
            var b = new Outcome { ok = true, value = make_tree(Numerics.sub32(depth, 1)) };
            return new S_Node { left = (S_Node)Outcome.payload(a), right = (S_Node)Outcome.payload(b) };
        }
        static long check_tree(S_Node node) {
            Guard.check();
            var l = Outcome.optional(node.left);
            if (!l.ok) return 1;
            var left = (S_Node)l.value;
            var r = Outcome.optional(node.right);
            long right_check = !r.ok ? 0 : check_tree((S_Node)r.value);
            return Numerics.add32(Numerics.add32(1, check_tree(left)), right_check);
        }

        sealed class Future { public Thread thread; public object value; }
        public static void main(string[] a) {
            long n = long.Parse(a[0]), min_depth = 4, max_depth = Math.Max(n, 6);
            long stretch = max_depth + 1;
            Out.line($"stretch tree of depth {stretch}\t check: {check_tree(make_tree(stretch))}");
            var long_lived = make_tree(max_depth);
            var handles = new System.Collections.Generic.List<Future>();
            Poll.on = true;
            for (long depth = min_depth; depth <= max_depth; depth = Numerics.add32(depth, 2)) {
                var cell = new Cell_i64 { v = depth };
                var f = new Future();
                f.thread = Host.thread(() => {
                    long iterations = 1L << (int)(max_depth - cell.v + min_depth), batch = 0, i = 1;
                    int fuel = 1024;
                    while (i <= iterations) {
                        batch = Numerics.add32(batch, check_tree(make_tree(cell.v)));
                        i = Numerics.add32(i, 1);
                        if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                    }
                    f.value = new S_DepthResult { iterations = iterations, depth = cell.v, check = batch };
                });
                handles.Add(f);
            }
            foreach (var f in handles) {
                f.thread.Join();
                var r = (S_DepthResult)f.value;
                Out.line($"{r.iterations}\t trees of depth {r.depth}\t check: {r.check}");
            }
            Out.line($"long lived tree of depth {max_depth}\t check: {check_tree(long_lived)}");
        }
    }

    static class NBody {
        static double unwrap(Outcome o) { if (!o.ok) fail(); return (double)o.value; }
        static void fail() => throw new Raised(new UnwrapError());

        static Outcome offset_momentum(Array_f64 vx, Array_f64 vy, Array_f64 vz, Array_f64 mass, double solar) {
            double px = 0, py = 0, pz = 0;
            long n = vx.len();
            for (long i = 0; i < n; i++) {
                double m = unwrap(mass.get_option(i));
                px += unwrap(vx.get_option(i)) * m; py += unwrap(vy.get_option(i)) * m; pz += unwrap(vz.get_option(i)) * m;
            }
            vx.set(0, -px / solar); vy.set(0, -py / solar);
            return vz.set(0, -pz / solar);
        }
        static double energy(Array_f64 x, Array_f64 y, Array_f64 z, Array_f64 vx, Array_f64 vy, Array_f64 vz, Array_f64 mass) {
            double e = 0;
            long n = x.len();
            for (long i = 0; i < n; i++) {
                double mi = unwrap(mass.get_option(i));
                e += 0.5 * mi * (unwrap(vx.get_option(i)) * unwrap(vx.get_option(i)) + unwrap(vy.get_option(i)) * unwrap(vy.get_option(i)) + unwrap(vz.get_option(i)) * unwrap(vz.get_option(i)));
                for (long j = i + 1; j < n; j++) {
                    double dx = unwrap(x.get_option(i)) - unwrap(x.get_option(j)), dy = unwrap(y.get_option(i)) - unwrap(y.get_option(j)), dz = unwrap(z.get_option(i)) - unwrap(z.get_option(j));
                    e -= mi * unwrap(mass.get_option(j)) / Math.Sqrt(dx * dx + dy * dy + dz * dz);
                }
            }
            return e;
        }
        static object advance(Array_f64 x, Array_f64 y, Array_f64 z, Array_f64 vx, Array_f64 vy, Array_f64 vz, Array_f64 mass, double dt) {
            Outcome o;
            int fuel = 1024;
            long n = x.len(), i = 0;
            while (true) {
                if (i >= Numerics.sub32(n, 1)) break;
                if (!(o = vx.get_option(i)).ok) return null; double ivx = (double)o.value;
                if (!(o = vy.get_option(i)).ok) return null; double ivy = (double)o.value;
                if (!(o = vz.get_option(i)).ok) return null; double ivz = (double)o.value;
                if (!(o = mass.get_option(i)).ok) return null; double mi = (double)o.value;
                long j = Numerics.add32(i, 1);
                while (j < n) {
                    if (!(o = x.get_option(i)).ok) return null; double t = (double)o.value;
                    if (!(o = x.get_option(j)).ok) return null; double dx = t - (double)o.value;
                    if (!(o = y.get_option(i)).ok) return null; t = (double)o.value;
                    if (!(o = y.get_option(j)).ok) return null; double dy = t - (double)o.value;
                    if (!(o = z.get_option(i)).ok) return null; t = (double)o.value;
                    if (!(o = z.get_option(j)).ok) return null; double dz = t - (double)o.value;
                    double d_squared = dx * dx + dy * dy + dz * dz;
                    double dist = Math.Sqrt(d_squared);
                    double mag = dt / (d_squared * dist);
                    if (!(o = mass.get_option(j)).ok) return null; double mj = (double)o.value;
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    if (!(o = vx.get_option(j)).ok) return null; vx.set(j, (double)o.value + dx * mi * mag);
                    if (!(o = vy.get_option(j)).ok) return null; vy.set(j, (double)o.value + dy * mi * mag);
                    if (!(o = vz.get_option(j)).ok) return null; vz.set(j, (double)o.value + dz * mi * mag);
                    j = Numerics.add32(j, 1);
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                vx.set(i, ivx); vy.set(i, ivy); vz.set(i, ivz);
                i = Numerics.add32(i, 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            i = 0;
            while (i < n) {
                if (!(o = x.get_option(i)).ok) return null; double t = (double)o.value;
                if (!(o = vx.get_option(i)).ok) return null; x.set(i, t + dt * (double)o.value);
                if (!(o = y.get_option(i)).ok) return null; t = (double)o.value;
                if (!(o = vy.get_option(i)).ok) return null; y.set(i, t + dt * (double)o.value);
                if (!(o = z.get_option(i)).ok) return null; t = (double)o.value;
                if (!(o = vz.get_option(i)).ok) return null; z.set(i, t + dt * (double)o.value);
                i = Numerics.add32(i, 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return Unit.INSTANCE;
        }
        public static void main(string[] a) {
            var f = new Array_f64[7];
            for (int k = 0; k < 7; k++) { f[k] = new Array_f64(0); foreach (double v in Bodies.data[k]) f[k].push(v); }
            offset_momentum(f[3], f[4], f[5], f[6], Bodies.solar);
            Out.line(energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
            long steps = long.Parse(a[0]);
            int fuel = 1024;
            for (long i = 0; i < steps; i = Numerics.add32(i, 1)) {
                advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            Out.line(energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    static class MatrixMultiply {
        static void fail() => throw new Raised(new UnwrapError());
        static double num(Outcome o) { if (!o.ok) fail(); return (double)o.value; }
        static Array_f64 row(Outcome o) { if (!o.ok) fail(); return (Array_f64)o.value; }

        static Array_Array_f64 build(long n) {
            double t = 1.0 / n / n;
            var m = new Array_Array_f64((int)n);
            for (long i = 0; i < n; i++) {
                var r = new Array_f64((int)n);
                for (long j = 0; j < n; j++) r.push(t * Numerics.sub32(i, j) * Numerics.add32(i, j));
                m.push(r);
            }
            return m;
        }
        static Array_Array_f64 matmul(Array_Array_f64 a, Array_Array_f64 b) {
            int fuel = 1024;
            long n = a.len();
            var c = new Array_Array_f64((int)n);
            for (long i = 0; i < n; i++) {
                var ci = new Array_f64((int)n);
                for (long j = 0; j < n; j++) {
                    ci.push(num(row(b.get_option(j)).get_option(i)));
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                c.push(ci);
            }
            var d = new Array_Array_f64((int)n);
            for (long i = 0; i < n; i++) {
                var di = new Array_f64((int)n);
                var ai = row(a.get_option(i));
                for (long j = 0; j < n; j++) {
                    double s = 0;
                    var cj = row(c.get_option(j));
                    for (long k = 0; k < n; k++) {
                        s += num(ai.get_option(k)) * num(cj.get_option(k));
                        if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                    }
                    di.push(s);
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                d.push(di);
            }
            return d;
        }
        public static void main(string[] args) {
            long n = long.Parse(args[0]) / 2 * 2;
            var a = build(n); var b = build(n);
            var d = matmul(a, b);
            Out.line(num(row(d.get_option(n / 2)).get_option(n / 2)).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    static class QuickSort {
        static Array_i32 parse_numbers(Array_u8 bytes) {
            int fuel = 1024;
            long count = bytes.len();
            var nums = new Array_i32((int)checked(Numerics.truncatedQuotient(count, 2) + 1));
            long value = 0, i = 0;
            bool negative = false, in_number = false;
            while (i < count) {
                long b = bytes.read_slot(i);
                if (b == 45) { negative = true; in_number = true; }
                else if (b >= 48 && b <= 57) {
                    value = Numerics.add32(Numerics.mul32(value, 10), Numerics.sub32(b, 48));
                    in_number = true;
                } else if (in_number) {
                    if (negative) nums.push(Numerics.sub32(0, value)); else nums.push(value);
                    value = 0; negative = false; in_number = false;
                }
                i = Numerics.add32(i, 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            if (in_number) { if (negative) nums.push(Numerics.sub32(0, value)); else nums.push(value); }
            return nums;
        }
        static void swap(Array_i32 arr, long a, long b) {
            long tmp = arr.read_slot(a);
            arr.write_slot(a, arr.read_slot(b));
            arr.write_slot(b, tmp);
        }
        static void quicksort(Array_i32 arr, long lo, long hi) {
            Guard.check();
            int fuel = 1024;
            if (lo >= hi) return;
            long pivot = arr.read_slot(Numerics.truncatedQuotient(checked(lo + hi), 2)), i = lo, j = hi;
            while (i <= j) {
                while (arr.read_slot(i) < pivot) {
                    i = checked(i + 1);
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                while (arr.read_slot(j) > pivot) {
                    j = j - 1;
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                if (i <= j) { swap(arr, i, j); i = checked(i + 1); j = checked(j - 1); }
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            if (lo < j) quicksort(arr, lo, j);
            if (i < hi) quicksort(arr, i, hi);
        }
        public static void main(string[] a) {
            var nums = parse_numbers(new Array_u8(System.IO.File.ReadAllBytes(a[0])));
            quicksort(nums, 0, nums.len() - 1);
            for (long i = 0; i < 10; i++) Out.line(nums.read_slot(i).ToString());
            for (long i = nums.len() - 10; i < nums.len(); i++) Out.line(nums.read_slot(i).ToString());
        }
    }
}
