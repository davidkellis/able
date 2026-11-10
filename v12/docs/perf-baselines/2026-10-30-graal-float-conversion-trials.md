# Unselected float conversion trials — 2026-10-30

Four candidates pass their focused numeric checks but establish no complete
qualified performance improvement. Two paired pilots stop after unrelated
activity, with their completed float rows still above the native 1.02 limit.
Two other pilots fail quiet admission without timing. The separate five-row
concurrent diagnostic is unranked; all 75,000 warmup and 7,500 timed checksums
match. Every one of the 179 existing benchmark inputs is unchanged.

Production code is restored to compiler hash `654c77e797870d84...`, identical to
the preceding selected artifact. Only the new integer-to-floating boundary test
is retained; it and the existing cast boundaries pass on the restored compiler
(1.229s). Existing JVM and checksum evidence retains that same artifact and
input identity; no new full suite, matrix or timing window is claimed.

The 407/440 compatibility comparison remains input-qualified. Full v12,
repository acceptance and universal warmed 1.02 remain unmet.

[Trial details and continuation](../../design/graalvm-float-conversion-trials.md) ·
[Source manifest](2026-10-30-graal-float-conversion-trials-source-manifest.json)
