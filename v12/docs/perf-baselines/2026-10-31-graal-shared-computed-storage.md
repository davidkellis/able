# Shared computed storage on the JVM

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. The [design note](../../design/graalvm-shared-computed-storage.md)
describes dependency inference and common frame initialization.

Selected compiler: `able-graal-captured-local-compiler4`, SHA-256
`c4af0844f4cec74bce7005031c234e13876d84a1680d13b6b3286f1ec82dabb6`. The closed revision-4 rebuild is byte-identical.
Eleven frozen source/fixture/benchmark inputs extend the
[preceding literal checkpoint](2026-10-31-graal-large-literals.md). No AST/parser,
Java runtime, Go interpreter/checker, canonical stdlib or spec change.

## Correctness

Full JVM short passes in 536.786s (1743 pass events).
Both full strict Go interpreter suites pass in 282.572s/267.975s. Their inputs
are unchanged by the final JVM-only initialization correction. Scoped vet passes.
Compatibility is 419/452, with all preceding 451 source inventories, oracles
and statuses unchanged. Remaining counts: 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified; none is counted as a pass.
The harness still leaves all 227 normative headings unverified.

All 54 exact JVM programs meet independent expectations. Both Go modes agree
on 52; their static checkers reject the assignment-as-argument and narrower-
source probes, whose dynamic forms pass all runtimes. The 82-line shared
fixture passes static/dynamic checks in all runtimes. It uses distinct Error
names to isolate a known Go namespace identity gap; the original same-name
fixture and seven differing Go truthiness results remain. The original eight
programs pass both Go modes and fail the preceding JVM compiler.

Controls cover aliases observed through a captured value, declaration order,
single RHS effects, typed parameters, promoted loop writes, post-conversion
results, nil transitions, multiple writers, overflow/raised RHS atomicity and
`or` dependencies. Five counterfactuals remove collection, parameter types,
forward dependency types, block versions or handler-state initialization. Each
fails with the expected lowering failure or missing-map panic, without a Go
build failure.

Revision 3 is unselected: the full suite panicked while inferring an `or`
dependency in packed-integer-array code. Scan-state initialization now owns all
handler/channel/import/capture maps and receiver planning. The corrected full
suite includes that exact packed-array fixture. Earlier invalid benchmark Error
construction and missing diagnostic temp/environment setup are retained as
probe errors, not language failures.

All 79 checksum smokes pass (158 excluded warmup/790 sample checksums), retaining
all 189 previous inputs and adding two (191). Their timings are unranked.
The root wrapper still fails three historical spec-fingerprint checks, expected
2dbcd789... versus current ac4e7359...; historical evidence is unchanged.

## Performance

The runtime-defined workload stores computed i32/i64 values in one mutable
binding and reads them through a captured callback. The active width weights
the value by three or five. Matched native Go uses a tagged numeric value with
the same closure/update/reduction and narrowing check. Both restrict the count
to zero through one million. Independent arithmetic-series sums expect
1,999,998,500,000 at one million iterations.

Five alternating cohorts each exclude 10,000 warmups and retain 100 samples per
implementation. All 100,000 warmup and 1,000 timed checksums pass. Sixty quiet
seconds precede measurement; no build/test interference is observed. Primary
LogCompilation events and spanning tasks show no JVM/Able compilation or
invalidation during timed phases, with a 2ms clock margin.

JVM/native-Go ratio: **0.814859**; JVM mean 505605.872ns versus
Go 620482.608ns. Cohort ratios: 0.821268, 0.814284, 0.814228, 0.822705, 0.802147. Paired-ratio descriptive
95% interval: 0.804821–0.825031. Every cohort and the upper interval meet
1.02. This qualifies only this workload on this compiler. All earlier rows keep
their original measurement/compiler scopes; no universal target follows.

A separate unranked diagnostic inspects the actual warmed
`Program$ArgumentProfile$2::$profileBody$step`: a 530-byte JVM method and an 826-byte
compiled body with three cold calls, no overflow branches and no vector
instructions. JVM allocation accounting is unavailable. Concurrent diagnostic
sample times are not qualification evidence; use the quiet primary instead.

## Reproduction

Work directory: `/var/tmp/able-graal-captured-local1`. The
[source manifest](2026-10-31-graal-shared-computed-storage-source-manifest.json)
links frozen source, selected/failed compiler artifacts, independent exact
programs, actual reference differences, suite/corpus results, negative controls,
benchmark work directories, warmup/samples, primary phase reviews and publication
audit. Archives use standard tar/xz with ordinary tar hard links for identical
files and exclude runtime caches. Earlier source/evidence layers remain linked
and unchanged.
