# Bytecode Program-Image Live Overload Callable Identity Retained

Date: 2026-08-17

Decision: retain the live general overload-aware callable-identity tranche.
Exact numeric function IDs now carry checked overload identity from the AST
through program lowering and semantic execution. No named-container rule,
boxing veneer, string-selected static dispatch, or interpreter fallback was
added.

## Retained rule

The typechecker now retains the source `FunctionDefinition` on callable types,
prepares every inherent overload, and records the exact declaration selected
for each unambiguous top-level or inherent call. Program checking aggregates
those call-site selections by package.

Whole-program lowering catalogs every function in deterministic module and
declaration order. Duplicate qualified display names are legal and no longer
serve as identity. `ProgramCall.TargetFunction` comes from the exact selected
AST declaration; local/imported/member classification remains descriptive
metadata. Missing, foreign, or ambiguous targets reject before execution.
Closure occurrence accounting now preserves duplicate descriptive names.

Frozen flow images may deduplicate descriptive call-target rows. The semantic
executor therefore resolves each invoke instruction at its frozen source span,
selects the corresponding whole-program `ProgramCall`, and compiles its numeric
`TargetFunction`. A compound index assignment keeps its general nested read
shape through a narrowly scoped source-containment match. Builtins, interface
dispatch, native indexing, and dynamic rejection retain their existing paths.

No opcode, semantic-image version, or program-image version changed.

## Execution proof

An execution-level guard lowers two same-name/same-arity top-level overloads
and two inherent overloads, then runs the semantic executor three times. Every
run prints `1`, `2`, `3`, `4`, reports zero ordinary crossings, and retains no
host objects. This proves the numeric target is consumed at execution rather
than merely present as unused program metadata.

Focused guards also cover exact top-level, inherent-arity, and imported
selection; ambiguous selection absence; deterministic IDs; closure
multiplicity; complete six-application lowering; and missing/foreign target
rejection.

## Broad admission results

Three complete 66-application reports are byte-identical. The final SHA-256 is
`09c6bcbf09fa7fad7fc257b50f5b9b8104eb07939a4bbcd91d7d6b66b42ea7ad`.
Successful image audits rise from 60 to all 66 and audit errors fall from six
to zero. The admitted application set remains the same 12, so the report
decision is `no-new-benchmark-admission-no-ab-required`; no performance claim
or equivalent-language timing A/B is triggered.

The six formerly blocked applications now expose their real later boundaries:

| Application | Flow | Preflight | Later boundary summary |
|---|---:|---:|---|
| `config_validation_extraction` | 661 | 16 | filesystem, dynamic call, regex codepoints |
| `log_routing_redaction` | 662 | 16 | filesystem, dynamic call, regex replacement/codepoints |
| `policy_record_dispatch` | 670 | 18 | filesystem, dynamic call, future value, evaluation |
| `regex_set_audit` | 659 | 16 | filesystem host services |
| `regex_stream_audit` | 658 | 17 | filesystem, dynamic call, regex flow functions |
| `regex_suffix_audit` | 658 | 18 | filesystem, dynamic call, suffix/regex flow functions |

The deterministic corpus report SHA-256 is
`9fd2fdfff9275f365c9b7182593eacfea8ed79848f4c0922fa76dc7c97aa5f09`.
It inventories 284 fixtures, attempts 274 executable fixtures, typechecks 244,
and freezes 243—24 more than the previous 219. The overload collision is gone.
The corpus contains 46,921 flow and 425 preflight functions, 132 reachable and
293 unreachable rejections, and no eligible unresolved call feature.

The new qualified owner is
`flow-lowering-semanticabi-flow-function-0-block-8-is-unreachable`: 14 reachable
occurrences across eight programs and eight fixture families. Primitive
contextual move assignability reranks below it at five occurrences across
three families. One pre-existing generic-interface upcast ambiguity remains a
separate lower-admission failure.

## Verification and scope

- the exact execution guard passes three repeated runs;
- complete semantic runtime passes in 20.989 seconds;
- complete semantic ABI/lowering, driver, typechecker, and CLI packages pass,
  with each package below the one-minute limit;
- all 284 fixture parity rows pass in 16 sequential memory-bounded batches;
- complete canonical stdlib tree-walker and bytecode modes pass;
- final application and corpus reports reproduce byte-for-byte;
- all changed source files remain below 1,000 lines;
- disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB limit bounded the
  work; task scratch was removed after retaining hashes and summaries.

No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, benchmark-specific, named non-primitive nominal, default-selection,
or WASM change was made.

## Next recommendation

Next complete production-neutral unreachable-block flow-topology feasibility.

Why: the refreshed broad selector ranks the same unreachable-block owner at 14
reachable sites across eight programs and families, making it the widest
current barrier to lowering more Able functions into the single-owner runtime.

What it entails: inventory the exact AST/CFG shape at every site; distinguish
semantically dead post-terminator blocks from missing predecessor edges;
reproduce the rule outside a named regex function; and first build a
deterministic test-owned model and validator. Retain live code only if one
general CFG rule clears at least three unlike programs and preserves effects,
reachability, cleanup, and fail-closed validation.

Why it matters: an unsound dead-block deletion can silently change control
flow, while a regex-specific exception violates the generality gate. A bounded
feasibility tranche establishes whether these 14 boundaries can be removed by
one safe general lowering correction.
