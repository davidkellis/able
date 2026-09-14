# M5IF general iterator-literal feasibility — authorized

Date: 2026-08-14

Decision: authorize a separate live implementation tranche for general
iterator literals. This tranche retains no production execution code, changes
no engine selection, and leaves legacy bytecode as the default.

## Outcome

The post-M5UI corpus contains seven reachable `IteratorLiteral` rejections in
seven programs across six unlike fixture families. They cover direct and
implicit literals, lazy resumption, repeated exhaustion, nested loop control,
stdlib range iteration, captured nominal state, and re-entrancy.

M5IF proves one deterministic AST-free representation before changing live
lowering. The test-only program image uses numeric type, constant, instruction,
capture, cleanup, generator, and creation-site records. A continuation is the
existing shared `IteratorState`; the iterator, binding cells, primitive cells,
and static Array cells all retain their existing semantic layouts and owners.
There is no AST pointer, legacy runtime value or environment, Go callback,
goroutine field, `any`, named-container rule, or user-nominal dispatch rule.

The codec round-trips deterministically. Validation rejects malformed record
ranges, local/capture/constant operands, cross-generator branch targets,
invalid cleanup captures, unknown opcodes, duplicate identities, unresolved
static sites, dynamic sites with generators, truncation, and trailing bytes
before an executor can allocate state.

## Semantic proof

The model proves:

- creation is lazy and does not execute the body;
- `next` resumes at an explicit numeric program counter, `yield` suspends and
  returns a native cell, and `stop`, `return`, or body end terminate;
- completed iterators return `IteratorEnd` repeatedly;
- while/loop branches, `continue`, `break`, and a post-loop yield preserve the
  correct continuation;
- a captured static Array retains exactly the same semantic cell and
  generation-checked object identity;
- same-iterator re-entry while running is rejected;
- normal stop, explicit close, re-entrancy failure, and raised errors execute
  cleanup once, while close is idempotent and raised errors remain sticky;
- iterator state, captured cells, and binding references are visible through
  enumerated roots and collect to zero after roots close;
- an unresolved dynamic site rejects before capture evaluation or allocation;
- ordinary execution performs zero compiled/interpreted crossings.

The model deliberately represents continuations as data. It does not use the
legacy goroutine/channel generator driver or retain a host-language closure,
so live implementation can remain inside the single semantic runtime.

## Governing evidence

The model, codec, exact corpus inventory, identity, root, cleanup,
re-entrancy, error, and dynamic-preflight proofs passed three times. The exact
seven reachable corpus rows and their current source constructs are pinned by
the inventory test. Tree-walker/legacy-bytecode parity also passed three times
for:

- `06_01_compiler_iterator_literal`;
- `06_07_generator_yield_iterator_end`;
- `06_07_iterator_pipeline`;
- `06_12_18_stdlib_collections_array_range`;
- `07_07_bytecode_implicit_iterator`;
- `07_09_bytecode_iterator_yield`;
- `07_10_iterator_reentrancy`.

The inherited M5UI corpus remains unchanged: 284 inventoried fixtures, 29,065
flow functions, 192 preflight functions, 100 reachable rejections, and 92
unreachable rejections. The semantic ABI/runtime, loader, typechecker,
bounded stdlib/CLI gates, and complete fixture parity suite in 16
memory-bounded batches pass. Every individual test remains below one minute.

## Production decision

M5IF authorizes representation only. It adds no live opcode, image record,
lowering branch, executor behavior, cache identity change, compiler rule,
stdlib change, language change, named-container/non-primitive-nominal rule,
benchmark-specific path, or WASM work. Since production admission is
unchanged, no benchmark became newly executable; no A/B comparison is
required and no performance claim is made.

## Required next lane

Complete M5II: implement the authorized general iterator-literal records and
state machine in the versioned semantic program image.

Why: feasibility shows that the widest current repeated boundary can preserve
native carriers and shared nominal identity without calling the interpreter,
while live flow lowering still rejects all seven reachable iterator literals.

What it entails: version and validate the image and codec; freeze generator
instructions, captures, cleanup regions, and creation sites; lower resumable
control flow to numeric continuations; execute `next` and `close` with the
existing `Iterator`/`IteratorState` layouts; reject unresolved sites before
start; then renew exact admission, semantic execution, full parity/stdlib
gates, and any newly admitted verifier-backed benchmark comparisons.

Why it matters: only the live implementation removes these seven preflight
boundaries. Keeping it separate from feasibility prevents a hidden callback,
goroutine-owned continuation, AST retention, boxing veneer, or unsafe
validator relaxation from entering production.

The machine-readable record is
`2026-08-14-bytecode-semanticruntime-m5if-general-iterator-literal-feasibility-authorized.json`.
