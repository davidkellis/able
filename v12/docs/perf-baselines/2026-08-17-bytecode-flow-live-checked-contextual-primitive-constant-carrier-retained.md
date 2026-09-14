# Live Checked Contextual Primitive Constant-Carrier Lowering Retained

Date: 2026-08-17

Decision: retain the general checker-owned contextual primitive constant rule.
An unsuffixed integer literal that the authoritative whole-program typecheck
result resolves to a recognized primitive integer or float carrier is emitted
directly in that carrier. Strict move validation remains unchanged. No runtime
conversion instruction, box, callback, interpreter crossing, image/opcode
change, compiler rule, canonical stdlib change, nominal special case,
benchmark-specific rule, language change, dependency change, or WASM work was
needed.

## Production rule

Program lowering now carries the exact `typechecker.CheckResult` used for the
whole program into each module's flow options. It retains a literal fact only
when all of the following hold:

1. the source node is an unsuffixed `IntegerLiteral` with an exact value;
2. the checker fact belongs to that module and the same AST node;
3. an integer fact is non-explicit, retains the same literal value, and names a
   recognized signed or unsigned primitive carrier other than the ordinary
   default `i32`; or
4. a float fact names exactly `f32` or `f64`.

Flow construction consumes those read-only facts at constant emission. Integer
values must fit the selected carrier. Integer literals adopted into `f32` are
rounded at compile time exactly as the interpreter rounds them; `f64` retains
the corresponding double carrier. Lambda, iterator, and spawn body lowering
receives the same per-module facts, and execution-closure analysis uses the
same checked view as final program construction.

Missing facts retain the old syntactic path and therefore the strict move
rejection. Forged overflow, nominal targets, invalid primitive names, and facts
attached to explicitly suffixed literals fail deterministically. The validator
was not relaxed, and ordinary numeric widening remains illegal.

## Exact corpus result

Three complete corpus reports are byte-identical at SHA-256
`8ef0e2cabc8cd442b8ee4a155cd697887b8c28463e84e9ac5d7a7109a83a3349`.
The exact `primitive-contextual-move-assignability` owner is gone:

- flow functions: 46,993 to 47,003, up 10;
- preflight functions: 353 to 343, down 10;
- reachable rejections: 118 to 113, down 5;
- unreachable rejections: 235 to 230, down 5; and
- frozen fixtures: unchanged at 243.

This clears all ten source-current rows proven by the preceding feasibility
tranche. The five reachable functions span four programs and three unlike
families: four checked `i64 <- i32` literals and one checked `i8 <- i32`
literal. The analogous five unreachable stdlib functions also move to
validated flow. The renewed report contains zero occurrences of the old owner.

The next qualified owner is
`flow-lowering-semanticabi-function-0-instruction-33-pattern-test-clause-topology-mismatch`.
It has three reachable occurrences in unlike programs and families:
`14_02_regex_core_match_streaming`, `14_14_regex_literal_replace`, and
`14_15_regex_function_replace`. Another 22 unreachable rows share the exact
owner through the canonical regex replacement helper.

## Execution and application admission

A source-current semantic-runtime guard executes typed assignment, function
argument, struct field, unsigned integer, `f32` rounding, and transparent
primitive-alias cases three times. Each run produces the exact expected output
with zero ordinary crossings and zero retained host values.

Three complete 66-application reports are byte-identical at SHA-256
`90fe88a4fa5f3a915acd554ac7edf31a6ab92258311308e637aa08a5c9ec66c0`,
the same hash as the preceding live break-aware lowering record. All 66 image
audits succeed and the same 12 applications remain preflight-admitted. No
external application is newly admitted, so the report's decision is
`no-new-benchmark-admission-no-ab-required`; no equivalent-language A/B timing
claim is made.

## Verification

- native `i8`, `i64`, `u8`, `f32`, and `f64` constant encodings, deterministic
  image bytes, malformed/missing facts, nested callable propagation, exact
  old-owner inventory, execution, and zero-crossing guards pass three times;
- all semantic ABI packages pass; program lowering is the longest at 46.141
  seconds;
- semantic runtime passes in 21.943 seconds, with driver and typechecker gates
  also green;
- the CLI passes in two isolated filesystem lanes: seven tests that own their
  stdlib environment in 2.882 seconds and the other 143 tests in 44.178
  seconds;
- all 284 fixture parity rows pass in 16 bounded batches, slowest 8.422
  seconds;
- canonical stdlib tree-walker passes in 18 seconds and bytecode in 14 seconds;
- every touched code/test file remains below 1,000 lines; the largest is 979
  lines; and
- work used disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB memory
  limit, with disposable artifacts cleaned after verification.

The repository-wide wrapper's inherited compiled static-boundary hash mismatch
remains outside this bytecode tranche. No closed compiled evidence was
rewritten.

## Next recommendation

Next complete production-neutral M5CF feasibility for the general pattern-test
clause topology mismatch at semantic ABI function 0, instruction 33.

Why: it is the newly qualified widest reachable owner, shared by three unlike
programs and families, with 22 additional unreachable occurrences through the
same canonical helper.

What it entails: inventory the exact clause CFG and instruction/operand shape;
separate a general pattern-test construction defect from a validator or
reachability defect; reproduce the three reachable and representative
unreachable rows in a deterministic test-owned topology model; add malformed,
missing-edge, foreign-target, and non-equivalent-clause counterexamples; and
authorize live code only if one general flow rule clears all three unlike
programs without regex-name, helper-name, nominal, or benchmark-specific
treatment.

Why it matters: these functions still stop before the single-owner semantic
runtime despite having checked source and native carriers. A sound topology
repair would remove the next shared interpreter/preflight boundary; a
regex-specific exception would conceal a CFG bug and violate the project's
general-lowering rule.
