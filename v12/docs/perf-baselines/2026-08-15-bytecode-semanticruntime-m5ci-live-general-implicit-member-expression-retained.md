# M5CI live general implicit-member-expression program image retained

Decision: retain the live general implicit-member lowering. Production
selection does not change: `semantic-bytecode` remains opt-in and legacy
bytecode remains the default.

## What became live

Implicit member reads and assignments now lower directly into the existing
AST-free flow image. Shorthand methods receive a synthetic `self` parameter in
lexical register zero; ordinary functions use their first declared parameter.
Reads reuse `GetMemberValue`, writes reuse the receiver-first `set_member`
operation, and calls reuse frozen nominal member targets. No image version,
opcode, heap layout, AST field, legacy value, or conversion veneer was needed.

Pipe member forms use the already-evaluated left operand as the receiver for
both `|>` and `|>>`. Ordinary call expressions on a pipe RHS now receive the
pipe subject in the semantic argument position across value, host, local,
imported, and member calls. Checked receiver-first/UFCS calls resolve from the
typechecker's concrete receiver type against the existing general frozen
nominal member catalogue. Ambiguous or unproved sites remain dynamic. The rule
does not inspect a container or user-nominal name.

The implementation also corrected one adjacent general placeholder-scope bug:
a placeholder nested inside a pipe RHS belongs to that pipe and is not hoisted
into an enclosing expression. This preserves the specified nested callable
boundary and allows the fixture's output-producing outer call to execute.

All six governing programs execute through the live semantic runtime three
times with exact output, zero ordinary crossings, no retained roots, and zero
objects after collection. Deterministic encoding passes, and flow validation
rejects a member invocation whose receiver operand is missing.

## Admission

The representative set remains 1,669 flow / 1 preflight function. Across all
284 fixture rows, flow functions move from 29,121 to 29,133 and preflight
functions fall from 136 to 124. Reachable rejections fall from 85 to 76 and
unreachable rejections from 51 to 48. Required unresolved-call features fall
from 93 to 88. Exact implicit-member and unresolved pipeline-callable
rejections are now zero.

The current external audit covers all 66 applications. Nineteen image audits
succeed, 47 retain pre-existing audit errors, and no application becomes newly
admitted. No equivalent-language A/B timing is triggered, and this tranche
makes no benchmark performance claim.

## Verification

Manifest and ownership generation, semantic ABI/runtime/program lowering,
driver, typechecker, CLI selection/cache, deterministic and malformed-image
guards, and exact six-program live execution pass. All 284 fixtures pass in 16
bounded tree-walker/bytecode parity batches. The complete canonical stdlib
suite passes in tree-walker mode in 26 seconds and bytecode mode in 15 seconds.

The repository-wide wrapper stops before its Go phase on an inherited
content-address check: the historical compiled static-boundary census records
frontier SHA `96dc…`, while the current closed compiled frontier is `c507…`.
The semantic-runtime M1 record already preserves this mismatch. M5CI does not
alter either compiled artifact, so this tranche does not rewrite or claim to
refresh that historical census.

The semantic runtime retains no production import of the AST, legacy
runtime/interpreter, or compiler. Touched source files remain below 1,000
lines. No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, benchmark-specific, named non-primitive, default-selection, or
WASM change was made.

## Next

Complete M5CF, a production-neutral feasibility tranche for general
`RangeExpression` lowering.

Why: the refreshed corpus selects range expressions as the next qualified
shared rejection owner: six reachable occurrences in six programs spanning
five unrelated fixture families.

What it entails: inventory inclusive/exclusive and ascending/descending range
forms, for-loop and value contexts, inferred bound/step types, evaluation
order, overflow and termination semantics, roots, cleanup, and dynamic
pre-start rejection; then model the smallest AST-free numeric range record
using the existing typed cells and iterator/control-flow machinery. It must
remain production-neutral until repeated parity proves the representation.

Why it matters: range syntax is now the widest evidence-backed static boundary
remaining in this migration. Proving one general numeric representation is the
safe next step toward keeping more bytecode execution on native carriers
without inventing container-specific lowering or crossing into the legacy
interpreter.
