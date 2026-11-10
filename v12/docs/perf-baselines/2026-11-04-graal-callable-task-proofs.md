# Transported pure callable task performance

Date: 2026-11-04. Selected compiler:
`e7c3a077eb063476aa13b81d8dbc415e832a7442ecaa89873fe5eb561326bfea`.
Previous compiler: `52f0b09b2e3ee93921a812a6ea4f5597516b432c8ea1263b648baf834e37175d`.
Full v12 and universal warmed <=1.02x native Go remain unmet.

## Workload and measurement

`open_callable_spawn` defines a factory at runtime, transports its closed integer
lambda through an open callable boundary, spawns 100 calls and observes their
results. Expected checksum: 5050. Native Go retains the equivalent goroutine/Future
work. Both Able and Go workload sources and independent expected results are
unchanged. There is no compiler branch for this workload or a named container.

Oracle GraalVM 25.0.4 and Go 1.26.5, Linux amd64, CPU 2. Both compilers use identical
default profiles: `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`, with
compilation logging. No optional JDK all-thread tracking change is applied.
Each window has five alternating cohorts, separate processes and recorded excluded
warmup. Epoch/nanotime correlation and a 2ms margin check compilation/invalidation
events and complete compilation spans. Active guest JVMCI workload methods are
verified before each timed phase. Carrier holds and record output are untimed.

Normal host activity is retained as requested. Monitoring is informational;
no busy-host cohort is rejected. Startup, dynamic compilation and JIT warmup are
outside the warmed runtime claim.

| Retained window | JVM warmups per process | Samples per implementation/cohort | Current/native ratio | Paired descriptive 95% interval |
|---|---:|---:|---:|---:|
| First | 200000 | 1000 | 0.045649 | 0.024625–0.072483 |
| Longer | 500000 | 10000 | 0.064950 | 0.047187–0.083172 |

Native Go receives 100 excluded warmups per process. The first window verifies
2,000,500 warmup and 15,000 sampled checksums. Every current-compiler phase is
JIT-clean, so its candidate/native target passes. One old-compiler phase contains
JIT activity; that window does not qualify a compiler-to-compiler speedup.

The longer window was declared to extend warmup and sample count after that old
phase. It retains every cohort and verifies 5,000,500 warmup and 150,000 sampled
checksums. All ten JVM phases are clean. Mean payload times:

| Implementation | Nanoseconds | Ratio to native Go |
|---|---:|---:|
| Native Go | 36328.05742 | 1 |
| Previous compiler | 45170.81380 | 1.243414 |
| Selected compiler | 2359.50116 | 0.064950 |

Selected/native cohort ratios: 0.054230, 0.060938, 0.056244, 0.064374, 0.090110.
All five, the ratio of means and the upper descriptive interval are <=1.02.
Selected/previous ratio: 0.052235, with paired interval 0.039601–0.064770.
This comparison qualifies for this workload and these flags. Child-first
completion applies only to compiler-proved closed bounded pure bodies; unknown
or blocking task bodies still run on virtual threads.

The earlier compiler1 pilot is unranked and remains separate. The older optional
JDK tracking-profile experiment remains historical; no launch default changes.
Historical 5/11 qualifications and 132 checksum smokes are not transferred to
this binary. Remaining workloads, mutable tasks and concurrent/IO applications
need fresh qualification. A fast pure task row cannot establish general task
scheduler throughput or full language completeness.

## Evidence

Workspace: `/var/tmp/able-graal-callable-proofs-zs5ogq3s`.
Each `qualification{1,2}/open_callable_spawn` contains primary records, raw process
output, JIT XML, monitor observations, runner and phase-review logs.
`qualified-open-spawn{1,2}.json` adds the active guest checks and distinguishes
candidate/native qualification from paired compiler qualification.
`qualify-callable-timing.py` reproduces the latter checks. Source manifests and
byte-identical cold compiler builds bind the measurements to the selected inputs.

Large files may have verified `.gz` counterparts after session-only cleanup;
the cleanup index records decompressed hashes. Reanalysis uses fresh temp/cache
paths and copies decompressed outside the frozen workspace. Earlier sealed
checkpoints, including failed/unqualified windows, remain untouched.

Design and validation limits:
[`graalvm-callable-task-proofs.md`](../../design/graalvm-callable-task-proofs.md).
