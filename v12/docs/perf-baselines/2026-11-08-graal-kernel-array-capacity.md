# Kernel Array capacity: complete pipe versus native Go

Local session: 2026-11-08. Raw records retain UTC timestamps.
Selected compiler: `ed72c06802ea17a5f96ee1f8e22ef6b9c49c4266d21f21b3bb1cd5eea945d591`.

| Implementation | Mean elapsed ns | JVM / Go |
|---|---:|---:|
| Standalone native Go | 100880.182 | 1.000000 |
| Able on GraalVM | 166120.177 | 1.646708 |

Per-cohort native ratios: [1.769502767738769, 1.564918256325489, 1.7576658890710304, 1.555584666253609, 1.5873564259888033].
Paired descriptive 95% interval: [1.513989, 1.780022].
JIT-clean timed windows: True.
This row qualifies: False. Full v12 and universal warmed
<=1.02x acceptance remain unmet. No speed change is attributed to this semantic
increment or inferred from older compiler timings.

The reference is independently authored Go compiled with ordinary native
go build and GOFLAGS unset. It allocates/fills 65536 bytes, opens an OS pipe,
starts a goroutine writer, drains through EOF, closes/joins and sums the entire
payload. Able performs the corresponding complete work with a virtual-thread
producer. No Able-to-Go compiler baseline is used. Every warm and timed checksum
is 8189175. The complete selected generated JAR is measured directly; emitted
classes, resources and the virtual entry executor are individually pinned.

Five alternating process cohorts retain 4000 samples per lane/cohort. Each JVM
gets 320000 excluded warmups; each native Go process gets 100. Verified counts:
1600500 warmups and 40000 measured calls. Every timed JVM window has active
regular level4 JVMCI guest methods. Launch, first compilation, warmup and steady
execution remain distinct. Initial warmup has a benchmark-only 240-second
deadline per JVM; unit roots remain at 59 seconds.

Normal host activity and all cohorts remain. There is no quiet-machine gate
or removal of busy cohorts. Descriptive intervals are not universal speed
guarantees. Other earlier workloads retain their original compiler scopes.
The previous JFR is not transferred as a current artifact profile.

Raw result: `/var/tmp/able-graal-array-capacity-r6ecv_dt/qualification-pipe/primary.json`.
Review: `/var/tmp/able-graal-array-capacity-r6ecv_dt/qualification-pipe/review.json`.
JVMCI evidence: `/var/tmp/able-graal-array-capacity-r6ecv_dt/qualification-pipe/graal-compiler-proof.json`.
Artifact reach: `/var/tmp/able-graal-array-capacity-r6ecv_dt/qualification-pipe/artifact-reach.json`.
Validation/handoff: `v12/design/graalvm-kernel-array-capacity.md`.
