# Ratio, dependent bounds and checked arithmetic — 2026-10-28

The fresh window passes 50/57 workload means, with 7 performance
misses and 0 benchmark failures. Full v12 implementation and universal
warmed execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-ratio-dependent-range-computed`  
SHA-256: `9eabb2b7e51aaa2cefda13c1a277c96cb9e26d23082e417be16ec605111c90c3`  
Go reference: `/var/tmp/able-graal-ratio-dependent-range-go-ref-closed`  
SHA-256: `c80bb88525561db202c6a3450bef8f5a173d86bfb8f8fe01fa2206675adc23ee`

## Language and implementation

The maintainer selected the RHS value for a simple single-location assignment.
Sections 5.3 and 14.1.1 distinguish the setter's !void method result from the
assignment's !Value result. On setter success, indexed assignment returns its
saved RHS; on failure, it returns the setter Error. RHS, receiver and key run
once, in order, without a getter readback. Direct set calls and the existing
destructuring RHS/error rule remain unchanged. Graal now lowers value-producing
protocol writes. Both Go modes already implement this result adaptation.

Named generic functions now resolve self/forward/where dependent constraints
after inference, with declaration-owned type names and caller-owned evidence.
The Go checker predeclares all type binders before resolving constraints.
Generic-method/closure dependent bounds remain open. Stronger JVM tests expose
separate Go runtime operator-instance and shaped-overload gaps; failed valid
programs are retained. A stricter runtime guard prototype broke valid inherited
stdlib evidence and was restored; no production Go runtime guard change lands.

The external canonical library supplies ordinary Ratio arithmetic/comparison
protocols using its existing normalized i128 helpers. No nominal-type-specific
compiler rule is added. A fresh independent Fraction oracle and native Go
control exercise the new canonical-source Ratio workload.

An adaptive private reduction limit bounds all i64 prefixes and retains exact
fallback before a failing addition. Arithmetic float inputs use a converted
result guard with complete IEEE fallback; simple loads/call results keep the
smaller input guard. Cast saturation, NaN, exact minimum, f32, live stack
prefixes and error/effect order have focused coverage.

Design, proof and remaining work:
`../../design/graalvm-ratio-dependent-bounds-and-reductions.md`.

## Diagnostic trials

Adaptive reduction alone duplicated the floating formula in Graal machine code
and regressed the pilot by about 49%; retain that rejected trial. Combining it
with the cast result guard improves all five paired float cohorts, with mean
after/before 0.831460. The final arithmetic-input selection reproduces all 131
class files of that improving float artifact byte-for-byte. A post-window audit
also matches all five runtime-generated child class sets. Its diagnostic final
loop retains the same 1247-byte shape. The primary float mean is nevertheless
slower and variable across cohorts; the cause is unestablished. Preserve both
results and do not treat the paired win as stable universal performance.
Applying the result
guard globally regressed the two scalar pilots by about 3%/5.5%; the final
selection keeps their load-result cast form. A loop-local restriction was
superseded because Graal inlines the arithmetic helper later. Final primary
means are 1.464083x Go for float arithmetic and 2.446909x Go for
canonical Ratio. Retain every timing, including misses and variation.

A baseline build overlapping an edit was discarded, then rebuilt from an
immutable parent overlay. Current compiler/reference, semantic control and
two unscoped semantic candidates have matching frozen-overlay rebuilds.
Earlier arithmetic prototype binaries/diagnostics are preserved, without
claiming matching rebuilds for every rejected prototype. The superseded
unscoped conformance run was terminated and retained as incomplete; complete
final reports use the final arithmetic-input compiler. Failed fixture/parser
setup probes and rejected Go runtime-guard runs remain explicit.

## Verification

Final JVM short suite: 362.398s. Both full strict Go interpreter packages passed
(155.776s tree walker, 191.842s bytecode), followed by the new assignment fixture in
both modes. Final vet and focused tests pass. Four shared fixtures match both
checked Go modes and JVM. All 1,093 official Unicode 16 cases pass in all three
modes against the final compiler/reference and fresh canonical-library freeze.

Fresh compatibility is 361/402 with the new canonical library and
348/402 with the older frozen OS library. All 399 preceding fixture inputs
and all preceding passes remain intact; no compiler panic occurs. Three new
fixtures cover Ratio protocols, dependent named-function bounds and indexed
assignment results. The canonical matrix retains 14 compile errors, six output
mismatches and 21 unverified fixtures. Some failures are invalid static source
or target-specific host externs; corpus compatibility is not full normative
coverage. All 227 numbered spec headings still need the complete review.

The root wrapper still fails its historical performance-ledger comparison
(expected current, observed invalidated). Keep the failure; it is not a
successful repository-wide gate. Public String iterator-size, dynamic/nominal
ABI, contextual/eval, host/async and remaining lowering work stay open.

## Complete performance window

All preceding 56 sources, native Go controls, adapters, module inputs, oracles,
versions, CPU affinity, JVM flags and sample budgets are preserved. Each uses
200 excluded warmups, 100 timed samples and five alternating cohorts, except
the existing longer await window. The additional canonical Ratio workload
uses the same standard budget and its own new frozen canonical library. Every
previous workload retains its original frozen library root. New adapter/source
inventory entries are recorded without changing any old inventory value.

No unrelated check, build or profiling process runs alongside the clock.
Timings include GC and exclude launch, source installation/compilation and
separately recorded warmup. All 122,000 excluded warmup and 106,000 timed
checksums match. Independent audits recompute each phase count, sample mean,
ratio and 1.02 classification. Classification and mean changes outside paired trials have not been isolated.
Keep the borderline environment miss and await pass without attributing them
to a compiler improvement.

| Remaining workload | JVM / native Go mean |
| --- | ---: |
| frontier / float_arithmetic | 1.464083 |
| frontier / spawn_handoff | 1.295450 |
| frontier / recursive_quicksort | 1.295304 |
| mixed-scalars / dynamic_scalar_context | 1.114102 |
| source-backed / dynamic_scalar_context | 1.222842 |
| environment / os_environment | 1.027640 |
| canonical-ratio / canonical_ratio | 2.446909 |

Raw reports and independent input/record audits accompany this dated prefix.
The manifest binds parent evidence, source/dependency snapshots, immutable
library manifests, raw successful/failed trials, final artifacts and matching
overlay rebuilds. Full v12 and universal warmed 1.02 remain open.
