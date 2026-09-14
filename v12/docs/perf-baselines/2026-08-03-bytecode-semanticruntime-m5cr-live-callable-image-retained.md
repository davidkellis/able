# Semantic-runtime M5CR live callable/closure image retained

Date: 2026-08-03

Decision: **`retain-live-callable-closure-program-image`**.

M5CR implements the M5CP callable ABI in the frozen semantic program image.
Higher-order Able code in the governing lambda, mutex, and canonical
concurrency programs now stays inside one semantic owner with zero ordinary
crossings. Production selection remains opt-in and pre-start; legacy bytecode
remains the default engine.

The machine-readable authority is
`2026-08-03-bytecode-semanticruntime-m5cr-live-callable-image-retained.json`.

## Retained implementation

The semantic ABI, program image, and cache identity advance to version 4.
Seven general operations extend the 39-operation image to 46 operations:

- `MakeClosure`, `LoadCapture`, `StoreCapture`, and `InvokeValue`;
- `IteratorNext`, used by ordinary lowered `for` control;
- `InvokeEnsure`, which always runs cleanup while preserving an error; and
- `InvokeRescue`, which invokes a handler with the raised semantic value.

Each callable record contains ordered capture-name symbol IDs, an encoded
nested semantic image, and its SHA-256 identity. Nested code is decoded before
execution and is deterministic under decode/encode round trips.

Callable values are semantic `Function` cells whose `Environment` references
shared `BindingCell` objects. A captured assignment mutates the same cell
observed by the active frame and every closure, including returned closures.
No AST callback, Go closure, `runtime.Value`, legacy Environment, or conversion
veneer participates in ordinary invocation.

General lowering added lambda/function types, lexical free-variable capture,
call-by-value, `for`, `ensure`, and `rescue`. General kernel-boundary channel
and mutex effects cover try-send/receive, close/status, lock/unlock, and
channel iteration. Imported/re-exported function resolution uses checked
package exports and the shared call pipeline. No stdlib-container or other
non-primitive nominal special case was added.

## Governing execution

Three repeated semantic executions produced exact expected output:

1. `07_02_lambdas_closures_capture`: `closure 5`, `factory 12`,
   `verbose 12`, `apply 22`;
2. `12_05_mutex_lock_unlock`: `with_lock result 99`, `shared 3`,
   `unlock unlock error`; and
3. `06_12_19_stdlib_concurrency_channel_mutex_queue`: all eleven expected
   Channel, Mutex, and queue lines.

The CLI trace confirms all three select the semantic image before program
evaluation. `06_01_compiler_lambda_closure` additionally proves mutation
after closure construction, and `07_14_local_lambda_monomorphic_constraint`
proves a monomorphic callback.

Every semantic run recorded zero ordinary crossings, zero live host objects,
and zero enumerated roots at return. A final collection left zero live
objects.

## Coverage result

The refreshed 12-program representative census is:

| Measure | M5I | M5CR |
| --- | ---: | ---: |
| loaded/typechecked/frozen | 12 | 12 |
| preflight admitted | 3 | 6 |
| all functions flow-lowered | 3 | 5 |
| flow functions | 1,588 | 1,658 |
| preflight-only functions | 81 | 11 |

The six remaining rejected programs cover Array mutation/match, combined
error/match/range control, generator literals, cross-package interface
dispatch, dynamic imports, and Future fairness/cancellation. M5CR does not
infer that one of those surfaces is the next shared owner.

## Verification

- All semantic ABI and semantic runtime packages pass below one minute.
- Callable execution/cleanup, deterministic encoding, execution-closure
  admission, and CLI selection pass three repeated runs.
- The complete tree-walker/bytecode parity corpus passes in 16 bounded
  batches, each 2.046–4.183 seconds in the final handoff run.
- Broad Channel/Mutex, LinkedList/Iterable, Result, and Error stdlib guards
  pass.
- The three governing parity fixtures pass three repeated runs.
- Manifest, ownership, whole-program identity, and representative-census
  generation checks pass.

The intentionally changed ABI invalidated and refreshed the generated M2R
whole-program identities and M5P admission census. Large scratch remained
disk-backed under `/var/tmp` and was removed after use.

No compiler, canonical stdlib, legacy interpreter/runtime, dependency,
language-spec, compiled-carrier, named-container/non-primitive-nominal,
benchmark-specific, or WASM change was required.

## Next recommendation

Complete M5RR, a bounded rejection census over the six remaining
representative programs.

Why next: M5CR removed the callable boundary and doubled executable-image
coverage, but the remaining six programs expose several different surfaces.
The current aggregate preflight marker does not retain the exact failed
flow-lowering reason, so it cannot yet prove that one general implementation
owner repeats in three unlike programs.

What it entails: retain deterministic per-function flow rejection reasons,
classify the 11 preflight-only functions and unresolved dynamic-import
features, and rank exact shared owners across the six applications. Advance
only an owner present in at least three unlike programs; otherwise retain no
runtime code and document separate gaps.

Why it is important: the mission is one lowering and one semantic owner, not
fixture-by-fixture admission. An exact rejection census prevents a generator,
interface, match, Future, or dynamic-import feature from being generalized
without evidence and identifies the next boundary removal with the broadest
semantic reach.
