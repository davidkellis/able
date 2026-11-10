# Open dynamic outcome consumers — 2026-11-03

Full v12 conformance and the universal warmed 1.02x native-Go target remain open.
Compiler: `e4ca994a2ac9ed605b9308e5248ece38f4e292c5d8b0c0bf4a5aa49741478741`. Evidence: `/var/tmp/able-graal-result-consumers1`.

Postfix propagation and direct match subjects now consume the producer's actual
semantic value. This repairs valid Result definitions that generated an illegal
JVM call-site name, and matches that requested a primitive from an Outcome.
Inference retains open scalar alternatives across redefinition. Required return
types use checked projections. Known static mismatches remain compile errors.
Returned Error/nil values, raised exceptions, pending Future handles and nested
Future/outcome boundaries retain their distinct behavior. No runtime codec or
nominal-name fast path was added.

All 1237 JVM roots pass or skip in four complete batches without short
mode: 2803 passing leaves, two specified skips, maximum leaf
18.16s. Independent cold builds match and scoped vet passes.
All 124 checksum workloads, fourteen static/dynamic prefixes and eight native
controls pass. All 324 benchmark inputs are closed; the preceding 321 are
unchanged. The 493-case corpus preserves all sources, oracles and statuses:
474 pass, nine compile errors, ten unverified diagnostics. Normative review is
still seventeen partial, 210 unverified, none complete.

Go interpreter/AST/fixture/stdlib sources are unchanged from the preceding full
passing reference suites (3199 leaves each). Both Go CLI modes fail all six new
original runtime-definition probes with an overload ambiguity; parity remains
unverified. The failures are retained. Three historical root evidence checks
still fail against the stale spec fingerprint. The first candidate's cold-cache
test exceeded its old ten-second compile limit; the selected test uses one
fifty-second budget while preserving every cache correctness check.

The new workload forwards typed Results with postfix propagation and handles
returns in a loop. Native Go uses equivalent value/error returns. Its oracle is
max(count,0)^2. Prefixes -3, 0, 1, 3, 8, 17 and 64 include failure inspection.
Timed calls use count 64 and successful results; failure performance is untimed.
Each complete window has five alternating paired cohorts and 10000 samples per
cohort, with 100 excluded native-Go warmups. Normal host activity is allowed.

| Excluded JVM warmups | JVM / Go mean | Maximum cohort | Upper interval | JIT-clean | Qualified |
|---:|---:|---:|---:|---|---|
| 100000 | 0.466437 | 0.786975 | 0.899005 | no | no |
| 200000 | 0.835560 | 1.048101 | 1.053777 | yes | no |

The first window compiled the harness in all timed phases. The second window
extends excluded warmup based on those logs; every first-window observation is
retained. Its JIT-clean mean is 0.835560x Go, but one cohort is 1.048101x and the
upper descriptive paired 95% interval is 1.053777x. Neither window qualifies.
All 1701000 payloads match their oracles; all ten phases contain Graal-compiled
Able methods before timing. No resampling or quiet-host gate is used.

Only this workload is timed on the selected compiler; 123 current checksum
workloads remain untimed. The preceding compiler's separately scoped 13/16
campaign remains at [kernel-pool measurements](2026-11-03-graal-kernel-callable-pool.md).
No qualification transfers between compilers.

Eight rebuildable caches and private scratch reclaimed 3.58 GiB apparent.
All 3938 preceding indexed artifacts and frozen source remain intact.

[Design](../../design/graalvm-open-outcome-consumers.md).
[Machine-readable validation](../graal-open-outcomes-2026-11-03.json).
