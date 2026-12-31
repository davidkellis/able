// B1. Tasks as runtime async methods: what a call that could pause costs when it does not, what a
// waiting task costs, waiting deep inside calls, and tasks that never let go of their thread.
using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;
using N;

/** Able's scheduler: threads with large stacks, and one more thread when a task holds on to one. */
sealed class Scheduler : TaskScheduler {
    readonly ConcurrentQueue<Task> queue = new();
    readonly SemaphoreSlim work = new(0);
    readonly int stack, wanted;
    int threads, busy;
    long done;
    public int started;
    public Scheduler(int wanted, int stack) {
        this.wanted = wanted; this.stack = stack;
        for (int i = 0; i < wanted; i++) add();
        new Thread(watch) { IsBackground = true, Name = "watch" }.Start();
    }
    void add() { Interlocked.Increment(ref threads); started++; new Thread(loop, stack) { IsBackground = true }.Start(); }
    void loop() {
        while (true) {
            work.Wait();
            // Threads beyond the wanted number leave again once enough of them are free.
            if (!queue.TryDequeue(out var t)) continue;
            Interlocked.Increment(ref busy);
            TryExecuteTask(t);
            Interlocked.Decrement(ref busy);
            Interlocked.Increment(ref done);
        }
    }
    /** Work waits, nothing was finished for 10 ms: every thread runs a task that does not let go. */
    void watch() {
        long last = -1;
        while (true) {
            Thread.Sleep(10);
            long now = Volatile.Read(ref done);
            if (!queue.IsEmpty && now == last && threads < 256) add();
            last = now;
        }
    }
    protected override void QueueTask(Task t) { queue.Enqueue(t); work.Release(); }
    protected override bool TryExecuteTaskInline(Task t, bool queued) => !queued && Current == this && TryExecuteTask(t);
    protected override IEnumerable<Task> GetScheduledTasks() => queue;
    public Task<T> run<T>(Func<Task<T>> f) => Task.Factory.StartNew(f, CancellationToken.None, TaskCreationOptions.None, this).Unwrap();
}

interface IFib { Task<int> fib(int n); int plain(int n); }
sealed class FibA : IFib {
    public async Task<int> fib(int n) => n <= 2 ? 1 : checked(await Calls.next.fib(n - 1) + await Calls.next.fib(n - 2));
    public int plain(int n) => n <= 2 ? 1 : checked(Calls.next.plain(n - 1) + Calls.next.plain(n - 2));
}
sealed class FibB : IFib {
    public async Task<int> fib(int n) => n <= 2 ? 1 : checked(await Calls.next.fib(n - 1) + await Calls.next.fib(n - 2));
    public int plain(int n) => n <= 2 ? 1 : checked(Calls.next.plain(n - 1) + Calls.next.plain(n - 2));
}

static class Calls {
    public static IFib next;
    static Func<int, Task<int>> asyncFn;
    static Func<int, int> plainFn;
    static bool pause;
    static readonly TaskCompletionSource never = new();

    static int plain(int n) => n <= 2 ? 1 : checked(plain(n - 1) + plain(n - 2));
    static async Task<int> fib(int n) => n <= 2 ? 1 : checked(await fib(n - 1) + await fib(n - 2));
    /** With a place where it could wait, never taken. */
    static async Task<int> leaf(int n) {
        if (n <= 2) { if (pause) await never.Task; return 1; }
        return checked(await leaf(n - 1) + await leaf(n - 2));
    }
    static async ValueTask<int> value(int n) => n <= 2 ? 1 : checked(await value(n - 1) + await value(n - 2));
    static async Task<int> byDelegate(int n) => n <= 2 ? 1 : checked(await asyncFn(n - 1) + await asyncFn(n - 2));
    static int plainDelegate(int n) => n <= 2 ? 1 : checked(plainFn(n - 1) + plainFn(n - 2));
    // A loop body that calls a function which could pause, 1e8 times: the call may be inlined.
    static async Task<long> step(long v) { if (pause) await never.Task; return checked(v + 1); }
    static long stepPlain(long v) { if (pause) throw new Exception(); return checked(v + 1); }
    static async Task<long> loop(int n) { long v = 0; for (int i = 0; i < n; i++) v = await step(v); return v; }
    static long loopPlain(int n) { long v = 0; for (int i = 0; i < n; i++) v = stepPlain(v); return v; }

    static void time(string name, Func<long> f, double per) {
        double best = 1e9;
        for (int i = 0; i < 6; i++) {
            long a = GC.GetAllocatedBytesForCurrentThread();
            var w = Stopwatch.StartNew(); f(); double t = w.Elapsed.TotalNanoseconds / per;
            if (t < best) best = t;
            if (i == 5) Console.WriteLine($"{name,-44} {best,7:F2} ns/call  {(GC.GetAllocatedBytesForCurrentThread() - a) / per:F1} bytes/call");
        }
    }
    public static void run() {
        const int n = 36; const double calls = 2.0 * 14930352 - 1;
        asyncFn = byDelegate; plainFn = plainDelegate;
        time("static, plain", () => plain(n), calls);
        time("static, async Task, no pause inside", () => fib(n).Result, calls);
        time("static, async Task, could pause", () => leaf(n).Result, calls);
        time("static, async ValueTask", () => value(n).Result, calls);
        next = new FibA(); new FibB();
        time("interface, plain", () => next.plain(n), calls);
        time("interface, async", () => next.fib(n).Result, calls);
        time("delegate, plain", () => plainFn(n), calls);
        time("delegate, async", () => asyncFn(n).Result, calls);
        time("small callee in a loop, plain", () => loopPlain(100_000_000), 1e8);
        time("small callee in a loop, async", () => loop(100_000_000).Result, 1e8);
    }
}

static class Waiting {
    static long memory() { GC.Collect(); GC.WaitForPendingFinalizers(); GC.Collect(); return GC.GetTotalMemory(true); }
    static long rss() { using var p = Process.GetCurrentProcess(); return p.WorkingSet64 >> 20; }

    static async Task<long> wait(Chan<long> c) {
        if (c.poll(out long v) == Got.empty) v = (await c.receiveWaiting()).value;
        return v;
    }
    /** A wait below `depth` calls, each with a loop variable that must survive it. */
    static async Task<long> deep(Chan<long> c, int depth, long acc) {
        if (depth == 0) return await wait(c) + acc;
        long r = await deep(c, depth - 1, acc + depth);
        return r - depth + 1;
    }
    public static void million(int n, int depth) {
        long before = memory();
        var w = Stopwatch.StartNew();
        var c = new Chan<long>(1024);
        var tasks = new Task<long>[n];
        for (int i = 0; i < n; i++) tasks[i] = Task.Run(() => deep(c, depth, 0));
        SpinWait.SpinUntil(() => ThreadPool.PendingWorkItemCount == 0); Thread.Sleep(50);
        double made = w.Elapsed.TotalSeconds;
        long held = memory() - before;
        w.Restart();
        for (long i = 0; i < n; i++) if (!c.offer(i)) c.sendWaiting(i).Wait();
        long sum = 0;
        foreach (var t in tasks) sum += t.Result;
        Console.WriteLine($"{n} tasks waiting {depth} calls deep: started in {made:F2} s, {held / (double)n:F0} bytes each ({held / (double)n / (depth + 2):F0} a frame), all woken and finished in {w.Elapsed.TotalSeconds:F2} s, sum {sum}, rss {rss()} MB");
    }
    public static void threads(int n) {
        var w = Stopwatch.StartNew();
        long before = rss();
        using var go = new ManualResetEventSlim();
        var all = new Thread[n];
        try { for (int i = 0; i < n; i++) (all[i] = new Thread(() => go.Wait(), 1 << 20)).Start(); }
        catch (Exception e) { Console.WriteLine("threads: " + e.GetType().Name); }
        double made = w.Elapsed.TotalSeconds;
        Console.WriteLine($"{n} threads: started in {made:F2} s, {(rss() - before) * 1024.0 / n:F0} KB each");
        go.Set();
        foreach (var t in all) t?.Join();
    }
    /** Two tasks hand a value to and fro: the price of a pause and a wake-up. */
    public static void pingpong(int n) {
        Chan<long> a = new(1), b = new(1);
        async Task<long> side(Chan<long> from, Chan<long> to, bool first) {
            long v = 0;
            if (first) to.offer(0);
            for (int i = 0; i < n; i++) {
                if (from.poll(out v) == Got.empty) v = (await from.receiveWaiting()).value;
                if (!to.offer(v + 1)) await to.sendWaiting(v + 1);
            }
            return v;
        }
        for (int k = 0; k < 3; k++) {
            var w = Stopwatch.StartNew();
            var x = Task.Run(() => side(a, b, false)); var y = Task.Run(() => side(b, a, true));
            Task.WaitAll(x, y);
            b.poll(out _); a.poll(out _);
            Console.WriteLine($"ping-pong: {w.Elapsed.TotalMicroseconds / (2.0 * n):F2} us a hand-over");
        }
    }
    static volatile bool stop;
    /** More spinning tasks than threads, no polls in their loops; another task has to stop them. */
    public static void hogs() {
        var s = new Scheduler(4, 256 << 20);
        var w = Stopwatch.StartNew();
        var spin = new Task<long>[8];
        for (int i = 0; i < 8; i++) spin[i] = s.run(async () => { long k = 0; while (!stop) k++; await Task.Yield(); return k; });
        var last = s.run(async () => { await Task.Yield(); stop = true; return 0L; });
        last.Wait(); Task.WaitAll(spin);
        Console.WriteLine($"8 spinning tasks on 4 threads, stopped by a ninth after {w.Elapsed.TotalMilliseconds:F0} ms, {s.started} threads");
        // A task on this scheduler may recurse deeply between its pauses.
        int down(int n) => n == 0 ? 0 : 1 + down(n - 1);
        Console.WriteLine("recursion in a task: " + s.run(async () => { await Task.Yield(); return (long)down(2_000_000); }).Result);
    }
}
