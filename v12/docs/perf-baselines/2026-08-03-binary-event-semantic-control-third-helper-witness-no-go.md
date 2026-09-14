# Binary Event semantic control and third helper witness: no-go

Date: 2026-08-03

## Decision

Close this tranche with no compiler, generated-runtime, interpreter, bytecode
VM, canonical-stdlib, language, dependency, benchmark, frozen-workspace, or
WASM production change.

Binary Event Log is now a second semantics-aligned material residual:
generated Able is 2.1633x the semantics-matched Go control on the accepted
quiet cohorts. The generated program spends 31.49% of merged flat CPU in
out-of-line checked arithmetic and allocates 3.75x as many bytes and 3.05x as
many objects as the semantic control. Allocation profiles attribute the extra
objects to general Result/error/HashMap ABI wrappers rather than an
interpreter boundary.

Concurrent Tree Folds supplies a third unlike *profile* witness: 49.11% of its
merged flat CPU is in the same checked-arithmetic helper family. It does not
yet have a semantics-matched Go control, however. Concurrent Event Routing is
a useful negative control at 2.13%. The required three unlike,
semantics-aligned applications therefore do not yet exist, so no production
candidate is admitted.

## Semantic control

The isolated control under
`v12/tools/semantic-go-controls/binary_event_log/` preserves the application
contract rather than copying the simpler public Go comparator:

- checked `i32` and `i64` arithmetic, overflow control, Euclidean division and
  remainder, and checked casts;
- native Go slice carriers with Able length, capacity, signed-bounds, read,
  and write behavior;
- source-shaped little-endian binary decoding and Result-like failure flow;
- pointer identity for the nominal `EventRecord`;
- the Able integer hash contract (FNV-1a over big-endian `i64` bytes), key
  equality, and the current 16-entry HashMap lookup/update behavior;
- the same default and `--profile` round counts and exact verifier output.

Optional CPU, allocation-profile, and lightweight allocation-counter hooks are
inert unless their `ABLE_SEMANTIC_*` environment variables are set. Focused
tests cover arithmetic, divmod, Array/HashMap behavior, parse failure,
one-record exact output, and profiler output. The normal and `--profile`
semantic lanes both pass the public verifier.

This control intentionally uses only primitive-specific and general nominal
rules. It does not introduce a production `HashMap`, benchmark, or
non-primitive nominal special case.

## Strict artifacts and boundary integrity

Fresh `--no-fallbacks` products were built for Binary Event Log, Concurrent
Tree Folds, and Concurrent Event Routing. Each passes its public verifier,
resolves 96 packages, and omits
`able/interpreter-go/pkg/interpreter`. The Binary Event artifacts are:

| Artifact | SHA-256 |
| --- | --- |
| Strict generated binary | `ca4603139ab96b2a8a478108345a4ed9e4704e5169c82d43a89b5e5a8eba1ff0` |
| Generated `compiled.go` | `527a236c1b0caeeced149afe5da0bbd86e3c762ef58c4127cd893c2899311807` |
| Semantic Go binary | `c33b1a675090ca37d72578b7671b4d1b60ddfb800fdabeba5e4e6c11d2031f01` |
| Public Go binary | `0ff53af711506a29e30dbf99d79261d9155be62a43868235f99282588e2f5e03` |
| `events.bin` input | `b1a8e4b24ab6f0ae169112d22fc9fe44ae5c2c604bfda22168084d34ab861bc9` |

The measured output hash is
`e868e6ccf8e50f526c9534685c749b401a900fa61c57c9f5ee3472fccc26eaba`
for all three lanes. This establishes that the residual is inside
fallback-free generated execution, not boxing caused by a compiled/interpreted
transition.

## Repeated three-way timing

Twelve Latin-square cohorts were pinned to CPU 15 with `GOMAXPROCS=1`. Before
each cohort, three consecutive one-second samples had to remain at or below
5% CPU busy and 5% I/O wait. All 36 timed processes passed the profile
verifier and produced the same output hash.

The established whole-cohort maximum 15% lane-spread screen retains cohorts
1, 2, 3, 4, 6, 7, 8, 9, and 10:

| Lane | Accepted geometric time | Lane spread |
| --- | ---: | ---: |
| Generated Able | 0.177316 s | 6.14% |
| Semantic Go | 0.081967 s | 13.28% |
| Public Go | 0.018281 s | 11.79% |

Accepted geometric paired ratios are:

- generated Able / semantic Go: **2.1633x**;
- generated Able / public Go: **9.6994x**;
- semantic Go / public Go: **4.4837x**.

The public comparator omits required Able semantics and is not the admission
denominator. The unfiltered Able/semantic ratio is 2.1235x, so screening does
not change the conclusion.

## CPU and allocation differential

Twenty alternating CPU-profile processes per Able and semantic lane all
passed. The merged Able profile contains 3.62 sampled seconds; the semantic
profile contains 1.67:

| Checked-arithmetic owner | Generated Able | Semantic Go |
| --- | ---: | ---: |
| Checked multiply | 0.60 s | 0.41 s, inlined |
| Checked add | 0.27 s | 0.08 s, inlined |
| Checked divmod | 0.27 s | 0.27 s, inlined |
| Combined generated share | 1.14 s (31.49%) | n/a |

Go's compiler reports the semantic `checkedAddI32`, `checkedAddI64`,
`checkedMulI64`, and `checkedDivModI64` bodies as inlineable and confirms
inlining at the application call sites. The generated helpers remain
out-of-line general control-return functions. The remaining generated profile
also includes HashMap get/set and hash/equality work, Result mapping, and
allocation.

Five lightweight allocation-counter runs per lane are stable:

| Main-phase allocation measure | Generated Able mean | Semantic Go mean | Ratio |
| --- | ---: | ---: | ---: |
| Allocated bytes | 42,770,459.2 | 11,409,627.2 | 3.75x |
| Allocations | 798,760.8 | 262,203.2 | 3.05x |
| GC count | 16.2 | 2.0 | 8.10x |

Rate-one object profiles retain 212,992 parse-event allocations in both
lanes. The semantic control adds 49,154 event-error objects. Generated Able
adds 122,902 dynamic-`i64` conversions, 120,817 event-error objects, 106,487
successful Result-map union wrappers, 49,152 positional nominal
constructions, and 49,152 failure-union wrappers. These are general ABI/code
shape costs, but this tranche does not isolate one allocation rewrite across
three unlike semantics-aligned applications.

## Third-row audit

The existing corpus has several high static helper-count rows, but every
concurrency `--profile` option reduces work. No benchmark source or argument
contract was changed. Existing default verifier workloads were used.

Five hundred independent default Concurrent Tree Folds main-phase profiles
all pass with one output hash. Their merged 1.12 sampled seconds attribute
0.55 seconds (49.11%) to checked multiply, divmod, and add. The profile covers
tree construction/folding, `FoldAlgebra` interface dispatch, captured weight
and pruning callables, nominal fold state, and four spawned tasks. This is a
material third unlike profile witness, but not yet a semantic timing witness.

Two hundred independent default Concurrent Event Routing profiles all pass
with one output hash. Their merged 2.35 seconds attribute only 0.05 seconds
(2.13%) to checked arithmetic. Channels, nominal conversion, allocation, and
GC dominate. This negative control confirms that static helper counts and
concurrency alone do not establish material arithmetic cost.

The breadth state is therefore:

| Application | Material helper profile | Semantic control | Material semantic residual |
| --- | --- | --- | --- |
| Versioned Telemetry | 53.87% | yes | 1.9511x |
| Binary Event Log | 31.49% | yes | 2.1633x |
| Concurrent Tree Folds | 49.11% | no | pending |
| Concurrent Event Routing | 2.13% | no | negative |

## Safety and cleanup

All task artifacts stayed under the disk-backed workspace
`/var/tmp/able-v12-binary-event-semantic-20260803.QTC9JT`; none entered
RAM-backed `/tmp`. Builds were serialized with `GOMEMLIMIT=1GiB`, `GOGC=50`,
and `GOMAXPROCS=1` inside user cgroups capped at 6 GiB. Profiles were capped
at 4 GiB. No task process was killed and no memory warning occurred.

After durable evidence validation, the exact 449,384 KiB task workspace was
removed. Its path no longer exists and the deletion is not recoverable.

## Next

Build a semantics-matched Go control for Concurrent Tree Folds, then compare
its generated Able and semantic Go profiles and verifier output.

Why: Tree Folds is the only remaining third unlike application with a
material sampled checked-arithmetic share. Its current profile cannot admit a
production rule until required language and concurrency costs have been
separated from avoidable generated code shape.

What it entails: preserve checked `i32`/`i64` arithmetic and Euclidean
remainder, native Array/bounds behavior, nominal tree and fold-state identity,
`FoldAlgebra` interface dispatch, captured weight/prune callables, four
`spawn`/Future computations, and deterministic result aggregation. Because
the default process is short, use verifier-backed aggregated profiles and
only use timing if a stable workload exists without changing the benchmark.

Why it matters: if Tree Folds repeats the residual, the project will finally
have three unlike semantic witnesses for a general primitive checked-helper
lowering experiment. If it does not, the arithmetic route closes cleanly.
Either result prevents benchmark-specific or semantics-weakening production
changes while advancing compiled Able toward native Go performance.
