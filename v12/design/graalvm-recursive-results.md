# GraalVM recursive results and discarded unit results

Date: 2026-10-26

Full v12 and the universal warmed 1.02 native-Go target remain incomplete.
This tranche adds productive recursive return inference and removes some
discarded nil/void result carriers without changing value-producing calls.

## Recursive inference

Section 7.1.1 permits omitted return annotations. Previously the backend asked
for the selected callee's result even when it only needed parameter contexts,
then rejected recursive inference. The unchanged quicksort fixture exposed it.

Parameter-context selection now uses ordinary applicability/specificity without
forcing return inference. Return inference shares a transaction across its
dependent functions. Productive explicit returns and direct if/block tails seed
provisional signatures; an absent else contributes nil. Active members of a
mutual recursion can supply each other's seeds. The entire component is checked
again when a provisional signature differs from its completed result, including
integer widths and captured implementation dictionaries.

Signatures commit only at a fixed point. Failed inference restores every
dependent result, descriptor and inference flag. Unanchored cycles and results
that keep expanding after sixteen passes require annotations. This introduces
no dynamic carrier, interpreter fallback or runtime type-guessing machinery.

Inferred quicksort can return either void or nil. Forcing void would discard an
observable distinction. The shared fixture covers that distinction alongside
numeric widening, mutual and generic recursion, nominal results, callable
values and recursive mutation through aliases. JVM tests also cover failed
component rollback and runtime definition/redefinition.

The seed search remains incomplete for general pattern/handler, local-return
and dependent inference contexts. Explicitly generic anonymous functions and
the remaining broader callable/type-inference surfaces are still open.

## Discarded result optimization

The new sorting pilot allocated about 1,205 bytes per sort in a platform-thread
diagnostic, while its native Go counterpart allocated zero bytes on the heap.
Boxed nil/void results from recursive calls contributed to that difference.

For eligible statement calls, the compiler now emits a separate void-returning
entry. Its arguments and effects follow the ordinary function lowerer. The
original entry and its callable shape retain the complete result. The helper
is registered by JVM method identity before recursive lowering, so aliases
share it and recursive calls do not generate it repeatedly.

Eligibility is conservative: an inferred, boxed nil/void-only result; no
declared result annotation, generics, receiver or captures; no propagation,
deferred bodies, member/opaque/generic calls or value-bearing explicit returns;
and tails consisting of known nil/void calls, bare returns, nil or corresponding
conditional/block forms. These checks prevent result-context erasure from
changing type selection, propagation or capture behavior. Unproven cases keep
the ordinary entry. Explicit return-value calls and function values always use
the original entry.

This follows the semantic nil/void result domain and shared union/call lowering.
It adds no nominal container or application-name rule. Tests exercise value and
statement calls together, cleanup, propagation exclusion, imported aliases,
first-class functions, errors and logical source diagnostics.

## Verification

The final compiler and independent rebuild both hash to
`f00392f95d589f324e8d5eb8708f03f460602173e030bdab7743ab51da2b1c5f`.
The inference-only comparison compiler hashes to
`7b6bc7bfaebb512383de251c9ea1df61c7f3f7a991b2e6fdcf8a04a90851ddf6`;
its captured source overlay independently reproduces that binary.

JVM short (64.637s), full strict Go tree (93.709s), full strict bytecode
(94.312s), and vet pass. Selected-cache conformance passes 254/367; both
canonical dependency roots pass 290/367. Every previous fixture input and pass
is preserved. The existing quicksort fixture changes from compile error to pass,
and the new recursive fixture passes three independent executions per root.

Native Go AOT rejects the new fixture's function-value context because its
checker leaves the inferred factorial result Unknown. Both interpreters execute
it correctly. Keep that compiler failure explicit. The repository wrapper
validates 367 seeded fixtures, then retains its existing historical-ledger
failure before the Go suites. The normative spec, parser/AST, kernel and stdlib
sources are unchanged. Indexed-assignment and dynamic-definition result decisions
remain pending.

## Measured sorting pilot

The new Able and native Go programs both reserve 64 elements and run the same
in-place recursive quicksort. An independent Python sorted-sequence oracle checks
an order-sensitive polynomial hash over 1,000 generated inputs per run. The old
fixture's permutation-invariant sum remains unchanged; it is not the new oracle.
The preceding official compiler cannot compile this workload.

The existing dynamic-call timing protocol excludes compilation, definition,
launch and 200 warmups. Five alternating cohorts retain 100 measured samples per
implementation, every ordinary GC cost, and all results. All 3,000 warmup and
1,500 timed checksums match.

| Implementation | Mean time per run | Relative to native Go |
| --- | ---: | ---: |
| Native Go | 1.947181ms | 1.000000x |
| Inference-only JVM | 2.579212ms | 1.324587x |
| JVM with discarded-result entries | 2.502767ms | 1.285328x |

The optimized mean is 2.96% lower than the inference-only JVM, with a lower mean
in every paired cohort. This still misses the 1.02 native-Go limit.

Separate platform-thread diagnostics show 1,205.136 -> 552 bytes per sort,
a 54.20% reduction. Those diagnostic times are unranked. Primary virtual-thread
allocation counters remain unavailable; do not attribute exact allocation
counts to that timing series. Native Go reports zero heap allocation in its
primary run. Array storage and recursive escape behavior still need work.

All 39 preceding Able/module/native controls are frozen. Every class and
metadata entry in their static and dynamically installed JARs is identical to
the preceding official compiler; ZIP container order can differ. Their earlier
14/39 timing score is historical, not a newly timed score for this compiler.
No speed improvement is claimed on those unchanged programs. This sorting pilot
does not establish representative application parity or full v12 performance.

Evidence uses `2026-10-26-graal-recursive-returns` under
`v12/docs/perf-baselines/`, including raw timings, sources, overlays, artifacts,
unchanged-entry proofs, dependency identities and the final audit.

## Next work

Complete remaining recursive seed and contextual/callable cases through shared
inference, then generic anonymous functions, dynamic value/namespace ABI,
kernel/host/IO and concurrency gaps. Profile array escape/allocation and checked
arithmetic before optimizing further. Any storage reuse or escape proof must
preserve aliases, identity, errors, reentrancy, cancellation and cleanup.

Keep inference failures transactional and optimization eligibility explicit.
Result-context erasure needs a semantic proof: removing a return carrier is not
permission to change an inferred type, early propagation or a visible value.
