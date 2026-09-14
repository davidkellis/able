# Live Break-Aware Unbounded-Loop Lowering Retained

Date: 2026-08-17

Decision: retain the general construction-time rule. An unbounded `loop`
creates a continuation block only when lowering reaches an unlabeled `break`
owned by that loop. No compiler, executor, interpreter, runtime value, image
format, opcode, canonical stdlib, language, dependency, benchmark-specific,
named non-primitive, selection, or WASM change was made.

## Production rule

The prior lowerer allocated an exit for every unbounded loop. A break-free loop
could never target that block, but lowering selected it and emitted the source's
post-loop defensive expression there. Validation correctly rejected the
unreachable block.

`lowerLoop` now begins with no continuation. `lowerBreak` creates one lazily,
after its value has lowered successfully, for the current loop target. The loop
selects that block only when one was actually created; otherwise its lowering
cursor remains terminated and later source statements are not emitted.

This is stricter than an AST break census. A break in a nested loop belongs to
that loop, a break inside a callable is lowered by a separate lowerer, and a
source break after a terminating statement is never reached and therefore
cannot manufacture an outer continuation. Real reachable breaks retain their
result move, jump, continuation, and post-loop effects.

## Corpus result

The deterministic corpus report is byte-identical across three complete runs
at SHA-256
`6c51b47e63f91fbfc648556f4162f7630e76262a73cdaaccefd74c189dd293d5`.
The exact old `semanticabi: flow function 0 block 8 is unreachable` owner is
gone:

- flow functions: 46,921 to 46,993, up 72;
- preflight functions: 425 to 353, down 72;
- reachable rejections: 132 to 118, down 14;
- unreachable rejections: 293 to 235, down 58; and
- frozen fixtures: unchanged at 243.

All 14 reachable and 58 unreachable occurrences moved into validated flow
images. This is exact construction-time repair, not broad unreachable-block
deletion.

The renewed census selects `primitive-contextual-move-assignability` next: five
reachable occurrences in four programs and three unlike families (`06_01`,
`06_12`, and `07_13`).

## Application admission

The deterministic 66-application report is byte-identical across three runs at
SHA-256
`90fe88a4fa5f3a915acd554ac7edf31a6ab92258311308e637aa08a5c9ec66c0`.
All 66 image audits succeed. Six unlike regex-using applications each gain
three frozen flow functions and lose three preflight functions, for 18 fewer
ordinary semantic-runtime boundaries:

- `config_validation_extraction`: 661/16 to 664/13 flow/preflight;
- `log_routing_redaction`: 662/16 to 665/13;
- `policy_record_dispatch`: 670/18 to 673/15;
- `regex_set_audit`: 659/16 to 662/13;
- `regex_stream_audit`: 658/17 to 661/14; and
- `regex_suffix_audit`: 658/18 to 661/15.

The same 12 applications remain fully preflight admitted. Their later
filesystem, dynamic-call, regex, and concurrency boundaries remain honest, so
no new application execution path exists and no equivalent-language A/B timing
is triggered.

## Verification

- live unlike-shape, inner-loop, callable-scope, unreachable-source-break,
  real-break, validation, and exact 14-site inventory guards pass;
- complete semantic ABI, semantic runtime, program lowering, driver,
  typechecker, and CLI packages pass; the longest package is the CLI at 52.954
  seconds;
- all 284 fixture parity rows pass in 16 bounded batches, slowest 2.950
  seconds;
- canonical stdlib tree-walker passes in 14 seconds and bytecode in 13 seconds;
- every touched code/test file remains below 1,000 lines and each focused test
  remains below one minute; and
- work used serialized two-worker, 2 GiB-limited, disk-backed scratch.

The repository-wide wrapper's inherited compiled static-boundary hash mismatch
remains outside this bytecode tranche. No closed compiled evidence was
rewritten.

## Next recommendation

Next complete production-neutral feasibility for general primitive contextual
move assignability.

Why: it is the widest remaining qualified owner, with five reachable sites
across four programs and three unlike families.

What it entails: inventory the exact source and destination primitive types;
separate legal contextual literal typing and alias-normalized moves from broad
numeric coercion; build a deterministic primitive-only proof with malformed and
ambiguous counterexamples; and authorize live code only if one structural rule
preserves native carriers without a box, callback, interpreter crossing, or
nominal special case.

Why it matters: contextual primitive moves are the next static boundary keeping
otherwise frozen Able functions out of the single-owner runtime. Proving the
rule first advances native lowering without weakening type safety or replacing
one boundary with hidden conversion work.
