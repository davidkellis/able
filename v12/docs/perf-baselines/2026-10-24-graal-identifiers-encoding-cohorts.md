# Warmed JVM identifier/source-encoding measurements

Date: 2026-10-24

Six of eleven rows still exceed 1.02 native Go time. This is kernel evidence,
not representative application parity or full v12 coverage.

Five cohorts run ten warmups followed by ten timed samples per process. All
1,100 warmup and 1,100 timed checksums pass independent expected values. Source
compilation, first dynamic definition, process startup, and recorded warmups are
outside measured time. Exact JVM flags, source/binary/JAR hashes, toolchain
versions, raw pauses, and per-process means are retained in JSON.

| Workload | Go ms | JVM ms | JVM / Go | <=1.02 |
|---|---:|---:|---:|:---:|
| arithmetic | 2.6374 | 2.5968 | 0.98459 | pass |
| array | 1.3445 | 2.1462 | 1.59629 | MISS |
| bool_array | 3.6480 | 2.8887 | 0.79185 | pass |
| text_array | 3.1014 | 3.5866 | 1.15644 | MISS |
| wide_array | 5.4486 | 8.5809 | 1.57490 | MISS |
| wide_bool_array | 2.0043 | 1.3473 | 0.67222 | pass |
| wide_text_array | 3.4065 | 4.6166 | 1.35521 | MISS |
| text | 10.8817 | 3.5281 | 0.32422 | pass |
| float_arithmetic | 1.1509 | 1.5930 | 1.38413 | MISS |
| spawn_roundtrip | 3.5085 | 0.8387 | 0.23904 | pass |
| spawn_yield | 4.4282 | 25.6632 | 5.79545 | MISS |

The pure spawn row can evaluate a closed, pure, bounded task eagerly. The
yielding spawn row uses actual asynchronous scheduling and a matched native
Go `runtime.Gosched()`, and remains a miss. Neither row proves complete Future
semantics. Virtual-thread allocation data is unavailable (-1/null), not zero.

Previous measurements were not relabeled as results of this compiler. Earlier
five-cohort previous/current and rejected scheduler pilots remain separate.
Current conformance is 95/287: one new fixture passes, all preceding 94 passes
remain green, and missing/unverified cases still prevent completion.
