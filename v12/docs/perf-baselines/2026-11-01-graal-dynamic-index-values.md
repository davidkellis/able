# Dynamic indexed reads and stored callable values — 2026-11-01

Dynamic indexed reads and stored function/Apply values now use producer-owned
native bridges. Calls preserve evaluation order, checked parameter conversions,
nullable defaults, prefix partials and original receiver captures. Complete
function signatures receive checked facades across JVM class loaders. Returned
Error/nil handling preserves Futures inside successful indexed outcomes.
A final dependency drain includes adapters introduced by nominal field codecs.

Full JVM short passes (680.347s, 2113 pass events).
Both full strict Go interpreter suites pass (209.205s
treewalker, 217.738s bytecode; 3235 pass events each).
The shared fixture checks 32 lines. Compatibility is 433/466; all preceding
465 sources, expectations and statuses are unchanged. Nine compile errors,
three output mismatches and 21 diagnostic/setup-unverified fixtures remain.
All 93 checksum smokes pass with 226 inputs, preserving the preceding 220;
those timings are unranked. All 18 exact programs pass on the selected compiler;
eight agree across all three runtimes. Nine mutation controls build and fail
their intended probes. The malformed-return ABI oracle, scoped vet and pinned
cached byte-identical compiler rebuilds pass.

dynamic_index_values: 1.004177x native Go, descriptive paired 95% interval 0.997772–1.010583; meets 1.02 in every cohort and the upper interval.
dynamic_callable_values: 0.632939x native Go, descriptive paired 95% interval 0.623708–0.642209; meets 1.02 in every cohort and the upper interval.
Each timing applies only to this compiler and workload. Quiet admission,
whole-host work monitoring and a nested JIT event/task-span audit qualify each
window. Each checks 100500 excluded warmup calls and 1000 measured calls in five
paired cohorts. No qualification transfers to the preceding 91 workloads.

Unknown-receiver indexed writes/updates and member invocation, runtime-dependent
Index/Apply overloads and unmaterialized proofs, generic exports, retired nominal
generations, relative namespaces and full dynamic typing remain open. All 227 normative heading
reviews remain unverified. The root runner retains three historical
spec-fingerprint failures. Full v12 and universal warmed <=1.02 native Go remain
unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go |
| --- | ---: | ---: | ---: |
| dynamic_index_values | 371846.186 | 373399.236 | 1.004177 |
| dynamic_callable_values | 442739.858 | 280227.532 | 0.632939 |

Both native references use ordinary inlinable Go factories and native values.
The index row reads [3,5,7,11] using i&3; the callable row stores the closure
returned by a factory and invokes it in the same loop. There is no artificial
Go dispatch, reflection, noinline directive or boxed-value reference model.
Definitions and replacement happen before warmup. Independent checksums are
26*(n//4)+sum([3,5,7,11][:n%4]) and n*(n-1)/2+7*n. Both implementations pass
eight boundary-count checks for each workload. The preceding compiler cannot
produce the required checksum for either new workload and earns no speed score.

Each window alternates order across five paired process cohorts on CPU 0,
excluding 20000 JVM and 100 Go warmups per cohort before 100 samples each.
Every warmup and sample verifies the checksum. Startup, installation and dynamic
compilation are recorded separately. A 60-second quiet admission and whole-host
work monitor are required. Nested JVM compilation/invalidation events and task
spans are checked across the measured phase with a 2ms clock margin; 20ms
excluded pauses separate setup/teardown. Descriptive intervals describe these
five cohorts only. Unranked pilots and checksum smokes earn no performance score.

The evidence root is /var/tmp/able-graal-dynamic-index-values1. The qualified
windows are timing-index4 and timing-callable4: primary.json, primary-monitor.json,
plan.json, per-cohort JVM XML and review.json. Selection, readiness, source guard
and validation files bind the final compiler and source closure. Failed initial
full runs and unranked pilots remain retained. The first full JVM run exposed
missing generated callable-field classes; the final dependency drain fixes it,
and a separate built mutation reproduces that failure. The second full run
exposed capability inventory materializing unrelated generic interface proofs;
nonmaterializing discovery restores the existing explicit diagnostic.

The shared fixture contains seven agreeing scenarios and 32 output lines.
Eight separate programs agree across all runtimes. Combining the two different
dynamic Index implementations in one Go process exposes a reference lookup
difference, so the nominal Apply/Index scenario remains a separate exact probe.
Other retained Go differences include Future observation, parameter checks and
complete function-pattern input signatures. Expected outputs were not weakened.

The selected compiler is 281980ed2078bd6c19eb49883606ed44552bcd4c0e8ef2d7d997c8d777cc68ca.
Pinned cached rebuilds are byte-identical. Cold executable hashes differ;
3222 root-JAR class payloads agree across 18 exact probes. Dynamic units in
these probes use the selected compiler. The source manifest
and standard tar/xz archives retain the compiler, overlays, complete logs,
controls, ABI oracle, alternate-cache builds, failures and generated dynamic
units. See [the design](../../design/graalvm-dynamic-index-values.md).
