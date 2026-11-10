# Shared handles and callable return alternatives on the JVM

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. See the [design note](../../design/graalvm-shared-handle-storage.md).

Selected compiler: `able-graal-shared-handles-compiler7`, SHA-256
`f1adb65afb9249ad2270547bab40c3877051f9628d6a40db890f75c542880edc`. Its closed rebuild is byte-identical. Compiler images
5/6/7 are also identical despite the reference-only bytecode source revisions.
Fourteen frozen source/test/fixture/benchmark inputs extend the
[preceding pattern checkpoint](2026-10-31-graal-shared-pattern-storage.md).
Two Go bytecode lowerer files change; AST/parser, Java runtime, canonical stdlib
and normative spec production sources do not.

## Correctness

Full JVM short passes in 709.707s (1843 pass events). Both full strict Go
interpreter suites pass in 386.020s/370.581s. Scoped vet and the closed rebuild
pass. Compatibility is 421/454 with all preceding 453 source inventories,
expected outputs and statuses unchanged. Remaining counts: 9 compile errors,
3 output mismatches, 10 diagnostic-unverified and 11 setup-unverified. No missing
case is counted as a pass; all 227 normative headings remain unverified by the
corpus harness.

All 45 exact JVM programs meet independent expectations. Treewalker/bytecode agree on
41/39 respectively, retaining four pattern-shape probes and two bytecode
indirect-callee differences. The 106-line shared
fixture passes all runtimes. Five original probes agree in both Go modes and fail
the preceding JVM compiler; two other baseline probes retain the Go differences.
Seven effective mutations fail without Go build errors. The redundant prescan-
context mutation passes and receives no causal credit.

The first broad reference snapshot change regressed two cache/statistics checks
and two error-unwind fixtures. Final revision7 limits that reference fix to visible
callee writes; both full Go suites include and pass all four original regressions.
The original failed runs and explicit mode correction remain. A first parallel
corpus records five regex compile timeouts; the final full corpus independently
passes those unchanged inputs. An inline raised argument remains an open transfer
context. Invalid extern-helper usage and missing dynamic-compiler environment
were probe errors and are retained separately.

All 81 checksum smokes pass (162 excluded warmup/810 sample checksums), retaining
193 previous benchmark inputs and adding two (195). Their timings are unranked.
The root wrapper still fails three historical spec-fingerprint checks, expected
2dbcd789... versus current ac4e7359...; historical evidence remains unchanged.

## Warmed performance

The runtime-defined workload alternates typed i32/i64-returning functions in a
captured mutable binding, invokes the selected value, and reduces by active return
width. Matched Go uses typed function fields and a tagged numeric result with the
same capture/update/reduction and narrowing check. Both restrict counts to zero
through one million. An independent arithmetic-series oracle expects
1,999,998,500,000 at one million iterations.

Five alternating cohorts exclude 10,000 warmups and retain 100 samples per
implementation/cohort. All 100,000 warmup and 1,000 timed checksums pass. Sixty
quiet seconds precede measurement; no build/test interference is observed.
Primary LogCompilation events and spanning tasks show no timed compilation or
invalidation, with a 2ms clock margin. The first coordinator failed before
measurement on a copied parent report filename; the corrected retry completes
the preregistered measurement plan.

JVM/native-Go ratio: **0.553878**; JVM mean 1482654.908ns versus Go
2676864.050ns. Cohort ratios: 0.558801, 0.553461, 0.549253, 0.554491, 0.553425. The paired-ratio descriptive
95% interval is 0.549658–0.558115. This workload meets 1.02 on the mean and upper interval. Other rows retain their
original compiler and workload scopes; full conformance and universal speed do
not follow. Allocation accounting for the JVM task is unavailable.

## Reproduction

Work directory: `/var/tmp/able-graal-shared-handles1`. The
[source manifest](2026-10-31-graal-shared-handle-storage-source-manifest.json)
links selected and failed source views, compiler/reference binaries, exact programs,
mutations, suite/corpus/checksum results, raw primary warmup/samples and phase
reviews. Standard tar/xz archives use ordinary hard links for identical files and
exclude runtime caches. Earlier immutable layers remain linked and unchanged.
