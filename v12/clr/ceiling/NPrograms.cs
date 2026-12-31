// fib, binarytrees, nbody, matrixmultiply and quicksort as a lowering made for .NET would write them.
// Able's meaning is kept: checked arithmetic, bounds, polls, structs with identity stay objects.
using System;
using System.Globalization;
using System.Threading.Tasks;

namespace N {
    static class Fib {
        static int fib(int n) {
            Guard.check();
            if (n <= 2) return 1;
            return checked(fib(n - 1) + fib(n - 2));
        }
        public static void main(string[] a) => Out.line(fib(int.Parse(a[0])).ToString());
    }

    static class BinaryTrees {
        sealed class Node { public Node left, right; }
        sealed class DepthResult { public int iterations, depth, check; }

        static Node make_tree(int depth) {
            Guard.check();
            if (depth <= 0) return new Node();
            var l = make_tree(checked(depth - 1));
            var r = make_tree(checked(depth - 1));
            return new Node { left = l, right = r };
        }
        static int check_tree(Node node) {
            Guard.check();
            var left = node.left;
            if (left == null) return 1;
            var right = node.right;
            int right_check = right == null ? 0 : check_tree(right);
            return checked(1 + check_tree(left) + right_check);
        }
        static DepthResult batch(int max_depth, int min_depth, int depth) {
            int iterations = 1 << (max_depth - depth + min_depth), batch = 0, i = 1, fuel = 1024;
            while (i <= iterations) {
                batch = checked(batch + check_tree(make_tree(depth)));
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return new DepthResult { iterations = iterations, depth = depth, check = batch };
        }
        public static void main(string[] a) {
            int n = int.Parse(a[0]), min_depth = 4, max_depth = Math.Max(n, 6);
            int stretch = max_depth + 1;
            Out.line($"stretch tree of depth {stretch}\t check: {check_tree(make_tree(stretch))}");
            var long_lived = make_tree(max_depth);
            var handles = new Array<Task<DepthResult>>(0);
            Poll.on = true;
            for (int depth = min_depth; depth <= max_depth; depth = checked(depth + 2)) {
                int d = depth;
                handles.push(Task.Run(() => batch(max_depth, min_depth, d)));
            }
            for (int i = 0; i < handles.len(); i++) {
                var r = handles.get(i).value.GetAwaiter().GetResult();
                Out.line($"{r.iterations}\t trees of depth {r.depth}\t check: {r.check}");
            }
            Out.line($"long lived tree of depth {max_depth}\t check: {check_tree(long_lived)}");
        }
    }

    static class NBody {
        static double unwrap(Opt<double> o) { if (!o.ok) Fail.unwrap(); return o.value; }

        public static object offset_momentum(Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass, double solar) {
            double px = 0, py = 0, pz = 0;
            long n = vx.len();
            for (int i = 0; i < n; i++) {
                double m = unwrap(mass.get(i));
                px += unwrap(vx.get(i)) * m; py += unwrap(vy.get(i)) * m; pz += unwrap(vz.get(i)) * m;
            }
            vx.set(0, -px / solar); vy.set(0, -py / solar);
            return vz.set(0, -pz / solar);
        }
        public static double energy(Array<double> x, Array<double> y, Array<double> z, Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass) {
            double e = 0;
            long n = x.len();
            for (int i = 0; i < n; i++) {
                double mi = unwrap(mass.get(i));
                e += 0.5 * mi * (unwrap(vx.get(i)) * unwrap(vx.get(i)) + unwrap(vy.get(i)) * unwrap(vy.get(i)) + unwrap(vz.get(i)) * unwrap(vz.get(i)));
                for (int j = i + 1; j < n; j++) {
                    double dx = unwrap(x.get(i)) - unwrap(x.get(j)), dy = unwrap(y.get(i)) - unwrap(y.get(j)), dz = unwrap(z.get(i)) - unwrap(z.get(j));
                    e -= mi * unwrap(mass.get(j)) / Math.Sqrt(dx * dx + dy * dy + dz * dz);
                }
            }
            return e;
        }
        static object advance(Array<double> x, Array<double> y, Array<double> z, Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass, double dt) {
            Opt<double> o;
            int fuel = 1024, i = 0;
            long n = x.len();
            while (true) {
                if (i >= checked(n - 1)) break;
                if (!(o = vx.get(i)).ok) return null; double ivx = o.value;
                if (!(o = vy.get(i)).ok) return null; double ivy = o.value;
                if (!(o = vz.get(i)).ok) return null; double ivz = o.value;
                if (!(o = mass.get(i)).ok) return null; double mi = o.value;
                int j = checked(i + 1);
                while (j < n) {
                    if (!(o = x.get(i)).ok) return null; double t = o.value;
                    if (!(o = x.get(j)).ok) return null; double dx = t - o.value;
                    if (!(o = y.get(i)).ok) return null; t = o.value;
                    if (!(o = y.get(j)).ok) return null; double dy = t - o.value;
                    if (!(o = z.get(i)).ok) return null; t = o.value;
                    if (!(o = z.get(j)).ok) return null; double dz = t - o.value;
                    double d_squared = dx * dx + dy * dy + dz * dz;
                    double dist = Math.Sqrt(d_squared);
                    double mag = dt / (d_squared * dist);
                    if (!(o = mass.get(j)).ok) return null; double mj = o.value;
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    if (!(o = vx.get(j)).ok) return null; vx.set(j, o.value + dx * mi * mag);
                    if (!(o = vy.get(j)).ok) return null; vy.set(j, o.value + dy * mi * mag);
                    if (!(o = vz.get(j)).ok) return null; vz.set(j, o.value + dz * mi * mag);
                    j = checked(j + 1);
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                vx.set(i, ivx); vy.set(i, ivy); vz.set(i, ivz);
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            i = 0;
            while (i < n) {
                if (!(o = x.get(i)).ok) return null; double t = o.value;
                if (!(o = vx.get(i)).ok) return null; x.set(i, t + dt * o.value);
                if (!(o = y.get(i)).ok) return null; t = o.value;
                if (!(o = vy.get(i)).ok) return null; y.set(i, t + dt * o.value);
                if (!(o = z.get(i)).ok) return null; t = o.value;
                if (!(o = vz.get(i)).ok) return null; z.set(i, t + dt * o.value);
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return Unit.it;
        }
        public static void main(string[] a) {
            var f = new Array<double>[7];
            for (int k = 0; k < 7; k++) { f[k] = new Array<double>(0); foreach (double v in Bodies.data[k]) f[k].push(v); }
            offset_momentum(f[3], f[4], f[5], f[6], Bodies.solar);
            Out.line(energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
            int steps = int.Parse(a[0]), fuel = 1024;
            for (int i = 0; i < steps; i = checked(i + 1)) {
                advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            Out.line(energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    static class MatrixMultiply {
        static T unwrap<T>(Opt<T> o) { if (!o.ok) Fail.unwrap(); return o.value; }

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
            int fuel = 1024;
            long n = a.len();
            var c = new Array<Array<double>>((int)n);
            for (int i = 0; i < n; i++) {
                var ci = new Array<double>((int)n);
                for (int j = 0; j < n; j++) {
                    ci.push(unwrap(unwrap(b.get(j)).get(i)));
                    if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
                }
                c.push(ci);
            }
            var d = new Array<Array<double>>((int)n);
            for (int i = 0; i < n; i++) {
                var di = new Array<double>((int)n);
                var ai = unwrap(a.get(i));
                for (int j = 0; j < n; j++) {
                    double s = 0;
                    var cj = unwrap(c.get(j));
                    for (int k = 0; k < n; k++) {
                        s += unwrap(ai.get(k)) * unwrap(cj.get(k));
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
            int n = int.Parse(args[0]) / 2 * 2;
            var a = build(n); var b = build(n);
            var d = matmul(a, b);
            Out.line(unwrap(unwrap(d.get(n / 2)).get(n / 2)).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    static class QuickSort {
        static Array<int> parse_numbers(Array<byte> bytes) {
            long count = bytes.len();
            var nums = new Array<int>((int)checked(count / 2 + 1));
            int value = 0, i = 0, fuel = 1024;
            bool negative = false, in_number = false;
            while (i < count) {
                byte b = bytes.read_slot(i);
                if (b == 45) { negative = true; in_number = true; }
                else if (b >= 48 && b <= 57) { value = checked(value * 10 + (b - 48)); in_number = true; }
                else if (in_number) {
                    if (negative) nums.push(checked(0 - value)); else nums.push(value);
                    value = 0; negative = false; in_number = false;
                }
                i = checked(i + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            if (in_number) { if (negative) nums.push(checked(0 - value)); else nums.push(value); }
            return nums;
        }
        static void swap(Array<int> arr, long a, long b) {
            int tmp = arr.read_slot(a);
            arr.write_slot(a, arr.read_slot(b));
            arr.write_slot(b, tmp);
        }
        static void quicksort(Array<int> arr, long lo, long hi) {
            Guard.check();
            int fuel = 1024;
            if (lo >= hi) return;
            int pivot = arr.read_slot(checked(lo + hi) / 2);
            long i = lo, j = hi;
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
            var file = System.IO.File.ReadAllBytes(a[0]);
            var nums = parse_numbers(new Array<byte>(file, file.Length));
            quicksort(nums, 0, nums.len() - 1);
            for (long i = 0; i < 10; i++) Out.line(nums.read_slot(i).ToString());
            for (long i = nums.len() - 10; i < nums.len(); i++) Out.line(nums.read_slot(i).ToString());
        }
    }
}
