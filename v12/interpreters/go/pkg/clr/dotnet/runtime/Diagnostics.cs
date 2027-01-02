using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using able.net;

namespace java.lang {
    [Effect("calls waits")]
    public interface Runnable { void run(); }
}

namespace able.net {
    /** Starts a program. */
    [Effect("none")]
    public static class Launch {
        // As much as the JVM version gives main (deep recursion is ordinary in Able).
        const int Stack = 1 << 30;
        internal static Func<string> places;
        internal static Func<object, int> exitStatus;

        public static int run(string[] args, java.lang.Runnable entry, Func<string> places, Func<object, int> exitStatus) {
            able.prog.ProcessState.install(args);
            Launch.places = places;
            Launch.exitStatus = exitStatus;
            int code = 0;
            var thread = new Thread(() => {
                try { entry.run(); code = able.prog.Diagnostics.mainExitCode; }
                catch (Exception error) { code = able.prog.Diagnostics.uncaught(error); }
            }, Stack);
            thread.Start();
            thread.Join();
            TaskFailures.end();
            able.prog.Console.flush();
            return code & 255;
        }
    }
}

namespace able.prog {
    /** What a program prints when it ends with an error, and its exit code. */
    [Effect("none")]
    public static class Diagnostics {
        internal static int mainExitCode;

        /** Reports what no rescue caught, and returns the program's exit code. */
        internal static int uncaught(Exception error) {
            Console.flush();
            var output = System.Console.Error;
            object value = (error as Raised)?.value;
            string message = Diagnostics.message(error);
            if (message == null) { output.WriteLine(error); return 1; }
            bool first = true;
            foreach (string position in Trace.positions(error)) {
                output.WriteLine(first ? "runtime: " + position + " " + message : "note: " + position + " called from here");
                if (first) printCauses(value as Error);
                first = false;
            }
            if (first) { output.WriteLine("runtime: " + message); printCauses(value as Error); }
            return value == null ? 1 : Launch.exitStatus(value);
        }

        /** What an error of Able says, or null for another. */
        internal static string message(Exception error) => error switch {
            DivideByZeroException => "division by zero",
            OverflowException => "integer overflow",
            _ => ((error as Raised)?.value as Error)?.message().ToString(),
        };

        static void printCauses(Error error) {
            foreach (string cause in causes(error)) System.Console.Error.WriteLine("caused by: " + cause);
        }
        /** What caused an error, the cause of that, and so on (spec 15.3). */
        internal static IEnumerable<string> causes(Error error) {
            var seen = new HashSet<object>(ReferenceEqualityComparer.Instance);
            while (error != null && seen.Add(error)) {
                var cause = error.cause();
                if (!cause.ok) yield break;
                error = cause.value;
                if (error != null && !seen.Contains(error)) yield return error.message().ToString();
            }
        }

        /** main returned an i32: that value is the exit code. */
        public static void mainReturned(long code) => mainExitCode = (int)code;

        /** main returned a !void or !i32: an i32 or an Error. */
        public static void mainReturned(object value) {
            if (value is Outcome o) value = o.content;
            switch (value) {
                case long or int or short or sbyte or byte or ushort or uint:
                    mainExitCode = (int)Convert.ToInt64(value);
                    break;
                case Error error:
                    Console.flush();
                    System.Console.Error.WriteLine(error.message());
                    printCauses(error);
                    mainExitCode = Launch.exitStatus(error);
                    break;
            }
        }
    }
}
