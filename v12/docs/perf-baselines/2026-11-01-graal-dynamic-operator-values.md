# Dynamic nominal operator values — 2026-11-01

Unknown nominal values now invoke native Add/Sub/Mul/Div/Rem, bitwise/shift,
Neg and Not implementations through producer-owned bridges. Checked argument
conversion, literal context, declared results, Error behavior, callbacks and
indexed compound updates retain their ordinary semantics. Future parameters
remain handles when required. Open Future results use producer-owned decoders,
including generic nominal payloads that the scalar-only linker rejected.

Full JVM short passes (735.165s, 2131 pass events).
Both strict Go interpreter suites pass (269.549s
treewalker, 225.015s bytecode; 3239 pass events each).
Compatibility is 435/468, retaining all preceding 467 sources, expectations and
statuses. The shared fixture checks 16 lines. All 95 checksum smokes pass with
232 inputs, preserving all preceding 229; those timings remain unranked.
Ten exact programs pass on the selected compiler; four agree across all three
runtimes. Seven built mutations fail their intended probes; an ineffective
observation-removal mutation is excluded. Cached closed rebuilds, scoped vet,
the return ABI oracle and cold root class comparisons pass.

The new nominal-operator workload measures 0.904460x native Go; its
paired descriptive 95% interval is 0.882234–0.927324.
Its 1.02 all-cohort and upper-interval gate is met.
The indexed-update control measures 1.096504x native Go; its
interval is 1.086940–1.106129, and its gate is
unmet. Both windows use quiet admission, whole-host work monitoring
and nested JIT event/task-span audits. Each checks 100500 excluded warmup calls
and 1000 measured calls. Other workloads inherit no qualification.

Runtime-dependent operator overloads, unmaterialized generic proofs, unknown
member invocation, general simple indexed writes, generic dynamic exports,
retired nominal generations, relative namespaces and broader dynamic typing
remain open. Keep the parser trailing-function-literal failure and Go Future,
conversion, bytecode remainder, recovery and combined protocol lookup differences
visible. All 227 normative heading reviews remain unverified. The root runner
retains three historical spec-fingerprint failures. Full v12 conformance and
universal warmed <=1.02 native Go remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | 1.02 gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_nominal_operators | 447229.008 | 404500.650 | 0.904460 | met |
| dynamic_index_updates | 441006.522 | 483565.204 | 1.096504 | unmet |

Each window alternates order in five paired process cohorts on CPU 0, excluding
20000 JVM and 100 Go warmups per cohort before 100 samples each. Every call
checks its checksum. A 60-second quiet admission, whole-host build/test monitor
and recursive JVM compilation/invalidation and task-span audit qualify the
measurement. The clock margin is 2ms; excluded 20ms pauses separate teardown.
Intervals describe five observed cohorts, not a universal bound. Startup and
dynamic installation are recorded separately. Pilots and checksum runs earn no
performance score. The first pilot's copied scope label was stale; its timings
remain unranked and the final adapter/plan supplies the corrected scope.

The source manifest and ordinary tar/xz archives at
2026-11-01-graal-dynamic-operator-values-source-manifest.json and
2026-11-01-graal-dynamic-operator-values-evidence/ retain selected source,
raw records, failed-attempt logs and generated runtime units. Restore parent
layers first; artifact-index.json records logical hashes, sizes and modes.
The parent is the immutable dynamic-index-updates source manifest. Runtime
caches are excluded.

The pinned cached rebuild is byte-identical. The independent cold compiler
binary differs; root class payloads match on ten exact programs. Dynamic units
use the selected compiler in these checks, so this does not establish cold
dynamic reproducibility. Evidence files include readiness1.json,
source-guard1.json, exact2.json, counters2.json, reference-programs4.json,
fixture3.json, conformance1.json, corpus-comparison1.json, smokes95-final1.json
and validation1.json. timing-operators1 and timing-updates1 retain plans,
primary reports, monitors, per-cohort JIT XML and reviews. The final external
checker independently verifies archived hashes/JAR CRCs and recomputes timing
and nested JIT-window checks.

Selected compiler SHA-256: 720b2769e86f231b3cd2e9c7ccd8e65cd9c4d46b13660eaee9ef5f78314aa4cc.
Reference compiler SHA-256: aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.
