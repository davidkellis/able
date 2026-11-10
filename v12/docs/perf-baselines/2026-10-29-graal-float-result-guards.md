# Uniform floating result guards — 2026-10-29

Signed floating-to-integer casts now use the existing converted-result guard
for identifiers/calls as well as direct arithmetic. This exposes a smaller
optimized graph when inlining reveals an arithmetic producer. Numeric range,
NaN/infinity, truncation and operand-effect behavior remain checked.

Compiler: `5c156d648b3e03dd902fe57e4f5383d6b9c3dc84de988dcef885c9859a5f59b0`.
Reference: `39625b9a9c4a1bf94eabfae594a5b7690b2ed54b526f6bd41c929808f7c22319`.
Both independent builds match. Only the cast-lowering Go source changes from
the indexed-propagation checkpoint. The unchanged reference binary and 3,920
reference/checker/parser/fixture files bind the reused Go checks and the recorded
older-backend/stdlib/ledger failures and package timeouts.

JVM short/vet and all 1,093 Unicode cases pass. Both complete matrices retain
all 416 inputs, expected outputs and previous passes: 376/416 current-library,
363/416 older-library. The cancellation fixture fails twenty fresh runs per
library. Full v12 conformance is not established.

The fresh quiet full comparison passes **56/60**, with four performance misses
and no failed benchmarks. All **600,000 warmup and 109,000 timed checksums** are
valid. Every implementation/cohort excludes 1,000 warmups. Samples remain 100,
except await's retained 5,000; five cohorts, CPU 0 and JVM flags `-Xbatch
-XX:ActiveProcessorCount=1 -Xms128m -Xmx512m` are unchanged. Independent audits
recompute checksums, means, ratios and classifications. All 134 preceding
frontier inputs and all source/control/harness/window/oracle fields match.

| Workload | Able / Go mean |
| --- | ---: |
| Mixed-scalar dynamic context | 0.892982 |
| Source-backed dynamic context | 0.903825 |
| Native indexed results | 0.531503 |
| Float arithmetic | 1.073731 — miss |
| Spawn handoff | 1.194770 — miss |
| Recursive quicksort | 1.213325 — miss |
| Await protocol | 1.022657 — miss |

The paired four-workload pilot also improves the dynamic scalar cases in every
cohort, about 28–29% versus the preceding compiler. The arithmetic program's
paired JAR payloads are identical; its measured timing difference is not a code
change. Await and canonical Ratio straddle the 1.02 boundary between retained
windows. Ratio's new mean is 1.019316, with some individual cohorts above 1.02.
Every raw result remains visible; the broader universal goal is still unmet.

The new full window replaces the earlier combined retained/supplemental score
for the selected compiler. Earlier records, rejected input-guard code, pilot
failures, raw timings, frozen sources and independent reproductions are kept.
The unexecuted performance draft with a malformed child-adapter path is retained
alongside the corrected recipe; no measurement used that draft.

Continue native array outcome semantics, dynamic/nominal/async coverage and the
four performance misses. See [design](../../design/graalvm-float-result-guards.md).
