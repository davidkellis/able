# M5RI live general range-expression program image retained

Decision: retain live integer `RangeExpression` lowering. Production selection
does not change: `semantic-bytecode` remains opt-in and legacy bytecode remains
the default.

## What became live

Range start and end expressions now lower once, in source order, into typed
semantic registers. Inclusive and exclusive syntax select separate numeric
call-target flags. The typechecker matches the general `Range Start End Out`
protocol using all three checked interface arguments rather than a factory or
container name.

The current numeric range is a language-kernel syntax target: when the loaded
program has no Able `Range` implementation and the checked element type is an
integer, program lowering freezes that target directly. If an explicit Able
`Range` implementation is present, it is not bypassed; the instance remains
preflight-only until its arbitrary `Iterable` result has a frozen iterator
disposition. There is no `RangeFactory`, `KernelRange`, named-container, or
other non-primitive nominal branch.

Execution derives direction from the typed endpoints and materializes a native
semantic Array of native integer cells. It compares before appending and stops
on endpoint equality before applying another step. This preserves inclusive,
exclusive, ascending, descending, negative, stored-value, and direct-loop
forms and terminates at signed, unsigned, i128, and u128 limits without
wrapping into another iteration.

Semantic image, semantic behavior, and program formats advance from v9 to v10.
No opcode or heap layout is added. The version bump is required because new
range call flags change cached program meaning; it prevents a stale v9 image
from silently reusing the old preflight route.

## Adjacent general correctness repairs

Fresh execution exposed four pre-existing semantic-runtime gaps. Float-to-int
casts now truncate toward zero and reject non-finite or out-of-range results,
including 128-bit targets. Raising a primitive creates the shared `Error`
layout, while a nominal Error implementation remains its payload and message
source. The specification's E2 cast rule now unwraps a matching raised struct
or singleton payload. String equality and inequality compare UTF-8 contents;
nominal identity is unchanged.

These are language-wide rules. The guarded-union fixture now correctly selects
its source-level `"timeout"` content guard, and typed error recovery preserves
the nominal payload's fields. No canonical stdlib change was needed.

## Admission and benchmark gate

The representative set moves from 1,669 flow / 1 preflight function to 1,670 /
0. Across all 284 fixture rows, flow functions move from 29,133 to 29,139 and
preflight functions fall from 124 to 118. Reachable rejections fall from 76 to
70; unreachable rejections remain 48. All six range rejection rows disappear.

The 66-application admission report is byte-for-byte identical to M5CI. No
direct benchmark source contains range syntax and no application becomes newly
admitted, so no equivalent-language A/B timing or performance claim is
triggered.

## Verification

The six governing programs execute through the live semantic runtime three
times with exact output, zero ordinary crossings, no retained roots, and zero
objects after collection. A top-level initializer range passes three times.
Direct i8/u8/i128/u128 limit guards, deterministic encoding, conflicting-mode
validation, dynamic pre-start rejection, endpoint ordering, and cleanup pass.

All 284 fixtures pass in 16 bounded tree-walker/legacy-bytecode parity batches.
Semantic ABI/runtime/program lowering, driver, typechecker, ownership,
manifest, and scoped CLI selection/cache gates pass. The complete canonical
stdlib passes in tree-walker mode in 19 seconds and bytecode mode in 20
seconds. Every touched source file remains below 1,000 lines, and the semantic
runtime has no production import of the AST, compiler, legacy runtime, or
interpreter.

The repository-wide wrapper was not used to overwrite its inherited compiled
evidence mismatch: the historical census records `96dc…` and the closed
compiled frontier is `c507…`, as already documented by semantic-runtime M1.
M5RI changes no compiled artifact.

No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, benchmark-specific, named non-primitive, default-selection, or
WASM change was made.

## Next

Complete M5CF, a production-neutral feasibility tranche for general
`WhereClauseConstraint` handling.

Why: the refreshed corpus selects 12 reachable rows in five programs across
four unlike families. They cover ordinary constrained functions, verbose
anonymous functions, primitive Hash/Eq use, and generic persistent-map and
hash-set helpers.

What it entails: inventory the checked type parameters, interface obligations,
substitutions, and imported implementation witnesses at every site; prove that
where clauses are compile-time constraints rather than executable AST; and
model the smallest deterministic AST-free function/constraint metadata needed
for frozen generic calls. Exercise the five programs repeatedly, including
anonymous functions and stdlib generic collections, without naming a map/set
type or changing the canonical stdlib.

Why it matters: these constraints currently push otherwise checked generic
functions to preflight even though runtime execution should use already-proven
types and implementation dictionaries. Removing that metadata boundary is the
next broad step toward keeping generic Able code entirely inside the native-
carrier semantic runtime.
