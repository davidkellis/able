# M5MI live general match-pattern image retained

Date: 2026-08-04

Decision: retain the live, AST-free general match-pattern program image.

## Outcome

M5MI replaces the semantic flow lowerer's former type-test-only match path
with versioned pattern, child-edge, binding, clause, and site records.
`PatternTest` evaluates one frozen clause pattern transactionally, and
`PatternBind` exposes only the bindings from a successful pattern inside that
clause's compiled guard/body scope. Guards and bodies remain ordinary CFG
blocks. The subject is evaluated once before the ordered clause chain.

The image format, semantic version, and program format are now version 6.
The image has nine sections and 51 opcodes. The current manifest identity is
`95c3d6cfad76d7fe5d54d73cb0a1203c198234296945d2d7f54de702a75b19b0`.
The codec is deterministic, the validator checks ownership/topology and
rejects cyclic pattern graphs before recursive traversal, and generated
ownership metadata pins the new identity.

The rule is compositional. It handles wildcard, binding, literal, typed,
struct, and native Array patterns through shared records. It does not
discriminate on a named container or user nominal, retain AST nodes, import
the legacy interpreter/runtime, or add a conversion veneer. Primitive values
remain immediate semantic cells, static Arrays retain their native Array
layout, and user structs retain the common nominal definition/instance
encoding.

## Admission result

The prior qualified gap contained 14 reachable literal-pattern failures in
14 programs across the `06_01`, `06_05`, and `08_01` fixture families. The
general implementation also closed two separately classified guarded-match
failures.

The complete corpus moved:

| Measure | Before M5MI | After M5MI | Change |
|---|---:|---:|---:|
| Flow-lowered functions | 28,976 | 28,992 | +16 |
| Preflight-only functions | 261 | 245 | -16 |
| Reachable rejections | 126 | 110 | -16 |
| Unreachable rejections | 135 | 135 | 0 |

The 12-program representative set remains 1,661 flow functions and eight
preflight functions because none of its residual functions belonged to this
owner.

## Semantic proof

Seven live programs across four unlike families ran three times with exact
output or the exact non-exhaustive outcome, zero ordinary crossings, and no
retained roots:

- `04_06_04_union_guarded_match_exhaustive`
- `06_03_cast_error_payload_recovery`
- `06_05_control_flow_expr_value`
- `08_01_bytecode_match_basic`
- `08_01_bytecode_match_subject`
- `08_01_match_guards_exhaustiveness`
- `08_01_union_match_basic`

A direct live-runtime test additionally proves native Array element matching,
rest binding, and that a later mismatch exposes no partial bindings. The
existing index/error suite remains green, including concrete Error matches,
rescue/rethrow/ensure, failed-write atomicity, and cleanup.

The original 14 literal witnesses passed tree-walker/bytecode parity three
times. All 284 fixtures passed in 16 bounded batches. The semantic ABI,
program-lowering, semantic-runtime, driver, CLI-selection, and focused stdlib
gates also passed. Every touched source remains below 1,000 lines.

## Benchmark disposition

No current external benchmark became newly admitted. The recovered functions
are the 14 literal-pattern fixtures plus two guarded-match fixtures. The 66
current benchmark sources contain no non-nil literal match pattern; their nil
and simple nominal patterns were already admitted. Therefore the tranche
does not trigger a new equivalent-language A/B comparison and makes no
performance claim.

## Next

Complete M5UF, a production-neutral feasibility tranche for general interface
existential upcasting.

Why: the refreshed complete corpus selects
`interface-existential-upcast` as the largest remaining qualified owner:
10 reachable occurrences in 10 programs across 10 distinct fixture families.

What it entails: inventory the exact concrete-to-interface moves and freeze a
general, AST-free upcast/conformance record that uses the existing interface
definition, implementation, method-table, type-argument, and shared-cell
machinery. Prove identity, dispatch, generic substitution, cleanup, dynamic
preflight, and three-or-more unlike programs before authorizing live code.

Why it matters: interface values are now the broadest repeated boundary
preventing otherwise flow-lowerable programs from remaining in the single
semantic runtime. A feasibility gate prevents a broad ABI change or
named-type shortcut from being mistaken for a general solution.

The machine-readable record is
`2026-08-04-bytecode-semanticruntime-m5mi-live-general-match-retained.json`;
the exact refreshed censuses are the adjacent `-representative.json` and
`-corpus.json` files.
