# Live Contiguous Match-Clause Reservation Retained

Date: 2026-08-17

Decision: retain the general construction-order repair. Match lowering now
reserves a site's complete contiguous clause range before recursively lowering
any clause guard or body, then fills only the slot at
`ClauseStart + clauseOffset`. Strict image validation, source evaluation order,
match-site identity, the single-clause assignment route, opcodes, and image
format are unchanged.

No runtime conversion, box, callback, interpreter crossing, compiler rule,
canonical stdlib change, named nominal/container rule, benchmark-specific
rule, language change, dependency change, or WASM work was added.

## Production rule

`lowerMatch` creates the parent `MatchSiteRecord` placeholder, records the
current clause-table offset, and appends exactly `len(expression.Clauses)`
zero-value private slots. It then freezes and lowers clauses in source order,
writing each completed record into its preassigned slot. Nested matches append
their own reserved spans after the parent span.

This changes table construction, not expression evaluation. Guards and bodies
still lower and execute in source order. An incomplete lowering returns an
error without publishing its private image. A returned image must pass the
unchanged validator, which still resolves every pattern instruction through
the site's contiguous range and rejects foreign function or block ownership.

The independent array-pattern assignment path still appends one clause and one
site together. It is unchanged and remains valid.

## Exact and complete corpus result

The preceding feasibility inventory tracked 25 exact instruction-33 rows
across 24 programs and families: three reachable rows and 22 unreachable rows.
The live inventory rechecks the same source shapes and reachability, but now
requires the rejection to be absent and the affected functions to be validated
flow. All 25 exact rows clear.

The complete corpus shows the general repair clears a wider set of the same
topology defect at other instruction positions:

- flow functions: 47,003 to 47,054, up 51;
- preflight functions: 343 to 292, down 51;
- reachable rejections: 113 to 97, down 16;
- unreachable rejections: 230 to 195, down 35;
- frozen fixtures: unchanged at 243; and
- remaining pattern-test clause-topology mismatches: zero.

Three independently generated corpus reports are byte-identical at SHA-256
`0ca3d8feaced031f5e5b851a2d78f52a659f0ec48afa0fc5747ad5fe546d1548`.
The renewed selector has no qualified owner: the largest remaining local
owners span only two fixture families, so the required next lane is
`bytecode-frontier-architecture-reconciliation`.

## Structural and execution proof

Live lowering tests cover a nested match in the first parent clause, a nested
match in a later non-final clause, nesting in a guard, a terminating body, a
separately lowered callable, a flat match, and array-pattern assignment. Every
pattern instruction resolves through its owning site's reserved range to the
correct function and test block. Each image repeats byte-identically three
times.

Three unlike executable programs cover nested-first, nested guarded/later, and
terminating nested-clause shapes. Each executes three times with exact output,
zero ordinary crossings, no retained roots or host objects, and zero objects
after collection.

The three source-current reachable fixtures
`14_02_regex_core_match_streaming`, `14_14_regex_literal_replace`, and
`14_15_regex_function_replace` now keep the affected `main` and/or
`append_regex_replacement_tokens` functions in validated flow. Whole-program
execution remains honestly unavailable because each fixture later reaches the
independent `<dynamic-call>` / `regex_codepoints` boundary. The live tranche
does not conceal or cross that boundary.

## Application admission

Three complete 66-application reports are byte-identical at SHA-256
`ee51183c04c4de4360f5ec17da4a678110a446978f405679834d6116e880937d`.
All 66 image audits succeed and the same 12 applications remain preflight
admitted. No application is newly admitted, so the report decision is
`no-new-benchmark-admission-no-ab-required`; no equivalent-language timing
claim is made.

The regex applications gain validated functions but remain behind later
filesystem and dynamic-call features. This is the expected distinction
between removing a function-level ordinary boundary and admitting a complete
external application.

## Verification

- focused structural, malformed-model, exact-inventory, and execution guards
  pass three times;
- complete semantic ABI packages pass; `programlower` is the longest
  individual package at 51.601 seconds;
- semantic runtime passes in 21.162 seconds, with driver and typechecker also
  green;
- CLI passes in isolated lanes: seven environment-owning tests in 3.394
  seconds and the other 142 tests in 48.880 seconds;
- all fixture rows pass tree-walker/bytecode parity in 16 bounded batches,
  with a 3.27-second slowest warmed batch;
- the bytecode expected-output fixture lane also passes in 16 batches;
- canonical stdlib passes in tree-walker mode in 21.72 seconds and bytecode
  mode in 15.36 seconds;
- every touched source/test file remains below 1,000 lines; `control.go` is
  652 lines and the largest new test is 286 lines; and
- work used disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB memory
  limit.

The repository-wide wrapper's inherited compiled static-boundary hash mismatch
remains outside this bytecode tranche. No closed compiled evidence was
rewritten.

## Next recommendation

Next complete the bytecode-frontier architecture reconciliation.

Why: the complete local flow selector is now empty. The largest remaining AST
owners occur in multiple programs but only two fixture families, while the 54
blocked external applications cluster around structured concurrency, explicit
filesystem/I/O/native effects, dynamic calls, and a smaller set of honest
preflight-only functions.

What it entails: build a deterministic 66-application matrix that correlates
each reachable preflight function and required feature with the already
retained semantic-runtime capability surface; distinguish missing audit
support from missing executor support and genuine dynamic boundaries; rank
architecture owners by unlike applications admitted; and authorize production
work only if one general rule admits at least three unlike applications. If no
owner passes that gate, retain no production code and document the result.

Why it matters: local lowering work can no longer be selected responsibly from
the corpus. Reconciliation prevents one-family AST work from displacing the
actual performance mission and identifies whether the next broad gain is
capability admission, structured host effects, or another program-image
boundary—without reopening conversion veneers, named-container rules, or
WASM.
