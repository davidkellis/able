# Bytecode Semantic Runtime M5RC Corpus Rejection Census

Date: 2026-08-04

Decision:
**`authorize-general-owner-feasibility-no-execution-change`**.

M5RC completed the corpus-wide reachable rejection census and authorized only
the next production-neutral feasibility tranche. General `IndexExpression`
lowering is the largest exact reachable owner: 19 occurrences in 17 programs
from 10 fixture families. M5RC retained no execution code and changed no
runtime selection.

The machine-readable record is
`2026-08-04-bytecode-semanticruntime-m5rc-corpus-rejection-census-authorized.json`.

## Complete corpus accounting

The census inventoried all 284 execution manifests. Ten explicitly expect
typecheck diagnostics and are diagnostic fixtures, not executable candidate
witnesses. Every one of the remaining 274 source-backed executable fixtures
was attempted in deterministic order and bounded batches:

| Stage | Fixtures |
| --- | ---: |
| inventoried | 284 |
| expected typecheck diagnostics | 10 |
| executable and attempted | 274 |
| loaded | 274 |
| typechecked | 244 |
| frozen | 204 |
| classified admission failures | 70 |

The 204 frozen images contain 28,952 flow-lowered functions and 285
preflight-only functions. Exact reachability splits those preflight
rejections into 148 reachable program gaps and 137 unreachable dependency
occurrences. Only reachable occurrences can count toward an owner.

All 70 non-frozen executable fixtures remain visible and exactly classified:

| Admission owner | Programs | Families |
| --- | ---: | ---: |
| duplicate `impl:Iterable:String.iterator` catalogue owner | 37 | 30 |
| typecheck admission diagnostics | 30 | 19 |
| duplicate `impl:Formatter:Printer.format` catalogue owner | 3 | 3 |

Failure classification does not authorize or hide a correction. Failed
fixtures cannot witness a lowering candidate; qualification uses only frozen,
parity-verified program images.

## Reachable owner selection

The report groups exact reasons only where one general semantic rule exists.
In particular, it no longer combines unrelated incompatible register moves:
interface existential upcasts, union injection, generic normalization,
primitive contextual moves, and unmatched concrete pairs have separate
owners.

The leading exact reachable owners are:

| Owner | Programs | Families | Occurrences |
| --- | ---: | ---: | ---: |
| `IndexExpression` AST lowering | 17 | 10 | 19 |
| match-pattern lowering | 14 | 3 | 14 |
| interface existential upcast | 10 | 10 | 10 |
| `StructPatternField` AST lowering | 10 | 8 | 14 |
| `ArrayPattern` AST lowering | 8 | 3 | 8 |
| `IteratorLiteral` AST lowering | 7 | 6 | 7 |

Ranking is by distinct programs, then distinct fixture families, then exact
reachable occurrences. An owner qualifies only with at least three programs
and three families. `IndexExpression` is therefore the authorized feasibility
owner.

Its 17 verified programs cover lexical behavior, aliases and generic
substitution, assignment and value-returning assignment, map literals,
interface operator overloading, mutable collection operations, stdlib Array
helpers, bytecode control flow, and error rescue. This breadth is evidence
for the language-level indexing surface, not permission for a named Array,
Map, or other nominal-container rule.

## Dynamic-boundary separation

The frozen images expose 120 required unresolved call features:

- 5 explicit dynamic imports, which are ineligible static candidates;
- 114 unresolved dynamic calls, also ineligible;
- 1 unresolved static-import call, which remains eligible.

This separation prevents dynamic behavior from being counted as a static
lowering opportunity. It also keeps the one static import-resolution gap
visible without letting it manufacture broad support.

## Verification

- two independently generated complete census files were byte-identical;
- focused report classification, family, ranking, and lane tests passed three
  times;
- all 17 `IndexExpression` candidate fixtures passed tree-walker/bytecode
  parity three times;
- all 284 fixture parity rows passed in 16 bounded, sub-minute batches;
- inherited manifest, ownership, semantic ABI/runtime, callable/closure,
  structured-effect, cache, CLI-selection, broad-stdlib, and M5RR gates
  passed;
- `just bench-semantic-runtime-m5rc-check` passed;
- every individual Go test used a 60-second timeout and completed below it.

Runs used disk-backed `/var/tmp`, `GOMAXPROCS=2`, and `GOMEMLIMIT=2GiB`.
Production selection and legacy bytecode remain unchanged. No opcode,
executor, compiler, stdlib, language, dependency, named-container or
non-primitive-nominal special case, benchmark-specific rule, or WASM change
was made.

## Required next lane

Complete M5CF, general `IndexExpression` feasibility.

This is next because indexing is the largest exact reachable program-image
gap, spanning 17 verified programs and 10 unlike fixture families. M5CF must
model the language-wide `Index`/`IndexMut` protocol boundary before any live
implementation: frozen call targets, read and write forms, evaluation order,
`Result`/error propagation, alias and mutation identity, static versus dynamic
preflight, and cleanup must all remain on one semantic owner.

The feasibility model must cover at least three unlike governing programs and
must not contain Array-, Map-, stdlib-container-, or other named nominal
branches. It is not authorization to retry closed index micro-optimizations.
Only after this model passes may a separate live implementation tranche add
execution code and begin repeated verifier-backed A/B measurement.

This work is important because a sound general indexing boundary can admit a
broad part of the frozen corpus without boxing or falling back to the
interpreter, while an Array-specific shortcut would merely move the boundary
and violate the compiler/runtime architecture.
