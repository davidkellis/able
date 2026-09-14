# Semantic-runtime M5CP callable/closure ABI feasibility authorized

Date: 2026-08-03

Decision:
**`authorize-live-callable-closure-image-implementation`**.

The production-neutral model clears the callable/closure semantic-ABI gate.
It authorizes a separate live program-image implementation tranche, but it
does not retain a production route, change engine selection, or begin
tree-walker migration.

The machine-readable authority is
`2026-08-03-bytecode-semanticruntime-m5cp-callable-closure-abi-authorized.json`.

## Starting gap

The retained image already has `OpInvoke` for resolved named/member/builtin
targets and encoded nested code for `spawn`. It does not have ordinary
call-by-value invocation or an ordinary closure-environment record.
`LambdaExpression` therefore fails flow coverage, and calls whose callee is
not statically named become the unsupported `<dynamic-call>` feature.

The spawn representation cannot be reused as the ordinary closure ABI:
it synthesizes parameters and copies current captured values. Able closures
capture lexical bindings, and multiple closures must observe the same mutable
binding cell.

## Production-neutral ABI proof

The retained test-only model defines:

- immutable function and signature IDs, including monomorphized type-argument
  IDs;
- numeric, AST-free instruction records;
- `MakeClosure` from a function ID plus selected lexical binding cells;
- `InvokeValue` from a semantic callable cell plus semantic arguments;
- `LoadCapture` and `StoreCapture` through shared `BindingCell` identities;
- a semantic Function cell whose immutable declaration field is the function
  ID and whose Environment owns the captured binding references; and
- enumerated frame roots containing the active closure and registers. The
  heap tracer reaches Environment and BindingCell objects through that graph.

The model has six functions and 22 instructions. Its binary encoding
round-trips deterministically. Reflection guards reject model record fields
other than fixed-width IDs/opcodes and slices of those records. No AST
pointer, `runtime.Value`, legacy Environment, Go function, `any`, or adapter
is admitted.

Three repeated model runs each execute one `MakeClosure` and 21
`InvokeValue` instructions with zero ordinary crossings.

## Semantic cases

- A returned closure factory captures `amount` and produces the expected
  result `5`.
- Two closures share one mutable counter BindingCell and observe the sequence
  `1`, `2`.
- A monomorphized generic callback record retains its type argument ID and
  invokes the supplied closure by value.
- A recursive closure captures its own binding. The cycle
  `BindingCell -> Function -> Environment -> BindingCell` counts down from
  eight to zero without AST or Go closure identity.
- A raised captured value unwinds every invocation frame. The enumerated root
  count is unchanged before and after the error.
- Closing the external roots after every scenario leaves zero live heap
  objects and zero enumerated roots.

## Three-unlike-fixture gate

The governing programs are:

1. `07_02_lambdas_closures_capture`, covering captured lambdas, returned
   closure factories, and `apply_twice`;
2. `12_05_mutex_lock_unlock`, covering a generic `fn() -> T` helper, shared
   mutable capture, `ensure`, and rescued errors; and
3. `06_12_19_stdlib_concurrency_channel_mutex_queue`, covering the imported
   canonical generic `with_lock` helper inside the Channel/Mutex/queue stdlib
   graph.

Tree-walker/bytecode parity passed for all three in three repeated runs.
The model cases cover the callable ownership requirements these programs
share; production semantic-image execution remains intentionally unchanged.

## Verification and scope

- The callable model passed three repeated runs.
- The three unlike fixture parity gate passed three repeated runs.
- The model uses the retained Function, Environment, and BindingCell layouts
  and the retained root registry; no new runtime ownership domain was added.
- Work stayed serialized with `GOMAXPROCS=2` and `GOMEMLIMIT=2GiB`.
- No compiler, stdlib, production runtime/interpreter, dependency, language
  spec, named-container/non-primitive-nominal, benchmark, or WASM behavior
  changed.

## Next recommendation

Complete M5CR: implement the authorized callable/closure ABI in the frozen
program image, flow lowerer, validator, codec, and semantic executor.

Why next: M5CP proves the representation and ownership rules, but nine of the
twelve representative programs still cannot execute from the semantic image.
The repeated callable gap blocks three of them directly.

What it entails: add versioned image records/opcodes for closure creation,
capture access, and call-by-value; assign deterministic nested function IDs;
lower lexical captures to shared BindingCells; validate signatures, arity,
capture indexes, and root completeness; then execute the three governing
fixtures entirely from semantic images with exact output and zero ordinary
crossings. Production selection must remain unchanged until the full
representative and parity gates pass.

Why it is important: this is the live step that lets higher-order Able code
remain on one semantic owner. It removes the need for AST/Go closures or
boxing at callable boundaries and is the next direct path from 3/12 toward
complete executable-image coverage.
