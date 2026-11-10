# Open member spawn and task-cost profile — 2026-11-04

The selected compiler implements caller preparation for open member and safe
member spawned calls. Full v12 and the universal warmed 1.02x requirement remain
unmet. This record measures the existing open-callable spawn/join workload;
new member-specific application performance has not been qualified.

Compiler: `52f0b09b2e3ee93921a812a6ea4f5597516b432c8ea1263b648baf834e37175d`.
Raw evidence: `/var/tmp/able-graal-member-results-5qs4055h/runtime-profile`.
Each payload launches and joins 100 callable tasks; checksum 5050. Native Go
uses ordinary goroutines, captured function/arguments and channel completion.
Its source is unchanged. Both JVM labels use the same compiler and inputs.

| Configuration | Mean time/payload | Ratio to native Go | Paired descriptive 95% t interval | Target |
|---|---:|---:|---|---|
| Native Go | 36,984 ns | 1.000000x | reference | reference |
| Default JVM | 45,461 ns | 1.229211x | 1.179539–1.280639 | miss in all five cohorts |
| JDK tracking disabled | 43,106 ns | 1.165530x | 1.099840–1.233890 | miss in all five cohorts |

The optional/default ratio is 0.948194, with paired interval
0.907913–0.989365. All five optional-profile cohorts are faster, about 5.2%
less time on this workload. This does not meet native Go or establish a gain
for other programs. Default scheduler/launcher policy remains unchanged.
The optional invocation is `java -Djdk.trackAllThreads=false -jar program.jar`.
The installed JDK source confirms this switches its root container from thread
tracking to counting; root-container enumeration then lists platform threads.
Able's own task registry and virtual-thread execution remain intact.

All ten JVM phases are free of compilation/invalidation and overlapping
compilation tasks across the complete timed windows plus a 2ms margin. Active
Graal guest workload methods are verified before every phase. Each independent
cohort excludes 200,000 JVM warmups and 100 native Go warmups, then measures
1,000 samples per implementation. All 2,000,500 warmup and 15,000 timed payloads
match the independent checksum. Warmup/settling/carrier holds, logging and output
are outside individual measured calls. All cohorts and ordinary background host
activity are retained; no quiet-host admission or interference-based rejection.

The preceding compiler's 5/11 timing qualifications and 132 checksum rows are
historical. They are not promoted to this binary. The full current workload
suite and representative concurrent/IO applications still need qualification.
See [design](../../design/graalvm-open-member-spawn.md) and
[validation](../graal-open-member-spawn-2026-11-04.json).

The preceding same-session checkpoint is separately sealed and remains historical.
Generic identity and generic spawn-block handle regressions pass on this revision;
all 319 affected JVM roots / 849 terminal cases pass before the fresh timings.
