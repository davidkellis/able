# GraalVM checked assignment measurements — 2026-11-04

Selected compiler:
`92d498298c40b1e7547ca42224b2f7cbe7b250bd53ee06d558b61fffebcd5380`.
Cold frozen rebuild matches. Raw evidence:
`/var/tmp/able-graal-checked-stores-9agwbf2j`.
JDK 25.0.4-graal / Go 1.26.5; normal host activity is allowed.

| Workload/window | Able / Go mean | Cohorts ≤1.02 | JIT-clean phases | Disposition |
|---|---:|---:|---:|---|
| Checked field/local assignments, base | 0.600979 | 4/5 | 5/5 | Unqualified: cohort and interval misses |
| Open pending-Future polling | 0.135268 | 5/5 | 5/5 | Qualified |
| Open field writes | 0.187049 | 5/5 | 5/5 | Qualified |
| Result propagation | 0.619343 | 5/5 | 5/5 | Qualified |
| Wrapped await | 0.835299 | 5/5 | 5/5 | Qualified |
| Returned open-field mismatches | 0.219366 | 5/5 | 5/5 | Qualified |
| Checked assignments, longer study | 0.346004 | 5/5 | 5/5 | Qualified; base miss retained |

Each window uses five paired alternating cohorts and 100 excluded native Go
warmups per cohort. JVM base warmups: checked/mismatch 20000, polling/fields/
propagation 200000, await 50000. Base samples: checked/polling/fields/mismatch
100 per cohort, propagation/await 10000. Guest counts are 10000 except propagation
64 and await 1000. Field warmup was raised from the preceding checkpoint's
20000 before this campaign to address its retained runWorker compilation spans.
All guest sources and independent Go oracles are unchanged across these windows.

Checked base paired ratios: 0.615173, 0.515299, 2.154267, 0.158568, 0.557950;
descriptive paired 95% t interval [-0.165393, 1.765896]. A 3.564974ms JVM call
dominates one 100-sample mean; median 16.4965us. A different native Go cohort
contains a 5.270464ms call. These calls remain timed and no cause is inferred.
The follow-up was declared after inspecting the base raw records: 200000 JVM
warmups and 10000 samples per cohort, with the same guest count and compiler.
Its paired ratios are 0.322707, 0.322166, 0.434747, 0.324127, 0.324930; interval
[0.283936, 0.407535]. The harness is unchanged, but its periodic 20ms hold occurs
every samples records, so the cadence changes with the sample count. This study
does not erase the short-window miss or establish a compiler speedup.

The independent Go checked-store control rejects the same two String writes
without modifying the typed field/local, counts the returned failures, performs
both successful increments and checks 4*n. The generated JVM uses shared native
nominal/binding stores; no rule recognizes its Counter type or benchmark.

All seven selected-compiler windows retain 4453500 excluded warmup and 304000
sample checksums, all matching. All 35 sample phases have earlier Graal-compiled
guest methods and no compilation/invalidation events or spans overlapping the
phase with a 2ms margin. Harness/library events are included. Flags remain
`-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`; actual commands and CPU
affinity are retained. Launch, dynamic installation, compilation and first
execution remain separately recorded. Untimed carrier holds and output use the
existing harness. Normal background work is informational, not an admission gate.

The intermediate compiler `36b127fa...1fb68d` has six separately retained base
windows: checked 0.482738x, polling 0.272754x, fields 0.228540x, propagation
0.758997x, await 0.721438x and mismatch 0.225083x. Await retains a 1.128885x
cohort and 1.038339 interval upper bound and does not qualify. Those measurements
do not transfer to the selected compiler. No earlier checkpoint qualification
transfers either.

Virtual ThreadMXBean allocation records are unsupported (-1). The separate JFR
recording is diagnostic only: 10000 sample checksums match, but observed mean
543372ns, 443 GC pauses and sampled FieldValue/MessageError/Outcome allocations
show materially different instrumented execution. ThrowableTracer frames occur
in sampled stacks. Its roughly 16.08GB allocation weight is a sampling estimate,
not exact bytes or evidence explaining the earlier uninstrumented pause. The
initial recording omitted compiler discovery and failed during installation;
its failed setup is retained alongside the corrected diagnostic.

All 126 short checksum workloads pass; all preceding 330 inputs remain unchanged
and four new checked-assignment inputs bring the scope to 334. Their short
timings are unranked. Most workloads and representative applications still lack
current qualified measurements. Full v12 conformance and universal 1.02x remain
unestablished.

[Validation](../graal-checked-assignment-stores-2026-11-04.json) and
[semantics/next steps](../../design/graalvm-checked-assignment-stores.md).
