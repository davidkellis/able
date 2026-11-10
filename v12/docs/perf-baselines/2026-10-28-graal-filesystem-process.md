# Filesystem/process/terminal JVM checkpoint — 2026-10-28

The backend remains partial. Full v12 and universal warmed execution within 2%
of equivalent native Go are **not achieved**.

| Gate | Result |
| --- | --- |
| Ported canonical source | 348/394 fixtures pass |
| Compiler on preceding frozen OS library | 340/394 fixtures pass |
| Previous inputs/passes preserved | 392 inputs / 340 passes |
| Full strict Go treewalker / bytecode | pass / pass |
| JVM short / vet | pass / pass |
| Quiet native performance means | 31/52 pass; 21 miss |
| Excluded warmup / timed checksums | 112,000 / 101,000 valid |
| Full normative spec review | incomplete |

The 18 ported compile errors, seven output mismatches and 21 unverified
expected-diagnostic/setup cases remain in the raw matrix. All previous 51
benchmark source/control/harness inputs, JVM flags and sample budgets remain
identical. That subset scores 31/51 versus the earlier 29/51; this is not a
causal speedup claim. Qualified composites and raw channels change to pass.

The new runtime-compiled filesystem metadata pilot runs 10,000 ordinary stat
operations per invocation on a 17-byte file. Native Go uses `os.Stat` and the
same regular-file/size checks. An independent closed-form sum validates every
result. Launch, compilation, dynamic installation and recorded warmup are
excluded from the execution means. Five cohorts each use 200 warmups / 100
samples for this row.

| File metadata timing | Result |
| --- | --- |
| Native Go mean | 5.899ms |
| JVM mean | 6.724ms |
| Ratio | 1.139728x; miss |
| Cohort ratios | 1.115118, 1.156112, 1.152609, 1.129394, 1.146596 |

The smoke ratio with one warmup is retained as diagnostic evidence, not the
accepted result. The final metadata miss requires profiling of the general
host and nominal path. No container or benchmark name selects a compiler fast
path. Other rows retain their original await-specific sampling budgets.

Environment lookup averages 0.905022x Go, constructor interfaces 0.839248x,
and raw channels 1.004192x (one cohort above 1.02). All misses remain in the
primary summary.

The Linux native kernel uses modern glibc spawn actions, private JVM channel
adoption and a compiler-time C toolchain. Platform coverage, nonblocking socket
stdio, host/async interchange, general dynamic values and remaining semantics
are open. The root wrapper still fails its historical performance ledger test
following successful fixture coverage checks.

Implementation, tests, limitations and next steps:
[design handoff](../../design/graalvm-filesystem-process-terminal.md).
All raw reports, source/dependency snapshots, source deltas, failed attempts,
matching compiler/reference rebuilds and native provenance are linked from
[the source manifest](2026-10-28-graal-filesystem-process-source-manifest.json).
