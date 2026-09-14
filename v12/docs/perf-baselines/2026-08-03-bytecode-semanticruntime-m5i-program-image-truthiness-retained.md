# Semantic-runtime M5I general program-image truthiness coverage retained

Date: 2026-08-03

Decision:
**`retain-general-image-coverage-continue-before-live-m5`**.

M5I retains general AST-free program-image coverage, but it does not authorize
production tree-walker migration. All 12 representative programs now
typecheck and freeze, while only 3 pass semantic preflight. Production
selection remains unchanged.

The machine-readable authority is
`2026-08-03-bytecode-semanticruntime-m5i-program-image-truthiness-retained.json`.

## What was retained

- Definition-only modules freeze without a synthetic function. The focused
  interface/struct image has zero functions, three definitions, deterministic
  encoding/round trip, and successful preflight.
- Branches and unary `!`/`not` use Able truthiness for every semantic value.
  `nil` and semantic Error implementations are falsy; booleans retain their
  payload; zero, void, and other ordinary values are truthy.
- `&&` and `||` short-circuit and return the selected operand through ordinary
  image control flow.
- `elsif` lowers recursively to branches and merge blocks, with no AST
  callback.
- Nullable and union moves use directional assignability. A nullable target
  accepts `nil` or its inner type, and a union target accepts a declared
  member; the reverse narrowing remains invalid.
- Non-generic type aliases normalize through the general alias table.
  Reassigned unannotated locals use dynamic register metadata when standalone
  flow lowering lacks the whole-program widening fact; precise one-write
  locals remain typed so structured-effect receiver classification is
  preserved.
- The mutex fixture's `LocalMutex.handle` is now `i64`, matching the canonical
  kernel `MutexHandle = i64` definition. No typecheck bypass was added.

No runtime Value, interpreter callback, Go-binding adapter, named container,
or non-primitive nominal special case participates.

## Three-unlike-program gate

The retained semantic executor ran each program three times with exact output
and zero ordinary crossings:

1. `04_06_02_nullable_truthiness`: nullable and aliased-union truthiness,
   3/3 functions flow-lowered;
2. `06_11_truthiness_boolean_context`: unary truthiness, value-returning
   short circuit, Error falsiness, and inferred widening, 1/1 function
   flow-lowered; and
3. `08_01_if_truthiness_value`: zero/void/Error truthiness and `elsif`
   selection, 1/1 function flow-lowered.

Their expected output remains covered by the complete tree-walker/bytecode
fixture parity gate. The semantic verifier checks the same exact lines and
asserts `OrdinaryCrossings == 0`.

## Representative admission

Relative to the M5P starting point:

| Measure | M5P baseline | M5I retained |
|---|---:|---:|
| Typechecked without errors | 11/12 | 12/12 |
| Images frozen | 10/12 | 12/12 |
| All functions flow-lowered | 0/12 | 0/12 |
| Semantic preflight admitted | 2/12 | 3/12 |
| Flow-lowered functions | 1,303 | 1,588 |
| Preflight-only functions | 100 | 81 |

The total function count grows from 1,403 to 1,669 because M5I admits the
previously excluded definition-only interface graph and the canonically
corrected mutex graph, so the function columns are not a closed-cohort
percentage delta. The decisive breadth measures are that every image now
freezes and one additional representative program executes.

The M5P checked report was refreshed after this intentional coverage change.
Its ownership decision remains a live-migration no-go because 9/12 programs
still fail semantic preflight.

## Verification

- Definition-only deterministic lowering and directional assignability
  guards pass.
- The three-program semantic truthiness verifier passes three repeated runs.
- The canonical mutex fixture typechecks and passes tree-walker/bytecode
  parity.
- The retained governing flow images, including Future structured effects,
  preserve their exact feature census.
- The M2R whole-program closure record was deterministically refreshed after
  the intentional flow-code identity change; source closure, reachability,
  required features, and admission remain unchanged.
- All 284 fixture parity rows pass in 16 bounded batches.
- The broad channel/mutex, LinkedList, Result, and imported-error stdlib gate
  passes.
- The consolidated M0-M5I evidence chain passes with every individual test
  below one minute.

Work remained serialized with `GOMAXPROCS=2` and `GOMEMLIMIT=2GiB`; no
busy-CPU preflight was used.

No stdlib, compiler, production tree-walker, legacy interpreter/runtime,
language-spec, dependency, compiled-carrier, named-container,
benchmark-specific, or WASM change was required.

## Next recommendation

Complete M5CP, a production-neutral callable/closure semantic-ABI feasibility
tranche.

Why next: callable invocation is the largest repeated remaining general gap.
It appears in the lambda/capture fixture, the mutex helper fixture, and the
canonical concurrency stdlib fixture. The current image has spawn-only
closure code but no ordinary call-by-value instruction or closure-environment
record.

What it entails: model immutable function IDs plus captured semantic cells,
define AST-free make-closure and invoke-value records/opcodes, enumerate
closure environment roots, and prove recursion, mutable capture, generic
callback, error unwind, and cleanup behavior across at least three unlike
fixtures. Keep the work production-neutral until the ABI and ownership gates
pass.

Why it is important: callbacks and higher-order helpers cannot share one
semantic owner while callable values remain unresolved or depend on Go/AST
closures. Closing this boundary is the next prerequisite for lowering Able
once, avoiding boxing, and increasing the 3/12 executable-image result.
