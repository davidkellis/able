# Shared Unicode identifiers and JVM metadata encoding

Date: 2026-10-24
Status: implemented encoding corrections; keyword-policy clarification pending

The JVM exec corpus now passes 95/287 fixtures. The new shared Unicode fixture
passes, and none of the previous 94 passes regressed. Full v12 coverage and the <=1.02
native Go performance gate remain open. This tranche fixes source and name
encoding; it does not complete Future semantics, kernel/stdlib lowering, or
the normative coverage inventory.

Evidence uses `2026-10-24-graal-identifiers-encoding-` under
`../docs/perf-baselines/`. The final compiler is
`/var/tmp/ablegraal-v12-identifiers-encoding-verified`; source snapshots and
dependency hashes are recorded in `source-manifest.json`. Previous immutable
resolver/scheduler evidence remains under its own dated prefix.

## Source grammar and canonical AST

The identifier token now accepts the letter categories in §6.9 (`L`, `Nl`,
and underscore), followed by those categories or decimal digits (`Nd`). It
replaces a manually expanded ASCII expression that excluded the exact word
`loop` and allowed the keyword lexer to split longer names such as `looped`
and `looping` after `spawn`. Whole keyword-prefix identifiers now survive in
call targets. Identifier spelling is preserved without normalization.

Grammar corpus cases were added before AST verification. They cover spawned
keyword-prefix calls, Greek/Cyrillic/CJK letters, the `Nl` category, a non-ASCII
decimal digit after a letter, supplementary-plane letters, callable `fn` types,
and a rejected leading BOM. The active grammar corpus passes 32 cases; two
keyword-ban cases are explicitly held pending the decision below. The Go
parser checks exact definition/call/parameter identities, invalid initial
digits and combining marks, malformed UTF-8, and the BOM restriction.

The canonical AST structure and field semantics are unchanged. Generated
tree-sitter assets were regenerated, then Go was forced to relink the parser
using `GOCACHE=<repo>/v12/interpreters/go/.gocache go test -a ./pkg/parser`.
The same cache was used for subsequent builds and tests.

Source validation rejects malformed UTF-8 even inside a comment or literal.
A leading BOM is explicitly rejected; the grammar no longer treats BOM as
whitespace. U+FEFF inside string data remains an ordinary character. Existing
reference fixtures and canonical stdlib sources contain neither malformed
UTF-8 nor leading BOMs.

## Generated names

JVM class-file UTF8 constants for class, method, field, and descriptor metadata
must use modified UTF-8. The emitter already had a correct encoder for string
constants, but metadata bypassed it. Metadata now reuses that encoder, including
the surrogate pair encoding required for supplementary characters. The JVM
runtime test exercises a supplementary function/field name, Unicode local and
nominal names, and text containing both NUL and an emoji. Before the correction
the JVM rejected the program with `ClassFormatError: Illegal UTF8 string`.

The native Go comparison exposed a separate reference-compiler bug:
`exportIdent` uppercased the first byte of a name. It now decodes the first
rune before uppercasing it, preserving multibyte names and existing ASCII
spelling. This is a shared name-encoding correction, with no nominal-type
special cases or carrier changes.

The Unicode comparison uses explicit `Future.value()` to isolate name/text
encoding from incomplete contextual Future views. A separate attempted typed
i64 Future assignment fails in the Go compiler with
`expected integer, got *runtime.FutureValue`; printing a bare handle also
differs between the JVM and native Go compiler. These are recorded gaps, not
passing Future protocol comparisons. Implicit handle/value selection and the
complete explicit `!T` result contract remain implementation work.

## Keyword policy requires a language decision

Section 6.9 says keywords cannot be identifiers. Section 14.2 nevertheless
requires `Regex.match` with the signature `fn match(...)`; canonical stdlib
also declares `process.spawn`. A blanket reserved-word set breaks these APIs
and existing declaration/member uses. Callable `fn` type syntax must also
continue working independently of declaration names.

Maintainer clarification was requested: preserve the APIs with contextual
keyword rules, or enforce the blanket ban and change the affected APIs. No
answer or approval is inferred from elapsed time. Existing contextual parsing
is preserved while this is pending. The blanket restriction was removed, its
negative tests are explicitly held, and the temporary overload-fixture rename
was reverted. No shared fixture or canonical stdlib source was changed.

This contradiction is now listed in `spec/TODO_v12.md`; its previous claim
that no specification decisions remained was inaccurate. Full-spec completion
cannot be asserted until the contract and its negative tests agree.

## Verification and continuation

The final JVM short suite passes in 19.615s. Shared parser tests pass after
forced relinking. The full Go interpreter package passes in 74.088s with the
new shared fixture; the source-encoding change also passes the Go exec fixture
harness in 18.065s. The Unicode JVM/native Go comparison passes in 0.813s
after the shared name fix. Vet passes. The final corpus retains all 176
compile failures, one mismatch, ten unverified diagnostics, and five
unverified setup cases. No previous passing fixture regressed.

New runtime cases check independent expected output, not only agreement
between backends. Native Unicode compilation additionally checks the reference
name fix. The held keyword cases are not counted as conformance passes.
Handwritten source files remain below 1,000 lines; generated parser assets
retain their tool-generated layout.

The full warmed kernel comparison is rerun for the final immutable compiler;
its raw rows, warmups, pauses, hashes, and missing allocation counters remain
visible. Five cohorts validate 1,100 warmup and 1,100 measured checksums across
eleven rows and two implementations. Six rows miss <=1.02 native Go time
(1.15644-5.79545x). Pure bounded tasks take 0.23904x Go time; actual yielding
tasks take 5.79545x. An attempted byte-identity shortcut did not establish equivalent
JARs, so prior timings were not relabeled as measurements of the new compiler.
Representative applications and full language performance remain unverified.

Next resolve keyword policy, then complete the generic Future/status/value
contract and general kernel/interface lowering, contextual/flow typing,
remaining numeric rules, dynamic value interchange, IO/host/tooling, and the
normative spec audit. Actual asynchronous scheduling remains a substantial
performance gap even though pure bounded tasks optimize well.
