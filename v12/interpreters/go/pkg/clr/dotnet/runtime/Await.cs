using System;
using System.Collections.Concurrent;
using System.Diagnostics;
using System.Threading;
using System.Threading.Tasks;
using able.net;

namespace java.util.function {
    [Effect("calls waits")]
    public interface Function { Task<object> apply(object argument); }
}

namespace able.prog {
    using java.lang;
    using java.util.function;

    /** `await [...]`: the choice among arms that are ready (AwaitProtocol.java). */
    [Effect("calls waits")]
    public static class AwaitProtocol {
        [Effect("calls waits")]
        public interface Arm {
            bool isReady();
            bool isDefault();
            Runnable register(Runnable waker);
            Task<object> commit();
        }
        [Effect("calls waits")]
        public interface WakeBridge { Runnable runnable(); }
        public static Runnable unwrapWaker(object function, Runnable adapter) => function is WakeBridge b ? b.runnable() : adapter;

        // A peer claims the whole selection, not one registration: an arm that
        // loses never takes a value.
        internal sealed class Choice(Signal signal, int index) : Runnable {
            internal bool claim(object resource) {
                lock (signal) {
                    if (signal.selected != -1 && signal.selected != index || signal.reservation != null && signal.reservation != resource) return false;
                    signal.reservation = resource;
                    signal.selected = index;
                    return true;
                }
            }
            internal bool available(object resource) {
                lock (signal) return (signal.selected == -1 || signal.selected == index) && (signal.reservation == null || signal.reservation == resource);
            }
            internal Fiber owner => signal.waiter;
            public void run() => signal.fire();
        }
        internal sealed class Signal {
            internal readonly Fiber waiter = Fiber.current;
            internal volatile int selected = -1;
            internal object reservation;
            internal volatile bool active = true, fired;
            static readonly Spinning spinning = new();
            bool spun;
            internal void fire() { if (active) { fired = true; waiter.unpark(); } }
            internal int select(int index) { lock (this) return selected == -1 ? selected = index : selected; }
            internal bool retire() {
                lock (this) {
                    if (selected != -1) return false;
                    selected = -2;
                    return true;
                }
            }
            internal bool spin() {
                if (spun) return false;
                spun = true;
                for (int i = 0, budget = spinning.budget; i < budget; i++) {
                    if (fired) { spinning.succeeded(); return true; }
                    if (Spinning.crowded(i)) return false;
                    Thread.SpinWait(1);
                }
                spinning.failed();
                return false;
            }
        }
        // Arms made in Able call the channel with a waker of their own: this is the one it stands for.
        [ThreadStatic] static Choice registering;
        internal static Choice choiceOf(Runnable waker) => registering ?? waker as Choice;
        static Runnable register(Arm arm, Choice choice) {
            var outer = registering;
            registering = choice;
            try { return arm.register(choice); } finally { registering = outer; }
        }

        sealed class Retry : Exception { }
        public static object committed(object value) => Futures.awaitRetry(value) ? throw new Retry() : value;
        static async Task<object> commit(Arm arm) {
            try { return await arm.commit(); } catch (Retry) { return Futures.AWAIT_RETRY; }
        }

        static int cursor;
        static KernelFailure failure(string text) => new(Str.of("FutureError"), Str.of(text));
        static void checkCancellation() {
            if (Fiber.current.interrupted || Futures.cancelled() > 0) throw failure("await interrupted");
        }

        public static Task<object> choose(Arm[] arms) => chooseCollected((Arm[])arms.Clone());
        public static async Task<object> chooseCollected(Arm[] arms) {
            if (arms.Length == 0) throw failure("nothing to wait for: the list is empty");
            var defaults = new bool[arms.Length];
            int fallback = -1;
            for (int i = 0; i < arms.Length; i++) {
                if (arms[i] == null) throw failure("await arm is nil");
                if (!(defaults[i] = arms[i].isDefault())) continue;
                if (fallback >= 0) throw failure("await accepts at most one default arm");
                fallback = i;
            }
            var ready = new int[arms.Length];
            while (true) {
                checkCancellation();
                int winner = select(arms, defaults, ready);
                if (winner < 0) winner = fallback >= 0 ? fallback : settle(arms, defaults, ready);
                object value = winner >= 0 ? await commit(arms[winner]) : await waitFor(arms, defaults, ready);
                if (!Futures.awaitRetry(value)) return value;
            }
        }
        static async Task<object> waitFor(Arm[] arms, bool[] defaults, int[] ready) {
            var signal = new Signal();
            var registrations = new Runnable[arms.Length];
            try {
                for (int i = 0; i < arms.Length; i++) if (!defaults[i]) registrations[i] = register(arms[i], new Choice(signal, i));
                while (true) {
                    checkCancellation();
                    int winner = signal.selected;
                    if (winner < 0 && (winner = select(arms, defaults, ready)) >= 0) winner = signal.select(winner);
                    if (winner >= 0) {
                        cancel(registrations, winner);
                        return await commit(arms[winner]);
                    }
                    if (signal.fired && signal.retire()) return Futures.AWAIT_RETRY;
                    if (!signal.fired && !signal.spin()) await Fiber.park();
                }
            } finally {
                lock (signal) signal.selected = -2;
                signal.active = false;
                cancel(registrations, -1);
            }
        }
        static readonly Spinning settling = new();
        static int settle(Arm[] arms, bool[] defaults, int[] ready) {
            const int look = 16;
            for (int spent = look, budget = settling.budget; spent <= budget; spent += look) {
                if (Spinning.crowded(spent)) return -1;
                Thread.SpinWait(look);
                int winner = select(arms, defaults, ready);
                if (winner >= 0) { settling.succeeded(); return winner; }
            }
            settling.failed();
            return -1;
        }
        static int select(Arm[] arms, bool[] defaults, int[] ready) {
            int count = 0;
            for (int i = 0; i < arms.Length; i++) if (!defaults[i] && arms[i].isReady()) ready[count++] = i;
            return count == 0 ? -1 : count == 1 ? ready[0] : ready[(uint)Interlocked.Increment(ref cursor) % (uint)count];
        }
        static void cancel(Runnable[] registrations, int keep) {
            for (int i = 0; i < registrations.Length; i++) {
                if (i == keep || registrations[i] is not { } registration) continue;
                registrations[i] = null;
                try { registration.run(); } catch (Exception) { }
            }
        }
    }

    sealed class Callback(Action action) : Runnable { public void run() => action(); internal static readonly Callback None = new(() => { }); }

    /** The arms of the kernel; their callbacks run in the task that awaits. */
    [Effect("keeps 0 keeps 1 waits")]
    public static class AwaitBuiltins {
        public static AwaitProtocol.Arm defaultArm(Function callback) => new Default(callback);
        public static AwaitProtocol.Arm sleep(long milliseconds, Function callback) => new Sleep(System.Math.Max(0, milliseconds), callback);

        sealed class Default(Function callback) : AwaitProtocol.Arm {
            public bool isReady() => true;
            public bool isDefault() => true;
            public Runnable register(Runnable waker) => Callback.None;
            public Task<object> commit() => callback.apply(null);
        }
        sealed class Sleep(long milliseconds, Function callback) : AwaitProtocol.Arm {
            readonly long started = Stopwatch.GetTimestamp();
            double remaining => milliseconds - Stopwatch.GetElapsedTime(started).TotalMilliseconds;
            public bool isReady() => remaining <= 0;
            public bool isDefault() => false;
            public Runnable register(Runnable waker) {
                double left = remaining;
                if (left <= 0) { waker.run(); return Callback.None; }
                // The timer counts whole milliseconds: up, or the arm would not be ready.
                var timer = new Timer(_ => Fiber.start(waker.run), null, (long)System.Math.Min(System.Math.Ceiling(left), uint.MaxValue - 1), Timeout.Infinite);
                return new Callback(timer.Dispose);
            }
            public Task<object> commit() => callback.apply(null);
        }
    }

    /** A ?T of which only its receiver knows what T is. */
    sealed class Opened(bool ok, object value) : Outcome {
        public readonly bool ok = ok;
        public object content => value;
        public bool failed => !ok;
    }

    /** An arm on a Future (0), a channel (2 receives, 3 sends) or a mutex (4). */
    [Effect("keeps 0 keeps 1 keeps 2 keeps 3 calls waits")]
    public sealed class Arm(int kind, object carrier, object payload, Function callback) : AwaitProtocol.Arm {
        public readonly object carrier = carrier; // the program reads the Future of an arm
        public bool isDefault() => false;
        public bool isReady() => kind switch {
            0 => ((java.util.concurrent.FutureTask)carrier)?.isDone() ?? false,
            2 => ((Chan)carrier)?.awaitRecvReady(this) ?? false,
            3 => ((Chan)carrier)?.awaitSendReady(this) ?? false,
            _ => ((Mutex)carrier).awaitLockReady(),
        };
        public Runnable register(Runnable waker) => kind switch {
            0 => new Callback(((java.util.concurrent.FutureTask)carrier).listen(waker.run)),
            2 => ((Chan)carrier)?.registerAwait(this, false, null, waker) ?? Callback.None,
            3 => ((Chan)carrier)?.registerAwait(this, true, payload, waker) ?? Callback.None,
            _ => ((Mutex)carrier).register(waker),
        };
        public async Task<object> commit() {
            switch (kind) {
                case 0: return await Futures.value((java.util.concurrent.FutureTask)carrier);
                case 2:
                    object received = ((Chan)carrier).commitAwaitReceive(this);
                    if (Futures.awaitRetry(received)) return received;
                    var value = new Opened(received != null, (received as Chan.Received)?.value);
                    return callback == null ? value : await callback.apply(value);
                case 3: if (!((Chan)carrier).commitAwaitSend(this, payload)) return Futures.AWAIT_RETRY; break;
                default: if (!((Mutex)carrier).tryLock()) return Futures.AWAIT_RETRY; break;
            }
            return await callback.apply(null);
        }
    }

    /** A mutex of Able: any task may unlock it (Mutex.java). */
    [Effect("calls waits")]
    public sealed class Mutex {
        int held;
        int waiting; // how many are in the queue, or on the way there
        sealed class Waiter(Fiber fiber) { public readonly Fiber fiber = fiber; public volatile bool done; }
        readonly ConcurrentQueue<Waiter> queue = new();
        volatile ConcurrentDictionary<Runnable, bool> listeners;

        public static Mutex create() => new();
        public bool tryLock() => Volatile.Read(ref held) == 0 && Interlocked.CompareExchange(ref held, 1, 0) == 0;
        public bool lock_now() => tryLock();
        public async Task @lock() {
            for (int i = 0; Scheduler.parallel && i < 8; i++) {
                if (Spinning.crowded(i << 4)) break;
                Thread.SpinWait(32);
                if (tryLock()) return;
            }
            var self = Fiber.current;
            Interlocked.Increment(ref waiting);
            Waiter mine = null;
            try {
                while (true) {
                    queue.Enqueue(mine = new(self));
                    // The queue first, then the lock: unlock looks the other way round.
                    if (tryLock()) return;
                    if (self.interrupted) throw Chan.interrupted("mutex lock interrupted");
                    await Fiber.park();
                    mine.done = true;
                    if (tryLock()) return;
                }
            } finally {
                mine.done = true; // what is still in the queue wakes nobody
                // It may have used up the wake-up of another.
                if (Interlocked.Decrement(ref waiting) > 0 && Volatile.Read(ref held) == 0) wakeOne();
            }
        }
        void wakeOne() {
            while (queue.TryDequeue(out var next)) if (!next.done) { next.fiber.unpark(); return; }
        }
        public void unlock() {
            if (Interlocked.CompareExchange(ref held, 0, 1) != 1) throw new KernelFailure(Str.of("MutexUnlocked"), Str.of("unlock of unlocked mutex"));
            if (Volatile.Read(ref waiting) > 0) wakeOne();
            var wakers = listeners;
            if (wakers != null) foreach (var (waker, _) in wakers) if (wakers.TryRemove(waker, out _)) try { waker.run(); } catch (Exception) { }
        }
        /** Runs the waker once the mutex is unlocked, and just once. */
        public Runnable register(Runnable waker) {
            if (Volatile.Read(ref held) != 0) {
                var wakers = listeners;
                if (wakers == null) { Interlocked.CompareExchange(ref listeners, new(), null); wakers = listeners; }
                wakers[waker] = true;
                if (Volatile.Read(ref held) != 0 || !wakers.TryRemove(waker, out _)) return new Callback(() => wakers.TryRemove(waker, out _));
            }
            waker.run();
            return Callback.None;
        }
        public bool awaitLockReady() => Volatile.Read(ref held) == 0;
    }
}
