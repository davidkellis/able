# Dynamic callable members — 2026-11-01

Unknown dynamic receivers now invoke stored callable fields through native
producer bridges. Field lookup and the callee snapshot precede argument effects;
producer signatures govern prefix application, nullable arguments, conversions
and result encoding. In-scope UFCS names cannot shadow an actual stored field.
Known native UFCS callables remain available when a stored field is absent.
Direct dynamic-result member reads retain their actual semantic type. Safe calls
observe the receiver once, skip lookup/arguments on nil and keep a successful
Future result available as a handle in an explicit Future context.

Full JVM short passes (763.554s, 2154 pass events).
Both strict Go interpreter suites pass (289.850s
treewalker, 278.033s bytecode; 3243 events each).
Compatibility is 437/470, retaining all preceding 469 sources, expectations and
statuses. The shared fixture checks 40 lines. All 97 checksum smokes pass with
238 inputs, preserving all preceding 235; those timings are unranked. Fourteen
exact programs pass on the selected compiler; seven agree across all three
runtimes. Nine built mutations fail their probes; an ineffective outcome-marker
mutation is retained and excluded. Cached closed rebuilds, scoped vet, the
return ABI oracle and cold root class comparisons pass.

The new callable-field workload measures 0.246979x native Go, with a
paired descriptive 95% interval of 0.244170–0.249821.
Its 1.02 all-cohort and upper-interval gate is met.
The indexed-update control measures 1.100917x native Go, with an
interval of 1.084106–1.117720; its gate is unmet.
Both windows use quiet admission, whole-host work monitoring and recursive JIT
event/task-span audits. Each checks 100500 excluded warmup and 1000 measured
calls. Other workloads inherit no qualification.

General unknown-receiver method selection, runtime-dependent overloads, first-use
generic proofs, general simple indexed writes, generic exports, retired nominal
generations, relative namespaces and broad dynamic typing remain open. A retained
probe confirms that nullable Future arguments to late-bound functions still
fail on this and the preceding JVM compiler while both Go runtimes pass; native
callable-field arguments support that tested shape. Keep Go conversion,
Future-view, positional-call and diagnostic-recovery differences visible.
The overloaded-interface fixture is invalid under current §7.7; preserve its
original oracle and the correct JVM rejection. All 227 normative heading reviews
remain unverified. The root runner retains three historical spec-fingerprint
failures. Full v12 and universal warmed <=1.02 native Go remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | 1.02 gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_member_calls | 1125067.056 | 277868.422 | 0.246979 | met |
| dynamic_index_updates | 438611.712 | 482875.168 | 1.100917 | unmet |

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
runtime caches are excluded. The immutable parent is the dynamic-comparison-values
manifest. The cached closed source rebuild is byte-identical. Independent cold
root class equality covers fourteen programs; it is not evidence of cold dynamic-compilation reproducibility.

Key files: readiness2.json, source-guard2.json, source-closure2.json,
exact2.json, counters3.json, reference-programs4.json, fixture3.json,
conformance2.json, corpus-comparison2.json, smokes97-final2.json and
validation2.json. timing-members2 and timing-updates2 retain source-bound
plans, primary reports, monitors, per-cohort JIT XML and reviews. The external
checker verifies archived hashes/JAR CRCs and independently recomputes timing
and nested JIT-window checks, requiring task_done completion records.

Selected compiler SHA-256: 921d367859f001e2e87dba405cef59e2d4c76ebafcc4731292f6bf02d2daead5.
Reference compiler SHA-256: aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.
