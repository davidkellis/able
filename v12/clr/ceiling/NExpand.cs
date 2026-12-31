// nbody with `xs.get(i)!` expanded by the compiler into its test and its load, as pkg/graal's
// expand_call does for the JVM: RyuJIT does not thread a branch through the merged `ok` of a struct.
// The type arguments switch one property each, to see what it costs.
using System;
using System.Globalization;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace N {
    interface IFlag { bool on { get; } }
    readonly struct Yes : IFlag { public bool on => true; }
    readonly struct No : IFlag { public bool on => false; }

    static class NBodyExpanded<POLL, BOTH> where POLL : struct, IFlag where BOTH : struct, IFlag {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool outside(double[] d, int size, long i) =>
            (ulong)i >= (ulong)(uint)size || default(BOTH).on && (ulong)i >= (ulong)(uint)d.Length;
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        // Typed accesses: a store through a ref would make the JIT forget every field it has read.
        static double at(double[] d, long i) => default(BOTH).on ? Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)i) : d[(int)i];
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static void put(double[] d, long i, double v) { if (default(BOTH).on) Unsafe.Add(ref MemoryMarshal.GetArrayDataReference(d), (nint)i) = v; else d[(int)i] = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static void poll(ref int fuel) { if (default(POLL).on && Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; } }

        static object advance(Array<double> x, Array<double> y, Array<double> z, Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass, double dt) {
            double[] d;
            int fuel = 1024;
            long n = x.len(), i = 0;
            while (true) {
                if (i >= checked(n - 1)) break;
                d = vx.data; if (outside(d, vx.size, i)) return null; double ivx = at(d, i);
                d = vy.data; if (outside(d, vy.size, i)) return null; double ivy = at(d, i);
                d = vz.data; if (outside(d, vz.size, i)) return null; double ivz = at(d, i);
                d = mass.data; if (outside(d, mass.size, i)) return null; double mi = at(d, i);
                long j = checked((int)(i + 1));
                while (j < n) {
                    d = x.data; if (outside(d, x.size, i)) return null; double t = at(d, i);
                    d = x.data; if (outside(d, x.size, j)) return null; double dx = t - at(d, j);
                    d = y.data; if (outside(d, y.size, i)) return null; t = at(d, i);
                    d = y.data; if (outside(d, y.size, j)) return null; double dy = t - at(d, j);
                    d = z.data; if (outside(d, z.size, i)) return null; t = at(d, i);
                    d = z.data; if (outside(d, z.size, j)) return null; double dz = t - at(d, j);
                    double d_squared = dx * dx + dy * dy + dz * dz;
                    double dist = Math.Sqrt(d_squared);
                    double mag = dt / (d_squared * dist);
                    d = mass.data; if (outside(d, mass.size, j)) return null; double mj = at(d, j);
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    d = vx.data; if (outside(d, vx.size, j)) return null; t = at(d, j) + dx * mi * mag;
                    d = vx.data; if (!outside(d, vx.size, j)) put(d, j, t);
                    d = vy.data; if (outside(d, vy.size, j)) return null; t = at(d, j) + dy * mi * mag;
                    d = vy.data; if (!outside(d, vy.size, j)) put(d, j, t);
                    d = vz.data; if (outside(d, vz.size, j)) return null; t = at(d, j) + dz * mi * mag;
                    d = vz.data; if (!outside(d, vz.size, j)) put(d, j, t);
                    j = checked((int)(j + 1));
                    poll(ref fuel);
                }
                d = vx.data; if (!outside(d, vx.size, i)) put(d, i, ivx);
                d = vy.data; if (!outside(d, vy.size, i)) put(d, i, ivy);
                d = vz.data; if (!outside(d, vz.size, i)) put(d, i, ivz);
                i = checked((int)(i + 1));
                poll(ref fuel);
            }
            i = 0;
            while (i < n) {
                d = x.data; if (outside(d, x.size, i)) return null; double t = at(d, i);
                d = vx.data; if (outside(d, vx.size, i)) return null; t += dt * at(d, i);
                d = x.data; if (!outside(d, x.size, i)) put(d, i, t);
                d = y.data; if (outside(d, y.size, i)) return null; t = at(d, i);
                d = vy.data; if (outside(d, vy.size, i)) return null; t += dt * at(d, i);
                d = y.data; if (!outside(d, y.size, i)) put(d, i, t);
                d = z.data; if (outside(d, z.size, i)) return null; t = at(d, i);
                d = vz.data; if (outside(d, vz.size, i)) return null; t += dt * at(d, i);
                d = z.data; if (!outside(d, z.size, i)) put(d, i, t);
                i = checked((int)(i + 1));
                poll(ref fuel);
            }
            return Unit.it;
        }
        public static void main(string[] a) {
            var f = new Array<double>[7];
            for (int k = 0; k < 7; k++) { f[k] = new Array<double>(0); foreach (double v in Bodies.data[k]) f[k].push(v); }
            NBody.offset_momentum(f[3], f[4], f[5], f[6], Bodies.solar);
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
            int steps = int.Parse(a[0]), fuel = 1024;
            for (int i = 0; i < steps; i = checked(i + 1)) {
                advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
                poll(ref fuel);
            }
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    /** As above with i32 indexes compared as i32. */
    static class NBodyInt<POLL> where POLL : struct, IFlag {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static bool outside(double[] d, int size, int i) =>
            (uint)i >= (uint)size || (uint)i >= (uint)d.Length;
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        // Typed accesses: a store through a ref would make the JIT forget every field it has read.
        static double at(double[] d, int i) => d[i];
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static void put(double[] d, int i, double v) { d[i] = v; }
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        static void poll(ref int fuel) { if (default(POLL).on && Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; } }

        static object advance(Array<double> x, Array<double> y, Array<double> z, Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass, double dt) {
            double[] d;
            int fuel = 1024;
            long n = x.len(); int i = 0;
            while (true) {
                if (i >= checked(n - 1)) break;
                d = vx.data; if (outside(d, vx.size, i)) return null; double ivx = at(d, i);
                d = vy.data; if (outside(d, vy.size, i)) return null; double ivy = at(d, i);
                d = vz.data; if (outside(d, vz.size, i)) return null; double ivz = at(d, i);
                d = mass.data; if (outside(d, mass.size, i)) return null; double mi = at(d, i);
                int j = checked(i + 1);
                while (j < n) {
                    d = x.data; if (outside(d, x.size, i)) return null; double t = at(d, i);
                    d = x.data; if (outside(d, x.size, j)) return null; double dx = t - at(d, j);
                    d = y.data; if (outside(d, y.size, i)) return null; t = at(d, i);
                    d = y.data; if (outside(d, y.size, j)) return null; double dy = t - at(d, j);
                    d = z.data; if (outside(d, z.size, i)) return null; t = at(d, i);
                    d = z.data; if (outside(d, z.size, j)) return null; double dz = t - at(d, j);
                    double d_squared = dx * dx + dy * dy + dz * dz;
                    double dist = Math.Sqrt(d_squared);
                    double mag = dt / (d_squared * dist);
                    d = mass.data; if (outside(d, mass.size, j)) return null; double mj = at(d, j);
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    d = vx.data; if (outside(d, vx.size, j)) return null; t = at(d, j) + dx * mi * mag;
                    d = vx.data; if (!outside(d, vx.size, j)) put(d, j, t);
                    d = vy.data; if (outside(d, vy.size, j)) return null; t = at(d, j) + dy * mi * mag;
                    d = vy.data; if (!outside(d, vy.size, j)) put(d, j, t);
                    d = vz.data; if (outside(d, vz.size, j)) return null; t = at(d, j) + dz * mi * mag;
                    d = vz.data; if (!outside(d, vz.size, j)) put(d, j, t);
                    j = checked(j + 1);
                    poll(ref fuel);
                }
                d = vx.data; if (!outside(d, vx.size, i)) put(d, i, ivx);
                d = vy.data; if (!outside(d, vy.size, i)) put(d, i, ivy);
                d = vz.data; if (!outside(d, vz.size, i)) put(d, i, ivz);
                i = checked(i + 1);
                poll(ref fuel);
            }
            i = 0;
            while (i < n) {
                d = x.data; if (outside(d, x.size, i)) return null; double t = at(d, i);
                d = vx.data; if (outside(d, vx.size, i)) return null; t += dt * at(d, i);
                d = x.data; if (!outside(d, x.size, i)) put(d, i, t);
                d = y.data; if (outside(d, y.size, i)) return null; t = at(d, i);
                d = vy.data; if (outside(d, vy.size, i)) return null; t += dt * at(d, i);
                d = y.data; if (!outside(d, y.size, i)) put(d, i, t);
                d = z.data; if (outside(d, z.size, i)) return null; t = at(d, i);
                d = vz.data; if (outside(d, vz.size, i)) return null; t += dt * at(d, i);
                d = z.data; if (!outside(d, z.size, i)) put(d, i, t);
                i = checked(i + 1);
                poll(ref fuel);
            }
            return Unit.it;
        }
        public static void main(string[] a) {
            var f = new Array<double>[7];
            for (int k = 0; k < 7; k++) { f[k] = new Array<double>(0); foreach (double v in Bodies.data[k]) f[k].push(v); }
            NBody.offset_momentum(f[3], f[4], f[5], f[6], Bodies.solar);
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
            int steps = int.Parse(a[0]), fuel = 1024;
            for (int i = 0; i < steps; i = checked(i + 1)) {
                advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
                poll(ref fuel);
            }
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    /** The loop has no call and no growth, so a lowering may look at each array once, before it. */
    static class NBodySpans {
        static object advance(Array<double> x, Array<double> y, Array<double> z, Array<double> vx, Array<double> vy, Array<double> vz, Array<double> mass, double dt) {
            Span<double> xs = x.view(), ys = y.view(), zs = z.view(), vxs = vx.view(), vys = vy.view(), vzs = vz.view(), masss = mass.view();
            int fuel = 1024;
            long n = x.len(); int i = 0;
            while (true) {
                if (i >= checked(n - 1)) break;
                if ((uint)i >= (uint)vxs.Length) return null; double ivx = vxs[i];
                if ((uint)i >= (uint)vys.Length) return null; double ivy = vys[i];
                if ((uint)i >= (uint)vzs.Length) return null; double ivz = vzs[i];
                if ((uint)i >= (uint)masss.Length) return null; double mi = masss[i];
                int j = checked(i + 1);
                while (j < n) {
                    if ((uint)i >= (uint)xs.Length) return null; double t = xs[i];
                    if ((uint)j >= (uint)xs.Length) return null; double dx = t - xs[j];
                    if ((uint)i >= (uint)ys.Length) return null; t = ys[i];
                    if ((uint)j >= (uint)ys.Length) return null; double dy = t - ys[j];
                    if ((uint)i >= (uint)zs.Length) return null; t = zs[i];
                    if ((uint)j >= (uint)zs.Length) return null; double dz = t - zs[j];
                    double d_squared = dx * dx + dy * dy + dz * dz;
                    double dist = Math.Sqrt(d_squared);
                    double mag = dt / (d_squared * dist);
                    if ((uint)j >= (uint)masss.Length) return null; double mj = masss[j];
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    if ((uint)j >= (uint)vxs.Length) return null; t = vxs[j] + dx * mi * mag;
                    if ((uint)j < (uint)vxs.Length) vxs[j] = t;
                    if ((uint)j >= (uint)vys.Length) return null; t = vys[j] + dy * mi * mag;
                    if ((uint)j < (uint)vys.Length) vys[j] = t;
                    if ((uint)j >= (uint)vzs.Length) return null; t = vzs[j] + dz * mi * mag;
                    if ((uint)j < (uint)vzs.Length) vzs[j] = t;
                    j = checked(j + 1);
                    
                }
                if ((uint)i < (uint)vxs.Length) vxs[i] = ivx;
                if ((uint)i < (uint)vys.Length) vys[i] = ivy;
                if ((uint)i < (uint)vzs.Length) vzs[i] = ivz;
                i = checked(i + 1);
                
            }
            i = 0;
            while (i < n) {
                if ((uint)i >= (uint)xs.Length) return null; double t = xs[i];
                if ((uint)i >= (uint)vxs.Length) return null; t += dt * vxs[i];
                if ((uint)i < (uint)xs.Length) xs[i] = t;
                if ((uint)i >= (uint)ys.Length) return null; t = ys[i];
                if ((uint)i >= (uint)vys.Length) return null; t += dt * vys[i];
                if ((uint)i < (uint)ys.Length) ys[i] = t;
                if ((uint)i >= (uint)zs.Length) return null; t = zs[i];
                if ((uint)i >= (uint)vzs.Length) return null; t += dt * vzs[i];
                if ((uint)i < (uint)zs.Length) zs[i] = t;
                i = checked(i + 1);
                
            }
            return Unit.it;
        }
        public static void main(string[] a) {
            var f = new Array<double>[7];
            for (int k = 0; k < 7; k++) { f[k] = new Array<double>(0); foreach (double v in Bodies.data[k]) f[k].push(v); }
            NBody.offset_momentum(f[3], f[4], f[5], f[6], Bodies.solar);
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
            int steps = int.Parse(a[0]);
            for (int i = 0; i < steps; i = checked(i + 1)) {
                advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
            }
            Out.line(NBody.energy(f[0], f[1], f[2], f[3], f[4], f[5], f[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }

    /** What a C# programmer with raw arrays gets: how good RyuJIT itself is on this loop. */
    static class NBodyRaw {
        static void advance(double[] x, double[] y, double[] z, double[] vx, double[] vy, double[] vz, double[] mass, double dt) {
            int n = x.Length;
            for (int i = 0; i < n - 1; i++) {
                double ivx = vx[i], ivy = vy[i], ivz = vz[i], mi = mass[i];
                for (int j = i + 1; j < n; j++) {
                    double dx = x[i] - x[j], dy = y[i] - y[j], dz = z[i] - z[j];
                    double q = dx * dx + dy * dy + dz * dz, mag = dt / (q * Math.Sqrt(q)), mj = mass[j];
                    ivx -= dx * mj * mag; ivy -= dy * mj * mag; ivz -= dz * mj * mag;
                    vx[j] += dx * mi * mag; vy[j] += dy * mi * mag; vz[j] += dz * mi * mag;
                }
                vx[i] = ivx; vy[i] = ivy; vz[i] = ivz;
            }
            for (int i = 0; i < n; i++) { x[i] += dt * vx[i]; y[i] += dt * vy[i]; z[i] += dt * vz[i]; }
        }
        public static void main(string[] a) {
            var f = new double[7][];
            for (int k = 0; k < 7; k++) f[k] = (double[])Bodies.data[k].Clone();
            var w = new Array<double>[7];
            for (int k = 0; k < 7; k++) w[k] = new Array<double>(f[k], 5);
            NBody.offset_momentum(w[3], w[4], w[5], w[6], Bodies.solar);
            Out.line(NBody.energy(w[0], w[1], w[2], w[3], w[4], w[5], w[6]).ToString("R", CultureInfo.InvariantCulture));
            int steps = int.Parse(a[0]);
            for (int i = 0; i < steps; i++) advance(f[0], f[1], f[2], f[3], f[4], f[5], f[6], 0.01);
            Out.line(NBody.energy(w[0], w[1], w[2], w[3], w[4], w[5], w[6]).ToString("R", CultureInfo.InvariantCulture));
        }
    }
}
