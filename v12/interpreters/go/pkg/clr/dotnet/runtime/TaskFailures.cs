using System;
using System.Collections.Generic;
using System.Linq;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using able.net;
using able.prog;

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
                if (inbox?.add(this) != true) System.Console.Error.Write(text());
            }
            string told; // raising the error again adds to where it has been
            internal string text() => told ??= tell();
            string tell() {
                var text = new StringBuilder("Unhandled error in a task");
                if (scope != null) text.Append(" of the test \"").Append(scope.test).Append('"');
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
            ~Watch() { try { failure.report(); } catch (Exception) { } }
        }

        /** The task has failed, and somebody may still ask it. */
        internal static Watch failed(Failure failure) {
            lock (open) if (!ending) {
                open.Add(failure.number, failure);
                return new Watch(failure);
            }
            failure.report();
            return null;
        }

        /** Reports the rest when the program ends, by itself or with `exit`. */
        internal static void end() {
            lock (open) ending = true;
            able.prog.Console.flush();
            reportAll(null);
            inbox?.finish();
        }
        static void reportAll(Scope scope) {
            Failure[] rest;
            lock (open) rest = open.Values.Where(f => scope == null || f.scope == scope).ToArray();
            foreach (var failure in rest) failure.report();
        }

        // ---- The tests of `able test`

        /** A running test: the failures of the tasks that it starts belong to it. */
        internal sealed class Scope(string test, Scope outer) : HostHandles.IoHandle {
            internal readonly string test = test;
            internal readonly Scope outer = outer;
        }
        internal static Scope scope {
            get => Fiber.current.task is { } task ? task.scope : root;
            set { if (Fiber.current.task is { } task) task.scope = value; else root = value; }
        }
        internal static Scope beginTest(string name) => scope = new Scope(name, scope);
        internal static void endTest(Scope test) {
            scope = test.outer;
            reportAll(test);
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
        /** Later failures go to this inbox, no longer to the one before. */
        internal static Inbox handle() {
            lock (change) {
                var before = inbox;
                var now = inbox = new Inbox();
                before?.end();
                return now;
            }
        }
    }
}

namespace able.host {
    [Effect("none")]
    public static class able_spec {
        public static HostHandles.IoHandle begin_task_scope(Str name) => TaskFailures.beginTest(name.ToString());
        public static void end_task_scope(HostHandles.IoHandle scope) => TaskFailures.endTest((TaskFailures.Scope)scope);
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
