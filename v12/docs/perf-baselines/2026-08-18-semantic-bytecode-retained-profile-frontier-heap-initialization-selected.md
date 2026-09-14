# Semantic Bytecode Retained Profile Frontier Selects Heap Initialization

Date: 2026-08-18

Decision: retain no production or test code and select the private semantic-
heap initialization copy as the next feasibility target. The refreshed
retained-binary frontier proves broad reach, but it does not yet prove that
ownership can be transferred safely or that a live change improves complete
applications. No executor, heap, ABI, compiler, stdlib, legacy runtime,
selection, language, dependency, nominal special case, benchmark rule, or
WASM path changed in this tranche.

## Immediate question

The retained static nominal program index removed owner/member scans from all
six production-selected applications. Profiles taken before that retention
could no longer rank the next opportunity. The question was which exact,
non-closed direct owner is now largest across at least three unlike programs.

Five simultaneous CPU/allocation profiles were collected for each of audio
voices, packet codecs, scene tiles, state machines, stateful pipeline, and tree
folds. Every one of the 30 measured processes used the exact retained binary,
selected semantic bytecode from a warm image cache, produced its stable output
hash, and passed its external verifier. The live six-application execution
guard separately reports zero ordinary crossings for every selected program.

After exact-function intersection and caller attribution, the next eligible
owner is `Heap.Initialize -> cloneFields`. It is not the whole `cloneFields`
function: the larger `Heap.Resolve -> cloneObject` branch preserves mutable
snapshot isolation and remains closed after the immutable-borrow tranche.

## Measurement protocol

The executable SHA-256 was
`876bc00c882ff47e0a7ee74aaf275fd64bc22df06781362ed21ac98a3d4a2c83`,
exactly matching the retained static-index binary. Runs were serialized on
logical CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a 120-second timeout,
disk-backed `/var/tmp`, one isolated warm-up per application, and five fresh
profiled processes per application. CPU and allocation profiles were captured
together and merged only within one application.

The 30 measured rows are retained in
`2026-08-18-semantic-bytecode-retained-profile-frontier-heap-initialization-selected-raw-runs.tsv`
with SHA-256
`c89f072cd9c137e6d35c664dd5a55945d6e76b16b2061d185117a638b2a8ab02`.
The merged direct-owner summary is retained in the sibling `-summary.tsv`
with SHA-256
`6725ca6bf5e4f62d23ef83500a4942e4af5be62f2838cb9b69687605ee8310ab`.

## Refreshed frontier

The CPU region below is caller-attributed inclusive work under
`Heap.Initialize -> cloneFields`, including the slice allocation/copy children.
Allocation values are flat `cloneFields` allocation attributed to that exact
caller. Values are totals across the five merged profiles for each application.

| Application | CPU total | Initialize-copy CPU | Allocation total | Initialize-copy allocation | Sampled initialize objects |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 7.18 s | 0.08 s (1.11%) | 952.73 MiB | 103.02 MiB (10.81%) | 683,306 |
| Packet codecs | 5.53 s | 0.08 s (1.45%) | 558.36 MiB | 38.51 MiB (6.90%) | 324,798 |
| Scene tiles | 2.18 s | 0.01 s (0.46%) | 387.66 MiB | 15.50 MiB (4.00%) | 107,874 |
| State machines | 0.87 s | 0.03 s (3.45%) | 237.02 MiB | below sample floor | below sample floor |
| Stateful pipeline | 2.87 s | 0.04 s (1.39%) | 5,617.20 MiB | 61.01 MiB (1.09%) | 657,595 |
| Tree folds | 1.16 s | 0.02 s (1.72%) | 261.81 MiB | below sample floor | below sample floor |

Across the complete merged corpus, the region owns 0.26 of 19.79 sampled CPU
seconds (1.31%). Four unlike material allocation rows attribute 218.04 MiB and
1,773,573 sampled objects directly to the initialization clone. The two
shortest applications retain CPU reach but fall below the heap-profile sample
floor, so no allocation claim is made for them.

`cloneFields` as a whole is larger: it owns 1.72%-42.46% of sampled allocation
in four material rows. Caller attribution is required because 36.79%-79.05%
of those bytes in three rows and 74.54% in audio belong to copied `Resolve`
snapshots. Those snapshots include mutable BindingCell, Environment, Iterator,
and IteratorState records and are not authorized for borrowing or ownership
transfer.

## Selection gates

Larger repeated owners were excluded before selection:

- `runFrame`, frame register loads/stores, and binding refresh are closed frame
  work;
- `resolveMember`, `getMember`, type-name string work, string concatenation,
  and their map/hash descendants are closed member/index work;
- primitive integer execution already has a rejected live broad candidate;
- Go GC, allocation machinery, cgo profiling, and runtime helpers are not an
  Able-local rule;
- legacy interpreter package initialization is fixed launch ballast and is a
  closed route;
- `HostRegistry.Update` is stateful-pipeline-only; and
- the remaining `Resolve -> cloneObject` allocation is the required mutable
  snapshot boundary, not the already-retained immutable borrow.

The selected initialization branch clears the gate because every production
executor allocation funnels through the shared `Executor.allocateLayout ->
Heap.AllocateLayout -> Heap.Initialize` path. It is independent of application,
layout name, container, or nominal type. Its potential rule is ownership-based:
executor-private freshly built fields may be moved into a newly reserved heap
slot after validation, while public `Initialize`, public `AllocateLayout`,
`Mutate`, and `Resolve` preserve their copying contracts.

## Verification and scope

- six isolated warm-ups missed only while constructing their caches;
- all 30 measured processes were warm-cache hits, selected before evaluation,
  produced one stable output hash per application, and passed verification;
- `TestLiveStaticCallAssociationMaskedArgumentExecution` passed in 5.463
  seconds and reported zero ordinary crossings for all six selected programs;
- `TestSemanticExecutorGoverningProgramParityAndZeroOrdinaryCrossings` passed
  in 22.033 seconds;
- the measured scratch tree peaked at 297 MiB on disk-backed `/var/tmp`;
- no source file changed, so no broad code suite was required for this
  selection-only tranche; and
- the exact disposable scratch tree is removed after retaining this evidence.

## Next recommendation

Build a production-neutral ownership feasibility model for private semantic-
heap initialization, then authorize a live A/B only if the model preserves all
copy and failure contracts.

Why: `Heap.Initialize -> cloneFields` is the largest exact eligible owner on
the current retained binary that reaches all six unlike programs. The profiles
show material allocation in four, but they do not prove that every producer
relinquishes its field slices safely.

What it entails: inventory exact initialization counts and layouts in all six
applications; distinguish freshly owned executor fields from public or aliased
inputs; model an unexported validate-then-move path; prove caller mutation,
validation failure, cycles, GC roots, mutable snapshots, and public API copy
semantics remain unchanged; and measure copied versus owned initialization
over representative scalar, byte, cell, and object field shapes. Do not edit
production until those guards and at least three unlike live reaches clear.

Why it is important: removing one redundant deep copy from every eligible
semantic object construction attacks both allocation and CPU without boxing
native carriers, crossing into the legacy interpreter, or adding nominal-type
rules. It advances the single-owner lowering architecture while protecting the
semantic heap's observable isolation contract.
