using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using able.net;
using able.prog;
using java.util.concurrent;

namespace able.net {
    /**
     * Failed tasks that nobody has asked for their result (spec 12.2.5), as
     * TaskFailures.java. Tasks that succeed have nothing to do with it.
     */
    [Effect("none")]
    static class TaskFailures {
        /** Those that somebody may still ask, by age; guarded by itself, as is ending. */
        static readonly SortedDictionary<long, Failure> open = [];
        static long made;
        static bool ending;
        static volatile Inbox inbox;
        internal static Scope root; // the test that runs outside every task

        /** What a task's failure tells, without the task, which may be collected. */
        internal sealed class Failure(Exception error, Place site, Scope scope) {
            internal readonly Exception error = error;
            internal readonly Scope scope = scope;
            internal readonly long number = Interlocked.Increment(ref made);
            int settled;

            /** Somebody has seen the failure. */
            internal void settle() {
                if (Interlocked.Exchange(ref settled, 1) == 0) lock (open) open.Remove(number);
            }
            /** Nobody can ask any more. */
            internal void report() {
                if (Interlocked.Exchange(ref settled, 1) != 0) return;
                lock (open) open.Remove(number);
                var test = scope?.test;
                if ((test?.inbox ?? inbox)?.add(this) == true) return;
                if (test?.take(tell(null)) != true) System.Console.Error.Write(text());
            }
            string told; // raising the error again adds to where it has been
            internal string text() => told ??= tell(scope?.test.name);
            string tell(string test) {
                var text = new StringBuilder("Unhandled error in a task");
                if (test != null) text.Append(" of the test \"").Append(test).Append('"');
                text.Append(": ").Append(message(error)).Append('\n');
                bool first = true;
                void causes() {
                    if (first) foreach (string cause in able.prog.Diagnostics.causes((error as Raised)?.value as Error)) text.Append("  caused by: ").Append(cause).Append('\n');
                    first = false;
                }
                foreach (string position in Trace.positions(error)) {
                    text.Append(first ? "  at " : "  called from ").Append(position).Append('\n');
                    causes();
                }
                causes();
                if (Trace.position(site) is string started) text.Append("  task started at ").Append(started).Append('\n');
                return text.ToString();
            }
        }
        internal static string message(Exception error) => able.prog.Diagnostics.message(error) ?? java.lang.Throwable.getMessage(error).ToString();

        /** Tells when its task has been collected. */
        internal sealed class Watch(Failure failure) {
            internal readonly Failure failure = failure;
            ~Watch() { try { failure.report(); } catch (Exception) { } }
        }

        /** The task has failed, and somebody may still ask it. */
        internal static void failed(Failure failure) {
            lock (open) if (!ending) { open.Add(failure.number, failure); return; }
            failure.report();
        }

        /** Reports the rest when the program ends, by itself or with `exit`. */
        internal static void end() {
            lock (open) ending = true;
            able.prog.Console.flush();
            reportAll(_ => true);
            inbox?.finish();
        }
        static void reportAll(Func<Failure, bool> which) {
            Failure[] rest;
            lock (open) rest = open.Values.Where(which).ToArray();
            foreach (var failure in rest) failure.report();
        }

        // ---- The tests of `able test`

        /** How long a test waits for the tasks that it started, in all. */
        const long Patience = 1000;
        /** The running tasks that tests started. */
        static readonly ConcurrentDictionary<FutureTask, Scope> running = new();
        internal static volatile bool testing;

        /** A running test: the failures of the tasks that it starts are its own. */
        internal sealed class Test : HostHandles.IoHandle {
            internal readonly string name;
            readonly Scope outer, body, hooks; // the tasks of its body, and of what runs before and after it
            internal volatile Inbox inbox;
            readonly StringBuilder reports = new();
            bool ended;
            long patience = Patience;

            internal Test(string name) {
                testing = true;
                this.name = name;
                outer = scope;
                body = new(this);
                scope = hooks = new(this);
            }
            /** Takes the report of a failure while the test runs. */
            internal bool take(string report) {
                lock (reports) {
                    if (ended) return false;
                    reports.Append(report);
                    return true;
                }
            }
            async Task wait(Scope scope) {
                long start = Environment.TickCount64;
                await scope.wait(start + patience);
                patience = Math.Max(0, patience - (Environment.TickCount64 - start));
            }
            internal void beginBody() => scope = body;
            /** Waits for the tasks that the body started. */
            internal Task endBody() { scope = hooks; return wait(body); }
            /** What the tasks that nobody asked failed with; empty if none did. */
            internal async Task<string> end() {
                scope = outer;
                await wait(body);
                await wait(hooks);
                reportAll(f => f.scope?.test == this);
                inbox?.finish();
                inbox?.end();
                lock (reports) { ended = true; return reports.ToString(); }
            }
        }
        /** Where tasks of a test are started. */
        internal sealed class Scope(Test test) {
            internal readonly Test test = test;
            internal volatile Fiber waiting;
            bool busy => running.Any(r => r.Value == this);
            internal async Task wait(long limit) {
                var self = waiting = Fiber.current;
                for (long left; busy && (left = limit - Environment.TickCount64) > 0 && !self.interrupted; )
                    await Fiber.park(TimeSpan.FromMilliseconds(left));
                waiting = null;
            }
        }
        internal static void started(FutureTask task) { if (task.scope != null) running[task] = task.scope; }
        internal static void finished(FutureTask task) { if (running.TryRemove(task, out var scope)) scope.waiting?.unpark(); }

        internal static Scope scope {
            get => Fiber.current.task is { } task ? task.scope : root;
            set { if (Fiber.current.task is { } task) task.scope = value; else root = value; }
        }

        // ---- A handler of the program

        /** The failures that wait for the handler, which a task of its own runs. */
        internal sealed class Inbox : HostHandles.IoHandle {
            readonly Queue<Failure> waiting = new(); // guarded by this, as are the next two
            bool over;
            Fiber worker;
            int unfinished; // those waiting and the one that the handler has
            internal Failure taken;

            internal bool add(Failure failure) {
                Fiber sleeper;
                lock (this) {
                    if (over) return false;
                    unfinished++;
                    waiting.Enqueue(failure);
                    sleeper = worker;
                }
                sleeper?.unpark();
                return true;
            }
            internal void end() {
                Fiber sleeper;
                lock (this) { over = true; sleeper = worker; }
                sleeper?.unpark();
            }
            /** Waits for the next failure; false once another handler has taken over. */
            internal async Task<bool> next() {
                var self = Fiber.current;
                if (testing && self.task != null) finished(self.task); // no test waits for it
                while (true) {
                    lock (this) {
                        worker = self;
                        if (taken != null) { taken = null; unfinished--; }
                        if (waiting.TryDequeue(out taken)) return true;
                        if (over) return false;
                    }
                    await Fiber.park();
                    self.takeInterrupt();
                }
            }
            /** Waits for the handler, unless it is itself what ends the program. */
            internal void finish() {
                long limit = Environment.TickCount64 + 5000;
                while (Environment.TickCount64 < limit) {
                    lock (this) if (unfinished == 0 || worker == Fiber.current) return;
                    Thread.Sleep(1);
                }
            }
        }

        static readonly object change = new();
        /**
         * Later failures go to this inbox, no longer to the one before. One that a
         * test sets is for the tasks of that test.
         */
        internal static Inbox handle() {
            lock (change) {
                var test = scope?.test;
                Inbox before = test == null ? inbox : test.inbox, now = new();
                if (test == null) inbox = now; else test.inbox = now;
                before?.end();
                return now;
            }
        }
    }
}

namespace able.host {
    [Effect("none")]
    public static class able_spec {
        static TaskFailures.Test of(HostHandles.IoHandle tasks) => (TaskFailures.Test)tasks;
        public static HostHandles.IoHandle begin_tasks(Str name) => new TaskFailures.Test(name.ToString());
        public static void begin_body(HostHandles.IoHandle tasks) => of(tasks).beginBody();
        [Effect("calls waits")] public static Task end_body(HostHandles.IoHandle tasks) => of(tasks).endBody();
        [Effect("calls waits")] public static async Task<Str> end_tasks(HostHandles.IoHandle tasks) => Str.of(await of(tasks).end());
    }
    public static partial class able_concurrency {
        public static void failure_taken() => Fiber.current.task?.ask();
        public static HostHandles.IoHandle failures_handle() => TaskFailures.handle();
        [Effect("calls waits")]
        public static Task<bool> failures_next(HostHandles.IoHandle failures) => ((TaskFailures.Inbox)failures).next();
        public static Str failures_report(HostHandles.IoHandle failures) => Str.of(((TaskFailures.Inbox)failures).taken.text());
        /** Throws the error that the task failed with. */
        public static void failures_raise(HostHandles.IoHandle failures, Place at) {
            var taken = ((TaskFailures.Inbox)failures).taken;
            var error = taken.error;
            taken.text();
            if (error is Raised) Trace.rethrow(error, at);
            Trace.raise(new InvalidOperationException(TaskFailures.message(error)), at);
        }
        /** The handler failed: its failure and the one that it was given are printed. */
        public static void failures_refused(HostHandles.IoHandle failures, Str problem) =>
            System.Console.Error.Write("The handler of failed tasks failed: " + problem + "\n" + ((TaskFailures.Inbox)failures).taken.text());
    }
}
