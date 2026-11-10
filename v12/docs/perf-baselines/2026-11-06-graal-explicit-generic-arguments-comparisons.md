# Explicit generic arguments and comparison parsing — warmed performance

Date: 2026-11-06

All 31 selected rows qualify on compiler SHA-256 `109a304c723f6bfd03d9c877f64fadbbd4e5ae21a6d3cbe8aeaf3dbc2e93d438`.
The gate is warmed Able time / matched native Go time <=1.02 for every row,
every cohort and the upper paired descriptive 95% interval. Initial compilation,
launch and warmup are excluded from samples and retained in the raw reports.
This finite selection does not establish full v12 or universal native-Go parity.

| Workload | Mean ratio | Paired 95% interval | Worst cohort | JVM warmups | Samples/cohort |
|---|---:|---:|---:|---:|---:|
| uncontextualized_results | 0.182127 | 0.144609–0.228343 | 0.224675 | 20000 | 1000 |
| eager_operator_returns | 0.078916 | 0.071848–0.086004 | 0.088445 | 20000 | 1000 |
| call_operand_returns | 0.077520 | 0.073817–0.081263 | 0.082123 | 20000 | 1000 |
| open_callable_spawn | 0.061249 | 0.054624–0.068019 | 0.067243 | 200000 | 1000 |
| foreign_provider | 0.203003 | 0.197288–0.208827 | 0.211243 | 20000 | 1000 |
| foreign_mixed | 0.162392 | 0.154950–0.169973 | 0.169837 | 20000 | 1000 |
| dynamic_generic_exports | 0.204337 | 0.193030–0.215702 | 0.217209 | 20000 | 1000 |
| dynamic_generic_open | 0.215587 | 0.205019–0.226548 | 0.225187 | 20000 | 1000 |
| imported_spawn_call | 0.000661 | 0.000465–0.000871 | 0.000937 | 200000 | 1000 |
| imported_spawn_generic | 0.158856 | 0.136634–0.181512 | 0.189712 | 200000 | 1000 |
| imported_spawn_open | 0.145629 | 0.128697–0.163379 | 0.168365 | 400000 | 1000 |
| dynamic_concrete_overloads | 0.201847 | 0.192101–0.212121 | 0.212557 | 20000 | 1000 |
| dynamic_concrete_open | 0.221672 | 0.213942–0.229509 | 0.229841 | 20000 | 1000 |
| dynamic_concrete_spawn | 0.000444 | 0.000266–0.000696 | 0.000769 | 200000 | 1000 |
| retained_generic_call | 0.198318 | 0.144572–0.269803 | 0.260739 | 20000 | 1000 |
| retained_overloaded_call | 0.227220 | 0.206127–0.248265 | 0.254684 | 20000 | 1000 |
| retained_spawn_call | 0.000638 | 0.000578–0.000703 | 0.000703 | 200000 | 1000 |
| generic_member_spawn | 0.007146 | 0.003735–0.011089 | 0.010801 | 200000 | 1000 |
| generic_member_typed | 0.005790 | 0.005693–0.005890 | 0.005854 | 200000 | 1000 |
| generic_member_worker | 0.145221 | 0.141601–0.148888 | 0.149296 | 400000 | 1000 |
| dynamic_method_call | 0.216720 | 0.206754–0.226957 | 0.227484 | 20000 | 1000 |
| dynamic_method_bound | 0.194037 | 0.171851–0.218871 | 0.213329 | 20000 | 1000 |
| dynamic_method_worker | 0.228703 | 0.220177–0.237409 | 0.238122 | 800000 | 1000 |
| dynamic_array_call | 0.772303 | 0.757340–0.787499 | 0.786788 | 20000 | 1000 |
| dynamic_array_bound | 0.791366 | 0.750347–0.834463 | 0.832751 | 20000 | 10000 |
| definition_factory | 0.137603 | 0.110738–0.164394 | 0.172513 | 20000 | 1000 |
| canonical_array_completion | 0.077414 | 0.056804–0.104606 | 0.106437 | 400000 | 1000 |
| scoped_generic_call | 0.628922 | 0.612974–0.645392 | 0.644546 | 20000 | 1000 |
| scoped_generic_bound | 0.645062 | 0.596164–0.697103 | 0.683855 | 20000 | 1000 |
| nullable_tail_call | 0.139382 | 0.133721–0.145270 | 0.144841 | 20000 | 1000 |
| explicit_nullable_tail_call | 0.140698 | 0.132059–0.149275 | 0.148665 | 20000 | 1000 |

Each row uses five independent paired cohorts. Native Go has 100 untimed
warmup calls per cohort; JVM warmups are shown above. Confidence intervals
describe the five paired cohort ratios; the mean column is the ratio of means.
No aggregate mean can compensate for a failed row. All 155 JVM sample windows
have active guest Graal methods and no overlapping JIT events or compilation
spans, including a 2ms margin. Raw checksum and clock streams are retained.

GraalVM 25.0.4 and native Go 1.26.5 run with one active CPU on the same pinned
CPU. JVM heap is capped at 512MiB; surrounding jobs use verified 3GiB/zero-swap
scopes and an 8GiB host reserve. Normal background activity is permitted; every
cohort is retained. Reference builds keep normal Go optimization enabled.

The new explicit_nullable_tail_call row repeatedly calls a runtime-defined
generic function with an omitted !nil tail. Go supplies nil to its equivalent
generic function. Both compute the same wrapping integer sum. Nullable argument
completion and fixed parameter conversions are general compiler mechanisms.

Independent verification covers 310 raw streams and 19,415,500
checksummed values. Inputs, native references, harnesses, source snapshots and
compiler bytes are bound in the validation report. Historical failed attempts
and unqualified workloads outside this selection remain separate. Broader IO,
concurrent and long-lived application performance remains open.

Validation: `v12/docs/graal-explicit-generic-arguments-comparisons-2026-11-06.json`.
Design: `v12/design/graalvm-explicit-generic-arguments-and-comparisons.md`.
Raw evidence: `/var/tmp/able-graal-generic-tail-cg84cxqc`.
Final verification: `/var/tmp/able-graal-generic-tail-audit-jeskueyd/verification1.json`.
Create a fresh workspace to resume; the selected evidence directory is sealed.
