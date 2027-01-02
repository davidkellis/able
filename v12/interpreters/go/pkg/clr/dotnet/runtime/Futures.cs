using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using able.net;

namespace java.util.concurrent {
    [Effect("calls waits")]
    public interface Callable { Task<object> call(); }

    /** A Future: a task's result, once there is one. */
    [Effect("calls waits")]
    public sealed class FutureTask : Fiber {
        internal const int Running = 0, Success = 1, Cancelled = 2, Failed = 3;
        internal volatile int state;
        bool returned; // the value is an Error
        object value;
        Exception error;
        readonly Callable body;
        List<Action> listeners; // guarded by this
        internal readonly bool registered;
        internal volatile bool started;
        // For a failure that nobody asks for (TaskFailures.cs).
        readonly Place site;
        internal TaskFailures.Scope scope;
        volatile bool asked, detached;
        volatile TaskFailures.Watch unseen; // goes with the task

        internal FutureTask(Callable body, bool registered, Place site) {
            this.body = body;
            this.site = site;
            scope = TaskFailures.scope;
            this.registered = registered;
            task = this;
        }
        internal bool done => state != Running;

        void finish(int how, object value, Exception error) {
            List<Action> waiting;
            lock (this) {
                if (state != Running) return;
                this.value = value;
                this.error = error;
                state = how;
                waiting = listeners;
                listeners = null;
            }
            if (waiting != null) foreach (var listener in waiting) listener();
        }
        /** Calls back when it is done; returns what takes that back. */
        internal Action listen(Action listener) {
            lock (this) if (state == Running) {
                (listeners ??= []).Add(listener);
                return () => { lock (this) listeners?.Remove(listener); };
            }
            listener();
            return () => { };
        }

        /** The body of a task. A trace of its errors ends here (Trace.cs). */
        internal async Task run() {
            started = true;
            try {
                object result = await body.call();
                if (result is able.prog.Futures.Returned error) {
                    returned = true;
                    finish(Success, error.value, null);
                    if (state == Success) leave(error.raised);
                } else finish(Success, result, null);
            }
            catch (Exception failure) { finish(Failed, null, failure); if (state == Failed) leave(failure); }
            if (registered) able.prog.Futures.retire(this);
        }

        void leave(Exception failure) {
            if (asked) return;
            var left = new TaskFailures.Failure(failure, site, scope);
            unseen = new(left);
            if (asked) left.settle();
            else if (detached) left.report();
            else TaskFailures.failed(left);
            if (asked) left.settle();
        }
        /** Somebody has seen that it failed. */
        internal void ask() { asked = true; unseen?.failure.settle(); }
        /** Nothing holds it, so a failure is reported at once. */
        internal void detach() { detached = true; unseen?.failure.report(); }

        internal async Task settle() {
            if (done) return;
            var self = current;
            var forget = listen(self.unpark);
            while (!done) {
                if (self.interrupted) { forget(); return; }
                await park();
            }
        }
        /** The result of a task that is done. */
        internal object result() {
            if (state == Cancelled) throw new able.prog.Futures.Failure("Future cancelled");
            if (state == Failed) { ask(); Trace.rethrow(error, 0); }
            if (returned) ask();
            return value;
        }
        internal Exception failure { get { ask(); return error; } }

        public bool cancel(bool interrupt) {
            if (done) return false;
            finish(Cancelled, null, null);
            if (state != Cancelled) return false;
            if (interrupt) this.interrupt();
            return true;
        }
        public bool isCancelled() => state == Cancelled;
        public bool isDone() => done;
    }
}

namespace able.prog {
    using java.util.concurrent;

    /** What Able's Future is made of; Futures.java says what each function means. */
    [Effect("calls waits")]
    public static class Futures {
        static readonly ConcurrentDictionary<FutureTask, bool> pending = new();
        public static readonly object AWAIT_RETRY = new();

        [Effect("none")]
        internal sealed class Failure(string message) : KernelFailure(Str.of("FutureError"), Str.of(message));

        public static bool awaitRetry(object value) => value == AWAIT_RETRY;

        public static FutureTask start(Callable body, Place at) {
            var task = new FutureTask(body, true, at);
            pending[task] = true;
            if (TaskFailures.testing) TaskFailures.started(task);
            task.begin(() => _ = task.run());
            return task;
        }
        internal static void retire(FutureTask task) {
            pending.TryRemove(task, out _);
            if (TaskFailures.testing) TaskFailures.finished(task);
        }

        /** Runs a body that is short before its handle is returned. */
        static FutureTask eager(Callable body, Place at) {
            var task = new FutureTask(body, false, at);
            var fiber = Fiber.current;
            var outer = fiber.task;
            fiber.task = task;
            Fiber.enter();
            Fiber.wait(task.run()); // the compiler gives it only bodies that do not pause
            fiber.task = outer;
            return task;
        }
        public static FutureTask startInline(Callable body, Place at) => eager(body, at);
        public static FutureTask startBounded(Callable body, Place at) => eager(body, at);
        public static FutureTask startJoined(Callable body, Place at) => eager(body, at);

        public static int cancelled() => Fiber.current.task is FutureTask t ? t.isCancelled() ? 1 : 0 : -1;
        public static bool isCancelled() => cancelled() > 0;
        public static int status(FutureTask task) {
            int state = task.state;
            if (state == FutureTask.Failed) task.ask();
            return state;
        }
        /** What a body hands over when its result is an Error: a failure, if nobody asks. */
        [Effect("keeps 0 keeps 1")]
        internal sealed class Returned(object value, Exception raised) { internal readonly object value = value; internal readonly Exception raised = raised; }
        [Effect("keeps 0 keeps 1")] public static object returned(object value, Exception raised) => new Returned(value, raised);
        [Effect("none")] public static object result(object handed) => handed is Returned error ? error.value : handed;

        /** For a task that nothing holds. */
        public static void detach(FutureTask task) => task.detach();

        /** Nothing: a loop that does not pause keeps its thread (Scheduler.cs). */
        [Effect("none")] public static void poll() { }

        public static async Task yield() {
            if (Fiber.current.task != null && (Scheduler.crowded || runnable())) await Fiber.yield();
        }
        /** Whether another task could go on. */
        static bool runnable() {
            var self = Fiber.current;
            foreach (var (task, _) in pending) if (task != self && !task.waiting) return true;
            return false;
        }

        public static async Task<object> value(FutureTask task) {
            await task.settle();
            if (!task.done) throw new Failure("future wait interrupted");
            return task.result();
        }

        [Effect("none")]
        public sealed class Observed {
            public readonly bool ok; public readonly object value, raised;
            /** The operation of an overflow; the text of a FutureError. */
            public readonly Str overflow, error;
            internal Observed(object value) { ok = true; this.value = value; }
            internal Observed(string text) { error = Str.of(text); }
            internal Observed(Exception failure) {
                raised = (failure as Raised)?.value;
                if (failure is ArithmeticException e) overflow = Numerics.overflowOperation(e);
                error = Str.of("Future failed: " + java.lang.Throwable.getMessage(failure));
            }
        }
        /** The result of Future.value(): the task's error is a value. */
        public static async Task<Observed> observe(FutureTask task) {
            await task.settle();
            return task.state switch {
                FutureTask.Success => new Observed(task.result()),
                FutureTask.Cancelled => new Observed("Future cancelled"),
                FutureTask.Failed => new Observed(task.failure),
                _ => new Observed("future wait interrupted"),
            };
        }

        /** Waits until every other task waits for something or is done. */
        public static async Task flush() {
            for (int i = 0; runnable(); i++) {
                if (i < 20) { await Fiber.yield(); Thread.SpinWait(50); } else await Fiber.park(TimeSpan.FromMilliseconds(1));
            }
        }
    }
}
