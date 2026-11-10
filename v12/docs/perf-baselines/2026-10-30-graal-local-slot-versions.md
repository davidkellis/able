# Typed local versions — 2026-10-30

Selected compiler SHA-256:
`81addac929eeb18b07c23f35c2861c01cd950493db44136e4a3a8d38e0fcc801`.
The independent closed-overlay rebuild matches. The closure retains 6,440 inputs
and two inherited deletions. The reference CLI remains `9871c2d991aca55d...`.

Full JVM short tests pass (453.489s), scoped vet passes, and compatibility is
404/438. All 438 fixture sources/oracles are unchanged; truthiness is the sole
status improvement. All 73 smokes pass with 179 inputs and 146/730 warmup/timed
checksums. The unchanged Go source closure qualifies the preceding full strict
reference checks; fresh exact CLI probes retain the four remaining JVM gaps.

No complete qualified performance frontier exists for this selected compiler.
An earlier compiler's quiet fail-fast run completes three rows, then stops on
float arithmetic at 1.079905x Go. The local-version row is 0.975036x and boolean
arrays 0.672071x. These partial results keep their own compiler hash.

The unselected counter-range trial fails quiet admission. Its separate four-row
concurrent diagnostic is unranked; no runtime improvement is established by the
assembly comparison. Raw failures, unfinished trial checks and source freezes
remain archived. The root performance-ledger gate and normative review remain
open. Full v12 and the universal warmed 1.02 target are not established.

[Design and validation](../../design/graalvm-local-slot-versions.md) ·
[Source manifest](2026-10-30-graal-local-slot-versions-source-manifest.json)
