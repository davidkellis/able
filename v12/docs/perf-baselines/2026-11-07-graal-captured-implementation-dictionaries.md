# Captured implementation dictionaries: warmed native-Go comparison

All 36 selected workloads qualify on `2cbe4522975fc2623d56bd113207ed37e155ad45142394288c370854052fbf06`. The new dictionary row is 0.293650343x native Go; worst selected mean ratio is 0.816273488x.

The denominator is a standalone equivalent Go program compiled directly by Go. Able-to-Go output is a semantic oracle only. Initial installation, compilation and warmup are recorded separately and excluded. Every row retains all five alternating paired cohorts, all checksums and raw streams. Each cohort ratio and the upper descriptive 95% t interval must be <=1.02, with no compilation/deoptimization event or span in the timed window plus a 2 ms margin. Normal background host activity is permitted.

| Workload | Graal / native Go mean | Worst cohort | Upper descriptive interval | Qualified |
|---|---:|---:|---:|:---:|
| scoped_generic_bound | 0.528341 | 0.570738 | 0.564966 | yes |
| polymorphic_field | 0.376103 | 0.378201 | 0.377697 | yes |
| polymorphic_profile | 0.024160 | 0.024276 | 0.024329 | yes |
| uncontextualized_results | 0.189426 | 0.255717 | 0.262108 | yes |
| eager_operator_returns | 0.107260 | 0.126257 | 0.132963 | yes |
| call_operand_returns | 0.101984 | 0.113826 | 0.126427 | yes |
| open_callable_spawn | 0.053423 | 0.056671 | 0.056252 | yes |
| foreign_provider | 0.181995 | 0.223996 | 0.238530 | yes |
| foreign_mixed | 0.130241 | 0.177423 | 0.166440 | yes |
| dynamic_generic_exports | 0.210597 | 0.218631 | 0.222250 | yes |
| dynamic_generic_open | 0.218298 | 0.222584 | 0.221698 | yes |
| imported_spawn_call | 0.000761 | 0.001179 | 0.001054 | yes |
| imported_spawn_generic | 0.147636 | 0.149236 | 0.149129 | yes |
| imported_spawn_open | 0.144067 | 0.151946 | 0.154602 | yes |
| dynamic_concrete_overloads | 0.202639 | 0.207403 | 0.208012 | yes |
| dynamic_concrete_open | 0.203598 | 0.222454 | 0.232952 | yes |
| dynamic_concrete_spawn | 0.000777 | 0.001480 | 0.001312 | yes |
| retained_generic_call | 0.219333 | 0.221447 | 0.222764 | yes |
| retained_overloaded_call | 0.218869 | 0.221039 | 0.221257 | yes |
| retained_spawn_call | 0.000617 | 0.000636 | 0.000642 | yes |
| generic_member_spawn | 0.005937 | 0.009825 | 0.009818 | yes |
| generic_member_typed | 0.006628 | 0.011519 | 0.010107 | yes |
| generic_member_worker | 0.146357 | 0.158353 | 0.155162 | yes |
| dynamic_method_call | 0.200923 | 0.212392 | 0.221886 | yes |
| dynamic_method_bound | 0.206008 | 0.209095 | 0.209440 | yes |
| dynamic_method_worker | 0.248054 | 0.410871 | 0.369690 | yes |
| dynamic_array_call | 0.790135 | 0.807324 | 0.802996 | yes |
| dynamic_array_bound | 0.816273 | 0.908124 | 0.883520 | yes |
| definition_factory | 0.121733 | 0.136083 | 0.134036 | yes |
| canonical_array_completion | 0.081125 | 0.102581 | 0.099654 | yes |
| scoped_generic_call | 0.644817 | 0.672448 | 0.668228 | yes |
| nullable_tail_call | 0.136252 | 0.138920 | 0.138645 | yes |
| explicit_nullable_tail_call | 0.139173 | 0.190100 | 0.178013 | yes |
| generic_completion_error | 0.680943 | 0.801542 | 0.797731 | yes |
| lexical_generic_member | 0.126623 | 0.127532 | 0.127505 | yes |
| captured_dictionary | 0.293650 | 0.322739 | 0.316905 | yes |

Independently rechecked 33,218,000 warmup values and 810,000 timed values in 360 streams. The source closure contains 5,940 inputs. Cold rebuild bytes match the measured compiler.

The captured-dictionary native control uses a closure calling the concrete counter operation directly; it does not add interface dispatch to slow Go. The independent wrapping checksum is n(n-1)(n+1)/6. The earlier diagnostic measured 0.279175x; the complete selected refresh above retains its own five cohorts.

Qualification is limited to these selected workloads and this compiler. Full v12 conformance and representative concurrent/IO application acceptance remain unfinished. General tasks use virtual threads. No failed result is hidden by a skipped oracle, relabelled phase, deleted cohort or quiet-machine admission rule.

[Design](../../design/graalvm-captured-implementation-dictionaries.md) and [validation](../graal-captured-implementation-dictionaries-2026-11-07.json).

Raw evidence: `/var/tmp/able-graal-captured-dictionaries-nmf2co4l`. All earlier failed builds, reference regressions and superseded experimental sources are retained.
