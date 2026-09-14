# M5AF general array-pattern assignment feasibility authorized

Decision: authorize a live general array-pattern assignment program-image
implementation. M5AF itself is production-neutral: it changes no image,
lowerer, executor, engine selection, or application path.

## Exact boundary

The post-M5WI census selects five reachable rejected functions in five
programs across three fixture families. Their sources contain seven array-
pattern assignment sites: six declarations and one reassignment, four exact-
arity targets and three rest targets. The inventory includes nested nominal
field patterns, a wildcard pattern, two mismatch paths, an adjacent typed
binding context, and two call-valued RHS sites that expose evaluation order.

The distinction between five rejection rows and seven source sites matters:
preflight reports only the first unsupported assignment target in a function,
while a live implementation must lower every statically reachable target.

## Feasible representation

The test-only `AAP1` image reuses the production semantic ABI's compositional
`PatternRecord`, `PatternEdge`, and `PatternBindingRecord` representation. It
contains four types, 30 patterns, 20 edges, 19 bindings, 33 modeled values,
25 value-child edges, eight frozen RHS expressions, eight static sites, and
one unresolved dynamic site. Its deterministic encoding is 3,236 bytes.

Every model field is numeric; there is no AST, legacy runtime value, Go
callback, `any`, named-container discriminator, or non-primitive nominal fast
path. The codec rejects duplicate or unknown records, malformed pattern
shapes, cycles, foreign binding windows, invalid operators, unresolved static
expressions, dynamic sites retaining static pattern data, truncated bytes,
and trailing bytes.

Execution evaluates each RHS exactly once and in source order, roots the
result, recursively stages identifier/rest bindings through the shared
pattern graph, and commits only after the complete pattern succeeds. The
model covers exact and rest arity, nested nominal fields, wildcard and typed
children, declaration and reassignment, and new rest-Array construction.
Across eight static sites it records eight ordered RHS executions, 27 pattern
visits, 13 committed writes, three semantic Error results, zero failed writes,
and zero ordinary interpreter crossings. Roots and binding/environment/
function reachability are enumerated, and cleanup collects the modeled graph.
The dynamic site rejects before RHS evaluation or heap mutation.

This is a language-level array-pattern rule, not permission to discriminate
on a stdlib or user-defined container name. The live route must compose the
already-general pattern encoding and preserve the native static Array carrier.

## Gates

Model, codec, exact source/corpus inventory, malformed-record, transactional
failure, dynamic pre-start rejection, roots, cleanup, and zero-crossing tests
pass three times. All five governing programs preserve tree-walker/legacy-
bytecode parity three times. All 284 fixtures pass in 16 bounded parity
batches. Semantic ABI/runtime and driver packages pass.

M5WI's complete-corpus and benchmark-admission reports regenerate identically.
Admission therefore remains 29,170 flow / 87 preflight functions with 60
reachable and 27 unreachable rejections. The external 66-application set is
unchanged, so no A/B timing or performance claim is triggered.

The repository-wide wrapper retains the previously recorded historical
compiled-census/current-frontier content-hash mismatch. This feasibility
tranche does not modify that closed compiled evidence.

No compiler, canonical stdlib, production semantic runtime, legacy
interpreter/runtime, language, dependency, named non-primitive, benchmark-
specific, default-selection, or WASM change was made.

## Next

Complete M5AI: implement the authorized general array-pattern assignment rule
in the live semantic program image.

Why: M5AF proves that all seven current source sites can use one deterministic
numeric rule with transactional semantics, but their five governing functions
still preflight in production.

What it entails: add numeric assignment-site records that reference the
existing shared pattern/binding graph; lower the RHS before its target;
validate exact/rest arity and declaration-versus-reassignment binding windows;
stage every nested binding before committing; preserve Error results, roots,
cleanup, native primitive/Array carriers, and dynamic pre-start selection;
then renew repeated governing execution, full parity/stdlib, corpus admission,
and any newly admitted external benchmark A/B gate. No named container or
non-primitive nominal branch is allowed.

Why it matters: live implementation removes the next largest repeated static
boundary while keeping destructuring inside the single-owner Go semantic
runtime. That directly advances the bytecode performance mission by avoiding
interpreter callbacks and boxing without weakening Able assignment semantics.
