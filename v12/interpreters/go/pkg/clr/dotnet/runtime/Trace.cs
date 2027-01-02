using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Runtime.ExceptionServices;

namespace able.net {
    /**
     * A place in Able's source: what a function that raises takes as its last
     * argument, to say who failed. 0 is not known, and less is none, as for code
     * that no source has.
     */
    public enum Place { }

    /** An error that knows its place. */
    interface Placed { Place place { get; set; } }
    sealed class Overflowed : OverflowException, Placed { public Place place { get; set; } }
    sealed class Divided : DivideByZeroException, Placed { public Place place { get; set; } }

    /** Raising, and where an error came from (pkg/clr/sites.go). */
    [Effect("none")]
    public static class Trace {
        /** The JVM keeps this many frames of a trace. */
        const int Most = 1024;

        // RyuJIT expands no function that only throws, and knows that it does not
        // come back, which keeps the registers of the loop around the call: so
        // everything here that raises is a throw, and not told to stay whole.

        /** Raises a new error. */
        [DoesNotReturn] public static void raise(Exception error, Place at) => throw placed(error, at);
        internal static Exception placed(Exception error, Place at) {
            if (error is Placed p) p.place = at;
            return error;
        }

        /** Raises an error that may have been raised before: it still comes from there. */
        [DoesNotReturn, MethodImpl(MethodImplOptions.NoInlining)]
        public static void rethrow(Exception error, Place at) {
            if (error.StackTrace == null) throw placed(error, at);
            ExceptionDispatchInfo.Throw(error);
        }

        [DoesNotReturn]
        internal static void overflow(Place at) => throw new Overflowed { place = at };
        [DoesNotReturn]
        internal static void zero(Place at) => throw new Divided { place = at };

        /** What may fail in a method: an offset in its code, its place, and what is called there. */
        readonly record struct Site(int offset, int place, string callee);

        static Dictionary<string, Site[]> read(string table) {
            var sites = new Dictionary<string, Site[]>();
            foreach (string row in table.Split('\n', StringSplitOptions.RemoveEmptyEntries)) {
                string[] w = row.Split('\t');
                var list = new Site[(w.Length - 1) / 3];
                for (int i = 0; i < list.Length; i++) list[i] = new(int.Parse(w[3 * i + 1]), int.Parse(w[3 * i + 2]), w[3 * i + 3]);
                sites[w[0]] = list;
            }
            return sites;
        }

        /** A method's name in the table; the writer names it alike. */
        public static string name(Type type, string name, IEnumerable<Type> parameters) =>
            type.FullName + "." + name + "(" + string.Join(',', parameters.Select(p => p.Name)) + ")";

        /** The position of a place, without the calls around it. */
        internal static string position(Place at) =>
            Launch.places == null || at <= 0 ? null : Launch.places().Split('\u0002')[0].Split('\u0001')[(int)at - 1].Split('\n')[0];

        /** The positions, the place of the failure first, then those of the calls. */
        internal static IEnumerable<string> positions(Exception error) {
            if (Launch.places == null) yield break;
            string[] parts = Launch.places().Split('\u0002'), all = parts[0].Split('\u0001');
            var table = read(parts[1]);
            var program = Launch.places.Method.Module;
            MethodBase above = null, before = null; // called from the frame, and from there
            bool first = true;
            foreach (var frame in new StackTrace(error).GetFrames().Take(Most)) {
                var m = frame.GetMethod();
                if (m == null) continue;
                // A method in which every failure brings its own place has no row in the table.
                if (m.Module == program && (table.TryGetValue(name(m.DeclaringType, m.Name, m.GetParameters().Select(p => p.ParameterType)), out var sites)
                    || first && error is Placed { place: not 0 })) {
                    bool again = above != null && above.DeclaringType == typeof(Trace) && above.Name == nameof(rethrow) && before?.DeclaringType == typeof(ExceptionDispatchInfo);
                    int place = again ? 0 : first && error is Placed { place: not 0 } p ? (int)p.place
                        : first && above == null && error is OverflowException && Array.Find(sites, s => s.callee == "!") is { callee: not null } only ? only.place
                        : choose(sites, frame.GetILOffset(), above, program);
                    if (place > 0) foreach (string position in all[place - 1].Split('\n')) yield return position;
                    first = first && again;
                }
                before = above;
                above = m;
            }
        }

        static int choose(Site[] sites, int offset, MethodBase above, Module program) {
            bool runtime = above?.Module != program;
            Site[] left = above == null ? [] : Array.FindAll(sites, s => s.callee == (runtime ? "*" : "") + above.Name);
            if (left.Length == 0 && runtime) left = Array.FindAll(sites, s => s.callee[0] == '*');
            if (left.Length == 0) left = sites;
            // The offset is that of the statement that the call is in.
            int i = Array.FindIndex(left, s => s.offset >= offset);
            return left[i < 0 ? ^1 : i].place;
        }
    }
}
