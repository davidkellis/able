# Shared kernel selection and virtual task entry — 2026-11-03

Compiler: `0c4a65e0d0f55863fff7722daef66cd1fe15f02bec9cfc5e9c1bd566a4c51f4d`. Raw evidence: `/var/tmp/able-graal-kernel-pool1`.
The compiler and its independent cold rebuild match. Sources and all 321
benchmark inputs remain closed; the preceding 3916 indexed artifacts are intact.

Canonical kernel methods now participate in ordinary overload selection. An
inherent/interface tie prefers the inherent method; an equally specific UFCS
candidate remains ambiguous. Generated exports alone bypass source lookup.
Partial probes preserve real ambiguity while leaving unsuccessful arity probes
available to valid callable-result contexts. General tasks retain independent
virtual-thread execution, cancellation, completion and shared-value semantics.

The kernel-task mean is 0.626696x native Go, versus 1.260834x in the preceding
compiler's separately recorded normal-host window. It qualifies under the same cohort,
interval and JIT rules. These are separate host observations, not an isolated
causal percentage claim. The profile motivating the registry change remains
separate from native-Go qualification.

All 1232 JVM roots pass or skip in four complete batches without short
mode: 2795 passing leaves, two specified parity skips, maximum
leaf 23.62s. Both fresh Go interpreter suites pass. Scoped
vet, cold rebuilds, 123 checksum workloads, ten current static/dynamic kernel
prefix controls and fourteen independent Go selection controls pass. Corpus
sources/oracles/statuses remain identical in all 493 cases: 474 pass, nine
compile errors, ten unverified diagnostics. A separate valid runtime-defined Result-propagation probe still fails with an
illegal JVM call-site name; forwarding and explicit-handler controls pass.
Normative review remains seventeen partial, 210 unverified, none complete. Three historical root evidence checks
still fail against a stale spec fingerprint.

Each row retains all five alternating paired cohorts, excluded and checksummed
warmups, all samples, and complete compilation logs. Host monitoring is
informational; normal background work is allowed. A row qualifies only when
all cohort ratios and the upper descriptive paired 95% interval meet 1.02 and
all five JVM phases contain no compilation or invalidation. All 80
phases contain Graal-compiled Able methods; 77 are JIT-clean.
Every one of 12,608,000 payloads matches its independent oracle.

| Workload | JVM / Go mean | Maximum cohort | Upper interval | JIT-clean | Qualified |
|---|---:|---:|---:|---|---|
| spawn_kernel_calls | 0.626696 | 0.844913 | 0.967321 | yes | yes |
| spawn_partial_callbacks | 0.121344 | 0.152734 | 0.148651 | yes | yes |
| member_forwarding | 0.083567 | 0.092918 | 0.095454 | yes | yes |
| forwarded_overloads | 0.090573 | 0.116610 | 0.119138 | yes | yes |
| overload_callbacks | 0.101030 | 0.134373 | 0.125780 | no | no |
| callback_forwarding | 0.099354 | 0.120152 | 0.121301 | yes | yes |
| wrapped_await | 0.850926 | 1.150535 | 1.159281 | yes | no |
| dynamic_retired_unions | 0.581446 | 0.813901 | 0.761422 | yes | yes |
| dynamic_retired_nominals | 0.678520 | 0.926359 | 0.856732 | yes | yes |
| dynamic_helper_results | 0.103474 | 0.107720 | 0.108878 | yes | yes |
| fiber_worker_batches | 0.271637 | 0.299633 | 0.299335 | yes | yes |
| callable_forwarding | 0.288947 | 0.321823 | 0.314341 | yes | yes |
| static_forwarding | 0.082803 | 0.094187 | 0.091067 | yes | yes |
| qualified_callbacks | 0.078739 | 0.083115 | 0.082416 | yes | yes |
| hkt_namespaces | 0.076389 | 0.079252 | 0.079579 | yes | yes |
| spawn_method_workers | 0.324357 | 0.342033 | 0.339546 | no | no |

13/16 windows qualify; 16/16 means meet 1.02. Another 107 checksum workloads
and representative applications remain untimed. Full v12 conformance and the
universal warmed 1.02x native-Go target remain unestablished.

Superseded candidate outputs, the reproduced partial-call regression, interrupted
supervisors and incomplete campaigns remain separate from selected evidence.
Completed measurements were recovered without resampling. The final full-suite
supervisor is detached and records actual command exit statuses. Disposable
caches and scratch reclaimed 4.01 GiB apparent, with source and evidence kept.

[Design](../../design/graalvm-kernel-callable-pool.md).
[Machine-readable validation](../graal-kernel-pool-2026-11-03.json).
