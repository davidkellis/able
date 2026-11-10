# Consumer requests for native generic interface slots

Consumer requests now reach source-backed producer compilation and runtime
redefinition. The ordinary specialization planner emits the producer's native
generic interface slot, retaining its captured private override or default.
Parsed declaration snapshots retain known requests across different updater
artifacts; two consecutive replacements keep the producer's prior requests.
Tests preserve distinct producer dictionaries, mutable aliases, Self results,
saved views across replacement, bound interface arguments and primitive results.

The final JVM short suite passes (798.048s,
2242 pass events). Both strict Go interpreter suites pass
(273.141s treewalker, 262.295s bytecode;
3257 pass events each). All 105 checksum smokes pass with
262 benchmark inputs, retaining the preceding 256 unchanged. The shared six-line
fixture passes both Go modes. The five-line separate-updater regression, thirty-two count controls, the
earlier-compiler negative control, scoped vet and a byte-identical frozen rebuild pass.

Conservative source compatibility is 455/477. All 476 preceding source fixtures,
expectations and reviewed statuses are unchanged. Five repeats of each of two
scheduler-dependent fixtures preserve their existing mismatches. Nine compile failures, three output
mismatches and ten unverified diagnostics remain, and all 227 normative heading
reviews remain unverified. The root runner still fails three historical
spec-fingerprint checks; the specification and external runtime inputs are unchanged.

The two new generic interface workloads qualify at
0.575554x (one factory) and
0.079502x (repeated factory) native Go runtime after warmup.
All seven preceding controls are freshly qualified on this compiler. Every
selected cohort and upper descriptive interval meets 1.02. The other 96 checksum
workloads receive no performance qualification from these results.

Full v12 conformance and the universal warmed <=1.02 native Go target remain unmet.
New specializations requested only after a producer has loaded still fail in the
retained late-request probe. Consumer constraint dictionaries, dependent bounds
and unavailable consumer nominal arguments need transport and materialization.
General overload/generic dispatch, live references, broader dynamic typing and
remaining nominal/return contexts also remain open. Requests never replace a
producer override with a consumer default or silently reselect a private proof.

| Workload | JVM / Go | Paired descriptive 95% interval |
|---|---:|---:|
| dynamic_local_bindings | 0.082023 | 0.078296–0.085789 |
| dynamic_index_updates | 0.481357 | 0.479825–0.482892 |
| dynamic_omitted_arguments | 0.626437 | 0.618218–0.634742 |
| dynamic_named_partials | 0.625310 | 0.605733–0.645439 |
| dynamic_named_arguments | 0.628075 | 0.619227–0.637035 |
| dynamic_interface_return_view | 0.580592 | 0.570991–0.590315 |
| dynamic_interface_return_calls | 0.082674 | 0.080164–0.085184 |
| dynamic_generic_interface_view | 0.575554 | 0.561007–0.590497 |
| dynamic_generic_interface_calls | 0.079502 | 0.078571–0.080433 |

Each row uses five alternating paired cohorts on CPU 0, 20,000 excluded and
checksummed JVM warmups, 100 excluded native Go warmups and 100 measured calls
per process. Every call receives one million iterations. Native Go methods and
factories remain ordinarily optimizable; no dispatch or allocation is forced.
The two new independent oracles are n*(n-1)//2+7*n, with eight boundary counts
also checked in both runtimes. The preceding 256 inputs are unchanged.

Pinned Go 1.26.5 and GraalVM 25.0.4, heap/processor/batch flags and recursive JIT
queue/nmethod/invalidation/task-span checks are unchanged. Every selected window
passes 60 quiet seconds of admission and whole-host build/test monitoring, with
a two-millisecond margin around the timed JVM interval. The indexed, returned
interface and new generic-slot harnesses retain 1,024 checked excluded Math.max
calls before installation. Installation, JIT warmup and steady execution are
separate. Cold dynamic compilation reproducibility is not established.

Compiler1 passed its initial validation and nine timing windows, then failed
an additional replacement test: an updater without matching requests dropped
producer slots. Its records remain unselected. Compiler2 retains requests in the
parsed declaration snapshot and merges current caller and prior producer files.
The original failing source now passes, including two replacements in the JVM
regression test. The JVM suite, corpus, checksum smokes and all nine qualification
windows are repeated on Compiler2. Both strict Go runs reuse unchanged runtime
and shared-fixture inputs; the second source delta changes only cmd/ablegraal.

The compiler and embedded runtime remain frozen across the complete JVM run,
including child compiler builds using the same overlay. The frozen rebuild is
identical. All raw sources, binaries, overlays, controls, sample/JIT records and
logs are retained under `/var/tmp/able-graal-generic-slots1`. Adjacent evidence
and the source manifest bind this publication. Older checkpoints remain sealed;
no unmeasured performance scores transfer to this compiler.

The retained interface-overload fixture conflicts with §7.7's single-signature
interface contract. Both Go source harnesses execute it while the JVM rejects
its duplicate method. Its historical oracle and compatibility status remain
unchanged. The static method-bound and bare-return fixtures need a separate
compile-time/runtime diagnostic review. See source-oracle-review2.json in the
adjacent evidence; no implementation is weakened to increase the fixture count.
