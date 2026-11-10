# GraalVM live helper bindings — 2026-11-01

Supported unqualified helper calls inside saved dynamic bodies now observe
current public/private package bindings through typed native call sites.
Initialization uses staged definitions; native signature carrier owners preserve
the tested nominal aliases across replacement. Open numeric casts reuse primitive
conversions, primitive method receivers stay native, and typed primitive
patterns/placeholder arguments preserve their required context.

The final JVM short suite passes (772.451s, 2204 pass events).
Both strict Go fixture suites pass (237.289s treewalker,
224.528s bytecode; 3251 pass events each). Compatibility
is 441/474, preserving every preceding fixture source, expectation and status.
All 101 checksum smokes pass with 250 inputs, including all 247 preceding inputs;
their short timings are unranked. Fourteen exact JVM programs pass; four agree
across all three runtimes. The shared fixture checks nine lines. Sixteen count
controls and the parent-compiler stale-helper negative control pass. Scoped vet,
source closure checks and a byte-identical frozen rebuild pass.

The live-helper workload qualifies at 0.080019x native Go. Omitted arguments,
named partials and named arguments qualify at 0.647724x, 0.633214x and 0.630017x.
Every cohort and upper descriptive interval for those four rows meets 1.02.
The clean indexed-update control measures 1.079973x; every cohort misses 1.02.
Other workloads inherit no performance qualification.

Full v12 conformance and universal warmed <=1.02 native Go remain unmet.
Unqualified calls with inferred, nominal or Future returns still need completion,
as do runtime generic/overload dispatch, live references, broad dynamic typing,
retired nominal generations, relative namespaces and remaining method/indexed
write contexts. The same 33 corpus cases remain failing or unverified, all 227
normative heading reviews remain unverified, and the root runner retains three
historical spec fingerprint failures. Call-order and Go runtime differences
remain recorded; the v12 specification is unchanged.

## Selected implementation

Compiler: `/var/tmp/able-graal-live-symbols1/compiler6`.
SHA-256: `35298c18844ee1d8f1dbaf7c4ed988582c0442cafca643f31f814e892f027945`.
Source closure: `/var/tmp/able-graal-live-symbols1/source-closure5.json`;
overlay: `overlay5.json` in the same directory. Parent checkpoint:
`/var/tmp/able-graal-dynamic-omissions1` (unchanged).

Design and scope: [live helper bindings](../../design/graalvm-dynamic-local-bindings.md).
The new unqualified path covers explicit scalar, nullable-scalar, result-scalar
and void return types on ordinary package functions. Existing nominal/callable
argument bridges remain available. Inferred, nominal-returning and
Future-returning helper calls retain their preceding lowering. Primitive typed
destructuring uses checked probes and commits no bindings on failure.

The source audit accounts for 7,335 closed inputs and all 1,051 Go/embed package
inputs, with all 543 external runtime inputs unchanged. The 22 selected compiler
files stay below 1,000 lines. The selected executable and frozen-overlay rebuild
are byte-identical. This does not establish cold dynamic-compilation reproducibility.

## Validation

| Suite | Pass events | Seconds | Longest leaf test |
|---|---:|---:|---:|
| JVM short | 2204 | 772.451 | 10.5s |
| Strict Go tree-walker | 3251 | 237.289 | 14.31s |
| Strict Go bytecode | 3251 | 224.528 | 14.26s |

There are six JVM skips and three skips in each Go suite. Every leaf test stays
below one minute. The corpus remains nine compile failures, three output
mismatches, ten unverified diagnostics and eleven unverified setup cases.
The full top-level runner fails its unchanged historical spec fingerprint checks;
it is not a green validation result.

The canonical shared fixture is `exec/13_26_dynamic_local_bindings`. It checks
saved bodies, private native arguments and initialization-time binding in the
common three-runtime subset. Executor-dependent channel probes stay separate.
The fourteen exact programs retain argument-order, failed-definition publication,
private-import recovery and Future/cast differences instead of changing their
oracles to hide disagreements.

## Warmed performance

| Workload | JVM / Go | Paired descriptive 95% interval | 1.02 gate |
|---|---:|---:|---|
| dynamic_local_bindings | 0.080019 | 0.079407–0.080634 | pass |
| dynamic_omitted_arguments | 0.647724 | 0.629065–0.666387 | pass |
| dynamic_named_partials | 0.633214 | 0.628596–0.637842 | pass |
| dynamic_named_arguments | 0.630017 | 0.624632–0.635449 | pass |
| dynamic_index_updates | 1.079973 | 1.052394–1.107549 | miss |

Each selected row uses five alternating paired process cohorts pinned to CPU 0,
20,000 excluded JVM payload warmups, 100 excluded Go cache/scheduler warmups,
and 100 measured calls per process. Every payload invocation uses one million
iterations. Each window checks 100,500 excluded warmup checksums and 1,000
measured checksums. Whole-host build/test monitoring and recursive JIT
queue/nmethod/invalidation/task-span review pass for all selected windows.
No outlier samples are removed. The interval is descriptive across five paired
cohorts; it is not a guarantee for other programs or hardware.

The indexed row additionally performs 1,024 checked, excluded JDK
`Math.max(long,long)` warmup calls per JVM before installation. Two earlier
windows were rejected because this library method compiled within the
conservative phase-end clock margin. Both rejected windows remain in the
workspace (`timing-dynamic_index_updates` and `timing-index-repeat1`). The clean
window is `timing-index-library-warm1`. Its compiler, Able workload, payload
warmup, Go control, samples and clock audit are unchanged. The additional
library warmup is recorded explicitly and changes no timed Able method.

The new kernel retains a closure before redefining its private helper and then
calls that saved body in a dynamic loop. Native Go uses an ordinary inlineable
helper/closure and the same loop. An independent series sum checks results.
The parent compiler returns checksum 3 instead of 7 for the one-element case;
the selected compiler passes all eight boundary counts in both Go and JVM runs.
This kernel is a dispatch boundary measurement, not an application scorecard.

## Evidence and reproduction

Primary records, JIT logs, monitors, retained JARs and rejected runs are under
`/var/tmp/able-graal-live-symbols1`. `validation2.json` summarizes selected
checks; `timing-plans-final2.json` selects the five timing windows. Adjacent
`2026-11-01-graal-dynamic-local-bindings-evidence/` contains compact audit/review copies and an artifact index;
`2026-11-01-graal-dynamic-local-bindings-source-manifest.json` records the frozen input chain and selected hashes.

```sh
source /var/tmp/able-graal-live-symbols1/env.sh
go -C v12/interpreters/go test ./cmd/ablegraal -short -count=1 -timeout=30m
go -C v12/interpreters/go test ./pkg/interpreter -count=1
go -C v12/interpreters/go test ./pkg/interpreter -count=1 -args -exec-mode=bytecode
```

Repeat qualified performance only after all builds/tests stop, using the
retained timing plans, harnesses, admission monitor and phase audit. A short
benchmark smoke does not replace that procedure. Next work is to complete the
remaining result/dispatch contexts and remove indexed-loop overhead using
proven bounds/ownership while preserving overflow, aliasing and Error behavior.
