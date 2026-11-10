# Primitive append loops — 2026-11-08

The denominator is equivalent handwritten standalone Go compiled by ordinary
native go build, with GOFLAGS unset and GOMAXPROCS(1). Able-to-Go output is not
the performance reference. The application allocates/fills a 65536-byte payload,
creates an OS pipe, spawns a writer, reads through EOF, closes/joins and sums all
bytes. No payload construction, IO, concurrency or final reduction is excluded.

| Complete warmed application | Mean ns | Time / native Go |
|---|---:|---:|
| Handwritten native Go | 105429.294 | 1.000000 |
| Previous Graal compiler | 341790.540 | 3.241893 |
| Proved append loops | 217090.486 | 2.059110 |

Elapsed time decreases 36.4843%; all five paired trial/base ratios improve:
0.687150, 0.641470, 0.604708, 0.626873 and 0.618024. Their descriptive paired
95% t interval is 0.596227–0.675063. Trial/native cohort ratios are 2.102820,
2.107329, 1.929992, 2.059949 and 2.099601; their descriptive paired 95% interval
is 1.966722–2.153154. Every cohort remains above 1.02. The implementation and
application-wide target are not complete.

Five alternating cohorts retain 4000 samples per lane/cohort, 160000 excluded
warmups per JVM process and 100 native-Go warmups. All ten timed JVM windows are
clean for queued/in-progress compilation, nmethod publication, deoptimization
and traps, with a 2 ms review margin. The active compiled workload is verified.
All 1600500 recorded warmup checksums and 60000 timed checksums pass. The harness
also records its 1024 untimed phase prewarms per branch separately.

Java 25.0.4-graal uses -Xbatch, ActiveProcessorCount=1, a 128–512 MiB heap and
CPU 0 affinity. Normal background work is retained, as requested. Read-only work
monitoring does not filter cohorts or stop foreign jobs. Carrier holds and phase
labels remain unchanged from the prior whole-application protocol.

Timing inputs/compiler2/source2 are frozen before measurement. Final source3
adds only a separate regression file; every previous production input matches.
All final strict application class images, including the exact measured source,
match the timed version after normalizing only the cold compiler-path constant.
This supports the measured implementation scope without asserting a fresh timing
run of final compiler3. Fifteen initial application checksum smokes and five final
exact-input smokes are unranked. Buffered/rendezvous timings retain old scopes.

A separate diagnostic JFR run uses the same measured artifact, 160000 warmups
and 10000 samples; all 170000 checksums pass. Its 811 execution samples and 3408
allocation samples indicate construction/native push, host unsigned Array copies,
growth and scheduler/reduction work remain. Sampling weights do not establish
exact wall-time shares, bytes per application or partial-write amplification.
Count actual current read/write sizes before another copy optimization.

Raw benchmark and review records:

- `/var/tmp/able-graal-append-copy-v9668r5q/qualification-pipe2/primary.json`
- `/var/tmp/able-graal-append-copy-v9668r5q/qualification-pipe2/review2.json`
- `/var/tmp/able-graal-append-copy-v9668r5q/qualification-pipe2/effect2.json`
- `/var/tmp/able-graal-append-copy-v9668r5q/pipe-copy-reach2.json`
- `/var/tmp/able-graal-append-copy-v9668r5q/app-controls3/complete.json`
- `/var/tmp/able-graal-append-copy-v9668r5q/profile2/review.json` and `profile2/pipe.jfr`

Fresh validation, unchanged-input evidence, memory limits, cleanup, inherited
wrapper failures and open normative work are recorded in
`v12/docs/graal-primitive-append-2026-11-08.json` and `v12/design/graalvm-primitive-append-loops.md`.
Final seal audit: `/var/tmp/able-graal-append-audit-c64xlux5/verification1.json`.
