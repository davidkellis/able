# Dynamic namespace routing — 2026-11-04

The current compiler meets the warmed 1.02× native Go limit on the two workloads
below. This does not qualify the remaining workloads or establish full v12.

Compiler: `d5786f7d73f34c911beedbfaf47b95ad553e82178a03abc607f8ceaa8d83aa0d`.
Graal JDK 25.0.4. Normal-host measurements follow the maintainer's instruction
to continue normally: background build observations are informational, not an
admission requirement. Every planned and superseded attempt is retained.

| Workload | Able mean | Native Go mean | Ratio | Five cohort ratios | Descriptive paired 95% interval |
| --- | ---: | ---: | ---: | --- | --- |
| Runtime-defined relative namespace, 10000 iterations | 3754.382 ns | 5349.466 ns | 0.701824× | .8493, .6131, .7534, .6102, .6851 | .576580–.827890 |
| Immediately joined kernel calls, eight updates | 406.895 ns | 9688.714 ns | 0.041997× | .0636, .0393, .0423, .0367, .0252 | .024061–.058800 |

Both means, every cohort and both upper intervals meet 1.02. Whole timed phases
were reviewed for compilation/invalidation events, including harness activity,
with ±2ms boundary padding; both rows are clean. Each cohort also has compiled
Able methods before timing, retained in `compiled-before5.json`. Launch, installation, dynamic
compilation and warmup are excluded and retained in the raw records. The kernel
row exercises the previously proved immediate-join optimization, not general
channel/IO scheduling throughput.

Namespace: five cohorts, 20000 JVM warmups and 100 Go warmups per cohort, then
100 samples per implementation. All 100500 warmup and 1000 sample payloads equal
50065000. The independently implemented Go loop uses the same mutable bias and
iteration count. Dynamic installation is performed before measuring repeated
calls; its cold parser/compiler costs are still present in the raw artifacts.

Kernel: five cohorts, 200000 JVM warmups and 100 Go warmups per cohort, then
10000 samples per implementation. All 1000500 warmup and 100000 sample payloads
equal 36. The input and native oracle are unchanged from the preceding checkpoint.

Before the general primitive-global optimization, the namespace row missed at
1.070216× (upper paired interval 1.259757). An actual guest-body JFR profile
identified primitive global access. In a paired baseline/candidate campaign the
baseline was 1.020243× and candidate 0.663262× (candidate/base ratio of means
0.650102). Isolated candidate and promoted runs were 0.629516× and 0.807759×.
The final initializer-Error fix was followed by the two fresh measurements in
the table. Earlier results retain their compiler identities and never substitute
for the final rows. The initial invalid minified source attempt has no score.

All 122 preceding short checksum workloads also pass. Their 318 inputs are
unchanged; the short timings are unranked. The earlier 13/18 timing campaign is
historical evidence and does not transfer to this compiler. Full v12 still needs
normative section review and corpus/diagnostic reconciliation; representative
application timing and broad concurrency/native-host performance remain open.

Raw root: `/var/tmp/able-graal-package-routing-ibpy6kpk`.
Final rows: `qualification7/timing1-dynamic_namespace_routes/review-normal1.json`
and `qualification8/timing1-spawn_kernel_calls/review-normal1.json`.
The raw trees retain timestamped JVM logs, native reference records, every
warmup/sample checksum, compilation artifacts, plans, monitors and profiles.
Source closure: `source5.json`; validation: `checkpoint-summary5.json`.

See [implementation and remaining work](../../design/graalvm-dynamic-package-routing.md)
and [checkpoint JSON](../graal-dynamic-package-routing-2026-11-04.json).
