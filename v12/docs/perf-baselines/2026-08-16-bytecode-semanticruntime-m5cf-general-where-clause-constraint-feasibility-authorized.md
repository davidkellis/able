# M5CF general where-clause feasibility authorized

Decision: authorize a live general `WhereClauseConstraint` program-image
implementation. M5CF itself is production-neutral: it changes no image,
lowerer, executor, engine selection, or application path.

## Exact boundary

The post-M5RI census selects 12 reachable rejected functions in five programs
across four fixture families. Their sources contain 18 where-clause subjects
and 27 interface-obligation edges over `Clone`, `Describable`, `Display`,
`Eq`, and `Hash`. The rejected functions comprise two ordinary generic
functions, nine imported canonical-stdlib functions, and one verbose generic
anonymous function. Six have multiple type parameters and five attach more
obligations than parameters.

The distinction between 12 functions, 18 subjects, and 27 obligations matters:
the live rule must freeze every checked obligation even though preflight
reports only the first unsupported node for a function.

## Feasible representation

The test-only `AWC1` image contains five interfaces and methods, 12 functions,
18 type parameters, 27 constraints, 15 implementations and method targets,
28 representative static instantiations, and one unresolved dynamic site.
The static sites carry 40 exact type substitutions and 58 implementation
witnesses. They cover local nominal implementations, imported interface paths,
native primitive subjects, one and two type parameters, one to four
obligations per function, recursive stdlib helper calls, and a nested verbose
lambda.

Every encoded record field is numeric. A static site is valid only when it has
exactly one concrete substitution for each function type parameter and exactly
one witness for each constraint. Each witness must select the unique
interface/concrete-type implementation and its exact nonzero method target.
Function, parameter, constraint, implementation, and site windows must be
disjoint and complete. The deterministic codec rejects malformed or ambiguous
records, foreign parameters, missing targets, incorrect witnesses, unknown
flags, truncated bytes, and trailing bytes.

Execution consumes the already-frozen implementation-method targets. It never
evaluates a `WhereClauseConstraint` node and does not allocate, retain roots,
or cross an ordinary interpreter boundary. Across the 28 static sites the
model performs 58 witness dispatches, zero constraint-AST evaluations, zero
ordinary crossings, and no heap-state change. A dynamic site that lacks frozen
substitutions or witnesses rejects before dispatch or heap mutation.

This is not authorization to accept where-clause syntax as an executable
no-op. The live implementation must extend ordinary function/lambda generic
metadata, freeze typechecker-proven substitutions and implementation targets,
and then remove the source constraint nodes from execution. It may not add a
`PersistentMap`, `HashSet`, or other named non-primitive nominal rule.

## Gates

Model, codec, exact source/corpus inventory, malformed-record, dynamic
pre-start rejection, roots, cleanup, and zero-crossing tests pass three times.
All five governing programs preserve tree-walker/legacy-bytecode parity three
times. All 284 fixtures pass in 16 bounded parity batches. Semantic
ABI/runtime, driver, typechecker, CLI selection, and complete canonical stdlib
suites pass; stdlib took 15 seconds in tree-walker mode and 14 seconds in
bytecode mode.

M5RI's complete-corpus report regenerates identically. Admission therefore
remains 29,139 flow / 118 preflight functions with 70 reachable and 48
unreachable rejections. The external 66-application set is unchanged, so no
A/B timing or performance claim is triggered.

The repository-wide wrapper retains the previously recorded historical
compiled-census/current-frontier content-hash mismatch. This feasibility
tranche does not modify that closed compiled evidence.

No compiler, canonical stdlib, production semantic runtime, legacy
interpreter/runtime, language, dependency, named non-primitive,
benchmark-specific, default-selection, or WASM change was made.

## Next

Complete M5WI: implement the authorized general where-clause metadata rule in
the live semantic program image.

Why: M5CF proves that checked substitutions and interface witnesses can be
represented deterministically without executable AST, but all 12 governing
functions still preflight in production.

What it entails: extend shared function and verbose-lambda generic metadata;
lower every where-clause subject and obligation to numeric records; freeze the
typechecker-proven type substitution and unique implementation-method target
at each static instantiation; consume those targets during generic member
dispatch; preserve dynamic pre-start rejection; then renew repeated exact
execution, full parity/stdlib, corpus admission, and any newly admitted
external benchmark A/B gate. The implementation must use shared nominal
translation and existing primitive carriers, with no named-container branch.

Why it matters: live implementation removes 12 broad generic metadata
boundaries and keeps primitive and nominal generic calls inside the
single-owner semantic runtime. That is the next direct step toward native Go
carrier performance without compiler/interpreter boxing or callbacks.
