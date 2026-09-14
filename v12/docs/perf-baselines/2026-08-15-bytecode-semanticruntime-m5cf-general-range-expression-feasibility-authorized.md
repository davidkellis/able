# M5CF general range-expression feasibility authorized

Decision: authorize a live general `RangeExpression` program-image
implementation. M5CF itself is production-neutral: it changes no image,
lowerer, executor, engine selection, or application path.

## Exact boundary

The post-M5CI census selects six reachable rejection rows in six programs
across five fixture families. Those six functions contain ten actual syntax
sites: eight inclusive, two exclusive, two descending, one with a negative
start, one stored range value, and nine direct `for` loop operands.

The distinction matters because the live rule must represent every syntax site
even though preflight currently reports one rejection per function.

## Feasible representation

The test-only `ARM1` image contains six numeric endpoint-expression records,
one general numeric `Range Start End Out` protocol record, ten static sites,
and one unresolved dynamic site. A site records only endpoint identities,
integer formats, value-versus-loop context, inclusivity, and a numeric frozen
protocol identity. The protocol record carries separate numeric inclusive and
exclusive targets. It does not encode `RangeFactory`, `KernelRange`, another
nominal name, an AST node, a Go callback, `any`, or a legacy runtime value.

Execution evaluates the start once and then the end once. Direction is derived
from their typed comparison and the step is typed positive or negative one.
The selected language-level Range protocol target constructs the iterable;
the model uses existing semantic Integer/WideScalar and Array/iterable cells
behind that target. An unresolved protocol implementation rejects before
either endpoint is evaluated.

Inclusive/exclusive ascending and descending results, negative endpoints,
stored-value and direct-loop contexts all match the governing programs. Limit
tests cover i8 maximum, descending i8 minimum, u8 maximum, equal exclusive
bounds, i128 maximum, and u128 maximum. The final endpoint is emitted and the
range terminates without incrementing past it, so correctness does not depend
on signed or unsigned wraparound. Indirect 128-bit cells remain traced through
existing roots and are fully collected afterward.

The encoding is deterministic and defensive validation rejects duplicate or
unknown expressions, invalid integer formats, missing protocol targets,
unknown protocols, mismatched endpoint/output types, invalid contexts, and a
dynamic site that retains static endpoint state.

## Gates

Model, codec, exact inventory, limit, pre-start rejection, roots, cleanup, and
zero-crossing tests pass three times. All six governing programs preserve
tree-walker/legacy-bytecode parity three times. All 284 fixtures pass in 16
bounded parity batches. Semantic ABI/runtime, driver, typechecker, legacy
range, CLI selection, and complete canonical stdlib suites pass; stdlib took
18 seconds in tree-walker mode and 16 seconds in bytecode mode.

M5CI's representative, complete-corpus, and benchmark-admission reports
regenerate identically. Admission therefore remains 29,133 flow / 124
preflight functions with 76 reachable and 48 unreachable rejections. The
external 66-application set is unchanged, so no A/B timing or performance
claim is triggered.

The repository-wide wrapper retains the previously recorded historical
compiled-census/current-frontier content-hash mismatch. This feasibility
tranche does not modify that closed compiled evidence.

No compiler, canonical stdlib, production semantic runtime, legacy
interpreter/runtime, language, dependency, named non-primitive,
benchmark-specific, default-selection, or WASM change was made.

## Next

Complete M5RI: implement the authorized general range-expression rule in the
live semantic program image.

Why: M5CF proves one AST-free representation across ten sites and five unlike
families, but production flow lowering still rejects all six governing
functions.

What it entails: lower start and end exactly once into existing typed
registers; freeze the checked general Range protocol implementation and select
its inclusive or exclusive target numerically; preserve stored iterable values
and direct loop consumption, direction, integer limits, roots, cleanup, and
dynamic pre-start rejection; then renew repeated exact execution, full
parity/stdlib, corpus admission, and any newly admitted external benchmark A/B
gate. No `RangeFactory` or `KernelRange` named-type branch is permitted.

Why it matters: live implementation is what removes the next six static
boundaries and keeps range-heavy control flow within the single-owner semantic
runtime. Preserving protocol dispatch makes that improvement language-wide
rather than a shortcut for the current stdlib implementation.
