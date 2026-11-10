# Retired nominal global storage

Retained dynamic struct globals now preserve native storage after same-name
type replacement. Fresh functions share old named, positional, nested, generic
and recursive values, including Array/callable/Future payloads. Source-backed
declarations retain their original carriers even without globals. Initialization,
aliases, checked class-image sharing and active functions remain intact.
General tasks still use virtual threads; scheduler/IO class bytes are unchanged.

The new workload measures 0.436994x native Go runtime under the maintainer's
normal-background policy. Three fresh windows have JIT-clean measured phases;
two meet every cohort and upper descriptive interval limit. The worker control
averages 0.969805x but misses those gates (upper interval 1.170128x). Its miss
is retained. The helper control measures 0.086346x. The other 107 checksum
workloads have no timing qualification for this compiler. Prior windows retain
their original compiler scope.

All 1141 JVM test roots pass or skip across four complete batches:
2187 passing leaves, 6 skips, maximum leaf
19.48s. Both full strict Go interpreter suites pass
(241.328s / 273.927s;
3265 pass events each). All 110 benchmark checksum workloads, 24 count controls,
four built mutation controls and the 26-line shared fixture pass. The twelve
original exact Go comparisons and a source-backed factory agree. Two additional
source-backed global examples, including their preload variants, retain Go
undefined-global differences. Frozen rebuilds are byte-identical and vet passes.

Conservative compatibility is 459/481; every preceding 480 source, expectation
and reviewed status is unchanged. Four normative sections are partially reviewed;
223 remain unverified and none is fully certified. Retired executable/proof,
Error/interface/named-union graphs, general dynamic typing, broader language
coverage and universal performance remain open. The root runner retains three
historical spec-fingerprint failures. The spec, Go runtime and all 543 external
runtime/stdlib inputs are unchanged. Full v12 and the universal 1.02 goal remain
unmet.

| Workload | JVM / Go runtime | Paired descriptive 95% interval | Result |
|---|---:|---:|---|
| dynamic_retired_nominals | 0.436994 | 0.216565–0.705024 | met |
| fiber_worker_batches | 0.969805 | 0.779327–1.170128 | miss |
| dynamic_helper_results | 0.086346 | 0.075446–0.096812 | met |

The selected compiler SHA-256 is `07de75bee62094a9318efc7b118dad3e962b66289da5acae701d0f53fe8745e6`. This is a scoped checkpoint,
not a language-completion percentage or universal speed certificate.

Each window uses five alternating paired cohorts on CPU 0, 20000 excluded JVM
warmups, 100 excluded native Go warmups and 100 measured calls per implementation
per cohort. JVM flags are `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.
All 304500 timed-window payload invocations are checksummed. Recursive JIT queue,
nmethod, trap, deoptimization, non-entrant and task-span checks retain the 2ms
clock margin. All fifteen measured JVM phases are clean. The timestamp harness
is byte-identical to the parent checkpoint, including untimed carrier guards.
Background activity is recorded and permitted by the maintainer; these windows
are normal-host observations. No quiet-host admission or certificate is claimed.
No cohort or worker miss is removed. Earlier compiler-2 windows remain separate
and unselected, including their worker miss.

The new workload replaces a generic type name before compiling a reduction over
its original global aliases. Native Go uses ordinary generic records, pointers
and inlinable operations. The independent checksum is `n*(n-1)/2+7*n`. Six counts
including zero and one million are checked in both runtimes. The unchanged worker
control has its separate six counts and arithmetic oracle. Compilation, linking,
installation and warmup are outside the steady execution samples and retain
their own raw records. The 110 short checksum smokes are unranked timing data.
All 274 preceding benchmark inputs are unchanged; five inputs are added.

The exact original failure is preserved: the parent prints 7 twice, reports a
compile Error for a fresh reader after Box changes, then prints 7 again. The
selected compiler prints 7 four times. Six additional exact programs agree with
both Go modes. Three source-backed JVM cases preserve global or returned-object
aliasing. The factory agrees with Go; the two source-backed global cases and
their preloaded variants expose undefined globals in both Go modes. Raw sources,
outputs and failed comparison assumptions remain available.

The version-3 declaration envelope carries reachable resolved storage graphs
and current declaration prefixes. The version-2 envelope remains readable.
Ordinary nominal emission and complete dependency/class-image checks still
control sharing. Fifteen real runtime-generated JARs retain the metadata; the
original and restored class images match. Disassembly contains native primitive
field reads/writes and the original typed location access. No hot reflection,
symbol-map lookup or interpreter fallback is added. Futures, its polling budget
and BlockingIO class images match the parent byte for byte.

Four mutant compilers build successfully. Dropping archive transport, removing
distinct generation names, omitting source-backed prefix publication or retaining
unreachable graphs each fails a bounded control. Metadata checks cover recursive
graphs, malformed/duplicate records, wrong origins, stable ordering, original
empty prefixes and pruning. Existing initialized globals are not replayed.

Early revisions retain a source-backed generic carrier regression and an
incomplete correction that did not account for returned objects without globals.
Their obsolete full runs were stopped only within this checkpoint's process
trees. A later monolithic run timed out at Go's default ten-minute package limit,
without an individual test failure. The accepted suite uses four balanced batches
with an explicit package timeout and independently verifies every listed root.
Its passing leaves all finish within one minute. The complete strict Go fixture
suites use the same interpreter/parser/AST/fixture inputs across these revisions.

Compatibility remains conservative: nine compile failures, three scheduler-order
mismatches and ten unverified diagnostics remain unresolved. Old sources/oracles
and statuses are unchanged. Scoped normative reviews are partial; no section is
certified complete. Root fingerprint failures remain historical evidence and are
not repaired by advancing old snapshots.

The raw checkpoint is `/var/tmp/able-graal-retired-nominals1`. Adjacent evidence
and the source manifest bind the published sources, compiler, checks, samples and
remaining gates. The design is `v12/design/graalvm-retired-nominals.md`.
