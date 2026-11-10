# Destructuring shared storage on the JVM

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. The [design note](../../design/graalvm-shared-pattern-storage.md) describes
pattern leaf planning, outcome carriers and rest-array conversion.

Selected compiler: `able-graal-shared-carriers-compiler4`, SHA-256
`3e6cc7d74c6cafe6f0a772ca830a424e25b77a3f3d5d9f4fc3f588086f0be3a0`.
The closed revision-5 rebuild is byte-identical. Fifteen frozen source, test,
fixture and benchmark inputs extend the
[preceding computed-storage checkpoint](2026-10-31-graal-shared-computed-storage.md).
No AST/parser, Java runtime, Go interpreter/checker, canonical stdlib or spec change.

## Correctness

Full JVM short passes in 593.922s (1793 pass events). Both full strict Go
interpreter suites pass in 270.384s/256.790s (3204 pass events each). The final
revision adds only a guard test file: all four extra static/dynamic JVM cases and
exact Go controls pass. Production and fixture inputs are unchanged after the full
runs. Scoped vet and the closed rebuild pass.

Compatibility is 420/453, preserving every preceding 452 source inventory,
expected result and status. Remaining counts: 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified. These are not passes; all 227
normative headings remain unverified by the corpus harness.

All 52 exact JVM programs meet independent expectations. Both Go modes agree on
50; each terminates on two undefined-read probes caught by JVM rescue. The shared
fixture prints 102 expected lines in all runtimes, omitting those two probes.
Four additional guards agree separately. Eight valid baseline programs pass both
Go modes and fail the preceding JVM compiler. Initial malformed struct-renaming
probes and their corrected baseline remain with the evidence.

Controls cover patterns, aliases, separate escaping captures, typed conversions,
aggregate assignment results, mixed declarations, one-time RHS evaluation,
atomicity, numeric widths, nil/Error alternatives and stack categories. Seven
counterfactuals fail as expected without Go build failures. An eighth, redundant
annotation mutation passes because canonical checks remain; it is retained without
causal credit. Original missed-caller and wrong dup_x2 failures remain.

All 80 checksum smokes pass (160 excluded warmup/800 sample checksums), retaining
191 previous benchmark inputs and adding two (193). Their timings are unranked.
The root wrapper still fails three historical spec-fingerprint checks, expected
2dbcd789... versus current ac4e7359...; historical evidence remains unchanged.

## Performance

The runtime-defined workload starts with a one-element destructuring declaration,
alternates computed i32/i64 writes to the captured binding, and weights reads by
three or five according to the active width. Matched Go uses the same seed,
tagged numeric value, callback, update and reduction with a narrowing guard.
Both reject counts outside zero through one million. Independent arithmetic-series
sums expect 1,999,998,500,000 at one million iterations.

Five alternating cohorts each exclude 10,000 warmups and retain 100 samples per
implementation. All 100,000 warmup and 1,000 timed checksums pass. Sixty quiet
seconds precede measurement; no build/test interference is observed. Primary
LogCompilation events and spanning tasks show no JVM/Able compilation or
invalidation during timed phases, with a 2ms clock margin. The first coordinator
attempt failed before measurement due to a parent report filename; the corrected
retry completes the same preregistered plan.

JVM/native-Go ratio: **0.809236**; JVM mean 505186.436ns versus Go 624275.836ns.
Cohort ratios: 0.807808, 0.817622, 0.811194, 0.806184, 0.803521. The paired-ratio
descriptive 95% interval is 0.802517–0.816014. Every cohort and the upper interval
meet 1.02. This qualifies only this workload on this compiler. Prior measurements
retain their original compiler and workload scopes. JVM allocation accounting is
unavailable; no allocation claim follows. Earlier actual-body profiles keep their
original compiler identities and are not transferred to this result.

## Reproduction

Work directory: `/var/tmp/able-graal-shared-carriers1`. The
[source manifest](2026-10-31-graal-shared-pattern-storage-source-manifest.json)
links frozen source, compiler artifacts, exact programs and reference differences,
full suites, corpus and checksum results, effective/nonisolating mutations,
benchmark work directories, primary warmup/samples, phase reviews and publication
audit. Archives use standard tar/xz with ordinary tar hard links for identical
files and exclude runtime caches. Earlier source/evidence layers remain linked
and unchanged. No stage, commit or push is performed.
