# GraalVM open Error members — 2026-11-04

Full v12 conformance and the universal warmed 1.02x native-Go target remain unmet.
5/11 selected windows qualify. Missing qualification: index_assignments, dynamic_result_propagation, wrapped_await, checked_assignments, dynamic_field_writes, open_callable_spawn.

Compiler `e022a47d8063d9c8f63c719ca22b9ca02f65f6957f00a2781d68079edcd659e1` matches its cold rebuild. Each row retains five
independent process cohorts, every warmup/sample checksum and the paired
descriptive 95% t interval. Qualification requires every cohort and the upper
interval at or below 1.02, with no JVM compilation/invalidation across the whole
timed phase. Background activity is allowed; no quiet-host filter is applied.

| Workload | Able / Go mean | Paired descriptive interval | Current JIT clean | Target |
|---|---:|---:|---|---|
| open_error_members | 0.002613x | 0.002131–0.003099 | yes | pass |
| channel_roundtrip | 0.040118x | 0.026235–0.057638 | yes | pass |
| index_assignments | 1.476532x | 0.943065–2.054459 | yes | miss |
| dynamic_result_propagation | 0.409064x | -0.560572–2.789931 | yes | miss |
| wrapped_await | 0.804664x | 0.419693–1.449436 | yes | miss |
| generic_apply | 0.138427x | 0.107552–0.175392 | yes | pass |
| checked_assignments | 0.496602x | -0.114583–1.440411 | yes | miss |
| dynamic_field_writes | 0.299470x | 0.252144–0.353599 | no | miss |
| dynamic_assignment_failures | 0.286615x | 0.205175–0.421268 | yes | pass |
| dynamic_future_handles | 0.341768x | 0.240824–0.503274 | yes | pass |
| open_callable_spawn | 1.198825x | 1.084245–1.330649 | yes | miss |

The Error-method row reads constant message/cause results through captured
methods. Graal can remove invariant work; its ratio is specific to that shape.
Payload mutation and Error aliasing are separate correctness controls. Native
references use ordinary Go implementations, without artificial boxing/noinline
penalties. The native indexed-write reference retains its unchanged source hash.

Launch, dynamic installation and warmup are excluded and recorded separately.
Active Graal guest methods are checked before each timed phase. Earlier compiler
scores and short checksum timings do not transfer. Previous/current comparisons
retain any dirty previous phase and do not establish a gain from such a phase.

Native Callable experiment: The direct-Callable capture trial remains unselected: its paired speed interval spans 1 and the preceding compiler retained JIT activity in one phase. It reduces measured process heap allocation by about 13.4%, but does not establish a speed gain or meet native Go.

Detailed results: [validation](../graal-open-error-members-2026-11-04.json).
Raw evidence: `/var/tmp/able-graal-error-contracts-n7l0j778`. Source guard: `/var/tmp/able-graal-error-contracts-n7l0j778/source-guard1.json`.
