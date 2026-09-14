# Bytecode region census and generic store/discard no-go

Date: 2026-08-03

Decision: retain the census evidence and no production code.

A release-disabled diagnostic resolved the aggregate bytecode dispatcher into
dynamic opcode transitions and statically closed basic blocks across six
unlike sustained applications. Two full verifier-backed censuses per
application were byte-for-byte deterministic and dropped no programs.

The broadest transition, `StoreSlotNew -> Pop`, was material in all six
applications. A general emit-time store/discard fusion removed that transition
and 6.97% of all executed K-Nucleotide bytecodes, but five balanced pairs made
wall time 8.44% worse. The candidate and diagnostic instrumentation were
therefore removed completely.

The machine-readable companion is
`2026-08-03-bytecode-region-census-store-discard-no-go.json`. The six complete
promoted census snapshots are under
`2026-08-03-bytecode-region-census-profiles/`.

## Measurement contract

The diagnostic counted:

- every adjacent dynamic opcode pair;
- basic blocks split at control-flow leaders; and
- blocks whose complete instruction sequence passed the existing conservative
  statically primitive proof, including primitive kind and operator in the
  recorded shape.

It did not encode application names, source families, named containers,
non-primitive nominal types, or measured-count thresholds. Its large
transition table existed only when explicitly enabled. The complete
instrumentation was removed after evidence collection, so normal execution
retains neither storage nor a census branch.

Every promoted process used CPU 15, one logical CPU, Go 1.26.5, the canonical
external stdlib, disk-backed `/var/tmp`, `GOMEMLIMIT=2GiB`, `GOGC=50`, a 3 GiB
memory ceiling, and a 6 GiB swap ceiling. Work was serialized. Per the user's
direction for this active workstation, no busy-CPU preflight was used.

All twelve census processes and all ten timing processes passed their public
output verifiers. `programs_dropped` is zero in every census. One initial
K-Nucleotide launch used the wrong systemd working directory; it produced no
application result, was rejected before promotion, and was replaced.

## Deterministic six-application census

| Application | Dynamic instructions | Pairs | Closed shapes | Repeated SHA-256 |
| --- | ---: | ---: | ---: | --- |
| K-Nucleotide | 750,775,159 | 232 | 16 | `6dcf211c...0368` |
| Sudoku Masks | 735,748,477 | 151 | 15 | `2c09c946...050c` |
| TapeLang Alphabet | 377,761,258 | 124 | 8 | `a90d6881...f857` |
| Binary Trees | 158,084,526 | 127 | 6 | `db2e0378...1031` |
| N-Body | 149,002,361 | 113 | 8 | `7f2bbde9...19e` |
| Policy Record Dispatch | 149,848,174 | 359 | 38 | `19b4856e...d7da` |

For each application, the second complete JSON snapshot is byte-for-byte
identical to the promoted first snapshot. A final diagnostic rebuild also
reproduced the N-Body snapshot exactly.

## Shared material transitions

Material means at least 1% of the application's complete dynamic instruction
stream in at least three unlike applications.

The broadest transition families are:

| Transition | K | Sudoku | Tape | Trees | N-Body | Policy |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `StoreSlotNew -> Pop` | 5.106% | 6.165% | 3.216% | 12.174% | 6.913% | 6.190% |
| `Pop -> LoadSlot` | 4.436% | 3.710% | 3.369% | 8.125% | 8.658% | 6.001% |
| `LoadSlot -> LoadSlot` | 2.722% | 6.474% | <0.001% | 0% | 19.866% | 6.932% |
| `StoreSlotBinaryIntSlotConst -> Jump` | 2.136% | 2.347% | 1.685% | 0% | 0.671% | 2.372% |

Ten additional transitions clear the three-application threshold. Their exact
counts remain in the promoted snapshots. A transition alone does not establish
static closure or identify the work performed inside its opcode handlers.

The only statically closed exact blocks reaching 1% in three applications are:

| Closed block | K | Sudoku | Tape | Trees | N-Body | Policy |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `StoreSlotBinaryIntSlotConst[+] -> Jump` | 2.673% | 4.224% | <0.001% | 0% | 0% | 2.778% |
| `Pop -> Jump` | 1.137% | 1.794% | 1.531% | 0% | 0% | 0.106% |

## Correlation

The all-six `StoreSlotNew -> Pop` share is negatively correlated with both
the aggregate profile owners and the current target gap:

| Quantity | Pearson correlation |
| --- | ---: |
| `runResumable` flat CPU | -0.5461 |
| `execCallOpcode` flat CPU | -0.3533 |
| target-excess seconds | -0.4253 |
| minimum Python/Ruby ratio | -0.1171 |

This does not prove that the transition is free. It shows that broad dynamic
reach did not track the measured dispatcher cost or target shortfall across
the six applications, so an A/B result was required.

## General store/discard experiment

The sole admitted experiment recognized a generic `StoreSlot`,
`StoreSlotNew`, or `StoreImplicitSlot` immediately followed by `Pop`. The
emitter reused the store instruction's existing discard-result behavior and
omitted the pop. It did not inspect an application, container, nominal type,
or measured frequency.

On K-Nucleotide the candidate changed:

- dynamic instructions: 750,775,159 to 698,440,738, a reduction of
  52,334,421 or 6.97%;
- `StoreSlotNew -> Pop`: 38,334,293 to zero; and
- verified output: unchanged byte-for-byte.

The order-balanced wall-time pairs were:

| Pair | Baseline | Candidate | Candidate delta |
| --- | ---: | ---: | ---: |
| 1 | 42.13 s | 46.30 s | +9.90% |
| 2 | 41.63 s | 45.47 s | +9.22% |
| 3 | 43.52 s | 47.45 s | +9.03% |
| 4 | 43.79 s | 48.02 s | +9.66% |
| 5 | 44.08 s | 46.07 s | +4.51% |
| Mean | 43.030 s | 46.662 s | **+8.44%** |

Every pair regressed. The candidate therefore failed at the first material
witness and was not advanced to additional applications. Removing bytecodes
by routing through the generic discard-result store path is not a useful
proxy for removing VM work.

## Retained state

The candidate and diagnostic instrumentation were removed completely after
the final deterministic check. This tranche retains only this record, its
machine-readable companion, and the six raw snapshots. It changes no
compiler, runtime, interpreter, bytecode VM, stdlib, language, benchmark,
dependency, frozen workspace, or WASM production code.

Verification passed:

- full `go test ./pkg/interpreter ./cmd/able`;
- performance evidence-ledger and frontier unit tests;
- checked evidence ledger: 23 current closures, zero invalidated;
- checked performance frontier: 132 rows, zero actionable groups;
- JSON parsing and repeated raw-snapshot checksums;
- `git diff --check`; and
- exact source-delta checks for every production file touched by the temporary
  census.

The full affected Go package run took 6m14s in aggregate, peaked at 2.8 GiB,
and used zero swap. Go removed its observed transient RAM-backed
`/tmp/go-build604023587` directory at exit. The exact 472,832 KiB task
workspace and pointer were removed from `/var/tmp` after evidence promotion;
these disposable artifacts are not recoverable.

## Next recommendation

Prototype the exact closed primitive block
`StoreSlotBinaryIntSlotConst[+] -> Jump` as one general fused store/backedge
superinstruction, using K-Nucleotide, Sudoku Masks, and Policy Record Dispatch
as the three material witnesses and TapeLang, N-Body, and Binary Trees as
negative controls.

Why: it is the strongest remaining census result that combines exact static
primitive closure with material reach in three unlike applications. Unlike
the rejected store/discard experiment, it can remove a complete arithmetic,
store, and control-transfer region rather than merely change the internal
store result policy.

What it entails: implement one operator-general or checked-primitive-safe
opcode/lowering rule without application or nominal knowledge; add semantic
and control-flow guards; confirm the emitted shape; and run at least five
order-balanced verifier-backed baseline/candidate pairs on all three material
witnesses before retention. Use the other three applications to ensure the
opcode does not impose a broad dispatch cost when absent or immaterial.

Why it matters: bytecode remains far from the Python/Ruby target. This is the
first evidence-backed opportunity to test whether a statically closed native
region can remove real dispatcher and handler work while staying within the
shared primitive lowering rules and without crossing a compiled/interpreted
boundary. Do not begin WASM work.
