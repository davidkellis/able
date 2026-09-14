# Pattern-Test Clause Topology Feasibility Authorized

Date: 2026-08-17

Decision: authorize live general contiguous match-clause range reservation.
Retain only the test-owned numeric topology model, exact source-current
inventory, and this decision. No production lowerer, validator, executor,
runtime, image/opcode, compiler, canonical stdlib, language, dependency,
selection, benchmark-specific, nominal, or WASM change was made in this
feasibility tranche.

## Immediate question

The renewed complete corpus selected
`flow-lowering-semanticabi-function-0-instruction-33-pattern-test-clause-topology-mismatch`
as its only qualified reachable owner. The question was whether the 25 rows
share a general clause-ownership defect or merely happen to fail in regex code
at the same instruction.

They share one general table-construction defect. A `MatchSiteRecord` owns a
contiguous range beginning at `ClauseStart`, and every `OpPatternTest` resolves
its clause as `ClauseStart + clauseOffset`. The validator correctly requires
that resolved clause to belong to the current function and test block.

`lowerMatch` records an outer clause, then recursively lowers that clause's
guard and body before recording the next outer clause. If the guard or body
contains a nested match, the nested site's clause records are appended between
two outer records. The outer `ClauseCount` still describes a contiguous range,
so a later outer `OpPatternTest` resolves a nested clause and the strict
validator reports the instruction-33 topology mismatch.

No regex type, helper name, nominal representation, dynamic dispatch, or
runtime value participates in the failure.

## Exact inventory and source proof

Three complete corpus reports are byte-identical at SHA-256
`8ef0e2cabc8cd442b8ee4a155cd697887b8c28463e84e9ac5d7a7109a83a3349`.
The production-neutral inventory contains 25 exact rows across 24 programs and
24 fixture families:

- three reachable rows in `14_02_regex_core_match_streaming`,
  `14_14_regex_literal_replace`, and `14_15_regex_function_replace`;
- 22 unreachable rows; and
- two source functions in two packages: the streaming fixture's `main` and
  canonical stdlib `append_regex_replacement_tokens`.

The streaming `main` witness has a two-clause outer match. Its first clause
contains two nested two-clause matches, so four nested records appear before
the second outer record. The replacement helper has a four-clause outer match;
the third and fourth clauses contain two nested two-clause matches, so the
first interleaving occurs after outer clause offset two. The two replacement
applications independently make the shared helper reachable.

The exact inventory encodes deterministically in 5,003 JSON bytes. It repeats
three times while reproducing the unchanged production rejection, typecheck
success, preflight-only function flags, and exact reachability for all three
reachable programs.

## Test-owned topology proof

The version-1 numeric model encodes deterministically in 7,017 JSON bytes. It
contains three program functions, nine match sites, 22 clauses, and 44
pattern-test/bind instructions. Every site reserves its entire clause range
before its nested sites append records. The model validates each clause's site,
offset, function, test/guard/body/next blocks, parent site, and instruction
ownership, and round-trips identically three times.

Reordering the same records into append-as-lowered order fails deterministically
for all three programs. Ten negative layouts cover interleaving, missing and
overlapping ranges, foreign function/parent ownership, wrong test and guarded
bind blocks, broken next-clause edges, out-of-range offsets, and unknown pattern
instruction kinds. A nested match confined to the final outer clause validates
without being classified as an interleaving candidate because no later outer
record can be displaced.

## Authorized live shape

The live tranche may reserve exactly `len(expression.Clauses)` clause slots at
the outer site's `ClauseStart` before recursively lowering any clause guard or
body. Each outer clause must fill only its preassigned
`ClauseStart + clauseOffset` slot. Nested match sites then append after the
reserved parent span and retain their own contiguous ranges.

This is a construction-order repair, not relaxed validation. It does not
require pre-evaluating source expressions, changing pattern semantics, deleting
blocks, changing match-site IDs, adding an opcode, or changing the image
format. The existing single-clause assignment-pattern route remains valid.
Incomplete lowering may return an error without exposing its unfilled private
image; a successfully returned image must still satisfy the current validator.

The live tranche must cover nested matches in early and later clauses, guarded
clauses, terminating bodies, nesting inside separately lowered callables, flat
matches, and assignment-pattern sites. It must then prove all 25 exact rows are
gone, execute the three reachable programs with zero ordinary crossings, and
renew corpus, application, fixture, CLI, and stdlib gates. Equivalent-language
A/B timing is required only if an external application becomes newly admitted.

## Verification and scope

- focused model, corruption, non-candidate, exact inventory, source-shape, and
  current-rejection guards pass three times;
- all semantic ABI/runtime packages, driver, and typechecker pass;
  `programlower` is the longest individual package at 54.807 seconds;
- CLI passes in two isolated filesystem lanes: seven environment-owning tests
  in 3.181 seconds and the other 143 tests in 43.547 seconds;
- all 284 fixture parity rows pass in 16 bounded batches, slowest 7.096
  seconds;
- canonical stdlib tree-walker passes in 18 seconds and bytecode in 12 seconds;
- three 66-application reports are byte-identical at
  `90fe88a4fa5f3a915acd554ac7edf31a6ab92258311308e637aa08a5c9ec66c0`;
  all audits succeed, the same 12 applications remain admitted, and no A/B is
  due;
- both new test files are below 1,000 lines, with the largest at 475; and
- work used disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB memory
  limit.

The repository-wide wrapper's inherited compiled static-boundary hash mismatch
remains outside this bytecode tranche. No closed compiled evidence was
rewritten.

## Next recommendation

Next implement M5CI live general contiguous match-clause range reservation.

Why: feasibility proves that all 25 rows share one construction-order defect,
and three unlike reachable programs are currently held at preflight solely by
that defect.

What it entails: reserve the outer site's complete clause slice before lowering
guards or bodies; fill each exact reserved slot; preserve strict validator and
single-clause assignment behavior; add nested-first, nested-later, guarded,
terminating, callable-scope, flat, assignment, execution, zero-crossing, exact
inventory, corpus, application, fixture, CLI, and stdlib guards; and run A/B
timing only if external admission changes.

Why it matters: this converts the next shared preflight boundary into ordinary
single-owner flow without a runtime veneer or regex-specific exception. It also
restores the image's fundamental contiguous-range invariant, preventing later
match features from inheriting the same hidden corruption.
