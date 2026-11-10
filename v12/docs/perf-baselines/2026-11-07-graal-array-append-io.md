# Graal array append and IO application replay — 2026-11-07

Baseline: unchanged handwritten Go, compiled by ordinary native `go build`.
No Able-to-Go output is used for timing. This is a fresh three-application
replay on compiler SHA-256
`e854982605651487ba1fdfe5892a28a6df224a202e71c4be29705b107c6074c1`.

| Application | Native Go mean (ns) | Graal mean (ns) | Graal / Go | Upper descriptive 95% interval | Timed JIT windows clean | <=1.02x qualified |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Buffered channel, 65,536 transfers | 2,153,883 | 2,035,834 | 0.945192 | 0.963165 | Yes, 5/5 | Yes |
| Rendezvous channel, 2,048 transfers | 301,479 | 394,609 | 1.308910 | 1.463081 | No, 4/5 | No |
| Pipe stream, 65,536 bytes | 102,583 | 342,953 | 3.343170 | 3.472292 | Yes, 5/5 | No |

Five alternating process cohorts retain all samples and normal host activity.
Each implementation has 1,000 samples per cohort. JVM warmups are 15,000 for
buffered channels and 40,000 for the other rows; native Go has 100. Initial
compile/launch/install and recorded warmup are excluded. Allocation, blocking,
host IO, EOF drain and task joins inside `run` are timed. CPU affinity is CPU 0;
JVM processor count and Go `GOMAXPROCS` are one. Actual JVM commands use the SDK
binary and explicit `-Xbatch -Xms128m -Xmx512m` flags inside the 3 GiB scope.

The preceding compiler with original stdlib is also replayed for pipe streaming:
349,761 ns, or 3.409533x native Go, with clean JIT windows. The current/preceding
point ratio is 0.980536, with paired descriptive interval 0.945748–1.014871.
A reliable speedup is not established. Channel implementation code did not
change; the clean buffered result is a qualification, not an attributed speedup.

All 676,500 warmup and 35,000 measured checksums pass across the full replay,
including the preceding pipe control. Standalone Go sources/ELFs, all Graal
JARs, 35 raw process streams and recursive JIT event/span reviews are retained.
The rendezvous miss includes guest worker compilation in one timed window;
the pipe miss persists after clean warmup. Neither is admitted by averaging
with passing rows. No earlier scorecard is refreshed by these three rows.

Workspace: `/var/tmp/able-graal-stream-profile-h3zpcp2h`.
See each `qualification-*/primary.json`, `review2.json`, retained raw records,
`native-artifacts1.json`, `baseline-stdlib-source1.json` and `audit1.json`.
The pipe primary report's inherited wrapper metadata field does not wrap
benchmark Java; actual commands and `review2` document that distinction.

[Implementation and remaining gaps](../../design/graalvm-array-append-io.md).
[Validation record](../graal-array-append-io-2026-11-07.json).
Full v12 and application-wide <=1.02x acceptance remain incomplete.
