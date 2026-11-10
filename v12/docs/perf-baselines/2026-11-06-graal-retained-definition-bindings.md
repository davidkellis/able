# Retained definitions and canonical completion performance

Full JVM: 1407 roots/3546 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3380 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All preceding test IDs and statuses remain; every individual case stays below
one minute. Both scoped vet checks and a byte-identical cold compiler pass.
Compatibility is 502/521, with nine compile and ten diagnostic cases remaining.
All 520 previous corpus sources, oracles and statuses remain. This corpus does
not establish full normative acceptance.

All 27 fresh warmed workloads qualify at <=1.02x native Go: five cohorts and
at least 1000 samples per implementation/cohort, complete checksums and clean JIT windows.
The retained-bound-Array row uses 10000 samples per implementation/cohort for
the same 100000-iteration input; its earlier 1000-sample ratio/CI miss remains
unqualified. The instrumented JFR diagnostic remains unranked.
The factory uses 20000 excluded JVM warmups; completion uses 400000; native Go
uses 100. The open imported-spawn worker uses 400000 JVM warmups and a recorded
two-second pre-measurement carrier hold after retaining its unqualified 400000-
and 800000-warmup attempts. Its private harness changes only that untimed hold;
the canonical harness stays unchanged. Earlier contaminated windows and the unadopted scheduler experiment
remain separate. Compilation, installation, first execution and excluded warmup
costs are retained separately. Other applications remain unqualified.

Memory limits stayed at 3 GiB/zero swap with an 8 GiB host reserve; no OOM was
observed. Verified cleanup reclaimed 8.089 GiB logical data
and 8.179 GiB allocated file data. Fourteen prior
frozen workspaces remain unchanged. Three existing wrapper fingerprint failures
and native Go AOT evidence remain separate.

| Workload | JVM / Go | Paired 95% upper bound | JVM warmups | Samples/cohort/implementation |
| --- | ---: | ---: | ---: | ---: |
| uncontextualized_results | 0.160973 | 0.223678 | 20000 | 1000 |
| eager_operator_returns | 0.076229 | 0.080972 | 20000 | 1000 |
| call_operand_returns | 0.083479 | 0.112546 | 20000 | 1000 |
| open_callable_spawn | 0.070023 | 0.092628 | 200000 | 1000 |
| foreign_provider | 0.153452 | 0.210282 | 20000 | 1000 |
| foreign_mixed | 0.156530 | 0.163932 | 20000 | 1000 |
| dynamic_generic_exports | 0.172787 | 0.232434 | 20000 | 1000 |
| dynamic_generic_open | 0.197914 | 0.244334 | 20000 | 1000 |
| imported_spawn_call | 0.000602 | 0.000936 | 200000 | 1000 |
| imported_spawn_generic | 0.143368 | 0.146910 | 200000 | 1000 |
| imported_spawn_open | 0.150555 | 0.160154 | 400000 | 1000 |
| dynamic_concrete_overloads | 0.202512 | 0.212727 | 20000 | 1000 |
| dynamic_concrete_open | 0.213514 | 0.227179 | 20000 | 1000 |
| dynamic_concrete_spawn | 0.000651 | 0.000684 | 200000 | 1000 |
| retained_generic_call | 0.209520 | 0.219514 | 20000 | 1000 |
| retained_overloaded_call | 0.211973 | 0.226070 | 20000 | 1000 |
| retained_spawn_call | 0.000791 | 0.001181 | 200000 | 1000 |
| generic_member_spawn | 0.005778 | 0.006057 | 200000 | 1000 |
| generic_member_typed | 0.000662 | 0.000721 | 200000 | 1000 |
| generic_member_worker | 0.147085 | 0.163369 | 400000 | 1000 |
| dynamic_method_call | 0.225666 | 0.237731 | 20000 | 1000 |
| dynamic_method_bound | 0.193510 | 0.207832 | 20000 | 1000 |
| dynamic_method_worker | 0.258128 | 0.372121 | 800000 | 1000 |
| dynamic_array_call | 0.832683 | 0.896477 | 20000 | 1000 |
| dynamic_array_bound | 0.796921 | 0.896966 | 20000 | 10000 |
| definition_factory | 0.115010 | 0.129767 | 20000 | 1000 |
| canonical_array_completion | 0.055510 | 0.080607 | 400000 | 1000 |

Every row retains its entire five-cohort run. Earlier completion, worker and short-window Array attempts remain unqualified; no timed cohort was discarded. See [evidence](../graal-retained-definition-bindings-2026-11-06.json) and [design](../../design/graalvm-retained-definition-bindings.md). Full v12 and representative application/concurrency performance remain unfinished.
