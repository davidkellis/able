# Safe runtime callable fields — 2026-10-29

Safe calls now evaluate a callable-field receiver once, skip arguments on nil,
and otherwise reuse ordinary function/generic/partial/Apply invocation. Void
and nested Result returns retain their values. Static wrapped fields still
require handling; redundant safe navigation on non-optional fields is permitted.
The JVM join preserves live operands and excludes locals initialized only on
the present branch. Failed verifier and fixture drafts are retained.

Compiler: `fe18e096ee3b13a1a0a5165a349554fa7d87e5312ab12e3e6d0fa269a0750b87`.
Unchanged reference: `8b53729863c311b9eeb8e2264e5204df16857f9dafc927b7164f406781a555c1`.
Frozen/reproduced and working-tree compiler builds match. Full JVM short passes
(624.553s wall), both strict full Go modes pass (300.489s/300.490s wall), as do
checker/vet, focused/fixture checks and all 1,093 Unicode cases. Twenty checked
Go CLI probes match the JVM expectations after correcting an isolated-source-root
setup error; both the failed and corrected probe collections are retained.

Composite canonical compatibility is **388/423**. The initial full audit records
386 passes and two compile timeouts at its existing 20-second deadline. Both
cases pass two executions on targeted retries at that same deadline, compiling
in 7.737s/7.459s. The composite records every component and original timeout.
All 422 preceding fixture sources, expected outputs and final compatibility
statuses are unchanged. The new safe-field fixture supplies one added pass.
Eleven compile failures, ten unverified diagnostic cases, three output mismatches
and eleven unverified setup cases remain. This does not establish full v12.

All **63 workloads** pass compilation/checksum smokes: 188 excluded warmup and
940 timed checksums, with all preceding 140 benchmark inputs unchanged. The new
safe-field native-Go control retains the same four callable targets and skips
the call on every eighth nil receiver. Its separate warmed diagnostic validates
10,000 warmup and 1,000 timed checksums: mean JVM/Go time 0.173480483, cohort
range 0.089441996–0.264483821. It remains **unranked** shared-machine evidence.
The short smokes establish no speed ratio. All 62 preceding entry class maps
match exactly; dynamic payload comparisons retain source-identity differences
and do not transfer earlier timing results.

The initial qualified-window controller stopped before timing when its collector
rejected the two compile timeouts. A separate 63-workload attempt uses the
explicit composite compatibility report and failed continuous idle admission;
no timing started. Its planned 630,000 warmup/112,000 timed checks were not
executed. Historical 56/60 belongs to its older compiler.

A separate probe confirms a pre-existing `or` discrepancy: both Go modes catch
a raised Error, while both preceding/current JVM compilers pass it to `rescue`.
The safe-field fixture evaluates calls before their returned-value handler,
preserving the intended oracle. The maintainer selected returned-value-only
handling on 2026-10-29; Go alignment is the next change.
Remaining safe method categories, wrapped field/method collisions, general
dynamic union/arity dispatch and nominal interchange remain open. The root
wrapper retains its dated performance-ledger failure. Full v12 and the warmed
1.02 limit remain unmet. See the [handoff](../../design/graalvm-safe-callable-fields.md).
