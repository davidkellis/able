# M5PF general placeholder-expression feasibility — authorized

Date: 2026-08-15

Decision: authorize a separate live implementation tranche for general
placeholder expressions. M5PF retains no production execution code, changes
no engine selection, and leaves legacy bytecode as the default.

## Outcome

The post-M5II corpus contains six reachable `PlaceholderExpression`
rejections in six programs across five unlike fixture families. Their source
forms cover pipe callables, ordinary partial calls, captured method receivers,
bare and repeated holes, numbered argument reordering, nested lexical
captures, explicit-lambda scope boundaries, and left-to-right call effects.

M5PF proves one deterministic AST-free representation before live lowering.
The test-only image contains numeric constants, expression instructions,
lexical captures, explicit arities, and callable creation sites. It reuses the
existing shared `Function`, `Environment`, and `BindingCell` layouts;
primitive arguments/results remain immediate semantic cells. There is no AST
pointer, legacy runtime value or environment, Go callback field, `any` field,
named-container rule, or non-primitive nominal discrimination.

The codec round-trips deterministically and validates record identities,
instruction/capture windows, arities, flags, opcodes, parameter/capture/
constant/register operands, required static returns, truncation, and trailing
bytes before execution.

## Semantic proof

The model proves:

- bare `@` addresses parameter one and repeated bare placeholders reuse the
  same already-evaluated argument;
- maximum numbered-hole position determines arity, while `@1`, `@2`, and
  `@3` preserve their specified expression/call positions;
- a pipe supplies its subject as the callable's first argument;
- callable creation does not execute the body, and lexical binding identities
  are resolved once and retained by generation-checked object ID;
- captured receiver and outer-lambda bindings retain their existing shared
  `BindingCell` identities without boxing or conversion;
- invocation evaluates expression/call operands left-to-right, including the
  `first` then `second` effect order in the partial-application witness;
- explicit nested lambdas delimit placeholder scope while returning the inner
  placeholder callable;
- callable/environment/binding references are visible through enumerated
  roots and collect to zero after roots close;
- an unresolved dynamic site rejects before capture resolution or allocation;
- ordinary model execution performs zero compiled/interpreted crossings.

The eight static model sites produce the governing results `17`, `15`, `36`,
`879`, `7`, `907`, `12`, and `123`. One dynamic site is deliberately
non-executable. The representation is general expression/callable data and
contains no fixture name or named nominal/container branch.

## Governing evidence

The model, deterministic codec, exact corpus/source inventory, identity,
ordering, root, cleanup, and dynamic-preflight proofs passed three times.
Tree-walker/legacy-bytecode parity also passed three times for:

- `02_lexical_comments_identifiers`;
- `06_01_compiler_pipe`;
- `06_01_compiler_placeholder_lambda`;
- `07_05_partial_application`;
- `07_06_shorthand_member_placeholder_lambdas`;
- `07_08_bytecode_placeholder_lambda`.

The inherited M5II corpus remains unchanged: 284 inventoried fixtures, 29,116
flow functions, 141 preflight functions, 87 reachable rejections, and 54
unreachable rejections. The semantic ABI/runtime and driver suites,
typechecker, bounded stdlib/CLI guards, and complete fixture parity suite in
16 memory-bounded batches pass. Every individual test remains below one
minute.

## Production decision

M5PF authorizes representation only. It adds no live image section or opcode,
lowering branch, executor behavior, cache identity change, compiler rule,
stdlib change, language change, dependency, named-container/non-primitive
special case, benchmark-specific path, or WASM work. Production admission is
unchanged, so no benchmark became newly executable; no A/B comparison is
required and no performance claim is made.

## Required next lane

Complete M5PI: implement general placeholder-expression callable records and
execution in the versioned semantic program image.

Why: feasibility proves that the current widest repeated boundary can use the
existing callable and shared-binding ABI with native primitive carriers, but
live flow lowering still rejects all six governing functions.

What it entails: version and validate the image/codec; freeze placeholder
callable sites with explicit arity, instructions, and capture binding IDs;
lower the smallest callable-expected expression while respecting nested
lambda/iterator/spawn boundaries; execute calls and pipes through the shared
semantic executor; reject unresolved sites before start; then renew exact
corpus admission, repeated live execution, full parity/stdlib gates, and any
newly admitted verifier-backed benchmark comparisons.

Why it matters: only the live tranche removes these six compiler/interpreter
boundaries. Keeping it separate prevents AST retention, hidden boxing,
duplicate closure ownership, ambiguous placeholder scope, or fixture-specific
partial-application rewrites from entering production.

The machine-readable record is
`2026-08-15-bytecode-semanticruntime-m5pf-general-placeholder-expression-feasibility-authorized.json`.
