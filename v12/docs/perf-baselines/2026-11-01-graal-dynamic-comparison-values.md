# Dynamic nominal comparison values — 2026-11-01

Unknown nominal values now use declared Eq/PartialEq and Ord/PartialOrd
implementations through checked native producer bridges. Ordering uses declared
union tags; != negates equality. Unsuffixed integer constants retain numeric
context, while suffixed/stored arguments keep conversion checks. Future
arguments stay handles until their selected contract requests a value view.
Typed Future transport through an open semantic boundary also preserves handles,
including an indexed getter Error that must skip its RHS observation.

Full JVM short passes (750.046s, 2140 pass events).
Both strict Go interpreter suites pass (288.231s
treewalker, 277.500s bytecode; 3241 pass events each).
Compatibility is 436/469, preserving all preceding 468 sources, expectations
and statuses. The shared fixture checks 36 lines. All 96 checksum smokes pass
with 235 inputs, preserving all preceding 232; their timings are unranked.
Nine exact programs pass on the selected compiler; three agree across all
three runtimes. Nine built mutations fail their intended probes. Cached closed
rebuilds, scoped vet, the return ABI oracle and cold root class comparisons pass.

The nominal-comparison workload measures 0.170371x native Go, with a
paired descriptive 95% interval of 0.168909–0.171846.
Its 1.02 all-cohort and upper-interval gate is met.
The indexed-update control measures 1.090777x native Go, with an
interval of 1.039504–1.144492; its gate is unmet.
Both windows use quiet admission, whole-host work monitoring and recursive JIT
event/task-span audits. Each checks 100500 excluded warmup calls and 1000
measured calls. Other workloads inherit no qualification.

Runtime-dependent overloads, unmaterialized generic proofs, unknown member
invocation, general simple indexed writes, generic dynamic exports, retired
nominal generations, relative namespaces and broader dynamic typing remain
open. More complex outcome/Future/comparison contexts remain unverified. Retain
the Go heterogeneous-comparison, argument/literal checking, nil-contract,
Future-view and recovery differences. All 227 normative heading reviews remain
unverified. The root runner retains three historical spec-fingerprint failures.
Full v12 conformance and universal warmed <=1.02 native Go remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | 1.02 gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_nominal_comparisons | 484862.616 | 82606.478 | 0.170371 | met |
| dynamic_index_updates | 445956.090 | 486438.574 | 1.090777 | unmet |

Each window alternates order in five paired process cohorts on CPU 0, excluding
20000 JVM and 100 Go warmups per cohort before 100 samples each. Every call
checks its checksum. A 60-second quiet admission, whole-host build/test monitor
and recursive JVM compilation/invalidation and task-span audit qualify the
measurement. The clock margin is 2ms; excluded 20ms pauses separate teardown.
Intervals describe five observed cohorts, not a universal bound. Startup and
dynamic installation are separate. Pilots and checksum runs earn no speed score.

The sibling source manifest and ordinary tar/xz evidence archives retain selected
source, raw records, failed attempts and generated runtime units. Restore parent
layers first. artifact-index.json records logical hashes, sizes and modes;
runtime caches are excluded. The immutable parent is the dynamic-operator-values
manifest. Source revision 2 changes only the benchmark oracle description and
rebuilds the identical compiler. Independent cold root class equality covers
nine programs; it is not evidence of cold dynamic-compilation reproducibility.

Key files: readiness1.json, source-guard1.json, source-closure2.json,
exact2.json, counters2.json, reference-programs2.json, fixture1.json,
conformance1.json, corpus-comparison1.json, smokes96-final1.json and
validation1.json. timing-comparisons1 and timing-updates1 retain source-bound
plans, primary reports, monitors, per-cohort JIT XML and reviews. The external
checker verifies archived hashes/JAR CRCs and independently recomputes timing
and nested JIT-window checks, requiring task_done completion records.

Selected compiler SHA-256: b13e4a7920117169620abc8e797ef9cb9a7b09e54f69cd20bef873a3c1007b47.
Reference compiler SHA-256: aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.
