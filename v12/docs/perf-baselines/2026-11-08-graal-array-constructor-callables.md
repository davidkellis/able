# Constructor callable checkpoint: complete pipe versus native Go

Local session: 2026-11-08. Raw records retain UTC measurement timestamps.
Selected compiler: `005ca1af5b75115e58f34944575af7135c0ebaa9d77b90e13c9a32737775be40`.

| Implementation | Mean elapsed ns | JVM / Go |
|---|---:|---:|
| Standalone native Go | 101047.090 | 1.000000 |
| Able on GraalVM | 167990.304 | 1.662495 |

Per-cohort native ratios: [1.5146333182482847, 1.7345688932334138, 1.751768804667689, 1.555983608947984, 1.7598423568827781].
Paired descriptive 95% interval: [1.516647, 1.810072].
JIT-clean timed windows: True.
This row qualifies: False. Full v12 and universal warmed
<=1.02x remain unmet. No speed change is attributed to the correctness increment;
previous compiler/workload qualifications retain their original scope.

The reference is independently authored standalone Go built with native go build
and GOFLAGS unset. Both implementations allocate/fill 65536 bytes, open an OS
pipe, start a producer, drain through EOF, close/join and sum the entire payload.
Go uses a goroutine and Able a virtual thread. The checksum is 8189175 for every
warm/timed call. The complete selected generated JAR is measured directly;
emitted classes/resources and its virtual entry executor are individually pinned.

Five alternating process cohorts retain 4000 samples per lane/cohort. Each JVM
gets 320000 excluded warmups; each Go process gets 100. Verification counts:
1600500 warmups and 40000 measured calls. Every timed window has active regular
level4 JVMCI guest methods. Launch/compilation, warmup and steady execution are
separate. JVM warmup has a benchmark-only 240-second deadline; unit roots remain
at 59 seconds. Normal host activity and all cohorts remain, without busy-sample
removal or a quiet-machine gate. Intervals are descriptive, not universal bounds.

Raw report: `/var/tmp/able-graal-array-constructors-kpltzpeb/qualification-pipe/primary.json`.
Review: `/var/tmp/able-graal-array-constructors-kpltzpeb/qualification-pipe/review.json`.
JVMCI evidence: `/var/tmp/able-graal-array-constructors-kpltzpeb/qualification-pipe/graal-compiler-proof.json`.
Artifact reach: `/var/tmp/able-graal-array-constructors-kpltzpeb/qualification-pipe/artifact-reach.json`.
Handoff: `v12/design/graalvm-array-constructor-callables.md`.

A fresh exact-artifact JFR diagnostic uses 80000 excluded warmups and 40000
checksum-checked profile calls. It is separate from timing qualification.
Profile record: `/var/tmp/able-graal-array-constructors-kpltzpeb/profile.json`.
