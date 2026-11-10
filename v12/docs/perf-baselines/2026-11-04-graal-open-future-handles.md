# Open Future handle methods — 2026-11-04

Native handle polling qualifies at 0.281702× native Go after the declared
extended warmup. Field writes and result propagation also qualify on this
compiler. Wrapped await retains a cohort miss. Full v12 and universal 1.02×
native performance remain unestablished.

Compiler: `d3d4ed031d2a48d25ec972b1216a80719dd9c2923f1b0e088ba9f02c0a90bf47`.
An independent cold rebuild matches. Graal JDK 25.0.4, Go 1.26.5, one logical
CPU; `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Normal host activity
is permitted. All windows, cohorts, samples and JIT events remain retained.

| Workload and warmed scope | Able mean ns | Native Go mean ns | Ratio | Maximum cohort | Upper paired interval | JIT-clean | Qualified |
| --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Open Future polling, 10000 polls; 200000 JVM warmups | 17425.156 | 61856.770 | 0.281702× | 0.294037× | 0.297114× | yes | yes |
| Field mutation, 10000 updates; 20000 JVM warmups | 7286.592 | 24364.328 | 0.299068× | 0.385933× | 0.383652× | yes | yes |
| Result propagation, 64 iterations; 200000 JVM warmups | 96.549 | 116.301 | 0.830165× | 0.996030× | 1.003807× | yes | yes |
| Wrapped await, 1000 operations; 50000 JVM warmups | 88858.394 | 145470.163 | 0.610836× | 1.031127× | 0.985816× | yes | no |

The table covers four selected workloads, not representative application
coverage. Every row has five alternating paired cohorts and 100 excluded Go
warmups per cohort. Polling and field mutation use 100 samples per implementation;
propagation and await use 10000. Means alone do not qualify await: one cohort
exceeds 1.02. All 20 timed phases in the table are clean under the existing
whole-phase ±2ms JIT clock review, including harness activity. Compiled Able
methods precede timing in every cohort.

The polling workload retains one gated task in a runtime-defined nominal field
and inspects its handle from a separately compiled extension. Native Go polls
the corresponding task's completion channel. Both count the same Pending
observations and create one task during setup, with no task creation per poll.
This qualifies pending-handle inspection, not concurrent application throughput,
all Future states, or blocking IO.

The first valid polling window used 20000 JVM warmups and averaged 0.290129×.
Its five ratios and upper interval met 1.02, but one ForkJoinPool.runWorker
compilation spanned the timed phase: compilation ran from 16.479 to 16.973s,
while that phase ran from 16.603 to 16.617s. That window remains unqualified.
After inspecting those events, a separate plan increased fixed JVM warmup to
200000. Source, native oracle, sample/cohort counts and host policy stayed the
same. The resulting clean window is the first table row; the prior window was
not discarded or replaced by resampling. An earlier invalid setup reused a
global name and has no performance score; its failure remains separately.

Across all five valid windows, all 2452500 warmup and 203000 sample payloads
match independent expected values. Of those five windows, three qualify and
24/25 timed phases are clean. Three of the four selected workloads have a
qualifying current-compiler window; await remains unqualified. Earlier compiler
scores do not transfer, and no causal speedup is inferred from changed host
timings between windows.

All 123 short checksum workloads pass on this compiler, including the preceding
field-mutation workload: 246 warmup and 1230 sample payloads. All 322 preceding
inputs are unchanged. The new polling workload adds four frozen input files;
short timings remain unranked. Launch, compilation, installation and declared
warmup are excluded from warmed ratios and retained separately.

Raw root: `/var/tmp/able-graal-open-futures-z8k83sj9`. Controls:
`qualification1/timing1-*/review-normal1.json`; initial valid polling:
`qualification2`; extended-warmup polling: `qualification3`.
Source closure: `source2.json`; validation: `checkpoint-summary2.json`.
Plans, source/artifact identities, native references, checksums, timestamped
JIT logs, monitors, warmups and failed drafts remain available.

See [implementation](../../design/graalvm-open-future-handles.md) and
[checkpoint JSON](../graal-open-future-handles-2026-11-04.json).
