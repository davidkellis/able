# Dynamic integer consumers — 2026-10-28

Control correction (2026-10-28): the original native Go control included a
range check around an Able integer `as` cast. Section 6.3.5 N2 specifies a
wrapping bit-pattern cast. Original sources/trials remain retained; the corrected
control and fresh comparison are recorded in
`2026-10-28-graal-typed-dynamic-integers.md`. Treat the original ratio as historical
rather than evidence from the corrected control.

Full v12 and universal warmed execution within 2% of native Go remain unmet.

| Gate | Result |
| --- | --- |
| Ported / compiler-only corpus | 349/394 / 341/394; all prior inputs/passes preserved |
| Full JVM short / vet | pass / pass |
| Checked Go character examples | both modes pass |
| Go/reference and stdlib sources | unchanged; preceding strict checks retained by audit |
| Quiet native performance means | 33/53 pass, 20 miss, none failed |
| Excluded warmup / timed checksums | 114,000 / 102,000 valid |
| New runtime-defined i32 formatting pilot | 0.428361x Go; all five cohorts below 1.02 |

The new row runs a million checked casts and decimal formatting operations.
Native Go performs the same cast and formatting; a closed-form sum/digit-count
oracle validates every result. Launch, source compilation, dynamic installation
and recorded warmup are excluded. Five cohorts use 200 warmups / 100 samples.
All 52 preceding comparison inputs, flags, budgets and pass/miss results remain.

Dynamic primitive result consumers use explicit ABI shapes at cold linking.
Typed-call/argument checks, unsigned/char formatting, body effects and
cross-thread redefinition remain tested. Character statement/tail values and
zero-argument UFCS eligibility are also fixed. No named container or benchmark
selects a compiler lowering rule.

Eighteen ported compile failures, six output mismatches, 21 unverified
expected-diagnostic/setup cases and normative spec review remain open. Typed
primitive dynamic lanes and general nominal/erased values are still incomplete.
Implementation and limitations:
[design handoff](../../design/graalvm-dynamic-integer-consumers.md).
Raw reports, old/new source snapshots, failed attempts and byte-identical
compiler/reference/native provenance:
[source manifest](2026-10-28-graal-dynamic-integer-consumers-source-manifest.json).
