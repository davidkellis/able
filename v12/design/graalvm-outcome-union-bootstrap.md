# Outcome/explicit-union interchange and canonical bootstrap

Date: 2026-10-25 (local session date)
Status: partial v12; full conformance and universal native speed remain open.

## General compiler correction

Sections 4.6.2 and 11.2.1 define ?T and !T as unions. Their JVM carriers can
now convert to equivalent explicit unions through the common assignability and
conversion path. It recursively checks every success and nil/Error alternative,
loads the active payload, and converts that payload to the target representation.
Direct whole-variant matches retain their existing priority. No Option/Result or
other user container name receives a lowering special case. Numeric type identity
inside explicit unions remains exact; no new implicit numeric union coercion was
introduced.

The conversion preserves payload identity and the operand-stack prefix at branch
merges. Shared fixture 11_02_outcome_union_conversion uses unrelated generic union
names, permuted variants, nested nullable/result values, false, byte/wide/float
payloads, interpolation prefixes and mutation through a recovered concrete Error.
Both Go modes pass it with strict fixture checking. JVM rejection tests prevent
missing nil/Error alternatives, incompatible payloads and narrowing.

Return handling previously accepted any Outcome as another Outcome and arbitrary
structs/strings as result failures. These unchecked fallbacks are removed; valid
return conversions use the shared rules. An inherited fieldmore unit test used a
String as an Error; its exact original source and failed check are archived. It
now returns IndexError and retains its output oracle; a separate negative test
requires the invalid String return to be rejected. Typed/struct Error patterns
now inspect a result failure before treating the same concrete type as a success
payload, preserving the recovered Error's identity.

## Canonical source selection is a separate axis

The installed selected stdlib cache and its pins are unchanged. Four immutable
canonical workspace copies preserve the original input, first helper move, all
three helper moves and the subsequent numeric correction. Each uses a separate
ABLE_HOME with a local override, never a rewritten published release. Their 80
source/manifest hashes and override paths are captured. These are workspace
snapshots, not evidence of a new published stdlib version.

The only external canonical source edit is src/text/string.able. Three size
helpers on private string iterator types moved from Iterator implementations
(which declare no size method) into private inherent methods. UTF-8 continuation
bytes explicitly convert from u8 to i32 before mixed bitwise operations, avoiding
an implicit promoted result assigned back to i32. Both reference interpreter
modes pass the canonical string and Option/Result fixture probes after these edits.
The deprecated in-tree stdlib remains untouched.

Canonical Option/Result source helpers now pass the JVM fixture through ordinary
generic methods and union conversion. Canonical string compilation still fails:
imported Array.get selects an Index get returning !u8 where read_byte requires
?u8. The exact isolated native/imported probes remain. Correct generic candidate
specificity and protocol/inherent conflicts must be reconciled through the shared
callable machinery; this checkpoint does not bypass them or claim text completion.

## Verification and dependency axes

The selected-cache corpus passes 198/327, with three executions per pass; all 326
preceding fixture inputs and 197 passes remain. Remaining: 105 compile failures,
four output mismatches, ten diagnostic and ten setup cases unverified.

Canonical sources pass 199/327: 104 compile failures, the same four mismatches,
ten diagnostics and ten setup cases unverified. With the same corrected sources,
the preceding compiler passes 197/327. The two compiler gains are the existing
stdlib Option/Result fixture and the new conversion fixture. All original canonical
passes remain; source corrections alone do not count as compiler gains. All 227
numbered spec headings still require normative review. The full spec, AST/parser,
indexed assignment result decision and existing cache are unchanged.

JVM short suite passes in 36.540s; the disabled-remainder control in 46.280s.
Both full Go interpreter commands pass (93.107s and 87.454s), strict shared fixture
checks pass in both modes, and vet passes. The root wrapper validates 327 seeded
entries, then stops at its existing evidence-ledger assertion before Go suites.
No historical failure or admission check was weakened.

Compiler: /var/tmp/ablegraal-v12-outcome-bootstrap-final.
SHA-256: f07a74de506a430938b96abe95d25beb64afc3af870fb761b43424ada17a548f.
Snapshot: /var/tmp/able-graal-outcome-bootstrap-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-25-graal-outcome-bootstrap-.

## Warmed performance

Five alternating cohorts, fifty warmups and ten samples retain 32,750 warmup and
6,550 timed checksum checks. All preceding 32 native controls remain frozen.
The new outcome_unions row dynamically compiles generic nil/present conversion
through both representations, then consumes its result. Native Go uses equivalent
generic carriers and branches; all helpers inline into its direct loop. Seven
preflight counts pass on both implementations. The preceding JVM rejects this row,
which remains unsupported rather than a pass or a fabricated comparison.

15/33 meet 1.02; 18 miss. outcome_unions is 1.603881x Go.
The complete scorecard and raw records retain every miss and every A/B regression.
No samples are filtered. The checked variant disables only positive constant
remainder masking. Diagnostic traces for fourteen workloads show no Able
compilation/inlining events during their timed phase and no >3x first-sample
jumps. Required checks finished before primary timing.

Preceding-JVM regressions above 1.02: spawn_yield 1.021895x, generator_linear 1.134525x, index_protocols 1.180283x.
spawn_yield has an identical static Program image. Generator/index Program diffs
reorder independent local initialization; five repeated static compilations per
compiler yield three baseline and four current Program images for each of those
workloads. This is diagnostic evidence of nondeterministic emission, not proof
that the observed performance differences are harmless or caused by conversion.
All A/B samples remain. The outcome row's conversion helpers inline in Graal's
trace; allocation counters are unavailable, so no zero-allocation JVM claim is made.

The inherited environment/isolation prose described the preceding row and said a
baseline existed on every row. Actual group definitions/commands correctly omit
it for outcome_unions. The original records remain with a separate scope correction;
verification checks the implementation sets, hashes and commands rather than that
prose. Prepare provenance fields explicitly before future runs.

## Next work and process

Complete general generic method/implementation specificity, source/kernel method
interoperability, full shorthand composition/truthiness, contextual method/flow
inference and the remaining v12 surfaces. Make local initialization order stable
before interpreting small generated-code A/B differences. Profile range/check and
carrier costs after inlining rather than assuming that inlining guarantees native
speed. Retain the selected-cache and canonical matrices separately and archive
source corrections before the next dependency change. Full v12, representative
application parity and the universal 2% limit remain unestablished.
