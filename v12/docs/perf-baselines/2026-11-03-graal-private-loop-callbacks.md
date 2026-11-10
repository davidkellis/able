# Private loop proofs and callback arithmetic — 2026-11-03

Full v12 conformance and the universal warmed <=1.02x native-Go target remain
unestablished. All fifteen measured means meet 1.02; twelve pass every cohort,
interval and recursive JIT-phase gate. All 122 checksum workloads pass, with
107 still untimed. Compatibility is 474/493; it is not a completion percentage.

## Implementation

Private affine i64 reductions can select the existing whole-prefix proof before
task polling activates. Checked fallback, scalar stores and chunk-boundary polls
remain. Pure callable construction need not enable task polling.

Unrelated deferred functions/lambdas no longer reject a private loop proof.
Capture slots still exclude escaping locals. A conservative syntax check rejects
references to the counter, bound or accumulator before skipping deferred-body
writes. Iterator, spawn, nested-loop and control-transfer barriers remain.
Selection uses primitive expression/binding properties, without nominal-type or
workload-name rules. Static and runtime-defined source use the same compiler.
General tasks continue to use JVM virtual threads.

Independent BigInt oracles cover 102 arithmetic prefixes before and after polling
activation and seventeen callback prefixes, including callback counts and failed
stores. Captured counter, accumulator and bound mutations remain checked.
Compound assignment preserves the existing RHS-first rule. Three isolated
negative controls detect missing overflow guards, polls and deferred references.

Design: [reduction proofs](../../design/graalvm-reduction-chunks.md).
Spawn preparation remains as selected by the maintainer in
[12.2.2](../../../spec/full_spec_v12.md#1222-semantics): callable/receiver and
arguments prepare in the caller; only the body runs asynchronously. A spawn
block defers all its contents. The canonical specification is unchanged from
that resolved checkpoint.

## Correctness

Compiler SHA256: `defeae12f33432c1e21005f9ddc4b9e73f19400f4e874eb94be59f5d623a3644`.
Reference CLI SHA256: `1b601404c9d2f89e70f041d82f824e936bffce2e1136713afe2de188601cf19e`.
Spec SHA256: `2b9988fb3941248a5ee005ce57e1249e09dd6c874c264cbdca588b33e4fae05f`.
Independent cold builds reproduce both binaries. Later fixture-only rebuilds
remain byte-identical. All 543 external runtime/stdlib inputs are unchanged;
the canonical external stdlib and frozen v10/v11 trees were not modified.

All 1220 JVM roots pass or skip in four complete batches: 2578 passing leaves,
six skips, maximum leaf 25.73s. Both fresh full
Go suites pass with strict fixture checking: 3326 pass events and 3199 passing
leaves each, three skips; 239.588s treewalker
and 231.255s bytecode. Scoped vet, 120 independent
count controls and all 122 checksum workloads pass. The reference implementation
code remains unchanged; both Go modes were rerun for the shared fixture changes.

Two old concurrency fixtures assumed queue order or completion after a yield.
Channel handoffs now order the trace and observation; a buffered start signal
and cleanup notification order cancellation. Both stdout oracles are unchanged.
The programs pass 120 repeated three-runtime executions, both actual Go fixture
harnesses, and twenty current JVM runs per corrected fixture. The broad substring
filter also reruns one unchanged array-helper fixture twenty times. All sixty
JVM executions pass. Earlier nested handoff drafts hang in both Go CLI modes
while completing on the JVM; those drafts remain recorded and are not evidence
of a JVM restriction. No runtime scheduling implementation changed here.

Reviewed compatibility is 474/493: nine sources retain compile errors and ten
diagnostic cases remain unverified. All 491 other preceding fixture sources,
oracles and reviewed statuses are unchanged. The two revised sources retain
their oracles. Normative review remains seventeen partial, 210 unverified, none
certified complete. Six paired diagnostic controls distinguish valid static or
target-specific rejection from missing features, without upgrading the corpus
classifications. The original float fixture constructs NaN with division by
zero, which v12 requires to raise; its valid control uses fractional power and
an annotated empty map. The unsuccessful first positive draft is retained.
The root runner still has the same three historical native-hot-tier checks
failing against stale evidence fingerprints. It is not reported green.

## Fresh warmed measurements

Each window uses five alternating paired cohorts and 10000 samples per cohort.
JVM and Go warmup are separately excluded and checksummed. Normal background
activity is permitted. All 75 phases contain Graal-compiled Able methods, and
73/75 are JIT-clean. All 11,507,500 warmup/sample payloads match independent
oracles. No observation, failed gate or window is dropped or resampled.

| Workload | Able / Go mean | Qualified |
| --- | ---: | :---: |
| spawn_partial_callbacks | 0.141331 | yes |
| member_forwarding | 0.076362 | yes |
| forwarded_overloads | 0.082939 | yes |
| overload_callbacks | 0.126896 | yes |
| callback_forwarding | 0.101832 | yes |
| wrapped_await | 0.961969 | no |
| dynamic_retired_unions | 0.518783 | yes |
| dynamic_retired_nominals | 0.464621 | yes |
| dynamic_helper_results | 0.091364 | yes |
| fiber_worker_batches | 0.249263 | no |
| callable_forwarding | 0.285909 | yes |
| static_forwarding | 0.079047 | yes |
| qualified_callbacks | 0.078611 | yes |
| hkt_namespaces | 0.077352 | yes |
| spawn_method_workers | 0.392855 | no |

Partial callables improve from the preceding published 1.692417x miss to
0.141331x. Overload callbacks improve from the retained intermediate 1.153518x
miss to 0.126896x. Qualified callbacks and HKT namespaces also benefit from the
general proof; their fresh means are 0.078611x and 0.077352x respectively.
These are separate compiler measurements, not transferred scores.

Wrapped await averages 0.961969x but one cohort reaches 1.364652x; its upper
interval limit is 1.242976. Both worker means meet the numeric limit, but one
timed phase in each retains JIT activity. All three rows remain unqualified.
Detailed events, raw payloads, JIT logs and generated artifacts remain indexed.

## Retained predecessors and remaining work

The sealed affine-only frame `/var/tmp/able-graal-reduction-qualified2` passes
all 1218 JVM roots and 122 checksum rows. It retains eight completed primary
windows (seven qualify), including its callback miss; seven later windows never
started after the next general proof improvement was identified. Its audit binds
2657 artifacts and 472 JAR CRCs. The separate prototype at
`/var/tmp/able-graal-private-lambda-bounds1` retains the rejected syntax-only
proof and the revised diagnostic pilot. The selected frame retains the first
callback-test draft's incorrect compound-order expectation and its correction.

Next qualify wrapped await and the worker JIT boundaries, extend the 107 untimed
workloads and representative applications, and complete section-by-section v12
review. Generic/open/safe spawned targets, callback ownership, propagated-return
inference, host boundaries and the recorded Go scheduler drafts remain open.
The adjacent source manifest and evidence directory bind the exact sources,
compiler, checks and all retained observations.
