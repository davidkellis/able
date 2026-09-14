# Bytecode Semantic Runtime M5RR Exact Rejection Census

Date: 2026-08-03

Decision:
**`retain-rejection-evidence-no-shared-owner`**.

M5RR retains deterministic rejection evidence but no execution change. The
six remaining representative programs do not share one eligible general
program-image owner across the required three unlike programs, so no lowering
or runtime candidate is authorized.

The machine-readable record is
`2026-08-03-bytecode-semanticruntime-m5rr-exact-rejection-census-no-go.json`.

## Retained diagnostic rule

Every function frozen as `ProgramFunctionPreflightOnly` now has exactly one
sorted `programlower.FlowRejection` containing its package, qualified
function, source path, stable category, and exact detail. Module and
whole-program lowering verify that the reason count equals the preflight-only
function count. The evidence travels with `ProgramCoverage`, including cache
records, but remains outside `ProgramImage`; it cannot affect validation,
execution, ABI identity, engine selection, or runtime behavior.

Two independently generated census files were byte-identical. Focused
lowering and cache round-trip tests also prove complete deterministic reason
coverage.

## Exact census

The 12-image classification scope contains all 11 preflight-only function
occurrences reported by M5CR:

| Exact owner | Occurrences | Candidate-scope programs |
| --- | ---: | --- |
| `InterfaceConstraint` AST lowering | 3 | Array Ops only |
| `IteratorLiteral` AST lowering | 3 | Iterator Pipeline, Array Ops |
| `StructPatternField` AST lowering | 2 | Errors/Match/Range, Future Fairness |
| `IndexExpression` AST lowering | 1 | Array Ops |
| `RangeExpression` AST lowering | 1 | Errors/Match/Range |
| register move assignability | 1 | Interface Dispatch |

Eight of the 11 occurrences are in the six remaining candidate images. The
other three are unreachable dependency functions in already admitted images:
two `InterfaceConstraint` occurrences and one `IteratorLiteral` occurrence.
They are classified for completeness but do not manufacture a third unlike
candidate program.

The highest eligible candidate-scope reach is two unlike programs:

- iterator literals: Iterator Pipeline and Array Ops;
- struct-pattern fields: Errors/Match/Range and Future Fairness.

Every other eligible owner occurs in one candidate program. Therefore the
three-unlike-program admission gate fails and no execution code is retained.

## Dynamic-boundary separation

The import/dynamic fixture has no preflight-only function; all 133 functions
flow-lower. Its failure is two required unresolved call features:

- `hello` is a static selectively imported rename that remains unresolved.
  It is classified as the eligible general
  `static-import-call-resolution` gap, but occurs in only one program.
- `ping` comes from `dynimport` and is classified as an ineligible explicit
  dynamic-import boundary, as required by the language specification.

This distinction prevents a static import-resolution gap from being hidden
under the dynamic boundary while also preventing `dynimport` from being
treated as a static lowering candidate.

## Verification

- exact reason coverage: 11 preflight-only occurrences, 11 reasons;
- candidate scope: six frozen images, eight reasons;
- unresolved call features: one static-import gap and one explicit dynamic
  import;
- repeated report generation: byte-identical;
- focused program-lowering and cache round-trip tests: pass;
- three repeated tree-walker/bytecode parity runs for all six candidate
  fixtures: pass;
- inherited M5CR admission, callable, semantic-runtime, complete fixture
  parity, broad stdlib, cache, CLI, dependency, and ownership gates: pass.

Production selection and the legacy bytecode default are unchanged. No
program-image opcode, executor, compiler, stdlib, language, dependency,
named-container/non-primitive-nominal, benchmark-specific, or WASM change was
made.

## Required next lane

Complete M5RC, a corpus-wide reachable rejection census.

This is next because the bounded representative set proves no three-program
owner, while iterator literals and struct-pattern fields each stop at two.
M5RC will apply the retained exact evidence to the complete source-backed
executable fixture corpus, distinguish reachable root gaps from repeated
unreachable dependency occurrences, and rank only statically eligible owners
by distinct unlike programs. It will authorize implementation only if one
general rule reaches at least three unlike verified programs.

This work is important because expanding evidence can find a genuinely broad
boundary without weakening the admission threshold or implementing one-off
iterator, pattern, interface, range, index, Future, or import behavior.
