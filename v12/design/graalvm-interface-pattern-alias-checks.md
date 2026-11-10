# Eliminate repeated interface checks for aliased snapshots

Two existing native-speed misses now meet the warmed target: interface patterns
average 0.920728x Go and explicit interface adapters average 0.899741x Go.
A related foreign-interface control averages 0.624396x Go, with a selected/previous
interval of 0.982267–1.008233. These qualifications apply to the selected compiler
and these three unchanged workloads. Full v12 and universal warmed 1.02 remain unmet.

## Shared lowering rule

`dynamic_interface_open.go` first checks a snapshot's `capturedView()` against
the requested interface. If that fails, fresh conversion used to repeat the
same interface test on `FieldValue.value`. Both fields are final and the getter
returns its saved reference. When the two references are identical, the second
check must also fail. The selected rule skips that one alternative only when
the candidate is exactly the requested interface and those references are equal.

Distinct references still run the payload test. In particular, a raw saved
formatter can differ from an already adapted payload, and the payload may
satisfy the interface. The rule keeps the first saved-view preference, nominal
conversions, captured dictionary selection, visibility/scope, ambiguity and
construction errors, nil handling, generic distinctions and foreign fallback.
It caches no value, proof, method target or conformance result. Mutation remains
visible through existing views. No nominal-name, container or benchmark rule is
introduced. Java runtime, parser, AST, Go references, canonical stdlib and the
normative spec are unchanged.

## Profiling and choice

The retained `dynamic_interface_patterns` miss was reproduced on the preceding
compiler before selection. Baseline assembly contains two secondary-super
interface lookup sequences in the hot loop; adapter bytecode repeats the exact
interface test after the captured-view check. The benchmark's plain nominal
snapshots save identical payload and captured references. This motivates a
reference-identity guard in shared interface lowering.

Both diagnostic profiles identify the executed
`Program$ArgumentProfile$1::$profileBody$step` from actual JFR samples. The first
assembly decoder initially selected the last generated profile (`$2`); that
was not the sampled target. Preserve that draft, but use the corrected `$1`
selection. The selected baseline/candidate machine bodies are 2768/2744 bytes
and contain 29/26 call instructions. These are diagnostic observations, not
per-instruction latency estimates or evidence of zero allocations. The five
baseline allocation samples include startup/JFR effects; no allocation-rate
claim follows from them.

Diagnostic profiles are separate from primary timing. Their public JFR files
exclude environment, initial properties/security properties and process inventory;
sanitization metadata records hashes and excluded event kinds. Reproduction
scripts and safe execution/allocation sample exports are retained.

## Correctness boundary

`TestOpenInterfacePatternReferenceAlias` compiles a tiny nominal/interface program
and a Java boundary probe. It makes 20,000 calls on an aliased nominal snapshot
before switching to equal and distinct saved/payload references, interface views,
nil, and a nonconforming nominal value. An independent warmup checksum is 140000.
The expected observations are seven 7s, two absent results and a final 11 after
mutating the original cell through a held view. The test uses JVM verification,
batch compilation and a 50-second deadline. Existing open-interface checks also
pass, preserving private views, captured proofs, scope, ambiguity and errors.

The counterfactual changes only reference equality to inequality. The warmed
boundary probe then fails semantically after its first three successful outputs:
a distinct saved reference incorrectly skips a valid interface payload. It is
an expected test failure, not a Go build failure. Removing the optimization
would restore the correct slower baseline and receives no semantic-test credit.

The full JVM short suite passes (550.377s, 1844 pass events), scoped vet passes,
and the frozen-source rebuild is byte-identical. All 81 checksum smokes pass,
with all 195 preceding inputs unchanged and no new workload. Compatibility stays
421/454; all 454 fixture sources, independent oracles and statuses are unchanged.
The 33 remaining cases comprise 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified cases. All 227 normative heading
reviews remain unverified. The root runner still fails its same three historical
native-hot-tier spec-fingerprint checks; their evidence has not been rewritten.

The preceding full strict Go interpreter results (386.020s treewalker,
370.581s bytecode; 3206 pass events each) are retained with their original source
closure. No Go reference or shared fixture changed. The final audit checks all
closed inputs, frozen inputs, external runtime inputs and inherited deletions;
it verifies the exact non-Graal parent inputs before reusing those results.
These are retained results, not fresh full Go runs. Previously recorded Go
Future/function pattern-shape, indirect-callee, checker and namespace differences
remain open.

## Paired measurement

| Existing workload | Previous / Go | Selected / Go | Selected / previous | Selected / Go descriptive 95% interval |
| --- | ---: | ---: | ---: | --- |
| `dynamic_interface_patterns` | 1.059946 | 0.920728 | 0.868655 | 0.896294–0.945450 |
| `dynamic_interface_adapters` | 1.063845 | 0.899741 | 0.845745 | 0.870510–0.929658 |
| `foreign_interface_views` | 0.627428 | 0.624396 | 0.995168 | 0.622799–0.625995 |

All three rows use unchanged Able/Go sources, oracles and benchmark settings,
1,000,000 iterations, CPU 0, five alternating cohorts, 10,000 excluded warmups
and 100 retained samples per implementation/cohort. Each row checks 150,000
warmup results and 1,500 timed results across Go, previous and selected compiler.
The two dynamic rows expect 333333999999; the foreign row expects 499999833333.
No build/test interference is observed. All 30 JVM timed phases across the three
rows have no compilation/invalidation events or spanning compilation tasks
within the reviewed windows, including a 2ms clock margin. Warmup is retained
separately and never counted as steady execution.

Every selected cohort and the upper paired interval meet 1.02 for each row.
The two dynamic rows use 13.1% and 15.4% less time than the previous compiler.
The foreign control's selected/previous interval includes one; do not claim an
improvement there. Intervals describe five cohorts on this host, not arbitrary
machines or programs. Short checksum smoke timings are unranked. Every other
qualification and miss retains its original compiler/workload scope.

## Continuation

Continue the 33 compatibility cases and all 227 normative reviews, remaining
carrier kinds, named union identity, growing cycles, mixed-width literals,
heterogeneous callable contracts/partials, captured proofs, generic/nominal and
namespace boundaries, control transfers, and JVM resource limits. Profile and
qualify remaining native misses on their actual hot targets; nullable fields,
handoff, quicksort, float, boolean-array and ratio costs retain prior evidence.
This checkpoint clears two reproduced existing misses without changing inputs;
it does not complete the implementation or establish universal native speed.

Preceding semantics: [shared handles](graalvm-shared-handle-storage.md).
Evidence: [dated record](../docs/perf-baselines/2026-10-31-graal-interface-pattern-alias-checks.md).
