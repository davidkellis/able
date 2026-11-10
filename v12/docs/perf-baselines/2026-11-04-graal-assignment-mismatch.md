# GraalVM returned-assignment mismatch measurements — 2026-11-04

Compiler: `dd21dc7fbabfb0d78b4eeda6b14b58c684acc37bd721cd0974d0cbd72eee8562`.
Cold frozen rebuild matches. Raw evidence:
`/var/tmp/able-graal-assignment-failures-eu0ymqjo`.
JDK 25.0.4-graal / Go 1.26.5. Normal host activity is allowed, as requested.
All windows and cohorts remain; prior compiler qualifications do not transfer.

| Workload | Able / Go mean | Cohorts ≤1.02 | JIT-clean phases | Disposition |
|---|---:|---:|---:|---|
| Open pending-Future handle polling | 0.280802 | 5/5 | 5/5 | Qualified |
| Returned field mismatch + successful increment | 0.203691 | 5/5 | 5/5 | Qualified |
| Open field writes | 0.145923 | 5/5 | 3/5 | Unqualified: runWorker compilation spans |
| Result propagation | 0.705780 | 3/5 | 5/5 | Unqualified: cohort and interval misses |
| Wrapped await | 0.605655 | 5/5 | 4/5 | Unqualified: harness compilation/invalidation |

Every row uses five paired alternating cohorts and 100 excluded native Go
warmups per cohort. JVM warmups: polling and propagation 200000, field writes
and mismatch 20000, await 50000. Samples per cohort: 100 for polling/field/
mismatch and 10000 for propagation/await. Guest counts: 10000, 10000, 10000,
64 and 1000 respectively. All 2452500 excluded warmup and 203000 sample payloads
match. Launch, definition, compilation and first execution are separately
retained by the benchmark adapters. Execution and allocation costs remain timed.

Graal flags remain `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`;
CPU-affinity selection and actual process commands are in each primary report.
Untimed carrier holds, clock correlation and recursive whole-phase JIT review
are unchanged from the preceding harness. Compiled Able methods precede samples
in all 25 phases. JIT events include harness/library activity with a 2ms margin;
no overlapping activity was discarded because it was outside the guest method.

Polling paired ratios: 0.215276, 0.384841, 0.278689, 0.286200, 0.277837;
descriptive 95% paired t interval [0.212892, 0.364246]. Mismatch paired ratios:
0.356110, 0.163923, 0.291265, 0.118105, 0.337765; interval [0.121135, 0.385732].
The new independent Go control performs checked field conversion, returns a
failure for the incompatible String, leaves the counter unchanged, and performs
the same successful increment. No compiler rule recognizes the benchmark or
its nominal counter type.

Field phases 0 and 2 overlap ForkJoinPool.runWorker compilation. Propagation
retains 6.556996x and 1.126546x cohort misses, with interval upper bound 5.130440x.
Await phase 2 contains PrintStream.writeln invalidation and ByteBuffer.clear /
BufferedWriter.newLine compilation. The respective passing overall means do not
qualify these rows. No quiet-host admission or outcome-based resampling was used.
No causal performance gain is inferred from variation across checkpoints.

All 125 short checksum workloads pass with 250 warmup and 1250 sample payloads;
all 326 preceding inputs are unchanged and four new inputs bring the scope to
330. Those short timings are unranked. The initial polling command-line driver
mistake never executed the guest and remains alongside its corrected result.

Validation and complete ratios:
[checkpoint JSON](../graal-assignment-mismatch-2026-11-04.json).
Semantics and remaining work:
[design record](../../design/graalvm-assignment-mismatch.md).
Full v12 conformance and universal 1.02x remain unestablished.
