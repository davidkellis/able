# M5CF general implicit-member-expression feasibility — authorized

Date: 2026-08-15

Decision: authorize a separate live implementation tranche for general
`ImplicitMemberExpression` lowering. M5CF retains no production execution
code, changes no engine selection, and leaves legacy bytecode as the default.

## Outcome

The exact post-M5PI corpus contains nine reachable implicit-member rejection
rows in six programs across five unlike fixture families. The witnesses cover
field reads, field assignment, method `self`, a standalone function's first
parameter, method calls with ordinary/partial/trailing-lambda arguments, pipe
subject method shorthand, and a method adjacent to iterator execution.

M5CF proves one deterministic AST-free representation before live lowering.
Numeric member records identify fields or frozen method targets. Numeric
function and instruction records perform ordinary member reads, writes, calls,
arithmetic, and returns. Numeric sites select either the enclosing function's
first parameter or the already-evaluated pipe subject as the receiver source.
Both sources converge on a shared `BindingCell` and the same nominal member
table.

The model reuses the existing `StructDefinition`, `StructInstance`,
`BindingCell`, `Function`, and `Environment` layouts. Primitive values remain
immediate semantic cells. Its records contain no AST pointer, legacy runtime
value/environment, Go callback, `any`, container name, or user-nominal name
branch. Three unrelated nominal shapes are distinguished only by numeric
definition and member identities.

## Semantic proof

The model proves:

- method bodies and standalone functions resolve `#member` from parameter
  zero's existing lexical binding;
- `subject |> #method` evaluates the subject once and dispatches its frozen
  numeric method through the same nominal member machinery;
- reads and writes share one field record, and the `#value = #value + 1`
  witness preserves read/add/store/read order and assignment result;
- receiver identity is unchanged by mutation, while a nested callable
  captures the same receiver `BindingCell` and observes the updated field;
- ordinary, partial, unary-callback, binary-callback, and iterator-adjacent
  contexts all retain their expected results without a named-type rule;
- invocation registers, receiver bindings, nested environments, and captures
  are visible to root enumeration and collect to zero after roots close;
- an unresolved dynamic site rejects before receiver evaluation or allocation;
- ordinary model execution performs zero compiled/interpreted crossings.

The nine qualified static sites produce `3`, `5`, `10`, `12`, `7`, `4`, `8`,
`3`, and `7`. One additional dynamic site is deliberately non-executable. The
codec validates identities, member kinds and targets, receiver sources,
function/instruction windows, parameter/register operands, flags, required
returns, truncation, and trailing bytes before execution.

## Governing evidence

The model, defensive codec, exact corpus/source inventory, single-evaluation,
assignment/capture identity, roots, cleanup, and dynamic-preflight proofs pass
three repeated runs. Tree-walker/legacy-bytecode parity also passes three times
for:

- `06_01_compiler_method_call`;
- `06_01_compiler_pipe`;
- `07_04_trailing_lambda_method_syntax`;
- `07_05_partial_application`;
- `07_06_shorthand_member_placeholder_lambdas`;
- `07_07_bytecode_implicit_iterator`.

The inherited M5PI corpus remains unchanged: 284 inventoried fixtures, 29,121
flow functions, 136 preflight functions, 85 reachable rejections, and 51
unreachable rejections. Semantic ABI/runtime and driver suites, typechecker,
bounded stdlib/CLI guards, and all 284 fixture rows in 16 memory-bounded
batches pass. Every individual test remains below one minute.

## Production decision

M5CF authorizes representation only. It adds no live image section, opcode,
lowering branch, executor behavior, cache identity change, compiler rule,
stdlib change, language change, dependency, named-container/non-primitive
special case, benchmark path, or WASM work. Production admission is unchanged,
so no benchmark becomes newly executable; no A/B comparison is required and
no performance claim is made.

## Required next lane

Complete M5CI: implement the authorized general implicit-member rule in the
versioned semantic program image.

Why: feasibility proves that every current qualified site is only a receiver
binding plus ordinary nominal member work, but production flow lowering still
rejects all nine functions and keeps those programs at the boundary.

What it entails: version and validate the image/codec as needed; lower
function-first-parameter and pipe-subject receiver sources into existing
lexical slots; reuse the general nominal member read/write and frozen method
targets; preserve assignment order, captures, identity, roots, and dynamic
pre-start rejection; then renew exact corpus admission, repeated live
execution, full parity/stdlib gates, and any newly admitted verifier-backed
benchmark comparisons.

Why it matters: the live tranche removes these repeated static boundaries
without boxing, AST retention, interpreter callbacks, or named-type shortcuts,
moving bytecode execution closer to the same native-carrier, single-owner
architecture already achieved by compiled Able.

The machine-readable record is
`2026-08-15-bytecode-semanticruntime-m5cf-general-implicit-member-expression-feasibility-authorized.json`.
