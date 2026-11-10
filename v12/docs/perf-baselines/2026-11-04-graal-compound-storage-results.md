# GraalVM compound storage results — 2026-11-04

Compiler `fd4fc3b1d4fec176eeb022aa5b9e575a4f406c7fd646c62a9228833a638c76aa` matches its frozen rebuild.
Raw evidence: `/var/tmp/able-graal-or-flow-p0vu5ylf`.
JDK 25.0.4-graal / Go 1.26.5; normal host activity is permitted.

| Current workload | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Result propagation | 0.606132 | 4/5 | 1.013980 | Unqualified |
| Indexed assignments | 1.552830 | 0/5 | 1.679282 | Unqualified |
| Checked field/local stores | 0.492512 | 5/5 | 0.546234 | Qualified |
| Open field writes | 0.215431 | 5/5 | 0.290074 | Qualified |
| Open returned field mismatches | 0.202536 | 5/5 | 0.206979 | Qualified |
| Open Future polling | 0.330848 | 5/5 | 0.403054 | Qualified |
| Wrapped await | 0.921087 | 5/5 | 0.966216 | Qualified |

5/7 windows qualify. Every row uses five alternating paired cohorts on CPU 2.
The indexed and propagation rows also run the preceding compiler in each cohort.
Their relative descriptive intervals cross 1, so neither establishes a compiler
speed change. No preceding score transfers and no earlier miss is erased.

JVM flags: `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.
Excluded JVM warmups/samples: indexed, checked stores and propagation
200000/10000; await 50000/10000; fields/polling 200000/100; mismatch 20000/100.
Native Go receives 100 excluded warmups per cohort. Counts, independent native
sources, expected outputs and the harness are unchanged. The untimed carrier
holds and whole-phase JIT review retain the preceding recipe; all samples remain.
The first failed preparation omitted sibling JDK tools and did not run timed
workloads. Its logs remain; the corrected qualification is a separate directory.

The selected compiler/native pairs have 5353500 warmup and 403000 sample
payloads. Including the preceding compiler in the two comparisons gives
7353500 warmup and 503000 sample payloads.
All match. All 35 selected phases are JIT-clean, with
active Graal-compiled workload/guest methods before sampling. Baseline phase
proofs and every compilation/invalidation review are retained separately.

A changed-input JFR diagnostic runs the propagation workload with one million
iterations, 2000 warmups and 1000 samples. All 3000 checksums match; mean is about
972us. Ninety-two of 98 execution samples have the generated specialized step
body as their first guest frame. No allocation samples occur in the sample
phase; Throwable statistics plateau at 71 in the recording. These observations
do not prove zero allocation. Virtual ThreadMXBean counters remain unsupported.
This instrumented larger-input recording is not native qualification.

All 128 short checksum rows pass, with 256 warmup and 1280 sample payloads;
their timings remain unranked. All preceding 341 benchmark inputs are unchanged.
Full v12, remaining representative application qualification and universal
warmed 1.02x remain unestablished.

[Validation](../graal-compound-storage-results-2026-11-04.json) and
[implementation/next steps](../../design/graalvm-compound-storage-results.md).
