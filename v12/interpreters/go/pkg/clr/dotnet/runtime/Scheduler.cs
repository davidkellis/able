using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using System.Threading.Tasks;

namespace able.net {
    /**
     * A task of Able: what it does next, and whether someone woke it. park and
     * unpark are those of java.util.concurrent's LockSupport, so that channels,
     * mutexes and await are the JVM's algorithms.
     */
    [Effect("calls waits")]
    public class Fiber {
        const int Empty = 0, Permit = 1, Parked = 2;
        [ThreadStatic] static Fiber running;
        Action next;
        int state;
        int nested; // its thread waits with it: below are calls that cannot pause
        volatile bool awake, asked;
        /** What the library calls the current task: none in main. */
        internal java.util.concurrent.FutureTask task;

        internal static Fiber current => running ??= new();
        /** A new one, which begins with an action. */
        internal static void start(Action body) => Scheduler.add(new Fiber { next = body });
        internal void begin(Action body) { next = body; Scheduler.add(this); }

        internal bool interrupted => asked;
        internal bool takeInterrupt() { bool was = asked; asked = false; return was; }
        internal void interrupt() { asked = true; unpark(); }
        internal bool waiting => Volatile.Read(ref state) == Parked;

        /** What a worker does with it until it pauses or ends. Then it may already run elsewhere. */
        internal void run() {
            running = this;
            var go = next;
            next = null;
            go();
        }

        /** Pauses until unpark, or not at all when that came first. */
        internal static Parking park() => new(current);
        internal readonly struct Parking(Fiber fiber) : ICriticalNotifyCompletion {
            public Parking GetAwaiter() => this;
            public bool IsCompleted => fiber.asked || Interlocked.CompareExchange(ref fiber.state, Empty, Permit) == Permit;
            public void GetResult() { }
            public void OnCompleted(Action then) => UnsafeOnCompleted(then);
            public void UnsafeOnCompleted(Action then) {
                var f = fiber;
                f.next = then;
                if (Interlocked.CompareExchange(ref f.state, Parked, Empty) != Empty) {
                    Volatile.Write(ref f.state, Empty);
                    f.ready();
                } else if (f.asked && Interlocked.CompareExchange(ref f.state, Empty, Parked) == Parked) f.ready();
            }
        }
        /** The same, at most so long. */
        internal static async Task park(TimeSpan time) {
            var self = current;
            using var timer = new Timer(_ => self.unpark(), null, time, Timeout.InfiniteTimeSpan);
            await park();
        }

        internal void unpark() {
            while (true) {
                int s = Volatile.Read(ref state);
                if (s == Permit) return;
                if (Interlocked.CompareExchange(ref state, s == Parked ? Empty : Permit, s) != s) continue;
                if (s == Parked) ready();
                return;
            }
        }
        void ready() {
            if (nested == 0) { Scheduler.add(this); return; }
            lock (this) { awake = true; Monitor.Pulse(this); }
        }

        /** Lets others run first. */
        internal static Yielding yield() => new(current);
        internal readonly struct Yielding(Fiber fiber) : ICriticalNotifyCompletion {
            public Yielding GetAwaiter() => this;
            public bool IsCompleted { get { if (fiber.nested == 0) return false; Thread.Yield(); return true; } }
            public void GetResult() { }
            public void OnCompleted(Action then) => UnsafeOnCompleted(then);
            public void UnsafeOnCompleted(Action then) { fiber.next = then; Scheduler.add(fiber); }
        }

        // A call that may pause, from code that cannot: enter() before it, wait()
        // with what it returned. The thread stays, and runs the rest itself.
        public static void enter() => current.nested++;
        public static T wait<T>(Task<T> call) {
            leave(call);
            return call.GetAwaiter().GetResult();
        }
        public static void wait(Task call) {
            leave(call);
            call.GetAwaiter().GetResult();
        }
        static void leave(Task call) {
            var self = current;
            if (!call.IsCompleted) while (true) { self.step(); if (call.IsCompleted) break; }
            self.nested--;
        }
        internal void enterHere() => nested++;
        internal void leaveHere() => nested--;
        /** Waits with the thread until unpark, and goes on. */
        internal void step() {
            for (int i = 0; i < 400 && !awake; i++) Thread.SpinWait(4);
            if (!awake) {
                Scheduler.hold();
                lock (this) while (!awake) Monitor.Wait(this);
            }
            awake = false;
            run();
        }
    }

    /**
     * Runs tasks: as many threads as processors, and one more for each that
     * does not come back. A thread that ran one task for 10 ms while others wait
     * is counted out, and so is one that waits itself, at once; another takes its
     * place. Back here it leaves if there are enough. A loop that is counted out
     * also gets less of a processor than the others, or a thousand of them would
     * leave the rest a thousandth (Linux; a thread cannot take that back, so it
     * ends after its task). So no loop has to ask
     * whether others want to run, and every ready task runs in the end.
     */
    static class Scheduler {
        const int Stack = 1 << 30, Tick = 10;
        static readonly int wanted = Environment.ProcessorCount;
        static readonly ConcurrentQueue<Fiber> queue = new();
        static readonly SemaphoreSlim wake = new(0);
        static readonly object door = new();
        static readonly List<Worker> workers = []; // all of them; guarded by door, as is counted
        static readonly Stack<Worker> spare = new();
        static int counted, sleeping, looking;
        static Thread watch;
        static readonly AutoResetEvent work = new(false);
        static volatile bool watching, more; // it looks; it is to make a thread

        sealed class Worker {
            public volatile bool busy;
            public bool counts = true;      // guarded by door
            public bool slow;               // the same
            public int thread;              // its number in the system
            public long round, seen = -1;   // tasks it has run; what the watcher saw
            public readonly SemaphoreSlim call = new(0);
        }
        [ThreadStatic] static Worker me;

        internal static bool crowded => !queue.IsEmpty;
        internal static readonly bool parallel = Environment.ProcessorCount > 1;

        internal static void add(Fiber fiber) {
            queue.Enqueue(fiber); // a full fence
            if (!wakeOne() && Volatile.Read(ref counted) < wanted) grow();
            if (!watching) { watching = true; work.Set(); }
        }
        static bool wakeOne() {
            while (true) {
                int n = Volatile.Read(ref sleeping);
                if (n == 0) return false;
                if (Interlocked.CompareExchange(ref sleeping, n - 1, n) == n) { wake.Release(); return true; }
            }
        }
        static void grow() {
            // A new thread gets the share of the one that makes it.
            if (me is { slow: true }) { more = true; work.Set(); return; }
            Worker w;
            bool first = false;
            lock (door) {
                if (counted >= wanted) return;
                counted++;
                if (spare.TryPop(out w)) { w.counts = true; w.call.Release(); return; }
                workers.Add(w = new Worker());
                if (watch == null) { first = true; watch = new Thread(look) { IsBackground = true, Name = "able-watch" }; }
            }
            // These wait until the thread runs, which takes long on a busy machine.
            if (first) watch.Start();
            new Thread(() => loop(w), Stack) { IsBackground = true, Name = "able" }.Start();
        }

        static void loop(Worker self) {
            me = self;
            if (OperatingSystem.IsLinux()) self.thread = gettid();
            if (!queue.IsEmpty && Volatile.Read(ref counted) < wanted) grow();
            while (true) {
                if (!self.counts && !back(self)) {
                    if (self.slow) return;
                    self.call.Wait();
                    continue;
                }
                if (!queue.TryDequeue(out var fiber)) { rest(); continue; }
                self.round++;
                self.busy = true;
                fiber.run();
                self.busy = false;
            }
        }
        /** Counts a thread in again that was counted out, or sets it aside. */
        static bool back(Worker self) {
            lock (door) {
                if (self.counts) return true;
                if (self.slow) {
                    workers.Remove(self);
                    if (counted < wanted && !queue.IsEmpty) grow();
                    return false;
                }
                if (counted < wanted) { counted++; return self.counts = true; }
                spare.Push(self);
                return false;
            }
        }
        /** Waits for work: a little by looking, as most of it comes soon. */
        static void rest() {
            if (parallel && Interlocked.Increment(ref looking) <= wanted / 2)
                for (int i = 0; i < 100; i++) {
                    if (!queue.IsEmpty) { Interlocked.Decrement(ref looking); return; }
                    Thread.SpinWait(4);
                }
            Interlocked.Decrement(ref looking);
            Interlocked.Increment(ref sleeping);
            if (!queue.IsEmpty && takeBack()) return;
            wake.Wait();
        }
        static bool takeBack() {
            while (true) {
                int n = Volatile.Read(ref sleeping);
                if (n == 0) return false; // someone is waking this thread
                if (Interlocked.CompareExchange(ref sleeping, n - 1, n) == n) return true;
            }
        }

        static void slow(Worker w) {
            lock (door) if (w.counts && w.thread != 0 && setpriority(0, w.thread, 10) == 0) w.slow = true;
        }
        [DllImport("libc")] static extern int gettid();
        [DllImport("libc")] static extern int setpriority(int which, int who, int priority);

        /** The current thread is going to wait with its task. */
        internal static void hold() { if (me is Worker self) countOut(self); }
        static void leave(Worker w) {
            lock (door) {
                if (!w.counts) return;
                w.counts = false;
                counted--;
            }
        }
        static void countOut(Worker w) {
            leave(w);
            if (!queue.IsEmpty && !wakeOne()) grow();
        }

        /** Counts out the threads that do not come back while work waits. */
        static void look() {
            int idle = 0;
            while (true) {
                if (queue.IsEmpty) {
                    if (++idle > 20) { watching = false; Interlocked.MemoryBarrier(); if (queue.IsEmpty && !more) work.WaitOne(); watching = true; idle = 0; }
                } else idle = 0;
                work.WaitOne(Tick);
                if (more) { more = false; if (!queue.IsEmpty) grow(); continue; }
                Worker[] held;
                lock (door) held = workers.FindAll(w => w.counts && w.busy && Volatile.Read(ref w.round) == w.seen).ToArray();
                if (!queue.IsEmpty) {
                    foreach (var w in held) { slow(w); leave(w); }
                    foreach (var w in held) if (!queue.IsEmpty && !wakeOne()) grow();
                }
                lock (door) foreach (var w in workers) w.seen = w.busy ? Volatile.Read(ref w.round) : -1;
            }
        }
    }
}
