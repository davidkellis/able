# M5CI live general Index program image — retained

Date: 2026-08-04

Decision: retain the live, opt-in semantic-runtime implementation of general
`Index.get` and `IndexMut.set`. Production selection remains unchanged and
legacy bytecode remains the default.

## Outcome

M5CI versions the semantic image, program image, manifest identity, flow
lowerer, program merger, validator, and executor for indexed reads, plain
assignments, and compound assignments. Protocol-generated `get`/`set` targets
carry explicit semantic flags, so an ordinary member call such as
`arr.get(99)` cannot collide with `arr[99]`.

Static Arrays remain one native shared carrier through literals, kernel
methods, protocol indexing, member metadata, matching, and mutation. User
nominal types use the same frozen implementation-selection and nominal-cell
machinery as every other protocol implementation. There is no named
non-primitive container rule, conversion veneer, interpreter fallback, or
ordinary compiled/interpreted crossing.

Plain assignment validates both `Index.get` and `IndexMut.set` but invokes
only `set`. Compound assignment evaluates the right-hand side first, evaluates
receiver and key once, invokes `get`, applies the operator, and then invokes
`set`. Assignment returns the right-hand-side value. Bounds failures remain
atomic and produce the language `IndexError`. Dynamic or unresolved index
targets reject executor construction before roots or objects are allocated.

The governing error fixture also required two adjacent general semantic
closures: `rethrow` lowers to the currently rescued error, and named struct
patterns bind fields from the frozen nominal value. Integer division by zero
now raises the semantic `DivisionByZeroError`, allowing `rescue` and `ensure`
to remain inside the same executor.

## Governing verification

All six programs passed exact-output semantic execution three times from
frozen images:

| Fixture | Principal coverage |
| --- | --- |
| `04_07_02_alias_generic_substitution` | generic aliases, reads, Result propagation |
| `06_01_compiler_compound_assignment` | RHS-first single-evaluation read/modify/write |
| `06_01_compiler_index_assignment_value` | assignment expression value |
| `06_03_operator_overloading_interfaces` | unrelated user nominal `Index`/`IndexMut` |
| `06_08_array_ops_mutability` | native Array identity, mutation, explicit/protocol `get` separation, failed-write atomicity |
| `11_03_rescue_rethrow_standard_errors` | `DivisionByZeroError`, `IndexError`, rescue, rethrow, ensure |

Every run had exact expected output, zero ordinary crossings, no live host
objects, no retained roots, and zero live objects after the explicit cleanup
collection. Permanent tests also prove distinct protocol target flags,
byte-identical codec round trips, tampered-target rejection, and pre-start
dynamic-target rejection.

The six legacy tree-walker/bytecode parity rows and the wider 17-row indexing
corpus each passed three times. The semantic ABI/runtime package sweep,
typechecker, driver, CLI, and bounded stdlib regressions passed. The monolithic
`pkg/interpreter` aggregate was not used as a gate because its complete
fixture suite exceeded the project’s 60-second package timeout; the bounded
governing, corpus, and stdlib batches all passed.

## Admission change

| Census | Before M5CI | After M5CI | Change |
| --- | ---: | ---: | ---: |
| Representative flow functions | 1,658 | 1,661 | +3 |
| Representative preflight-only functions | 11 | 8 | -3 |
| Corpus flow functions | 28,952 | 28,976 | +24 |
| Corpus preflight-only functions | 285 | 261 | -24 |
| Corpus reachable rejections | 148 | 126 | -22 |
| Corpus unreachable rejections | 137 | 135 | -2 |

The refreshed raw evidence is in
`2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained-representative.json`
and
`2026-08-04-bytecode-semanticruntime-m5ci-general-index-retained-corpus.json`.

## Performance decision

No timing claim is made. The four existing benchmark applications containing
indexed access do not become runnable comparison candidates: three stop on a
separate duplicate-function catalogue failure and one stops on an unresolved
`with_capacity` call. M5CI therefore retains on broad correctness and
admission evidence, without inventing a benchmark or attributing unrelated
runtime performance to this change.

## Required next lane

Complete M5MF, the production-neutral feasibility model for general match
pattern lowering.

Why: after removing general indexing, `match-pattern-lowering` is the largest
qualified reachable owner: 14 occurrences across 14 programs and three
fixture families.

What it entails: freeze a general pattern decision representation for the
remaining literal, binding, array, nested struct, and union cases; preserve
left-to-right destructuring, guards, binding scope, non-exhaustive behavior,
nominal identity, error matching, roots, and cleanup. Prove the model across
at least three unlike families before changing live execution.

Why it matters: match rejection is now the widest verified boundary keeping
otherwise frozen functions from the single semantic owner. A representation
proof is necessary before live implementation so pattern support does not
reintroduce AST execution, adapters, or nominal-type special cases.
