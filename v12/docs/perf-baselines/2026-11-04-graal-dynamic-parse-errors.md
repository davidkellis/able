# Dynamic ParseError values — 2026-11-04

Full v12 conformance and universal warmed execution within 1.02x native Go
remain unestablished. Compiler: `ac9d1dfbb92e8cc0e93a8df33f7a6a323c1c4f3ee3e379fb589ad43e64b00372`.
Raw evidence: `/var/tmp/able-graal-parse-errors-wzpc3znq`.

Eval and definition failures preserve canonical ParseError/Span identity,
UTF-8 byte offsets and incomplete-input metadata. Encoding failures, local name
collisions, nested loaders, caller operands, package state and recovery have
focused controls. Scheduler and worker lowering are unchanged.

All 1255 JVM roots are covered without short mode: 2821
passing leaves, two specified skips, maximum leaf 57.54s.
One partition initially failed because a Java oracle still called a String
method after the helper acquired a richer Object result. Its corrected replay
keeps the original representation-sharing assertion and passes. All other roots
pass in the original partitions; earlier failures remain recorded. Full parser,
both fresh Go interpreter suites (3199 leaves each), scoped vet and an
independent matching cold rebuild pass. The root wrapper retains its three
historical stale-spec-fingerprint failures.

Compatibility is 474/493: nine compile errors and ten unverified diagnostics.
Two initial compile timeouts pass on focused replay; both attempts remain.
All 493 preceding sources, expected outputs and final statuses are unchanged.
Normative review remains seventeen partial, 210 unverified and none complete.

All 122 smoke workloads pass. With the three additional timed workloads,
125 distinct workloads have checked outputs. All 327 preceding benchmark inputs
are unchanged. The timing campaign checks 14809000 warmup/sample
payloads. Initial compilation and declared warmup are excluded from steady
execution. Each window retains five alternating paired cohorts and 10000 samples
per cohort, 100 excluded Go warmups and its declared JVM warmup count.
Normal machine activity is allowed; there is no quiet-host gate or resampling.
All JIT events, samples and missed thresholds remain visible.

The selected compiler qualifies 13/18 windows;
17/18 mean ratios meet 1.02.
86/90 phases are JIT-clean, and
90/90 have compiled Able methods before timing.

| Workload | JVM / Go mean | Maximum cohort | Upper interval | JIT-clean | Qualified |
|---|---:|---:|---:|---|---|
| dynamic_eval_callable | 0.107112 | 0.367905 | 0.322964 | yes | yes |
| dynamic_result_propagation | 0.370697 | 1.754037 | 1.607888 | yes | no |
| spawn_kernel_calls | 1.478356 | 2.736497 | 2.672468 | no | no |
| spawn_partial_callbacks | 0.128843 | 0.169742 | 0.175460 | yes | yes |
| member_forwarding | 0.085391 | 0.099170 | 0.100241 | yes | yes |
| forwarded_overloads | 0.087483 | 0.105840 | 0.110671 | yes | yes |
| overload_callbacks | 0.095692 | 0.100567 | 0.101283 | yes | yes |
| callback_forwarding | 0.115780 | 0.180587 | 0.175482 | yes | yes |
| wrapped_await | 0.841039 | 0.952853 | 1.055464 | yes | no |
| dynamic_retired_unions | 0.519281 | 0.616418 | 0.598430 | yes | yes |
| dynamic_retired_nominals | 0.509643 | 0.675832 | 0.663932 | yes | yes |
| dynamic_helper_results | 0.077537 | 0.082365 | 0.084257 | yes | yes |
| fiber_worker_batches | 0.267317 | 0.327269 | 0.316305 | no | no |
| callable_forwarding | 0.321989 | 0.373437 | 0.365262 | yes | yes |
| static_forwarding | 0.077094 | 0.079083 | 0.079049 | yes | yes |
| qualified_callbacks | 0.078429 | 0.081524 | 0.082844 | yes | yes |
| hkt_namespaces | 0.078694 | 0.080487 | 0.080469 | yes | yes |
| spawn_method_workers | 0.278138 | 0.322055 | 0.321569 | no | no |

These measurements apply to this compiler, its settings and these workloads.
Another 107 checksum workloads and representative applications remain untimed.
The eval-callable case measures invocation after creation. It does not establish
repeated-eval/compilation or failure-path performance. Repeated-eval compilation
reuse and artifact/loader lifetime management remain open.

Earlier comparison probes shared a directory, allowing package assembly to
combine their main functions. Those ambiguity messages cannot establish a
runtime ambiguity bug. Every corrected control has a separate directory.
The ten parse comparisons match four outputs in both Go modes with either
executor. The sixteen previous eval comparisons match six with serial and eight
with goroutine execution. Pending-Future progress matches under goroutines.
Remaining outputs differ in definition error categories, error-name shadowing,
malformed-input/BOM spans, empty/declaration-only eval, void rendering and
return-contract handling. Output conventions still require normative review;
the complete actual/expected streams and old attempts remain recorded.

Cleanup reclaimed 2.05 GiB apparent from private rebuildable storage.
Retained source, binaries, benchmark views, samples and JIT logs remain.

[Design](../../design/graalvm-dynamic-parse-errors.md).
[Machine-readable validation](../graal-dynamic-parse-errors-2026-11-04.json).
