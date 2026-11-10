# Retained named-union storage

Retained dynamic named unions now preserve native tag order, original generic
identities and recursive struct/union payload graphs after type replacement.
Fresh functions share Array/Future and optional/result/callable payloads;
source-backed factories keep their original carriers without globals. Recursive
restoration publishes alternatives together, avoiding incomplete field snapshots.
Original initializers, aliases and checked class sharing remain intact.
General tasks continue to use virtual threads; scheduler and IO classes are unchanged.

The new union workload measures 0.412014x native Go
runtime under the maintainer's normal-background policy. 3 of four fresh
windows meet all cohort and upper descriptive interval gates. Retained structs
measure 0.357976x, workers 0.775547x,
and dynamic helpers 0.080774x. Retained misses:
fiber_worker_batches. 19 of 20 measured JVM phases are JIT-clean.
The other 107 checksum workloads have no current-compiler timing qualification.
Historical windows keep their original compiler scope, including earlier worker misses.

All 1145 JVM test roots pass or skip across four complete batches:
2200 passing leaves, 6 skips, maximum leaf 29.69s.
Both full strict Go suites pass (298.586s / 329.557s;
3267 / 3267 pass events). All 111 checksum workloads, 24
count controls, five built mutation controls and the 17-line common fixture pass.
The six wider JVM programs pass; both Go modes agree on three and retain
generic-write, callable-return and failed-publication differences on three.
A source-backed union factory agrees with both Go modes. Unavailable retired
methods reject safely; existing functions keep original bodies. Frozen compiler
rebuilds are byte-identical and scoped vet passes.

Conservative compatibility is 460/482, preserving all preceding 481 fixture
sources, expectations and reviewed statuses. Five normative reviews are partial,
222 unverified, none fully certified. Retired executable/proof and Error/interface
graphs, general dynamic typing, broader language coverage and universal speed
remain open. The root runner retains three historical spec-fingerprint failures.
The spec, Go runtime and all 543 external runtime/stdlib inputs are unchanged.
Full v12 conformance and the universal <=1.02 performance goal remain unmet.

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | Qualification | Gates |
|---|---:|---:|---|---|
| dynamic_retired_unions | 0.412014 | 0.214500–0.710376 | normal_host | met |
| dynamic_retired_nominals | 0.357976 | 0.218779–0.602594 | normal_host | met |
| fiber_worker_batches | 0.775547 | 0.556478–0.978462 | unqualified | miss |
| dynamic_helper_results | 0.080774 | 0.055547–0.114214 | normal_host | met |

Selected compiler SHA-256: `627a5d062b823eb4d5410d5d242c7202ba125238aaff570d4b5c5eea2929f7b2`. This is a scoped checkpoint. Corpus counts
are compatibility observations, not a percentage of language completion.

Each window has five alternating paired cohorts, pinned to CPU 0, with 20000
excluded JVM warmups, 100 excluded native Go warmups and 100 measured calls per
implementation per cohort. JVM flags are `-Xbatch -XX:ActiveProcessorCount=1
-Xms128m -Xmx512m`. All 406000 window payload calls are checksummed. Recursive
JIT queue/nmethod/trap/deoptimization/non-entrant events and task spans use a
2ms clock margin. The timestamp harness is byte-identical to the parent,
including its untimed carrier guards. All samples and misses are retained.
Background activity is recorded and permitted by the maintainer; these are
normal-host observations. No quiet-host certificate is claimed. The worker
window is unqualified: its first measured cohort compiles LockSupport.park,
invalidates the old entry and traps/invalidates VirtualThread.park. Its low raw
average and interval do not count as a target pass. Future warmup work must
cover these scheduler transitions; this run is retained without a replacement.
The short
111-workload checks are checksum smokes with unranked timings. All 279 previous
benchmark inputs remain unchanged; five inputs are added.

The new workload replaces a union name before compiling a reduction over its
original stored value. Able matches the old alternative before the loop and
mutates its shared nominal payload. Native Go uses an ordinary closed tagged
record and pointer, with the same selection placement and count limit. The
independent oracle is `n*(n-1)/2+7*n`. Six counts from zero through one million
are checked on both implementations. The worker control retains its separate
six-count oracle. Compilation, installation and warmup remain outside steady
samples and have their own raw records.

The original parent failure and successful selected execution are retained.
The parent keeps old functions working but rejects a fresh reader because the
original union declaration is unavailable; the selected program prints 7 four
times. Wider JVM regressions cover reversed tags, multiple generic instances,
recursive graphs, nested aliases, optional/result and callable payloads, failed
initialization, and source-backed returned carriers with no package globals.
The recursive failure was caused by publishing a partial variant list. A trial
with annotated fields still failed and is retained; the selected test uses
the original unannotated source. A direct snapshot roundtrip also checks the
complete recursive alternatives and identical emitted class bytes.

Both Go modes run all six original wider programs. Tags, nested aliases and
recursive payloads agree. Generic writes recheck against the replacement union;
callbacks validate their old result against a new declaration; failed definitions
leave replacement publication visible. These six failed comparisons remain in
the evidence. The common shared fixture includes only the three agreed cases
and asserts 17 output lines. The wider compiler tests keep their independent
expectations. The source-backed generic union factory agrees in both Go modes.
Two additional probes show unavailable original methods reject, rather than
silently invoking a replacement method. Original compiled bodies still run.

The existing version-3 nominal archive now carries ordered named-union storage;
old struct records and the version-2 envelope remain readable. Reachability
pruning, semantic identities and full class-image/dependency checks remain in
force. Fifteen real generated JARs retain the metadata. Original and restored
union/struct carrier images are identical. Disassembly shows native field loads
and stores in the reduction; no reflective access or interpreter fallback is
added. Futures, its polling budget, BlockingIO and DynDeclarations images match
the previous selected compiler. An initial inventory compared the previous
checkpoint's older baseline JAR; that rejected comparison is retained separately.

Five mutant compilers build and are detected: omit named unions from the archive,
reuse generation names, publish recursive variants incrementally, omit
source-backed prefixes, or reverse archived tags. Corrupt kind, origin, arity,
duplicate and forbidden alternatives reject without leaving the union reserved.
All passing test leaves finish within one minute; complete JVM coverage is
partitioned into four batches with an explicit package timeout and a verified
root inventory. The root runner's three historical fingerprint failures remain
unchanged; both interpreter suites and scoped vet are run independently.

The initial census has 458 passes and two 20-second compiler timeouts. Both
unchanged fixtures subsequently pass three independent compilations/executions
each under a 50-second bound. The reviewed 460-pass count incorporates these
explicit rechecks; original timeout records remain available.

Nine compile failures, three retained scheduler-order mismatches and ten
unverified diagnostic fixtures remain. Existing sources and oracles are
preserved. No normative section is certified complete. The full language and
all-workload performance goals remain open.

Design: `v12/design/graalvm-retired-unions.md`. Raw checkpoint:
`/var/tmp/able-graal-retired-unions1`. Adjacent evidence and source manifest bind
selected sources, compiler, tests, raw samples, controls and remaining gates.
