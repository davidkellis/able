# Open field writes — 2026-11-04

The final compiler qualifies the new field-mutation workload. Two unchanged
control workloads retain misses. Full v12 and universal warmed execution within
1.02× native Go remain unestablished.

Compiler SHA-256:
`b011e3bd19d6c2352060c0e17d8396f4e15f4ccfe26287fc84c4f4b0e7af98d0`.
The independent cold rebuild matches. Graal JDK 25.0.4, Go 1.26.5, one logical
CPU, `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Normal host activity is
allowed under the maintainer's instruction; there is no quiet-host admission.

| Workload | Able mean ns | Native Go mean ns | Mean ratio | Maximum cohort | Upper descriptive paired interval | JIT-clean | Qualified |
| --- | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Dynamic field writes, 10000 updates | 9308.464 | 32796.144 | 0.283828× | 0.399491× | 0.450008× | yes | yes |
| Dynamic result propagation, 64 iterations | 160.833 | 134.402 | 1.196659× | 4.871702× | 3.857013× | yes | no |
| Wrapped await, 1000 operations | 77493.002 | 119147.119 | 0.650398× | 1.195612× | 1.273544× | yes | no |

All 15 whole timed phases are clean under the existing ±2ms JIT clock margin,
including harness activity. Each cohort has compiled Able methods before timing.
Only one of three windows meets every cohort/interval gate. Two of three means
meet 1.02; the aggregate cannot conceal either failed window.

Five alternating paired cohorts are retained for every row. Field writes use
20000 excluded JVM warmups and 100 Go warmups per cohort, then 100 samples per
implementation. Result propagation uses 200000/100 warmups and 10000 samples;
wrapped await uses 50000/100 warmups and 10000 samples. All 1351500 warmup and
201000 sample payloads match their independent expected values. Launch, static
and dynamic compilation, installation and warmup are excluded from these warmed
ratios and remain in the raw records.

The new workload initializes a global from a private retained function, then
mutates its nominal field from a separately compiled extension. The native Go
program resets and increments an aliased struct field for the same count;
expected output is that count. There is no added per-operation Go bridge or
goroutine overhead. This qualifies mutation through that open boundary, not
general concurrent application throughput.

The result-propagation miss includes one 3.757274ms sample in a cohort whose
median is 71ns. Every sample remains in the mean and interval. A separate JFR/GC
diagnostic measured a 93.342ns mean, sampled only byte-array allocations during
its timed phase, and recorded both GC pauses before that phase. Sampling cannot
prove zero allocation; that separate run cannot attribute the earlier scored
tails and does not qualify the workload. Wrapped await's cohort/interval misses
also remain visible.

Earlier compiler3 measurements are retained separately: field writes qualified
at 0.327830×, result propagation missed at 1.228636× with a ForkJoinPool
compilation span crossing timing, and wrapped await qualified at 0.387059×.
The final Error-completion correction changed the compiler, so those results
do not substitute for the final table. Earlier namespace/kernel and 13/18
campaign qualifications likewise do not transfer. No timing window was discarded
or replaced by resampling.

All preceding 122 short checksum workloads pass on the final compiler, checking
244 warmup and 1220 sample payloads. All 318 preceding inputs are unchanged.
Their short timings remain unranked.

Raw root: `/var/tmp/able-graal-retained-values-vp6s1cio`.
Final timing: `qualification3/timing1-*/review-normal1.json`; earlier timing:
`qualification1`, `qualification2`; diagnostic: `propagation-profile1`.
The source closure is `source4.json`; validation is `checkpoint-summary5.json`.
Raw artifacts retain plans, native oracles, timestamped samples, JIT logs,
monitors, compiler images and every failed attempt.

See [implementation and remaining work](../../design/graalvm-open-field-writes.md)
and [checkpoint JSON](../graal-open-field-writes-2026-11-04.json).
