# GraalVM kernel import contracts — 2026-11-04

Compiler `8570b57962eeae4231f0cf5836d20220b58061660142d08085a31ffae2289e7d` matches the frozen cold rebuild.
JDK 25.0.4-graal / Go 1.26.5; normal host activity is permitted.
Raw selected evidence: `/var/tmp/able-graal-kernel-imports-c07yelht`.

| Current workload | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Indexed assignments | 1.696369 | 2/5 | 2.654241 | Unqualified |
| Result propagation | 0.899895 | 4/5 | 1.043746 | Unqualified |
| Wrapped await | 0.794375 | 5/5 | 0.923894 | Unqualified |
| Generic Apply identity | 0.170312 | 5/5 | 0.191190 | Qualified |
| Checked field/local stores | 0.567935 | 5/5 | 0.695998 | Qualified |
| Open field writes | 0.274769 | 5/5 | 0.353802 | Qualified |
| Open returned field mismatches | 0.340207 | 5/5 | 0.379181 | Qualified |
| Open Future polling | 0.361094 | 5/5 | 0.529938 | Qualified |

5/8 windows qualify. Remaining unqualified rows: index_assignments, dynamic_result_propagation, wrapped_await.
Every row retains five alternating paired cohorts on CPU 2. All cohorts and the
descriptive 95% paired interval upper must meet 1.02, and the whole phase must be
JIT-clean. Mean alone does not pass. No earlier compiler score transfers.
Wrapped await meets its ratio gates but remains unqualified: the fifth cohort
contains PrintStream.writeln invalidation/recompilation and compilation of
ByteBuffer.clear and BufferedWriter.newLine. The full window and its raw
0.794375x mean remain unqualified for steady-state execution.

JVM flags: `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.
Excluded JVM warmups/samples: indexed/propagation/checked stores 200000/10000;
await 50000/10000; generic Apply 20000/1000; fields/polling 200000/100;
mismatch 20000/100. Native Go receives 100 excluded warmups per cohort.
The preceding compiler also runs for indexed, propagation and await.
All 344 benchmark inputs, native references, counts, oracles and harnesses are
unchanged. Generic Apply uses explicit wrapping accumulation in both languages;
its native identity calls are allowed to inline/devirtualize normally.

Selected/native pairs retain 5454000 warmup and 413000 sample payloads. With the
three preceding-compiler comparisons: 7704000 warmup and
563000 sample payloads; all match. Active Graal-compiled guest/workload
methods precede every phase. 39/40 selected and 15/15 preceding phases
are JIT-clean. Every compilation/invalidation event and span is retained, with
2ms margins. JIT activity keeps its window unqualified; no phase is discarded.
All 129 short checksum workloads pass (258 warmup/1290 sample payloads), with
unranked timings. Full v12 and universal warmed 1.02x remain unestablished.

An earlier mixed-reference/long profile trial is unselected. Its eight paired
windows and source are sealed at `/var/tmp/able-graal-mixed-profiles-5plb12ue`.
Indexed mean: trial 1.113295x Go versus preceding 1.090500x; trial/preceding
1.020903, interval [0.847920,1.206053]. No gain is established. It passes 1301 JVM
roots/2994 terminal tests/two skips, corpus 485/504 and all 129 checksum rows;
200 parking calls through 100 fresh channel pairs also pass. Six trial windows
qualify their stated native gates, but none transfers to the selected compiler.
The two initial duplicated-label argv failures never started timed work; the
corrected indexed/propagation windows run separately. A checksum preparation
manifest lacked environment fields; its corrected run is separately retained.
The runtime/profile implementation was restored exactly before the import fix.

[Validation](../graal-kernel-import-contracts-2026-11-04.json) and
[implementation/next steps](../../design/graalvm-kernel-import-contracts.md).
