// B2 redefinition, B3 errors, B4 deep stacks, B6 numbers and text.
using System;
using System.Diagnostics;
using System.Globalization;
using System.Reflection;
using System.Reflection.Emit;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;

static class Bench {
    public static void time(string name, Func<long> f, double per) {
        double best = 1e9;
        for (int i = 0; i < 8; i++) { var w = Stopwatch.StartNew(); f(); best = Math.Min(best, w.Elapsed.TotalNanoseconds / per); }
        Console.WriteLine($"{name,-52} {best,8:F2} ns");
    }
}

/** A function that code defined later may replace. The callers do not change. */
static unsafe class Redefine {
    static class Slot { public static Func<long, long> fn; public static delegate*<long, long> ptr; public static bool changed; }
    static class Fixed { public static readonly Func<long, long> fn = twice; }
    [MethodImpl(MethodImplOptions.AggressiveInlining)] static long twice(long v) => checked(v * 2 + 1);
    [MethodImpl(MethodImplOptions.NoInlining)] static long twiceCalled(long v) => checked(v * 2 + 1);
    [MethodImpl(MethodImplOptions.NoInlining)] static long slow(long v) => Slot.fn(v);

    static long direct(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= twice(i); return s; }
    static long call(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= twiceCalled(i); return s; }
    static long byField(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= Slot.fn(i); return s; }
    static long byPointer(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= Slot.ptr(i); return s; }
    static long byFixed(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= Fixed.fn(i); return s; }
    /** The original compiled in, behind a flag per function that a redefinition sets. */
    static long byFlag(int n) { long s = 0; for (int i = 0; i < n; i++) s ^= Slot.changed ? slow(i) : twice(i); return s; }

    static Func<long, long> define(long add) {
        var m = new DynamicMethod("redefined", typeof(long), new[] { typeof(long) }, typeof(Redefine).Module, true);
        var g = m.GetILGenerator();
        g.Emit(OpCodes.Ldarg_0); g.Emit(OpCodes.Ldc_I8, add); g.Emit(OpCodes.Add_Ovf); g.Emit(OpCodes.Ret);
        return m.CreateDelegate<Func<long, long>>();
    }
    public static void run() {
        const int n = 100_000_000;
        Slot.fn = twice; Slot.ptr = &twiceCalled; RuntimeHelpers.RunClassConstructor(typeof(Fixed).TypeHandle);
        Bench.time("direct, inlined", () => direct(n), n);
        Bench.time("direct, not inlined", () => call(n), n);
        Bench.time("readonly delegate (JIT knows the target)", () => byFixed(n), n);
        Bench.time("delegate in a field", () => byField(n), n);
        Bench.time("function pointer in a field", () => byPointer(n), n);
        Bench.time("flag test, original inlined behind it", () => byFlag(n), n);
        long before = byFlag(10);
        var w = Stopwatch.StartNew();
        Slot.fn = define(1000); Slot.changed = true;
        long after = byFlag(10);
        Console.WriteLine($"redefined in {w.Elapsed.TotalMilliseconds:F2} ms: {before} -> {after}");
        Bench.time("flag set: redefined code through the delegate", () => byFlag(n), n);
        Bench.time("delegate field after redefinition (DynamicMethod)", () => byField(n), n);
        // The cost of making code: 200 assemblies with one class each, collectible and run once.
        w.Restart();
        for (int i = 0; i < 200; i++) {
            var a = AssemblyBuilder.DefineDynamicAssembly(new AssemblyName("a" + i), AssemblyBuilderAccess.RunAndCollect);
            var t = a.DefineDynamicModule("m").DefineType("T", TypeAttributes.Public);
            var g = t.DefineMethod("f", MethodAttributes.Public | MethodAttributes.Static, typeof(long), new[] { typeof(long) }).GetILGenerator();
            g.Emit(OpCodes.Ldarg_0); g.Emit(OpCodes.Ldc_I4_1); g.Emit(OpCodes.Conv_I8); g.Emit(OpCodes.Add); g.Emit(OpCodes.Ret);
            t.CreateType().GetMethod("f").CreateDelegate<Func<long, long>>()(1);
        }
        Console.WriteLine($"an assembly with one class, built, loaded and run: {w.Elapsed.TotalMilliseconds / 200:F2} ms");
    }
}

static class Errors {
    sealed class Raised : Exception { public readonly object value; public Raised(object v) { value = v; } }
    static readonly Raised shared = new("x");
    [MethodImpl(MethodImplOptions.NoInlining)] static long fail(long i, int depth) { if (depth > 0) return fail(i, depth - 1) + 1; throw new Raised(i); }
    [MethodImpl(MethodImplOptions.NoInlining)] static long failShared(long i, int depth) { if (depth > 0) return failShared(i, depth - 1) + 1; throw shared; }
    static long loop(int n, int depth) { long s = 0; for (int i = 0; i < n; i++) try { s += fail(i, depth); } catch (Raised e) { s += (long)e.value & 1; } return s; }
    static long loopShared(int n, int depth) { long s = 0; for (int i = 0; i < n; i++) try { s += failShared(i, depth); } catch (Raised) { s++; } return s; }
    static long loopFinally(int n) { long s = 0; for (int i = 0; i < n; i++) try { try { s += fail(i, 0); } finally { s++; } } catch (Raised) { s++; } return s; }
    static long inlined(int n) { long s = 0; for (int i = 0; i < n; i++) try { if ((i & 1) == 0) throw new Raised(null); s++; } catch (Raised) { s += 2; } return s; }
    static long none(int n) { long s = 0; for (int i = 0; i < n; i++) try { s += i ^ s; } catch (Raised) { s++; } return s; }
    public static void run() {
        const int n = 200_000;
        Bench.time("raise and rescue, same function", () => inlined(n), n / 2.0);
        Bench.time("raise 1 call down", () => loop(n, 0), n);
        Bench.time("raise 1 call down, shared exception object", () => loopShared(n, 0), n);
        Bench.time("raise 1 call down, through an ensure", () => loopFinally(n), n);
        Bench.time("raise 10 calls down", () => loop(n, 10), n);
        Bench.time("raise 100 calls down", () => loop(n / 10, 100), n / 10.0);
        Bench.time("rescue that nothing reaches", () => none(100_000_000), 1e8);
    }
}

static unsafe class Deep {
    sealed class Node { public Node next; }
    static long down(long n) => n == 0 ? 0 : 1 + down(n - 1);
    static long forever(long n) { long a = forever(n + 1); return a + n; }
    [ThreadStatic] static nuint limit;
    static long checkedDown(long n) { byte b; if ((nuint)(&b) < limit) fail(); return n == 0 ? 0 : 1 + checkedDown(n - 1); }
    static void fail() { Console.Error.WriteLine("stack overflow: recursion too deep"); Environment.Exit(1); }
    [DllImport("overflow", EntryPoint = "able_guard")] static extern void guard();

    public static void run(string how) {
        var t = new Thread(() => {
            byte b; limit = (nuint)(&b) - (1u << 30) + 65536;
            if (how == "native") { guard(); }
            for (int i = 0; i < 3; i++) { var w = Stopwatch.StartNew(); long d = down(1_000_000); Console.WriteLine($"1e6 calls deep: {w.Elapsed.TotalMilliseconds:F1} ms"); }
            { var w = Stopwatch.StartNew(); long d = down(10_000_000); Console.WriteLine($"1e7 calls deep: {w.Elapsed.TotalMilliseconds:F1} ms"); }
            // A collection while the stack is deep has to walk it.
            { var w = Stopwatch.StartNew(); long d = deepGc(1_000_000); Console.WriteLine($"a gen0 collection below 1e6 frames: {d / 1e6:F0} ms"); }
            for (int i = 0; i < 40; i++) { down(1000); checkedDown(1000); }
            Thread.Sleep(200);
            Bench.time("a recursive call", () => { long s = 0; for (int i = 0; i < 100_000; i++) s += down(1000); return s; }, 1e8);
            Bench.time("a recursive call with a stack check", () => { long s = 0; for (int i = 0; i < 100_000; i++) s += checkedDown(1000); return s; }, 1e8);
            Console.Out.Flush();
            if (how == "checked") checkedDown(long.MaxValue); else forever(0);
        }, 1 << 30);
        t.Start(); t.Join();
    }
    static long deepGc(long n) {
        if (n > 0) return deepGc(n - 1) + 0;
        var w = Stopwatch.StartNew(); GC.Collect(0); return (long)w.Elapsed.TotalNanoseconds;
    }
}

static class Numbers {
    [MethodImpl(MethodImplOptions.NoInlining)] static UInt128 mulmod(UInt128 a, UInt128 b, UInt128 m) => a * b % m;
    [MethodImpl(MethodImplOptions.NoInlining)] static Int128 addmul(Int128 a, Int128 b, Int128 c) => checked(a * b + c);
    static long i64(int n) { long s = 1; for (int i = 0; i < n; i++) s = checked(s * 3 % 1000003 + i); return s; }
    static long u128(int n) { UInt128 s = 1; for (int i = 0; i < n; i++) s = mulmod(s + (uint)i, 0x123456789ABCDEFUL, 0xFFFFFFFFFFFFFFC5UL); return (long)s; }
    static long i128(int n) { Int128 s = 1; for (int i = 0; i < n; i++) s = addmul(s & 0xFFFFFFFFFFFF, 12345, i); return (long)s; }
    static readonly double[] sample = new double[100_000];
    public static void run() {
        const int n = 20_000_000;
        Bench.time("i64: checked multiply, remainder, add", () => i64(n), n);
        Bench.time("u128: multiply and remainder", () => u128(n), n);
        Bench.time("i128: checked multiply and add", () => i128(n), n);
        try { Console.WriteLine(checked(Int128.MaxValue + 1)); } catch (OverflowException) { Console.WriteLine("i128 overflow is caught"); }
        var r = new Random(1);
        for (int i = 0; i < sample.Length; i++) { do sample[i] = BitConverter.Int64BitsToDouble(r.NextInt64(long.MinValue, long.MaxValue)); while (!double.IsFinite(sample[i])); }
        Bench.time("double to shortest text", () => { long s = 0; Span<byte> b = stackalloc byte[32]; foreach (double d in sample) { d.TryFormat(b, out int k, "R", CultureInfo.InvariantCulture); s += k; } return s; }, sample.Length);
        var texts = Array.ConvertAll(sample, d => Encoding.UTF8.GetBytes(d.ToString("R", CultureInfo.InvariantCulture)));
        Bench.time("text to double", () => { long s = 0; foreach (var t in texts) s += double.Parse(t, CultureInfo.InvariantCulture) > 0 ? 1 : 0; return s; }, sample.Length);
        int bad = 0;
        for (int i = 0; i < sample.Length; i++) if (double.Parse(texts[i], CultureInfo.InvariantCulture) != sample[i]) bad++;
        Console.WriteLine($"round trips that fail: {bad}; 5e-324 -> {5e-324:R}, 1e23 -> {1e23:R}, 2^63 -> {9.223372036854775807E18:R}, -0.0 -> {-0.0:R}");
        string e = "e\u0301 \uD83D\uDC68\u200D\uD83D\uDC69\u200D\uD83D\uDC67 \u1100\u1161\u11A8";
        var g = StringInfo.GetTextElementEnumerator(e); int clusters = 0; while (g.MoveNext()) clusters++;
        Console.WriteLine($"grapheme clusters: {clusters} (5 expected); NFC length {"e\u0301".Normalize(NormalizationForm.FormC).Length}; upper of \u00DF: {"\u00DF".ToUpperInvariant()}; invariant mode: {AppContext.TryGetSwitch("System.Globalization.Invariant", out bool inv) && inv}");
        int assigned = 0; for (int c = 0; c <= 0x10FFFF; c++) if (Rune.IsValid(c) && Rune.GetUnicodeCategory(new Rune(c)) != UnicodeCategory.OtherNotAssigned) assigned++;
        Console.WriteLine($"code points with a category: {assigned}");
    }
}

static class FeatureMain {
    static void Main(string[] a) {
        Console.WriteLine($"-- {string.Join(' ', a)}");
        switch (a[0]) {
            case "calls": Calls.run(); break;
            case "warmpool": break;
            case "million": Waiting.million(int.Parse(a[1]), int.Parse(a[2])); break;
            case "threads": Waiting.threads(int.Parse(a[1])); break;
            case "pingpong": Waiting.pingpong(300_000); break;
            case "hogs": Waiting.hogs(); break;
            case "redefine": Redefine.run(); break;
            case "errors": Errors.run(); break;
            case "deep": Deep.run(a[1]); break;
            case "numbers": Numbers.run(); break;
        }
    }
}
