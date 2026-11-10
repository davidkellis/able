# Spawn preparation and callable results — 2026-11-03

Full v12 conformance and the universal warmed <=1.02x native-Go target remain
unestablished. This compiler qualifies 10/15 measured workloads; 14 mean ratios
meet 1.02. The new partial-callable workload misses at 1.692417x Go despite five
JIT-clean timed phases. All 122 checksum workloads pass; 107 remain untimed.

## Selected implementation

The user selected native Go call preparation. Section 12.2.2 now explicitly
requires callable/receiver and argument evaluation in the caller, before
submission and Future creation. Preparation failures reach the caller and create
no task. Only the prepared body runs asynchronously. An explicit spawn block
defers its whole contents.

Both Go runtimes now prepare calls in the caller. Bytecode operands remain in
the caller VM across suspension, with captured values escaping scratch storage.
Explicit function and receiver type bindings support caller-side conversions.
The existing stackful serial continuation runs the body in its child context.
Block spawn retains its cached lowering.

The JVM transports ordinary partial/placeholder construction results as Future
callables. Construction and repeated observation do not invoke the target body.
Dynamic partial capture stages are allocated before the prologue, preserving
zero-iteration frames. Generic callable families retain their carrier until the
ordinary conversion builds a monomorphic adapter. An early generic walk defers
Future arguments to typed preparation. The shared checker accepts partial Apply
calls while preserving nullable-tail completion.

General tasks retain JVM virtual threads. Pure callable-result completion uses
the existing permitted child-first path. No nominal type or workload name gets
a compiler lowering exception.

Design: [spawn preparation and partials](../../design/graalvm-spawn-preparation-and-partials.md).
Specification: [12.2.2](../../../spec/full_spec_v12.md#1222-semantics).

## Correctness and source identity

The selected compiler is
`c1bb675cb7dbce32c32b455bb432a39941b040eae34c5839a93e5b6981c38854`.
The final Go reference CLI is
`1b601404c9d2f89e70f041d82f824e936bffce2e1136713afe2de188601cf19e`.
The spec fingerprint is
`2b9988fb3941248a5ee005ce57e1249e09dd6c874c264cbdca588b33e4fae05f`.
Both binaries rebuild byte-identically in independent cold caches initialized
only after their source overlays close. A later Go receiver-binding correction
leaves the Graal binary identical: it does not depend on the Go interpreter.

All 1217 JVM roots pass or skip in four complete batches: 2575 passing leaves,
six skips, maximum leaf 49.38s. Both final full Go suites pass with strict fixture
typechecking enabled: 3326 pass events and 3199 passing leaves each, three skips;
package times 208.695s / 197.742s. Parser and typechecker packages pass (298 and
456 passing leaves). Scoped vet, one-process integration, final caller-preparation
race checks, seven isolated regression mutants and 120 independent count controls
pass. The four original programs pass eight strict Go executions and twelve
verifier-enabled JVM executions.

Compatibility is 472/493: ten diagnostic cases remain unverified, nine sources
fail compilation and two retain output mismatches. Normative review remains
17 partial, 210 unverified, no complete section. Compatibility is not a language
completion percentage; old fixtures still require review against the spec.

All 490 other preceding fixture sources, oracles and reviewed statuses remain
unchanged. Fixture 12_04 now orders start and cleanup with channels, rather than
assuming yield/flush orders cancellation. Error values are narrowed explicitly,
and a successful void result uses an explicit result check. Its stdout oracle
is unchanged. Forty repeated Go fixture-harness executions and twenty JVM runs
pass. Earlier scheduling races and unsuccessful fixture drafts are retained.

The root runner retains three historical native-hot-tier budget failures caused
by its stale spec fingerprint. The newly exposed opcode inventory gap is fixed:
the three call-preparation operations are classified, with 150 live opcodes and
144 semantic opcodes. Historical opcode measurements are not rewritten.

## Fresh warmed windows

JVM and Go warmup are excluded and checksummed. Each window retains five
alternating paired cohorts, 10000 samples per cohort and all raw observations.
All 75 JVM phases contain Graal-compiled Able methods; 68/75 are JIT-clean.
The 11,507,500 warmup/sample payloads match their independent oracles.
Normal background host activity is permitted, as requested; monitoring is
informational. No failed cohort or window is discarded or resampled.

| Workload | Able / Go mean | Qualified |
| --- | ---: | :---: |
| spawn_partial_callbacks | 1.692417 | no |
| member_forwarding | 0.094796 | yes |
| forwarded_overloads | 0.085249 | no |
| overload_callbacks | 0.959655 | no |
| callback_forwarding | 0.101319 | yes |
| wrapped_await | 0.928424 | yes |
| dynamic_retired_unions | 0.485907 | yes |
| dynamic_retired_nominals | 0.568778 | yes |
| dynamic_helper_results | 0.080697 | yes |
| fiber_worker_batches | 0.270133 | no |
| callable_forwarding | 0.314417 | yes |
| static_forwarding | 0.079166 | yes |
| qualified_callbacks | 0.913707 | yes |
| hkt_namespaces | 0.914587 | yes |
| spawn_method_workers | 0.316528 | no |

The five failures remain visible:

- Partial callables miss numerically in every cohort: 1.348018, 2.172726,
  1.786765, 1.895887 and 1.268250; descriptive interval upper limit 2.166940.
- Overload callbacks average 0.959655x but miss the cohort and interval limits;
  their upper limit is 1.318874.
- Forwarded overloads retain output-path compilation in phase 1.
- Scalar workers retain scheduler/method-handle JIT in phases 1, 2 and 4.
- Method workers retain synchronization, method-handle/channel or interruption
  JIT in phases 0, 2 and 4. Their numeric limits pass, but they are unqualified.

A separate diagnostic JFR records 1003/1023 samples in the generated native
arithmetic worker. Disassembly shows the existing whole-prefix scalar reduction
proof behind a polling-activation gate. Pure callable construction does not
activate that gate. The unapplied general arithmetic prototype at
`/var/tmp/able-graal-reduction-eager1` tests removing that gate for affine
counter/offset terms while preserving guards, checked fallback and chunk polls.
Its pilot is diagnostic evidence, not this compiler's qualification.

## Retained experiments and remaining work

The sealed first candidate at `/var/tmp/able-graal-spawn-partials1` has four
existing JVM callable-field failures. Its four completed primary windows,
all completed checks and unsuccessful development probes remain retained.
The corrected compiler was rebuilt, fully checked and timed independently.
No performance result is transferred between compiler identities.

Complete the remaining open/safe/generic spawned targets, Go callback-placeholder
ownership, JVM block-propagation inference, host concurrency, normative review
and representative application measurements. The adjacent source manifest and
evidence index bind the exact compiler, sources, raw records and generated JARs.
