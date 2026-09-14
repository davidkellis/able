# M5MF general match-pattern feasibility — authorized

Date: 2026-08-04

Decision: authorize a separate live implementation tranche for general match
pattern records. This tranche retains no production execution code, changes no
engine selection, and leaves legacy bytecode as the default.

## Outcome

The refreshed M5CI corpus contains 14 reachable
`match-pattern-lowering` failures in 14 verified programs across the `06_01`,
`06_05`, and `08_01` families. Every current failure has the same exact
detail: `unsupported match pattern *ast.LiteralPattern`.

A literal-only patch would close those rows but would immediately stop at the
next binding, guard, Array, nested struct, or union-domain pattern. M5MF
therefore proves one compositional representation for the language-wide
surface already authorized by the roadmap.

The production-neutral model freezes numeric type/member, constant, pattern,
ordered child-edge, guard, body, subject-expression, clause, and match-site
records. It has no AST pointer, legacy `runtime.Value`, interpreter
environment, Go function, `any`, container name, or nominal-name dispatch
field. Its binary encoding is deterministic and round-trips byte exactly.

## Semantic proof

The model proves:

- one subject evaluation, top-to-bottom clause evaluation, first-match
  selection, and expression-valued results;
- integer and String literal equality, binding and wildcard patterns, typed
  bindings, and frozen union/interface member tests;
- left-to-right nested struct and native Array destructuring, including an
  Array rest binding;
- transactional clause bindings: a failed guard discards tentative bindings
  before the next clause, and bindings do not escape the selected clause;
- exact nominal definition tests and preserved semantic `ObjectID` identity;
- concrete error matching through the open `Error` surface without replacing
  the error cell;
- a semantic `Non-exhaustive match` Error when no clause matches;
- preflight rejection of a dynamic site before its subject expression runs;
- enumerated frame roots for the subject, tentative bindings, and rest Array,
  followed by zero retained roots, hosts, or heap objects after collection;
- zero ordinary compiled/interpreted crossings.

The records are general semantic machinery. Static Arrays retain their native
carrier, user structs retain the shared nominal representation, and neither
path discriminates on a container or user type name.

## Governing evidence

The model and codec proof passed three times. Tree-walker/bytecode parity also
passed three times for all 14 current witnesses:

- ten `06_01` arithmetic/error-control programs;
- `06_05_control_flow_expr_value`;
- `08_01_bytecode_match_basic`;
- `08_01_bytecode_match_subject`;
- `08_01_union_match_basic`.

These cover three unlike fixture families and include literal selection,
expression values, a guarded binding, subject-once behavior, and a
union-typed program. The inherited M5CI admission/corpus checks, semantic ABI
and runtime packages, bounded stdlib/CLI gates, and the complete fixture
parity suite in 16 memory-bounded batches also pass. Every individual test
remains below one minute.

## Production decision

M5MF authorizes representation only. It adds no live opcode, image record,
lowering branch, executor behavior, cache identity change, compiler rule,
stdlib change, language change, named-container/non-primitive-nominal rule,
benchmark-specific path, or WASM work.

## Required next lane

Complete M5MI: implement the authorized general match decision records in the
versioned semantic program image.

Why: feasibility now shows that the remaining match boundary can be removed
without AST execution or a conversion veneer, while the live flow lowerer
still rejects all 14 reachable literal-pattern witnesses.

What it entails: version the image and codec; validate frozen type, constant,
pattern, child-edge, guard, clause, and site ranges; lower match patterns
compositionally; execute transactional bindings and guards with enumerated
roots; preserve non-exhaustive and error behavior; reject dynamic targets
before start; then require exact semantic execution, renewed admission/corpus
counts, full parity/stdlib gates, and any newly admitted verifier-backed
benchmark comparisons.

Why it matters: only the live implementation can turn this representation
proof into fewer preflight-only functions and fewer compiled/interpreted
boundaries. Keeping that work separate makes the format and semantic change
reviewable and prevents a fixture-specific literal shortcut.
