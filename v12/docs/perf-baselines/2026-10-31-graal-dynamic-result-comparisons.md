# Dynamic result comparisons — 2026-10-31

Direct comparisons can now consume the actual result of a dynamically imported
call without a local type annotation. Declaration-owned semantic encoders keep
String, numeric, bool, nil and void results correct across replacement. Arguments
and ordinary ABI validation remain checked. Unicode String ordering now follows
scalar order, including supplementary characters versus high BMP characters.

Full JVM short passes (672.427s, 2087 pass events).
Both full strict Go suites pass (276.952s treewalker,
264.967s bytecode; 3231 events each). The new common fixture checks
39 output lines; four exact programs agree across three runtimes. Eight accepted
mutation controls build and fail. A separate malformed-return ABI oracle passes.
Scoped vet and identical closed rebuilds pass. Compatibility is 431/464, with all
preceding 463 sources, expectations and statuses unchanged. All 89 checksum smokes
pass with 214 pinned inputs, preserving all preceding 211; short timings are unranked.

The dynamic String-result comparison workload measures 0.551605x native Go,
with a descriptive paired 95% interval of 0.458059–0.663136; it meets 1.02 in every cohort and the upper descriptive interval.
Quiet admission, whole-window monitoring and the nested JVM phase audit pass. Each of five cohorts excludes 20000 JVM and 100 Go warmups.
All 100500 warmup and 1000 measured checksums pass. No timing qualification
transfers to the preceding 88 workloads. The preceding compiler cannot compile
this workload and receives no speed score.

This closes direct comparison consumers only. Unannotated locals, other operators,
general dynamic values and nominal comparison protocol dispatch still need work.
Retired nominal generations, relative namespaces, generic exports and broader
publication remain open. A separate JVM Future comparison probe follows §12.3's
implicit value view; both Go runtimes currently disagree, so it is outside the
common fixture. All 227 normative heading reviews remain unverified. The root
runner retains three historical spec-fingerprint failures. Full v12 and universal
warmed runtime <=1.02x equivalent native Go remain unmet.

| Implementation | Mean time per million iterations |
| --- | ---: |
| Native Go | 731461.106 ns |
| GraalVM | 403477.914 ns |

The Able program installs a String-returning function, replaces it, then compares
its result to "selected" in a million-iteration loop. Matching native Go uses an
ordinary inlinable function and the same conditional sum. No reference overhead
is added. The independent checksum is m*(m+6), m=(n+1)//2, or 250003000000. Eight
count checks include zero, one, odd/even and million-iteration boundaries.

Five independent process cohorts alternate execution order on CPU 0. Each has
100 measured calls per implementation. JVM compilation, definitions, 20000 JVM
warmups and 100 Go warmups per cohort are excluded and retained separately. All
warmups and measured calls check their result. The descriptive interval reports
variation between five paired cohorts; it is not a universal performance bound.

Raw timing is /var/tmp/able-graal-dynamic-results1/timing1/primary.json, with
primary-monitor.json, review.json, plan.json and per-cohort JVM logs. The nested
JIT audit covers compilation and invalidation plus task spans with a 2ms clock
margin. Excluded 20ms pauses isolate setup/teardown. Short smokes and the early
pilot are unranked. The preceding compiler fails to compile this benchmark and
gets no speed score. Earlier qualified workloads retain their original compiler
scope; they have not all been requalified here.

The evidence archive and source manifest retain full suites, controls, invariant
and reference probes, source closures, initial failed parser attempts and dynamic
units. See [the design](../../design/graalvm-dynamic-result-comparisons.md).
