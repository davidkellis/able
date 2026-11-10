# Eager expression transfers: warmed native-Go comparisons

Date: 2026-11-05. Selected compiler:
`e9afe4204583dfc8fc17eb60e7b443cc47b09fd3d9bb9cba5b70ed4c8d80fde9`.
Full v12 and the universal warmed <=1.02x native Go target remain unmet.

## Work and controls

`eager_operator_returns` defines a loop at runtime. Its increment function returns
from the right operand of addition before that addition executes. The first
operand is a pure read. Native Go uses the equivalent direct return with no
artificial call or boxing overhead. Both accumulate with signed-i64 wrapping
semantics. Count 100000; expected 5000050000. A separate Python arithmetic-series
oracle checks every warmup and sample. No workload-specific lowering is added.

`call_operand_returns` and `open_callable_spawn` retain their prior sources and
native controls. The latter spawns 100 closed pure integer calls, checksum 5050.
General unknown, blocking and stateful bodies still use virtual threads. A pure
body row cannot establish scheduler throughput or concurrent application speed.

Oracle GraalVM 25.0.4 and Go 1.26.5, Linux amd64, CPU 2. Five alternating cohorts,
1000 samples per implementation per cohort. Go receives 100 excluded warmups. JVM receives
20000 for both return rows and 200000 for callable spawn. Launch, installation,
source compilation and warmup remain separate from measured payload calls.
All processes and cohorts remain evidence under normal host activity.

The verified scope is 3 GiB, high threshold 2 GiB, no swap. Validation wrappers use
heap 384 MiB/metaspace 256 MiB/code cache 128 MiB/CPU 2; measurement commands override the
effective heap to 512 MiB and CPU count to one with
`-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Actual wrapper contents,
commands and raw source/tool hashes are retained. Ordinary launcher defaults
are unchanged. There is no quiet-host admission or cohort filtering.

## Results

| Workload | Native Go ns | JVM ns | JVM/Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|---:|---:|---|
| eager_operator_returns | 46111.04740 | 3553.31280 | 0.077060 | 0.073488–0.080803 | yes |
| call_operand_returns | 45877.50620 | 3559.03360 | 0.077577 | 0.075868–0.079326 | yes |
| open_callable_spawn | 36676.02320 | 2275.42340 | 0.062041 | 0.044143–0.079934 | yes |

- `eager_operator_returns`: 100,500 warmup and 10,000 sampled checksums. Ratios: 0.079651, 0.072560, 0.075846, 0.078871, 0.078798.
- `call_operand_returns`: 100,500 warmup and 10,000 sampled checksums. Ratios: 0.078281, 0.076615, 0.075733, 0.078170, 0.079185.
- `open_callable_spawn`: 1,000,500 warmup and 10,000 sampled checksums. Ratios: 0.087545, 0.057261, 0.057236, 0.052130, 0.056020.

3/3 fresh rows qualify on this binary/profile. Qualification requires
every cohort ratio, the ratio of means and the upper paired descriptive 95% t
interval <=1.02. Each timed phase must have active guest JVMCI workload methods
and no compilation/invalidation event or intersecting compilation span within
its clock interval plus 2 ms. Dirty phases and misses remain in the review.
Historical qualifications and 132 older checksum rows do not transfer. These are
single-candidate/native windows; no paired old/new compiler speedup is claimed.

## Checked reporting and memory

`--compact-warmups` retains each complete process JSONL beside the primary report,
with source, label, cohort and raw hashes. Every warmup/sample checksum is checked;
only nonwarmup records remain in memory. Cohort merging no longer serializes and
reparses the complete record population. Default inline reporting remains available.
The largest measured benchmark scope peaked below 0.37 GiB; each independent
review peaked below 0.07 GiB, including the million-warmup spawn window.
Five unit controls verify equivalent measured means, warmup/sample failures,
allocation preservation and cohort summaries. The independent phase reviewer
streams every raw log again and compares all retained samples/boundary records.

Every heavy command is serialized through `v12/graal/run_bounded.py`, with verified
kernel limits and an 8 GiB host reserve. Resource reports include cgroup peaks and
OOM counters; absent fast-job counters are identified rather than treated as
zero process memory. Previous memory-pressure attempts remain separate evidence.

## Evidence and limits

Workspace: `/var/tmp/able-graal-expression-transfers-qutaul9f`. Selected inputs: source3.json; 5635 live/frozen
hashes; 18 changed/new inputs. Cold compiler rebuild is byte-identical. Each
`qualification/WORKLOAD` contains the primary report, raw records, JIT logs, phase
review, runner and informational host monitoring. Large files may have verified
`.gz` counterparts after cleanup; reconstruct copies outside sealed workspaces.

Full JVM: 1332 roots/3242 terminal passes, two skips. Each strict Go mode: 3264 passes,
three skips; all 1687 roots and 16 fixture batches covered. Frontends: 835 passes/one skip.
Corpus: 493/512 preserves every preceding 511 source/oracle/status entry; nine compile
failures, ten diagnostic cases and the 227-section normative review remain open.
The corpus keeps its Go-oriented oracles: several compile failures need static/runtime
or host-target review. Those entries remain unpassed; they are not a count of
missing language features. Unrelated nativeAOT/wrapper outcomes and retained prototype failures are reported
separately. Full language completeness and all-workload native parity are unfinished.

Design: [graalvm-eager-expression-transfers.md](../../design/graalvm-eager-expression-transfers.md).
