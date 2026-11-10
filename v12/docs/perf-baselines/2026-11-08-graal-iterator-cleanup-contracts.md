# Iterator contract checkpoint: complete pipe versus native Go

Local session: 2026-11-08. Raw records retain UTC measurement timestamps.
Selected compiler: `235e987b55e0eb847c5edbf79864873086c245de2354a4bd27a492729cfd0dd9`.

| Implementation | Mean elapsed ns | JVM / Go |
|---|---:|---:|
| Standalone native Go | 101605.908 | 1.000000 |
| Able on GraalVM | 169748.962 | 1.670660 |

Paired cohort ratios: [1.761032101415811, 1.725768712153894, 1.7472459113777787, 1.5541225667257395, 1.5619692668253506].
Descriptive paired 95% interval: [1.542097, 1.797958].
Clean JIT windows: True; this row qualifies: False.
Full v12 and universal warmed <=1.02x remain unmet. No speed change is attributed
to this correctness increment; older compiler/workload qualifications retain scope.

The reference is independently authored standalone Go built with ordinary native
go build and GOFLAGS unset. Both implementations allocate/fill 65536 bytes, open
an OS pipe, start a producer, drain through EOF, close/join and checksum the
complete payload. Go uses a goroutine; Able uses a virtual thread. Every warm
and timed call checks checksum 8189175. The direct selected JAR and every emitted
class/resource are pinned, including its virtual entry executor.

Five alternating process cohorts retain 4000 samples per lane/cohort. Each JVM
gets 320000 excluded warmups; Go gets 100. Verification checks 1600500
warmups and 40000 measured calls. Every timed window has active regular
level4 JVMCI guest methods. Launch/compilation, warmup and steady calls remain
separate. Benchmark-only JVM deadlines are 240 seconds; test roots remain 59s.
Normal host activity and every cohort remain; no busy-sample or quiet-host gate.
Intervals describe these cohorts and are not universal performance bounds.

The prior JAR's allocation/copy diagnostics report approximately 666 KB per
64 KB payload, one write and 17 reads including EOF. They do not establish
elapsed-time attribution. They use a different pinned artifact and are not
qualification of this compiler. Public Java u8 mapping and required copies stay.

Raw report: `/var/tmp/able-graal-iterator-costs-blcenmd7/qualification-pipe/primary.json`.
Review: `/var/tmp/able-graal-iterator-costs-blcenmd7/qualification-pipe/review.json`.
JVMCI evidence: `/var/tmp/able-graal-iterator-costs-blcenmd7/qualification-pipe/graal-compiler-proof.json`.
Artifact reach: `/var/tmp/able-graal-iterator-costs-blcenmd7/qualification-pipe/artifact-reach.json`.
Diagnostic records: `/var/tmp/able-graal-iterator-costs-blcenmd7/baseline-diagnostics.json`,
`/var/tmp/able-graal-iterator-costs-blcenmd7/copy-diagnostics/measure.stdout`.
Handoff: `v12/design/graalvm-iterator-cleanup-contracts.md`.
