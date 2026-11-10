# Warmed JVM resolution/scheduler measurements

Date: 2026-10-24

The completion gate remains open: six of eleven rows exceed 1.02 native Go time.
All raw samples, including pauses and outliers, are retained. These kernels are
boundary evidence; representative application parity is not established.

Five alternating cohorts use ten warmups and ten measured samples per process.
All 2,200 warmup and 2,200 measured results match independently computed checksums.
Source compilation, initial definition, process startup, and recorded warmups are
outside measured time. Current and queued artifacts run on virtual threads; the
platform control retains the preceding platform-thread entrypoint. Exact flags,
toolchain versions, sources, artifact hashes, and per-process timings are in JSON.

| Workload | Native Go ms | Current JVM ms | Current / Go | Queued / Go | Platform / Go | <=1.02 |
|---|---:|---:|---:|---:|---:|:---:|
| arithmetic | 2.6260 | 2.5937 | 0.98771 | 1.00032 | 0.99878 | pass |
| array | 1.3678 | 2.1816 | 1.59493 | 1.57434 | 1.59156 | MISS |
| bool_array | 3.5295 | 2.8635 | 0.81132 | 0.80949 | 0.81739 | pass |
| text_array | 3.1572 | 3.6373 | 1.15206 | 1.14923 | 1.17162 | MISS |
| wide_array | 5.4894 | 8.7354 | 1.59132 | 1.58748 | 1.58178 | MISS |
| wide_bool_array | 2.0089 | 1.3647 | 0.67933 | 0.67354 | 0.67677 | pass |
| wide_text_array | 3.4427 | 4.5868 | 1.33233 | 1.35475 | 1.34605 | MISS |
| text | 10.8092 | 3.5112 | 0.32484 | 0.32529 | 0.31803 | pass |
| float_arithmetic | 1.1679 | 1.5909 | 1.36218 | 1.35621 | 1.36782 | MISS |
| spawn_roundtrip | 3.5735 | 0.8825 | 0.24694 | 5.49813 | 14.75537 | pass |
| spawn_yield | 4.4636 | 25.9367 | 5.81075 | 5.92557 | 12.39382 | MISS |

`spawn_roundtrip` permits eager execution only after proving a closed, pure,
bounded body. `spawn_yield` cannot use that optimization and measures actual
asynchronous task scheduling with a matched Go `runtime.Gosched()`. It remains
a miss. No future-status/value completeness or full concurrency claim follows.

JVM allocation counters do not support these virtual threads: raw values are
`-1`, and the aggregate is `null`. They are not zero-allocation measurements.
The platform counter measures only its calling thread; Go reports total bytes.
Those are different scopes and cannot establish whole-runtime allocation parity.

The direct-counter control slowed single-task kernels. The switch-point guard
restored their prior range before asynchronous spawning. A removable thread-pool
queue was slower than the fork/join candidate in its five paired cohorts; both
were rejected in favor of the narrower pure-task optimization. Pilot JSON files
preserve these experiments and all their outliers. Native source changed when
the yielding row was added; compare implementations within a report, not ratios
across reports with different native binaries.

The full v12 conformance and representative application performance gates remain
open. Current exec corpus: 94/286 passes; no preceding-pass regressions.
