# M5PI live general placeholder-expression program image retained

Decision: retain the version-9 live placeholder-expression lowering.
Production selection does not change: `semantic-bytecode` remains opt-in and
legacy bytecode remains the default.

## What became live

Placeholder expressions now lower to ordinary AST-free callable images. The
callable function's existing `ParameterCount` freezes placeholder arity, its
ordinary flow instructions encode the body, and its existing capture list
points at shared `BindingCell` identities in an `Environment`. A new callable
flag identifies placeholder-created callables for validation and audit. The
executor reuses `MakeClosure`, `InvokeValue`, `LoadCapture`, and
`StoreCapture`; no new opcode or heap layout was needed.

The general analyzer preserves bare and repeated holes, numbered placement,
partial application, placeholder pipeline RHS values, nested lexical
captures, and left-to-right call arguments. Explicit lambdas, iterators,
spawns, and awaits establish the same scope boundaries as the language
implementations, so a placeholder in an inner scope cannot wrap its parent
expression. Calls remain part of their enclosing placeholder expression,
preserving the specified shared argument frame and evaluation order.

Calls through successfully checked lexical bindings are now catalogued as
`InvokeValue` calls rather than unresolved named dynamic calls. This also
covers a callable returned from another callable, which is required by the
nested-adder witnesses. The rule is lexical and general; it does not inspect a
container or user-nominal name.

Five programs freeze 14 placeholder callable records. Two programs execute
the complete live semantic route three times with exact output, zero ordinary
crossings, no retained roots, and zero objects after collection. All six
governing programs across five families retain tree-walker/legacy-bytecode
parity for three repeated runs. The other four programs retain independent
index or implicit-member blockers.

The program codec is deterministic and validation rejects a placeholder flag
on a zero-parameter callable. Frozen nested callable images now contribute
their concrete nominal method edges to whole-program reachability. That
ensures an adjacent preflight-only method rejects before instance allocation
instead of failing after partial execution.

## Admission

The representative set stays at 1,669 flow / 1 preflight function. Across the
complete fixture corpus, flow functions move from 29,116 to 29,121 and
preflight functions fall from 141 to 136. Reachable rejections move from 87
to 85 and unreachable rejections from 54 to 51. Exact placeholder-expression
rejections are now zero.

The five newly lowered functions account for the flow/preflight movement.
The smaller net reachable reduction is intentional: the frozen-callable
reachability correction moves three adjacent implicit-member method bodies
from unreachable to reachable. Required unresolved-call features fall from
123 to 93 because checked lexical callable invocations no longer masquerade
as unresolved named calls.

The current external audit covers all 66 applications. None of their sources
contains placeholder syntax, and the admitted application set is identical
to M5II: 19 image audits succeed, 47 retain pre-existing audit errors, and no
application becomes newly executable. No equivalent-language A/B timing is
required, and this tranche makes no benchmark performance claim.

## Verification

Manifest and ownership generation, semantic ABI/runtime/program lowering,
driver, typechecker, stdlib, CLI selection, deterministic and malformed-image
guards, repeated semantic execution, repeated six-program parity, and all 284
fixtures in 16 bounded batches pass. The semantic runtime has no production
import of the AST, legacy runtime/interpreter, or compiler. The program merge
helpers were split so every touched source file remains below 1,000 lines.

No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, benchmark-specific, named non-primitive, default-selection, or
WASM change was made.

## Next

Complete M5CF, a production-neutral feasibility tranche for general
`ImplicitMemberExpression` lowering.

Why: after M5PI's exact nested-call reachability correction, implicit member
access is the next qualified reachable owner: nine occurrences in six
programs across five unrelated fixture families. It is also the adjacent
blocker preventing three placeholder-heavy programs from entering the live
semantic runtime.

What it entails: inventory read, write, method-self, standalone function, and
iterator contexts; define an AST-free receiver-binding model using ordinary
lexical slots and shared nominal member resolution; prove assignment identity,
single evaluation, method dispatch, nested callable capture, roots, cleanup,
pre-start rejection, and zero ordinary crossings without adding a nominal-name
special case.

Why it matters: implicit member syntax is currently forcing otherwise static
nominal code across the semantic-runtime boundary. A general feasibility gate
must show that it is only lexical receiver lowering—not a type-specific
compiler shortcut—before live implementation is authorized.
