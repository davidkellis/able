// What both shapes share: output, marks for the cycle counter, polls, big stacks.
using System;
using System.Diagnostics;
using System.IO;
using System.Runtime.CompilerServices;
using System.Text;
using System.Threading;

static class Out {
    static readonly Stream raw = Console.OpenStandardOutput();
    static readonly byte[] buf = new byte[1 << 16];
    static int n;
    public static void line(string s) {
        int max = Encoding.UTF8.GetMaxByteCount(s.Length) + 1;
        if (max > buf.Length - n) flush();
        n += Encoding.UTF8.GetBytes(s, buf.AsSpan(n));
        buf[n++] = 10;
    }
    public static void flush() { raw.Write(buf, 0, n); raw.Flush(); n = 0; }
}

/** The JVM classes test a flag in every loop that is false until the first task starts. */
static class Poll {
    public static bool on;
    [ThreadStatic] static long deadline;
    [MethodImpl(MethodImplOptions.NoInlining)]
    public static void now() {
        long t = Stopwatch.GetTimestamp();
        if (t >= deadline) { deadline = t + Stopwatch.Frequency / 1000; Thread.Yield(); }
    }
}

/** Reports a stack that runs out, compiled in with -p:Extra=GUARD. */
static unsafe class Guard {
    [ThreadStatic] static nuint limit;
    [Conditional("GUARD"), MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void check() { byte b; if ((nuint)(&b) < limit) fail(); }
    [MethodImpl(MethodImplOptions.NoInlining)]
    static void fail() { Console.Error.WriteLine("stack overflow: recursion too deep"); Environment.Exit(1); }
    public static void enter(long bytes) { byte b; limit = (nuint)(&b) - (nuint)bytes + (1 << 16); }
}

static class Host {
    public const int Stack = 1 << 30;
    public static Thread thread(Action body) {
        var t = new Thread(() => { Guard.enter(Stack); body(); }, Stack);
        t.Start();
        return t;
    }

    static int Main(string[] args) {
        double start = Environment.TickCount64 / 1000.0;
        var body = Programs.find(args[0]);
        int runs = int.Parse(args[1]);
        var rest = args[2..];
        Exception failed = null;
        thread(() => {
            try {
                FileStream mark = null;
                // Without cycw, descriptor 9 is any file that is open, a library of .NET even.
                if (runs > 1 && Environment.GetEnvironmentVariable("CYCW_MARKS") == "9" && File.ResolveLinkTarget("/proc/self/fd/9", false)?.Name.StartsWith("pipe:") == true) { mark = new FileStream("/proc/self/fd/9", FileMode.Open, FileAccess.Write, FileShare.ReadWrite, 0); mark.WriteByte(1); }
                for (int i = 0; i < runs; i++) { body(rest); Out.flush(); mark?.WriteByte(1); }
            } catch (Exception e) { failed = e; }
        }).Join();
        if (Environment.GetEnvironmentVariable("CEILING_GC") != null)
            Console.Error.WriteLine($"gc: {GC.CollectionCount(0)} {GC.CollectionCount(1)} {GC.CollectionCount(2)} collections, paused {GC.GetTotalPauseDuration().TotalSeconds:F2} of {Environment.TickCount64 / 1000.0 - start:F2} s, {GC.GetTotalAllocatedBytes() >> 20} MB allocated");
        if (failed != null) { Console.Error.WriteLine(failed); return 1; }
        return 0;
    }
}
