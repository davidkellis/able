# Dynamic eval values — 2026-11-03

Full v12 conformance and the universal warmed 1.02x native-Go target remain open.
Compiler: `a78c7ccd8be30e044edc9e6a672db600c4752c34289ec3a65d373d18e3e3d41f`. Evidence: `/var/tmp/able-graal-dynamic-eval1`.

`dyn.eval` and package eval return actual semantic values, including String,
numeric widths, Array, nominal values, callables, failures and pending Futures.
Module bindings and retained private functions keep their namespace storage.
Unknown result alternatives receive runtime return-contract checks; known static
failures still require compatible return types. Retained call results no longer
request an assumed i64 carrier. Native opaque transport retains checked static
projection. Typed ParseError details and other roadmap gaps remain open.

All 1249 JVM roots pass or skip without short mode in four complete
batches, each containing two process partitions: 2815 passing
leaves, two specified skips, maximum leaf 36.66s. Independent
cold builds match and scoped vet passes. All 125 checksum workloads pass, with
327 closed benchmark inputs and all preceding 324 unchanged. Fourteen matched
static/dynamic prefixes and eight native controls pass. The 493-case corpus
preserves all preceding sources, oracles and statuses: 474 pass, nine compile
errors, ten unverified diagnostics. Normative review remains seventeen partial,
210 unverified and none complete.

Both Go interpreter suites retain their unchanged-source full passing evidence
(3199 leaves each). Of sixteen original new Go CLI probes, fourteen report
overload ambiguity and two exit early because empty eval returns nil; none
matches the complete specified output. Three historical root evidence checks
still fail against their stale spec fingerprint. Earlier compile-timeout runs
and cache-test failures remain recorded. The final corpus uses a 55-second
budget; cache checks retain their assertions through bounded compiler-output
fixtures using verified current runtime classfiles and real subprocess/JVM runs.

The new matched workload creates a stored callable through eval, then invokes
it in a loop. Native Go uses an equivalent stored function value. Both sum
2*index+1; the independent oracle is max(count,0)^2. Prefixes -3, 0, 1, 3, 8, 17
and 64 include empty execution. Timed calls use count 64; parsing, compilation,
callable creation and recorded warmup are excluded.

The current compiler has 13/18 qualified workload windows;
17/18 mean ratios meet 1.02. Each complete window
retains five alternating paired cohorts and 10000 samples per cohort, 100
excluded native-Go warmups and its declared JVM warmups. All
14809000 payloads match. 81/90 phases
are JIT-clean, and 90/90 have Graal-compiled Able
methods before timing. Whole-phase compilation/invalidation review uses the
preceding conservative gate, including untimed harness events. Normal host
activity is permitted; no quiet-host admission or resampling is used.

| Workload | JVM / Go mean | Maximum cohort | Upper interval | JIT-clean | Qualified |
|---|---:|---:|---:|---|---|
| dynamic_eval_callable | 0.290464 | 0.318290 | 0.317313 | yes | yes |
| dynamic_result_propagation | 0.676111 | 0.903987 | 0.831875 | yes | yes |
| spawn_kernel_calls | 1.441810 | 1.953211 | 2.026579 | no | no |
| spawn_partial_callbacks | 0.126847 | 0.141936 | 0.142073 | yes | yes |
| member_forwarding | 0.095324 | 0.138920 | 0.126122 | yes | yes |
| forwarded_overloads | 0.097298 | 0.133855 | 0.129591 | yes | yes |
| overload_callbacks | 0.131815 | 0.166969 | 0.167148 | no | no |
| callback_forwarding | 0.085562 | 0.094878 | 0.097833 | yes | yes |
| wrapped_await | 0.951987 | 1.047128 | 1.033450 | yes | no |
| dynamic_retired_unions | 0.473757 | 0.503994 | 0.508313 | yes | yes |
| dynamic_retired_nominals | 0.568877 | 0.597511 | 0.599904 | yes | yes |
| dynamic_helper_results | 0.078787 | 0.079466 | 0.079579 | yes | yes |
| fiber_worker_batches | 0.278769 | 0.319522 | 0.311433 | no | no |
| callable_forwarding | 0.282559 | 0.285748 | 0.286209 | yes | yes |
| static_forwarding | 0.078216 | 0.079982 | 0.080354 | yes | yes |
| qualified_callbacks | 0.078329 | 0.081547 | 0.081329 | yes | yes |
| hkt_namespaces | 0.077743 | 0.081104 | 0.081911 | yes | yes |
| spawn_method_workers | 0.331546 | 0.449677 | 0.452471 | no | no |

The eval-callable workload averages 0.290464x Go, with maximum cohort
0.318290 and upper descriptive interval
0.317313; its qualification is true.
Every failed threshold and JIT event remains in the linked raw reviews. The
complete superseded compiler campaign remains in `qualification1`; its results
are separately scoped. No qualification transfers between compiler identities.
Another 107 current checksum workloads and representative applications remain
untimed. The measured set does not establish universal performance or full v12.

The kernel miss also has a diagnostic JFR profile of its exact current consumer
JAR: 5634 CPU samples and checksum 75600000. Virtual-thread continuations,
Task.run, awaitDone and task registration dominate inclusive counts. Counts
overlap. Futures/Task bytecode matches the preceding final kernel-pool build;
no registry-replace sample occurs. This workload mutates an Array and waits
immediately, so pure scalar-worker batching does not establish its eligibility.
The diagnostic is not a qualifying timing window or a causal speed comparison.

Rebuildable private caches and scratch reclaimed 6.94 GiB apparent.
All 4399 preceding indexed artifacts and frozen source remain intact.

[Design](../../design/graalvm-dynamic-eval-values.md).
[Machine-readable validation](../graal-dynamic-eval-values-2026-11-03.json).
