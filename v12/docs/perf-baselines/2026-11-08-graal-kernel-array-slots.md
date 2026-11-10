# Kernel Array slots: complete pipe versus native Go

Local session: 2026-11-08. The raw report records its UTC measurement date.
Selected compiler: `d10a408c145cfa8230e69f33e05f74305a0230e5a821cca2b0c5ed5f4952220e`.

| Implementation | Mean elapsed ns | JVM / Go |
|---|---:|---:|
| Standalone native Go | 200363.492 | 1.000000 |
| Able on GraalVM | 333399.014 | 1.663971 |

Per-cohort native ratios: [1.8631331545210792, 1.6200864594656457, 1.7668253688783475, 1.8322061354519006, 1.1134653952838334].
Paired descriptive 95% interval: [1.256211, 2.022075].
JIT-clean windows: True.
This row qualifies: False. Full v12 and universal warmed
<=1.02x acceptance remain unmet. No speed change is attributed to this semantic
increment or inferred from older compiler timings.

The Go source is authored directly in Go and built by ordinary native go build,
with GOFLAGS unset. It allocates/fills bytes, opens an OS pipe, starts a goroutine
writer, drains through EOF, closes/joins and sums the complete payload. The Able
program performs the corresponding complete work with a virtual-thread producer.
No Able-to-Go compiler baseline is used. Every warm and timed checksum is 8189175.

Five alternating process cohorts retain 4000 samples per lane/cohort. Each JVM
gets 320000 excluded warmups; each Go process gets 100. Raw verification counts:
1600500 warm and 40000 measured.
Every timed window has active regular level4 JVMCI guest entries. Initial
compilation, launch, warmup and steady calls remain separate.

The first JVM's 120-second timeout retained 285772 correct warmup records and
no measured JVM samples. The retry changes only its deadline to 240 seconds.
Its complete five cohorts, normal host activity, JIT logs and checksums remain;
no quiet-host gate or sample removal is used. The native-only/partial first
attempt remains separately unqualified.

Current exact-artifact JFR: `/var/tmp/able-graal-array-slots-06c7cxv9/profile/pipe.jfr`.
Current bytecode: `/var/tmp/able-graal-array-slots-06c7cxv9/profile/bytecode.stdout`.
Profile details: `/var/tmp/able-graal-array-slots-06c7cxv9/profile/details.stdout`.
The diagnostic runs 80000 warmup plus 40000 checksum-checked profile calls.
JFR observes 8239 samples, 3525 with guest frames; the latter include 3160
execution and 365 native samples. Leading execution locations are Futures.poll
BCI 6 (1498 samples) and the generated ArgumentProfile body BCI 878 (1187).
The generated class is defined at runtime and absent from the JAR. A direct
javap lookup failed and is retained. The pinned ArgumentCode transform prepends
8 bytes without changing original instruction bytes: generated 878 maps to
original $profileBody$run 870, the receiver load for Iterator.next. Futures.poll
BCI 6 checks activeTasks before the empty-registry return; it is not Thread.yield.
These are location observations, not elapsed-cost attribution.

Allocation stack reanalysis is retained in profile/stacks.stdout. One Object[]
sample attached to a NoSuchMethodError constructor carries about 53.5 GB of
estimated interval weight. It does not establish live allocation size, exception
allocation volume or time dominance. Buffer byte/short conversion, host checks,
source iterator behavior and polling require controlled attribution.

JFR uses the bounded 384 MiB Java wrapper and is not timing qualification.
Native samples, execution samples and allocation weights have distinct meanings;
frame shares do not establish elapsed-cost percentages. Scheduler quantum remains
1024 and no cancellation or yield checks were removed.

Evidence: `/var/tmp/able-graal-array-slots-06c7cxv9/qualification-pipe-retry/primary.json`, `/var/tmp/able-graal-array-slots-06c7cxv9/qualification-pipe-retry/review.json`,
`/var/tmp/able-graal-array-slots-06c7cxv9/qualification-pipe-retry/artifact-reach.json` and `/var/tmp/able-graal-array-slots-06c7cxv9/qualification-pipe-retry/graal-compiler-proof.json`.
Every measured JAR class/resource is pinned. Sources and toolchain are in
`/var/tmp/able-graal-array-slots-06c7cxv9/source.json` and `/var/tmp/able-graal-array-slots-06c7cxv9/identity.json`.
Compile/test wrappers do not wrap benchmark Java; its SDK executable and flags
are recorded in progress commands and the review. All work remains in the
verified 3 GiB/zero-swap scope. Pre-publication peak is 1.546 GiB; no OOM
observed. The raw record retains missing final-event samples and cleanup totals.
