# Semantic Bytecode Heap-Owned Initialization Feasibility Authorized

Date: 2026-08-18

Decision: authorize one live, fail-closed A/B tranche for moving
executor-private freshly built field slices into a newly reserved semantic-
heap slot after validation. Retain the test-owned ownership model, exact six-
application inventory, repeated local benchmark, and this record. No live
executor, heap, ABI, compiler, stdlib, legacy runtime, selection, language,
dependency, nominal special case, benchmark rule, or WASM path changed in this
feasibility tranche.

## Immediate question

The retained-binary frontier selected `Heap.Initialize -> cloneFields` as the
largest exact eligible owner shared by all six production-selected
applications. The remaining question was whether the executor actually owns
the outer field slice and every nested byte/cell/object slice when it invokes
the heap, or whether removing the defensive copy would expose caller aliases.

The answer is yes for the private executor path and no for the public heap
path. All 18 production calls to `Executor.allocateLayout`, across nine source
files, build a new outer slice with `NewFields`, populate it through setters,
and do not use it after allocation. `SetBytes`, `SetCells`, and `SetObjects`
already detach their external inputs. Public `AllocateLayout`, `Initialize`,
`Mutate`, and `Resolve`, plus program-argument construction, do not carry that
private ownership contract and must remain copied.

## Exact six-application reach

A temporary observer was placed only on successful
`Executor.allocateLayout` calls, after public heap initialization succeeded.
It therefore excluded public program-argument construction and counted only
the proposed private ownership boundary. The observer was removed after
capture. Three complete runs produced the same 2,831-byte canonical JSON and
SHA-256
`705f4175081a70e88b88fe68e3f36d977f13ec30071cf4f5a72dea1f76e78c6a`.

| Application | Private initializations | Reached layouts | Instructions | Ordinary crossings |
| --- | ---: | ---: | ---: | ---: |
| Audio voices | 98,396 | 10 | 9,938,473 | 0 |
| Packet codecs | 49,248 | 10 | 5,595,983 | 0 |
| Scene tiles | 36,949 | 10 | 3,550,771 | 0 |
| State machines | 16,451 | 10 | 1,377,198 | 0 |
| Stateful pipeline | 45,111 | 10 | 1,726,792 | 0 |
| Tree folds | 24,664 | 10 | 2,623,035 | 0 |

The six programs perform 270,819 successful private initializations. The ten
layouts reached in every row are String, Array, Function, StructDefinition,
TypeRef, StructInstance, InterfaceDefinition, InterfaceValue, Environment, and
BindingCell. StructInstance accounts for 270,402 calls (99.8460%), but the
authorized rule is the shared ownership boundary, not a StructInstance or
nominal-type branch. The model covers all 27 manifest layouts.

The retained inventory is
`2026-08-18-semantic-bytecode-heap-owned-initialization-feasibility-authorized-inventory.json`.
Its file SHA-256, including the final newline, is
`1669c697d1fbcc0846337da4429463937bebd23c5e57ff31622390c1dfa6e18b`.

## Ownership model

The test-owned `initializeOwnedFeasibility` follows the existing lifecycle in
the same order:

1. generation- and release-check the reserved identity;
2. reject an already-ready object with the same diagnostic;
3. load the reserved layout and run the existing `validateFields` contract;
4. move the owned field slice into the slot; and
5. publish `Ready` only after successful validation.

The retained guards prove:

- owned initialization preserves outer and nested slice identity instead of
  cloning it;
- public `AllocateLayout` and `Resolve` still isolate caller mutations;
- setters detach external byte, cell, and object inputs before the move;
- all 27 immutable and mutable manifest layouts match copied initialization;
- invalid fields remain uninitialized and permit a valid retry;
- duplicate, released, and stale lifecycle diagnostics retain parity;
- cyclic object graphs remain traceable while rooted and collectible after
  root closure; and
- public `Mutate` continues to copy caller-owned mutable fields.

The model deliberately does not add an exported ownership API. The authorized
live shape is an unexported heap helper reachable only from
`Executor.allocateLayout`. Public heap entry points and their snapshot contract
remain unchanged.

## Local feasibility ceiling

Five one-second samples per shape ran serially on logical CPU 15 with one Go
worker and a 2 GiB Go memory limit. Each path includes identity/lifecycle
checks, layout validation, and publication; the difference is only clone
versus move.

| Field shape | Copied samples (ns/op) | Copied mean | Owned samples (ns/op) | Owned mean | Speedup | Copied B/op, allocs/op | Owned B/op, allocs/op |
| --- | --- | ---: | --- | ---: | ---: | ---: | ---: |
| Scalar | 77.95, 78.42, 77.93, 78.40, 77.55 | 78.050 | 17.44, 17.44, 17.56, 17.39, 17.48 | 17.462 | 4.470x | 80, 1 | 0, 0 |
| Bytes | 100.00, 99.73, 99.59, 101.10, 100.90 | 100.264 | 17.23, 17.30, 17.31, 17.23, 17.22 | 17.258 | 5.810x | 96, 2 | 0, 0 |
| Cells | 160.20, 159.30, 159.30, 160.00, 162.10 | 160.180 | 19.10, 19.11, 19.01, 19.20, 19.07 | 19.098 | 8.387x | 224, 2 | 0, 0 |
| Objects | 170.90, 171.90, 171.30, 172.00, 171.90 | 171.600 | 19.14, 19.35, 19.15, 19.13, 19.13 | 19.180 | 8.947x | 200, 3 | 0, 0 |

The allocation guard independently repeats 1/2/2/3 copied allocations and
zero owned allocations for scalar/byte/cell/object shapes. These local results
are a feasibility ceiling, not application evidence. The live six-application
A/B remains the retention authority.

Raw benchmark samples are retained in
`2026-08-18-semantic-bytecode-heap-owned-initialization-feasibility-authorized-raw-benchmark.tsv`
with SHA-256
`d796a2509df5b1f9b0f702285a210fa131d595700568cf3e3365cab0a97d5de4`.

## Verification and scope

- the temporary inventory passed three times in 15.121 seconds with an exact
  repeated digest and zero ordinary crossings;
- six retained feasibility tests pass three times in 0.062 seconds;
- the complete semantic-runtime package passes in 82.818 seconds;
- the five-repetition benchmark completes in 51.691 seconds, with each
  individual benchmark bounded to one second;
- the retained model file is 493 lines, below the 1,000-line limit;
- the final executable SHA-256 is exactly the retained
  `876bc00c882ff47e0a7ee74aaf275fd64bc22df06781362ed21ac98a3d4a2c83`,
  proving the temporary observer and all live edits were removed; and
- all large work used bounded concurrency and disk-backed `/var/tmp`.

No full application A/B was due because production behavior is unchanged.

## Next recommendation

Implement the unexported validate-then-move initializer for the private
executor allocation path and run a repeated verifier-backed live A/B across
all six applications.

Why: exact inventory proves the ownership boundary reaches all six programs
270,819 times, the model preserves every public and lifecycle contract, and
the local ceiling removes one to three allocations per initialization.

What it entails: add one unexported heap-owned initialization path; route only
`Executor.allocateLayout` through it; keep public `AllocateLayout`,
`Initialize`, program arguments, `Mutate`, and `Resolve` copied; add live
outer/nested ownership, error, cycle, collection, public-alias, and all-layout
guards; then run at least ten interleaved warm-cache baseline/candidate pairs
per application plus repeated allocation profiles. Retain only if all outputs
verify, ordinary crossings remain zero, and broad timing/allocation evidence
is non-regressive.

Why it is important: this is a general single-owner runtime rule that removes
redundant semantic-object construction work without boxing native carriers,
crossing into the legacy interpreter, changing the ABI, or recognizing any
named container or nominal type. The broad live gate prevents a large local
win from being retained unless it improves real unlike programs.
