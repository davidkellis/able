# Shared dynamic globals — 2026-10-31

Later dynamic definitions now share initialized global locations with earlier
functions. Native scalar cells and checked reference cells preserve mutations,
aliases, closures, captured interface dictionaries, Future visibility and
resumable generators. Initializers are not replayed. Failed initialization discards
new staged locations; replacing a global releases namespace ownership while
active functions retain their original locations. Initialization side effects
and writes to existing locations are not rolled back.

Full JVM short passes (625.088s, 2082 pass events).
Both full strict Go suites pass (286.049s treewalker,
273.776s bytecode; 3229 events each). The shared fixture checks
63 output lines. Eight exact programs agree across all three runtimes. Eight
accepted mutation controls build and fail. A separate ownership probe verifies
failed initialization, bounded owner retention and active old functions.
Scoped vet and byte-identical closed rebuilds pass. Compatibility is 430/463;
all preceding 462 sources, oracles and statuses remain unchanged. All 88 checksum
smokes pass with 211 pinned inputs, preserving all preceding 208. Short timings
are unranked.

The shared-global workload measures 0.554624x native Go, with a paired
descriptive 95% interval of 0.512866–0.599370. It meets the 1.02 limit in every cohort and the upper descriptive interval.
Quiet admission and whole-window monitoring pass; no JIT compilation or invalidation overlaps measured calls.
JVM warmup is 20000 calls per cohort; Go receives 100. All 100500 excluded warmup
and 1000 measured checks pass. The previous compiler cannot execute this workload
to a valid checksum and receives no speed score. No warmed qualification
transfers to the preceding 87 workloads.

New functions still cannot reconstruct a global's retired nominal declaration
after that type is redeclared; both Go runtimes succeed in the retained example.
Fully dynamic typing, value/type/callable interchange, relative namespace routing,
generic exports and broader nominal/proof publication remain open. Unannotated
dynamic-import String comparisons
also fail on this JVM and the preceding compiler; both Go runtimes pass. A local
String annotation works on all three runtimes. All 227
normative heading reviews remain unverified. The root runner retains three
historical spec-fingerprint failures. Full v12 and universal warmed 1.02x native
Go remain unmet.

The first dynamic definition creates a generic `Counter T`, initializes its
`state` global and aliases it. The second defines reset, step and read functions
using that existing storage. A measured call resets the counter, updates it one
million times through the alias and reads through the original global. Native
Go uses the same generic record, pointer alias and ordinary inlinable functions,
without added dispatch, synchronization or boxing. The independent checksum is
`n*(n-1)/2 + 7*n`, or `500006500000` for one million. Eight additional count checks
cover zero, one and the million-iteration boundary.

| Implementation | Mean time per million updates |
| --- | ---: |
| Native Go | 557684.326 ns |
| GraalVM | 309305.342 ns |

Five independent process cohorts alternate order on CPU 0, with 100 samples per
implementation per cohort. Launch, compilation, dynamic installation and warmup
are excluded and retained separately. Every warmup and sample checks its result.
The selected phase audit scans all nested JVM compilation/invalidation events
and compilation spans, with a conservative 2ms clock margin. Excluded 20ms pauses
separate teardown from that margin. The short checksum smokes and concurrent
pilot diagnostics carry no accepted timing claims.

Raw evidence: `/var/tmp/able-graal-dynamic-globals1/timing2/primary.json`,
`primary-monitor.json`, `review.json`, `progress.json`, per-cohort JVM logs and
`plan.json`. Full suites, mutation controls, ownership/type-generation probes,
source closures, the original phase-clean miss, assembly profiles, debug attempts
and retained dynamic units are included in
`2026-10-31-graal-dynamic-shared-globals-evidence/` and its source manifest.
See [the design](../../design/graalvm-dynamic-shared-globals.md).
