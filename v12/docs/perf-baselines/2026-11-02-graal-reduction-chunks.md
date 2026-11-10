# Guarded scalar reduction chunks

The compiler now emits guarded chunks for private signed-i64 reductions.
Whole-loop interval proofs remove inner arithmetic checks only when every prefix
is safe. Original scalar stores and evaluation order remain; failed guards use
the checked JVM loop. Chunk boundaries retain bounded scheduler polls, and a
one-millisecond virtual-thread budget avoids remounting short CPU workers.
General spawn still uses virtual threads. No benchmark or nominal-type rule is
introduced.

The coordinated 64-worker workload now measures 0.912142x
native Go (phase_clean). A fresh preceding-compiler control
using the same teardown guard measures 3.402634x
(unqualified); its historical unqualified record is unchanged.
Of twelve selected windows, 12 are phase-clean and 12 meet every cohort
and the upper descriptive interval limit of 1.02. All 270 benchmark inputs are
unchanged. The remaining 96 checksum rows have no inherited speed qualification.

Full JVM short passes (778.413s,
2270 pass events). Both fresh strict Go suites pass
(221.592s treewalker, 211.460s bytecode;
3261 pass events each). All 108 checksum workloads,
twelve boundary-count controls, ninety arithmetic-prefix cases and the six-line
shared fixture pass. A reversed guard mutation fails numerically; the no-poll
control fails single-carrier peer progress. Frozen rebuilds are byte-identical,
scoped vet passes and every passing leaf test takes less than one minute.

Two earlier Go treewalker runs retained a cancel-status failure. The existing
Future payload fixture assumed an immediate Cancelled state after a request.
Its two static/dynamic checks now accept initial Pending/Cancelled, then require
Cancelled after explicit value observation, preserving both alias Error checks
and every expected output line. Production Go behavior is unchanged. The final
full suites use this corrected fixture; all failed runs remain retained.

Conservative source compatibility is 457/479. Of the preceding 478 fixtures,
477 retain their source, expectation and reviewed status; only the documented
cancellation fixture source changes, with its oracle/status preserved.
Nine compile failures, three output mismatches and ten unverified diagnostics
remain. All 227 normative heading reviews are unverified, and the root runner
retains three historical spec-fingerprint failures. The specification and
external runtime inputs are unchanged. Full v12 and the universal warmed 1.02
native Go target remain unmet.

| Workload | JVM / Go runtime | Paired descriptive 95% interval | Phase / target |
|---|---:|---:|---|
| fiber_worker_batches | 0.912142 | 0.888471–0.935816 | phase_clean / met |
| dynamic_local_bindings | 0.079525 | 0.078668–0.080386 | phase_clean / met |
| dynamic_index_updates | 0.490939 | 0.472174–0.509848 | phase_clean / met |
| dynamic_omitted_arguments | 0.621179 | 0.599857–0.643156 | phase_clean / met |
| dynamic_named_partials | 0.624535 | 0.620197–0.628914 | phase_clean / met |
| dynamic_named_arguments | 0.627451 | 0.618982–0.636011 | phase_clean / met |
| dynamic_interface_return_view | 0.584606 | 0.566813–0.602445 | phase_clean / met |
| dynamic_interface_return_calls | 0.079301 | 0.073460–0.085185 | phase_clean / met |
| dynamic_generic_interface_view | 0.578563 | 0.572868–0.584309 | phase_clean / met |
| dynamic_generic_interface_calls | 0.078338 | 0.077674–0.079009 | phase_clean / met |
| dynamic_late_interface_view | 0.078266 | 0.077391–0.079152 | phase_clean / met |
| dynamic_late_interface_calls | 0.080379 | 0.078082–0.082675 | phase_clean / met |

The fresh parent worker control uses the same workload, native Go reference,
processor/heap/batch flags and harness. It measures 3.402634x Go
(unqualified). The preceding published 3.363323x record remains
unqualified and immutable. Early poll-removal, wider-poll and chunk-only trials
remain diagnostic and unselected. Poll removal cannot satisfy forward progress.

Every selected row uses five alternating paired JVM/Go cohorts on CPU 0, 20,000
excluded checksummed JVM warmups, 100 excluded native Go warmups and 100 measured
calls per process. Initial compilation/installation remains separate. Eleven
controls retain their million-iteration counts. The worker row starts 64 tasks,
uses channel readiness and release barriers, performs 25,000 arithmetic
iterations per task and joins every result. Its independent checksum is
n*25000*24999//2+25000*n*(n-1)//2. Six boundary counts are checked in both runtimes.
The Go reference uses ordinary goroutines, channels, a WaitGroup and separate
result slots with GOMAXPROCS(1); no forced no-inline or artificial boxing is added.

Each window requires sixty quiet admission seconds, whole-host build/test
monitoring, recursive compilation-span and invalidation reviews, and the same
two-millisecond JIT clock margin. The harness retains 1024 checked Math.max
warmups and additionally prewarms 1024 nonblocking carrier holds. A twenty-
millisecond untimed hold after the last sample precedes the existing sleep,
isolating scheduler parking from the end margin. Program inputs, measured method,
source warmup counts and the margin are unchanged. The fresh parent control
checks this instrumentation separately; no historical window is retroactively
reclassified. Any measured-phase JIT activity still prevents qualification.

The native loop proof bounds the remaining iteration count and each term's
complete interval. It admits invariant terms, a private counter, and either
addition/subtraction order with an invariant. It excludes calls, shared/captured
storage, nominal operations and control transfers. Every source assignment
remains; no arithmetic-series shortcut is emitted. Failed proofs retain the
original checked operations and error/store order. The same lowerer applies to
static and runtime-defined source. Details and bounds are in the design note.

Ninety source cases use an independent arbitrary-precision prefix oracle. The
six-line shared fixture passes the JVM and both Go modes. Reversing the upper
guard builds and runs but causes numerical mismatches on that same source;
removing polls causes a separate single-carrier peer-progress check to fail.
All earlier native-filesystem blocking, cancellation cleanup and 4096-virtual-task
checks remain in the full JVM suite.

The first JVM full suite passed on the frozen compiler. Two full Go treewalker
runs exposed an existing request/terminal-state race in the Future payload
fixture. A cancellation request to a started task may leave status Pending until
it is observed, as §12.2.3 permits. The correction checks this initial allowed
state, explicitly observes the Future value, then requires Cancelled and both
alias cancellation Errors. It does not claim that cancellation joins body
cleanup. Expected stdout is unchanged. The corrected fixture is frozen in a
second closure, the compiler rebuild stays identical, and the complete JVM and
both Go suites are rerun on that closure. Every failed/draft run is retained. Windows with observed host build/test interference receive at most one fresh attempt with identical harness bytes and settings; each prior window remains retained, and replacement is independent of measured speed.
All other preceding source expectations and reviewed statuses are unchanged.

The root runner still reports three historical spec-fingerprint failures; those
snapshots and the specification are not rewritten. All source, toolchain,
compiler, mutation, sample and JIT records live under
`/var/tmp/able-graal-loop-chunks1`. Adjacent evidence and the source manifest bind
the publication. The parent filesystem checkpoint remains sealed. These results
do not establish the entire v12 spec or the speed of the 96 unmeasured checksum
rows, IO-heavy applications, or arbitrary dynamic/concurrent programs.
