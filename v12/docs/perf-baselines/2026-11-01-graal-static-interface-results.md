# Static interface results and Future observation

Static interface annotations now preserve the full result context at dynamic
calls. Captured private dictionaries take priority over known-payload misses,
including compatible carriers with different instantiated slots. Required
interface contexts observe memoized Future layers after a handle miss; explicit
Future contexts keep their handle. The pattern probe retains the selected view
through publication, preserving aliases, failed bindings and task failures.

The final JVM short suite passes (788.615s,
2237 pass events). Both strict Go interpreter suites pass
(241.058s treewalker, 230.057s bytecode;
3255 pass events each); their runtime and fixture inputs
are unchanged by the final Future correction. All 103 checksum smokes pass with
256 benchmark inputs, retaining all preceding 250. The six-line shared fixture,
ten-line Future protocol test, five harness tests, 32 new count controls, old
compiler negative controls, scoped vet and a byte-identical frozen rebuild pass.
Short diagnostic timings remain unranked.

Conservative compatibility is 454/476. All 475 earlier fixture sources and
expectations are unchanged. Eleven legacy setup-marked source fixtures now run
through normal imports, matching Go's source harness; explicit setup evaluation
belongs to its AST/module.json lane. The initial full corpus observes 455 passes,
but its cancellation match misses in five immediate repeats and is retained as
an open mismatch. No cancellation fix is claimed. The reviewed remainder is
nine compile failures, three output mismatches and ten unverified diagnostics.
All 227 normative heading reviews remain unverified.

The returned-view and repeated-factory workloads qualify at
0.579698x and 0.077874x native Go after
warmup. Indexed updates qualify at 0.478661x. The live-helper,
omitted-argument, named-partial and named-argument controls qualify at
0.078381x, 0.630778x, 0.629240x and
0.619033x. Every selected cohort and upper descriptive interval
meets 1.02. Other workloads inherit no performance qualification.

Full v12 conformance and universal warmed <=1.02 native Go remain unmet.
Consumer-only generic interface slots, general runtime overload/generic dispatch,
live references, broad dynamic typing and remaining nominal/return contexts
stay open. The retained Go undefined-binding/nil-receiver and source-import
recovery differences remain visible. The root runner still fails three historical
spec-fingerprint checks. The specification is unchanged.

| Workload | JVM / Go | Paired descriptive 95% interval |
|---|---:|---:|
| dynamic_local_bindings | 0.078381 | 0.075955–0.080890 |
| dynamic_index_updates | 0.478661 | 0.476871–0.480455 |
| dynamic_omitted_arguments | 0.630778 | 0.626730–0.634833 |
| dynamic_named_partials | 0.629240 | 0.624651–0.633856 |
| dynamic_named_arguments | 0.619033 | 0.591049–0.647804 |
| dynamic_interface_return_view | 0.579698 | 0.575396–0.584034 |
| dynamic_interface_return_calls | 0.077874 | 0.076146–0.079639 |

Each selected row uses five alternating paired cohorts on CPU 0, 20,000 excluded
and checksummed JVM warmups, 100 excluded native Go warmups and 100 measured calls
per process. Inputs have one million iterations. Native Go factories remain
ordinary optimizable functions and interface values; no dispatch or allocation
is forced onto Go. Existing 250 benchmark inputs are unchanged. The two new
oracles independently compute n*(n-1)//2+7*n.

The pinned Go 1.26.5 and GraalVM 25.0.4, heap/processor/batch flags and recursive
JIT queue/nmethod/invalidation/task-span audit are unchanged. Clock admission
retains a two-millisecond margin and 60 quiet seconds, with up to ten minutes to
obtain that window. Whole-host build/test monitoring finds no interference in
selected windows. The indexed and two new interface harnesses perform 1,024
checked, excluded Math.max calls before installation. Installation, payload
warmup and steady samples remain separate. Cold dynamic compilation
reproducibility is not established.

Compiler3 passed its first regression round but failed a subsequent valid
implicit-Future probe. Its timing attempt is retained and unselected. Compiler4
adds one selected-view probe rather than a boolean test followed by another
conversion. Its final full JVM run, corpus and smokes are repeated. Go runtime
and shared fixture inputs remain byte-identical to their strict runs.

Raw sources, binaries, overlays, rejected drafts, controls, logs and JIT records
remain under `/var/tmp/able-graal-static-results1`. Adjacent evidence and the
source manifest bind the publication to that closure. Earlier checkpoints are
immutable and their other performance scores do not transfer.
