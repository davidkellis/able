# Call operand transfers: warmed performance

Date: 2026-11-04. Selected compiler:
`2c125992c73517301a430641ef73d45c3593280a3979768b0f427b0ade047182`.
Full v12 and universal warmed <=1.02x native Go remain unmet.

## Workloads and measurement

`call_operand_returns` defines an integer loop at runtime through Package.def.
Its increment function returns from its second call argument, so the target
function is never called. The first argument is a pure read. Native Go uses the
equivalent direct return and ordinary int64 loop, with no artificial boxing or
call overhead. Count 100000; expected checksum 5000050000. Python independently
computes the signed-i64 wrapping arithmetic-series result. No workload-specific
compiler rule was added.

`open_callable_spawn` is unchanged: a runtime-defined factory transports a closed
integer callable, spawns 100 calls and observes their results. Checksum 5050.
Unknown, parking or stateful bodies retain JVM virtual threads; this row tests
closed pure body proofs and cannot establish general scheduler throughput.

Oracle GraalVM 25.0.4 and Go 1.26.5, Linux amd64, CPU 2. Five alternating cohorts,
1000 timed calls per implementation/cohort, every cohort retained under normal
host activity. Native Go gets 100 excluded warmups; JVM gets 20000 for the new
row and 200000 for callable spawn. Launch, dynamic install/compilation and JIT
warmup are excluded and recorded separately. Short pilot timings are unranked.

Every heavy process runs in the verified 3 GiB scope with zero swap. The Java
wrapper supplies heap 384 MiB, metaspace 256 MiB and code cache 128 MiB. The
measurement flags explicitly override the effective heap to 512 MiB and processor
count to one: `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Wrapper contents,
commands and native builds are retained. These are recorded validation profiles;
the ordinary launcher is unchanged. No quiet-host admission or cohort filtering.

Per-call clocks are correlated with JIT log epochs. Compilation/invalidation events
and complete compilation spans are checked with a 2ms margin. Each phase must
have active guest JVMCI workload methods. Qualification requires clean phases,
every cohort ratio <=1.02, ratio of means <=1.02 and the upper descriptive paired
95% t interval <=1.02. All phases, including dirty ones, remain evidence.

| Workload | Native Go ns | JVM ns | JVM/Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|---:|---:|---|
| call_operand_returns | 47319.40820 | 3817.62040 | 0.080678 | 0.073993–0.087404 | yes |
| open_callable_spawn | 40683.99460 | 2189.24360 | 0.053811 | 0.044737–0.064241 | yes |

- `call_operand_returns`: 100,500 warmup and 10,000 sampled checksums. Cohort ratios: 0.082974, 0.075979, 0.076516, 0.089000, 0.079022.
- `open_callable_spawn`: 1,000,500 warmup and 10,000 sampled checksums. Cohort ratios: 0.041484, 0.056843, 0.059357, 0.053403, 0.061359.

2/2 newly measured rows qualify for this binary and profile. Historical
qualifications and the 132 earlier checksum rows do not transfer. Remaining
workloads, checked index/result transport, wrapped await, mutation, parking and
concurrent/IO applications need fresh work. No compiler-to-compiler gain is claimed
from these single-candidate/native windows.

## Evidence and limits

Workspace: `/var/tmp/able-graal-operand-transfers-9ba88070`. Each `qualification/WORKLOAD` contains the runner,
phase analyzer inputs, `primary.json`, `review1.json`, raw output and JIT logs.
`resource-summary5.json` and the per-job resource reports record limits, observed
peaks, exits and event counters. The reusable runner is `v12/graal/run_bounded.py`.
Its actual-kernel-limit, exit-status and descendant-deadline controls pass.

Sources and the byte-identical cold rebuild bind these measurements to the selected
compiler. Source5 adds only the memory tool to source4; compiler/tests/fixtures
remain source3. Source4 adds only the three new benchmark files. The full exec
corpus is 492/511; nine compile failures and ten diagnostic cases remain. Neither
this corpus nor two timing rows establish full 227-section normative coverage.

The callable-spawn report assembly was stopped under memory.high pressure after
all ten measured processes had completed. The streaming reconstruction verifies
all 1,000,500 warmup and 10,000 sample checksums directly from raw JSONL, and the
phase reviewer independently repeats that verification. The same samples and JIT
logs are retained; no process, cohort or sample was discarded. Reconstruction
peaked at about 93 MiB and review at about 67 MiB. The stopped assembly attempt
remains available. Java install/clock/settle records remain; the source-compile wall
time was not recovered and is explicitly absent rather than invented.

Session-owned cache cleanup retains raw files in verified archives; large reports
may have `.gz` counterparts with recorded decompressed hashes. Reanalysis uses
fresh wrappers/temp paths and copies decompressed outside sealed workspaces.
Earlier checkpoints, failed attempts and every cohort remain intact.

Design: [graalvm-call-operand-transfers.md](../../design/graalvm-call-operand-transfers.md).
