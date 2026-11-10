# Concrete dynamic overloads — 2026-11-05

Concrete dynamic families now publish source names, select public declarations
with the ordinary matcher, and preserve caller-side spawn preparation. Required
result checks run after the body. A generated exact forwarding entry may retain
the selected body's closed bounded primitive task proof.

Full JVM: 1367 roots/3385 terminal passes, 2 skips. Each strict Go mode: 3290 passes/3 skips across all 1689 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All preceding IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus compatibility is 497/516, with
nine retained compile cases and ten unverified diagnostics. All previous 515
sources/oracles/statuses remain. Negative and Go-host fixture applicability still
needs normative review; the count is not full v12 conformance.

| Workload | Able / native Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|:---:|
| uncontextualized_results | 0.200750× | 0.186785–0.215233 | yes |
| eager_operator_returns | 0.077819× | 0.075593–0.080092 | yes |
| call_operand_returns | 0.079869× | 0.074206–0.085536 | yes |
| open_callable_spawn | 0.056683× | 0.053757–0.059639 | yes |
| foreign_provider | 0.200176× | 0.184614–0.217012 | yes |
| foreign_mixed | 0.163292× | 0.153440–0.173865 | yes |
| dynamic_generic_exports | 0.200165× | 0.192251–0.208433 | yes |
| dynamic_generic_open | 0.227637× | 0.210206–0.245297 | yes |
| imported_spawn_call | 0.000811× | 0.000580–0.001035 | yes |
| imported_spawn_generic | 0.185667× | 0.131354–0.237719 | yes |
| imported_spawn_open | 0.155041× | 0.103229–0.210937 | yes |
| dynamic_concrete_overloads | 0.187159× | 0.154227–0.226993 | yes |
| dynamic_concrete_open | 0.185294× | 0.153869–0.226787 | yes |
| dynamic_concrete_spawn | 0.000566× | 0.000439–0.000718 | yes |

All fourteen rows use compiler `4cd40682d7ed340c3a66aebbfe9936cad4cdba08bc92ac8ac3c16ecd1b65e55c`. Native Go receives
100 excluded warmups per cohort; the JVM uses the per-row 20,000 or 200,000
excluded warmups recorded in the JSON. Each of five paired cohorts retains 1,000
samples per implementation. Every warmup/sample checksum is checked; all timed
windows are reviewed recursively for JIT events and overlapping compilation.
Every cohort ratio, ratio of means, and upper descriptive interval meets 1.02.
Normal host activity is permitted and all cohorts are retained. The tiny pure
spawn row permits Graal to eliminate task machinery under the closed-body proof;
general tasks continue to use virtual threads. Launch and first compilation are
outside these warmed measurements and remain separately recorded.

The initial overload-spawn prototype missed the target (about 1.22×) and is
retained in qualification1. The proof-preserving prototype is in qualification2;
qualification3 contains all selected fresh rows. Earlier qualifications and the
older checksum-only workload inventory do not transfer to this compiler.

Three old test oracles suppressed post-body mismatch effects. Only their expected
stdout/counters and the associated diagnostic changed. Original failed batches
remain separate; all three affected full batches were rerun successfully.
The required repository wrapper and auxiliary native-Go AOT probe are recorded
separately in the JSON, including any pre-existing failures.

Validation is serialized under verified 3 GiB cgroups with zero swap and host
reserve. All selected build/test/timing jobs reported zero OOM events. Short
reporting commands can finish before sampling; their missing counters are
recorded separately and their zero sampled peak is not a memory measurement.
Session-owned caches and individually verified
compressed raw artifacts reclaimed 5.127 GiB.
All nine previous exact seals match. Full v12 and the overall warmed target remain
unfinished.

[Design](../../design/graalvm-dynamic-concrete-overloads.md) ·
[Machine-readable evidence](../graal-dynamic-concrete-overloads-2026-11-05.json)
