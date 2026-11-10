# Dynamic indexed compound updates — 2026-11-01

Dynamic indexed compound updates now use producer-owned Index/IndexMut bridges.
The update preserves RHS/receiver/key evaluation order, getter Error identity,
checked arithmetic and assignment conversion, setter Errors, aliases, Futures
and operand returns. Primitive/String operators are supported; dynamically
selected nominal operator implementations remain open.

Full JVM short passes (724.932s, 2122 pass events).
Both strict Go interpreter suites pass (267.505s
treewalker, 230.227s bytecode; 3237 pass events each).
Compatibility is 434/467; all preceding 466 sources, expectations and statuses
are unchanged. The new shared fixture checks 41 lines. All 94 checksum smokes
pass with 229 inputs, retaining all preceding 226; their timings are unranked.
Nine exact programs pass on the selected compiler; five agree across all three
runtimes. Seven built mutations fail their intended probes. One ineffective
receiver-observation mutation remains recorded separately. Cached closed
rebuilds, scoped vet, the return ABI oracle and cold root class comparisons pass.

The new dynamic_index_updates workload measures 1.109322x native Go, with a
descriptive paired 95% interval of 1.099541–1.119102. Its 1.02 gate
is unmet.
All three timing windows are quiet-admitted and audited for nested JIT events
and task spans. Each checks 100500 excluded warmups and 1000 measured calls.
Only dynamic_index_values, dynamic_callable_values meet both the all-cohort and upper-interval gates.
No measurement qualification transfers to other workloads.

General simple indexed writes await reconciliation of target-dependent
conversion order in dynamic code. Unknown member invocation, dynamic nominal
operators, runtime-dependent protocol overloads, unmaterialized generic proofs,
generic exports, retired nominal generations, relative namespaces and broad
dynamic typing remain open. All 227 normative heading reviews remain unverified.
The root runner retains three historical spec-fingerprint failures. Full v12
and the universal warmed <=1.02 native Go requirement remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | 1.02 gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_index_updates | 439702.176 | 487771.114 | 1.109322 | unmet |
| dynamic_index_values | 372800.304 | 371498.654 | 0.996508 | met |
| dynamic_callable_values | 456943.408 | 277434.038 | 0.607152 | met |

Each window alternates order in five paired process cohorts on CPU 0, excluding
20000 JVM and 100 Go warmups per cohort before 100 samples each. Every call
checks its checksum. A 60-second quiet admission, whole-host build/test monitor,
and recursive JVM compilation/invalidation and task-span audit qualify the
measurement. The clock margin is 2ms; excluded 20ms pauses separate teardown.
Intervals describe five observed cohorts and do not establish a universal bound.
Startup and dynamic installation are reported separately. Short smokes, pilots
and standalone Java loop experiments are unranked.

The source manifest and ordinary tar/xz archives at
2026-11-01-graal-dynamic-index-updates-source-manifest.json and
2026-11-01-graal-dynamic-index-updates-evidence/ preserve the selected source,
full raw records, failed-attempt logs and retained runtime-generated units.
The parent is the immutable dynamic-index-values source manifest. Restore its
layers first, then this archive into an empty staging directory; the artifact
index records logical SHA-256, sizes and modes. Runtime caches are excluded.

The pinned cached compiler rebuild is byte-identical. The independent cold
compiler differs as a binary; root class payloads match on all nine exact
programs. Dynamic units are compiled by the selected compiler in those checks.
This does not prove cold dynamic compilation is reproducible.

Selected compiler SHA-256: 4ef5d861141741a3d5e9c8296bf35b8770e6c03d3ffd96d502ae3486f1bca52b.
Reference compiler SHA-256: aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.

The full evidence workspace is /var/tmp/able-graal-dynamic-index-writes1.
readiness1.json, source-guard1.json, exact1.json, counters3.json,
conformance1.json, corpus-comparison1.json, smokes94-final1.json and
validation1.json bind its checks. timing-updates1, timing-index1 and
timing-callable1 retain plans, primary reports, monitors, per-cohort JIT XML
and reviews. The external final checker independently recomputes timings and
checks every archive hash and JAR CRC.
