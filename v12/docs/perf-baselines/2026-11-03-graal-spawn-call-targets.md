# 2026-11-03 — Spawned call targets and channel waiters

The selected compiler supports additional spawned call targets and avoids
unnecessary unbuffered-channel receiver wakeups. Full v12 and universal warmed
execution time <=1.02x native Go remain unestablished.

Compiler: `42ff1b52dc50b85fa5012bd3ea72a52315e864bab054f59e3f9e28e84168e856`. Raw frame:
`/var/tmp/able-graal-spawn-methods-qualified2`.
The adjacent manifest binds frozen sources, selected compiler/reference, raw
artifact hashes, checks, compatibility, every timing window and failed probes.

Spawned ordinary/generic/interface/static methods, Apply callables, function
fields, bound values and lexical UFCS now retain ordinary target selection,
caller captures, generic contexts, private proofs and Future payloads. Chained
receiver calls remain inside the spawn operand. Removing unnecessary channel
receiver broadcasts improves concurrent method workers while retaining virtual
threads, select notifications, cancellation and close behavior.

All 1211 JVM roots pass or skip: 2530 passing leaves,
6 skips, maximum leaf 28.35s across four complete batches.
Both full strict Go suites pass (450.094s / 427.268s;
3285 pass events each). Parser, typechecker, scoped vet, one-process
integration, four selected regression mutants and 108 independent count controls
pass. Compiler and reference CLI rebuild byte-identically in a fresh frozen cache.
All 121 checksum workloads pass; 107 remain untimed on this compiler.

Fresh windows qualify 10/14 measured names. All 14 mean ratios meet
1.02; overload_callbacks fails cohort/interval limits. callback_forwarding,
fiber_worker_batches and spawn_method_workers retain timed-phase JIT activity.
The new worker mean is 0.321774x native Go; it remains unqualified. 64/70
JVM timed phases are JIT-clean. Every sample, cohort, event and earlier candidate
is retained; normal background host activity remains permitted.

Compatibility is 469/491 with all 490 preceding sources, expectations and reviewed
statuses preserved. Normative review is 17 partial, 210 unverified, none complete.
Three historical root spec-fingerprint failures remain. Spawn argument failure
timing differs from both Go modes and needs a reconciled rule. Generic Apply,
fully open/safe/partial spawned targets, broader host/concurrent applications,
remaining constructor/generic/dynamic contexts and normative coverage remain
open. Full v12 and universal warmed <=1.02x native Go remain unestablished.

| Workload | Able / native Go time | Complete qualification |
| --- | ---: | :---: |
| member_forwarding | 0.090071 | pass |
| forwarded_overloads | 0.106022 | pass |
| overload_callbacks | 0.693003 | no |
| callback_forwarding | 0.066512 | no |
| wrapped_await | 0.916631 | pass |
| dynamic_retired_unions | 0.432184 | pass |
| dynamic_retired_nominals | 0.560795 | pass |
| dynamic_helper_results | 0.081369 | pass |
| fiber_worker_batches | 0.272104 | no |
| callable_forwarding | 0.282687 | pass |
| static_forwarding | 0.079425 | pass |
| qualified_callbacks | 0.914961 | pass |
| hkt_namespaces | 0.914434 | pass |
| spawn_method_workers | 0.321774 | no |

## Measurement and unresolved gates

Every primary window uses five alternating native Go/JVM cohorts with 10000
samples per cohort. Native Go receives 100 excluded warmups. The JVM receives
50000, except callback forwarding (1000000) and both virtual-worker shapes
(200000). Every warmup and sample checksum is preserved. Process launch and
source compilation are excluded. Recursive JIT events and compilation spans are
reviewed against the complete sample phase with a 2ms clock margin. Complete
qualification requires every paired cohort and the descriptive paired 95% upper
interval to meet 1.02, and a JIT-clean phase. All 70 phases contain Graal-compiled
Able code. Normal background activity remains permitted; there is no quiet-host
admission or removal of inconvenient samples.

Overloaded callbacks average 0.693003x Go but have cohort ratios 2.004562 and
1.241110; the interval upper bound is 1.840874. Callback forwarding averages
0.066512x, but its fifth phase contains PrintStream.writeln, ByteBuffer.clear and
BufferedWriter.newLine JIT activity. The worker means are 0.272104x (scalar) and
0.321774x (generic methods); four scalar-worker phases and the last method-worker
phase retain scheduler JIT activity. Their numeric speed gates pass. These
windows retain their unqualified status, including output-path events outside
individual Able calls but inside the complete reviewed phase.

The new workload defines a generic receiver method at runtime, captures a nominal
offset in its callback, spawns 64 tasks, waits for readiness, closes a release
channel and joins every Future. Each task performs a checked 25000-step scalar
reduction. Equivalent Go uses a generic function, inline callback, goroutines,
channels and result joins. Its independent oracle is
`count * (25000 * 24999 / 2 + 7)`. Count controls include zero, one and 64.
The initial unchanged-source pilot is 1.099280x Go. JFR identifies virtual-thread
parking cost. Removing receiver registration/removal broadcasts yields a second
pilot of 0.346796x. Both pilots are unqualified and remain recorded.

## Semantic scope and validation

Ordinary/generic/interface/static methods, named implementations, bound methods,
function fields, Apply objects and lexical UFCS use ordinary callable selection.
Capture evaluation order remains distinct from JVM invocation order when UFCS
requires it. Future result context unwraps one layer. Private producer interface
proofs, mutable aliases, callback storage, cancellation and memoization have
focused controls. Generated runtime task bodies directly invoke the native
method and native i64 callback; all five cohort artifacts are inspected.
Six scheduler/IO/protocol runtime class controls match the preceding checkpoint;
Chan.class changes at the channel notification boundary. Nominal translation
uses shared rules, with no named-container or workload-specific branch.

The shared fixture has fourteen explicit outputs and passes both strict Go modes
and repeated verifier-backed JVM execution. The grammar corpus has 51 passing
cases. Complete receiver chains are inside the unary spawn operand; parenthesized
Future accesses remain outside it. Three existing concrete trees gain a unary
wrapper while their canonical AST JSON stays identical. AST definitions and
mapping are unchanged. All preceding fixture sources and oracles are preserved.

The final checks include 2530 JVM passing leaves, 6 JVM skips, 298 parser
leaves and 450 typechecker leaves. Both Go suites have 3171 passing leaves and
3285 pass events. No leaf exceeds one minute. Scoped vet and one-process CLI/
checker/interpreter integration pass. Four isolated regression mutants are
caught; 108 independent count controls pass. Three historical root-runner
spec-fingerprint failures remain unchanged. Compatibility counts do not measure
language completion. Normative review certifies no complete section.

## Retained failures and cache provenance

The experimental frame preserves the four Go-pass/JVM-fail originals, grammar
precedence attempts, benchmark pilots, failed JFR JSON parsing, undetected
scan-only mutation probes and first full Go extern failures. The JFR recording
is intact, but startup messages confused the JSON report reader; no diagnostic
JFR timing is qualified. A fresh extern directory reproduces the ABI mismatch.
A cache initialized under the frozen source overlay corrects internal/goarch
normal/plugin compatibility and changes the compiler binary. All final timings
and checks are fresh for that new identity. Six completed experimental windows
remain separate. A second independent cold cache reproduces both final binaries.
No language or benchmark source is changed to repair the build-cache mismatch.

Both Go modes still defer raised spawned-call arguments into the Future, whereas
the JVM evaluates those arguments in the caller. That open semantic difference
remains outside the shared oracle. Generic Apply, general open/safe/partial
spawned targets, arbitrary native host progress, remaining generic/dynamic
contexts, namespace/coherence rules and complete normative coverage remain open.
The v12 spec and all 543 external runtime/stdlib input hashes are unchanged.

See [the implementation note](../../design/graalvm-spawn-call-targets.md) and
[PLAN](../../../PLAN.md) for remaining work.
