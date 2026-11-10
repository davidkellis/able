# Dynamic method functions versus native Go — 2026-11-05

The selected compiler is `4f0f548faf05b5e748c6132b10e242e8778477df55af82b2cd448312ab842eb7`. All 23 scoped rows
qualify; 20 earlier controls were measured afresh. Full v12 conformance and the
overall warmed 1.02× goal remain unfinished.

Full JVM: 1387 roots/3488 terminal passes, 2 skips. Each strict Go mode: 3364 passes/3 skips across all 1694 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All previous IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

| Workload | JVM / Go mean time | Paired descriptive 95% interval |
|---|---:|---:|
| uncontextualized_results | 0.190635 | 0.111933–0.284706 |
| eager_operator_returns | 0.095936 | 0.065550–0.124121 |
| call_operand_returns | 0.088929 | 0.059231–0.118020 |
| open_callable_spawn | 0.074256 | 0.054698–0.097053 |
| foreign_provider | 0.166868 | 0.121777–0.212537 |
| foreign_mixed | 0.130738 | 0.098154–0.170889 |
| dynamic_generic_exports | 0.199744 | 0.191978–0.208689 |
| dynamic_generic_open | 0.219516 | 0.188149–0.251968 |
| imported_spawn_call | 0.000610 | 0.000467–0.000793 |
| imported_spawn_generic | 0.160159 | 0.120010–0.201233 |
| imported_spawn_open | 0.149958 | 0.136434–0.162990 |
| dynamic_concrete_overloads | 0.184755 | 0.155028–0.222972 |
| dynamic_concrete_open | 0.215954 | 0.202360–0.230422 |
| dynamic_concrete_spawn | 0.000639 | 0.000569–0.000708 |
| retained_generic_call | 0.214520 | 0.200223–0.229691 |
| retained_overloaded_call | 0.179488 | 0.135228–0.244456 |
| retained_spawn_call | 0.000756 | 0.000487–0.001026 |
| generic_member_spawn | 0.006011 | 0.005823–0.006202 |
| generic_member_typed | 0.000655 | 0.000619–0.000695 |
| generic_member_worker | 0.144656 | 0.140516–0.148795 |
| dynamic_method_call | 0.212657 | 0.154502–0.283406 |
| dynamic_method_bound | 0.215862 | 0.203191–0.230500 |
| dynamic_method_worker | 0.273418 | 0.204034–0.341045 |

All five cohorts and 1000 samples per implementation per cohort remain. Native Go
receives 100 excluded warmups; JVM warmups and initial installation/launch are
recorded separately. Warmup/sample checksums match independent wrapping-i64
oracles. JIT logs establish an active compiled guest workload before every
window and no compilation events or overlapping tasks in the timed phases.
Worker rows additionally require a compiled worker method. General work uses
virtual threads; no nominal-specific lowering or new pure-task proof was added.

The initial installation failure and other prototypes remain separate. A clean
warmed bound-method miss of 4.542148183× Go is retained. Binding only the source
at cold linkage, while supplying the receiver at each invocation, removes that
overhead. The production replacement is measured above; prototype results never
substitute for its qualification. Missing features and applications inherit no
qualification. Normal host activity was allowed.
No OOM was observed under verified 3 GiB limits/zero swap/8 GiB host reserve.
Counters that ended before observation are reported as unobserved. Session-owned
cleanup reclaimed 13.268 GiB after archive verification.

Evidence: [JSON](../graal-dynamic-method-exports-2026-11-05.json) and
[design](../../design/graalvm-dynamic-method-exports.md). Three existing wrapper
fingerprint failures and prior native AOT failures remain separate.
