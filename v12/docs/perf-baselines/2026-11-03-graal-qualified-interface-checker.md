# 2026-11-03 — Qualified interface Self and generic callback contexts

The selected compiler fixes the seven preserved qualified-call programs and
imported generic callback contexts. Full v12 conformance and universal warmed
runtime <=1.02 times equivalent native Go remain unestablished.

Compiler: `9ffbcbb0ecb9b692e17cdf8869e4cc134577f1c78645dae4300228daea9f12ee`. Raw frame: `/var/tmp/able-graal-qualified-checker1`.
The adjacent source manifest binds selected sources, immutable closure, native
reference CLI, tests, compatibility, timing records and retained artifact index.

| Workload | Able / native Go runtime | Every cohort and interval gate |
| --- | ---: | :---: |
| member_forwarding | 0.084332 | yes |
| forwarded_overloads | 0.081604 | yes |
| overload_callbacks | 0.890557 | yes |
| callback_forwarding | 1.515324 | no |
| wrapped_await | 1.076797 | no |
| dynamic_retired_unions | 0.664064 | no |
| dynamic_retired_nominals | 0.579396 | yes |
| dynamic_helper_results | 0.080797 | yes |
| fiber_worker_batches | 0.969719 | no |
| callable_forwarding | 0.286340 | yes |
| static_forwarding | 0.078348 | yes |
| qualified_callbacks | 0.912678 | yes |
| callback_forwarding (precision follow-up) | 0.087039 | yes |
| wrapped_await (precision follow-up) | 0.951627 | yes |
| dynamic_retired_unions (precision follow-up) | 0.480096 | yes |
| fiber_worker_batches (precision follow-up) | 0.991681 | no |
| fiber_worker_batches (guard correction) | 0.905486 | no |

Every window retains five alternating paired cohorts, CPU 0, -Xbatch and one
active JVM processor. JVM warmup is 50000 excluded calls, 100000 for the worker;
Go excludes 100. Wrapped-await uses a predeclared 1000 samples per cohort;
other primary rows use 100. Four precision follow-ups and a separate harness correction window use 10000 samples;
callback forwarding excludes 1000000 JVM warmups; await and retired unions retain 50000;
the worker retains 100000, then excludes 120000 in the guard correction window.
A 200ms excluded carrier hold precedes the final 10000 JVM
warmups. Every warmup and sample has an independently checked checksum. Recursive
JIT queue/nmethod/trap/invalidation and compilation-span checks retain the original
timestamp calculation and 2ms margin; the guard correction is identified separately. Each measured JVM phase retains a
Graal-compiled Program body. Normal background activity remains permitted.
No original cohort, failed control or historical timing window is discarded.
The first callback window overlaps ForkJoinPool.runWorker compilation, and its
1.515324x mean remains unqualified. The first await window is JIT-clean but its
1.076797x mean and 1.510092x cohort fail the speed gate. Complete follow-up
windows are reported separately; no code change is claimed as their cause.
The primary retired-union window also remains a miss despite a 0.664064x mean:
one cohort is 1.147383x and the interval upper bound is 1.124301x. Its one
predeclared larger-sample precision follow-up retains every initial observation.
The worker primary is JIT-clean and averages 0.969719x, but its 1.350513x cohort
and 1.244263x interval upper bound also fail. One complete larger-sample
follow-up retains its original warmup. Each failing primary shape has only one
predeclared precision follow-up. The worker precision window remains
unqualified: its mean is 0.991681x, maximum cohort 1.143966x and upper interval
1.098600x, with JIT events in all five measured phases. The trace identifies
benchmark OSR at backedge 101376, memory-accounting compilation and loop-exit
deoptimization. A separately predeclared correction excludes 120000 JVM calls
and uses a prewarmed post-record guard to move loop-exit activity beyond the
clock margin. Runtime workload methods are unchanged; no program speedup is
claimed. Every earlier worker observation remains retained. The guard correction
averages 0.905486x, with maximum cohort 0.926606x and interval upper bound
0.923233x. Three measured JVM phases still contain JIT events, so it remains
unqualified. The worker has no qualifying window on this compiler; no
additional resampling is used to erase the failure.

The new program defines Feed and its generic method implementation at runtime.
It calls Feed.feed<i64> directly with an inline unannotated lambda that captures
a mutable nominal offset. Go uses a generic free function with the same
receiver, arguments and closure; neither side adds noinline or an artificial
runtime dictionary. Both perform a bounded i64 reduction. Independent count
controls check n(n-1)/2+7n from zero through one million iterations. Native builds
clear overlay flags and retain actual source hashes. Short checksum smoke timing
is unqualified.

Qualified interface calls now retain and infer their explicit Self receiver,
including concrete Self results, nested callback Self, method values and method
generics. Source generic arity excludes the internal receiver binder. Namespace
provenance survives imports, renames, reexports and local shadows, so package-held
interface values keep bound method calls. Imported direct generic callbacks use
the existing JVM specialization argument matcher. Both Go runtimes execute all
seven preserved original programs with typechecking enabled. Parser and AST are
unchanged. Production tasks continue to use JVM virtual threads.

All 1197 JVM roots pass or skip across four complete batches:
2451 passing leaves, 6 skips, maximum leaf 30.59s. Both full strict Go fixture
suites pass (507.892s / 487.347s; 3281 / 3281 pass events).
Parser, typechecker and scoped vet pass. The checker roadmap
package/CLI/interpreter integration controls pass under the one-process memory guard. Seven built regression controls,
84 independent count controls and 21 repeated original JVM executions pass.
The masked same-module mutation and earlier test-authoring failures remain raw.
Closed compiler and reference CLI rebuilds are identical.

The new runtime-defined qualified-callback workload averages 0.912678x
native Go after 50000 excluded JVM warmups. 11/12 measured workload names have
a window meeting every cohort and interval gate; 75/85 selected JVM measured phases are JIT-clean.
Five complete alternating paired cohorts remain recorded. The worker excludes
100000 JVM warmups; other rows exclude 50000, Go 100. Primary wrapped-await uses 1000
samples per cohort; other primary rows use 100. Follow-ups use 10000 samples;
callback forwarding excludes 1000000 JVM warmups, await and retired unions 50000,
and the worker 100000 (120000 in the guard correction window). Normal background activity is permitted.
All 119 checksum workloads pass; 107 lack a current-compiler timing window.
All 306 preceding benchmark input hashes remain unchanged; three are added.

Compatibility is 467/489, preserving all 488 preceding fixture sources,
oracles and reviewed statuses. 14 normative reviews are partial, 213 unverified,
none certified complete. Three historical root spec-fingerprint failures remain.
The v12 spec and 543 external runtime/stdlib inputs are unchanged. Higher-kinded
Self, copied type-definition values/general namespace flow, generic Apply and
dependent statics, dynamic ABI/nominal conversion graphs, broader concurrency
and host boundaries, and the remaining normative inventory stay open.
Full v12 and universal warmed <=1.02 native Go runtime remain unestablished.

Primary windows failing qualification: callback_forwarding, wrapped_await, dynamic_retired_unions, fiber_worker_batches. Every miss and its complete cohorts remain retained.

The shared fixture passes three verifier-backed JVM executions and both full
strict Go suites. All seven original programs pass three independent JVM runs
and both strict Go modes. Their preceding strict checker failures, trusted Go
runs and one preceding Graal compilation failure are retained. No expected
output or old source is rewritten. Positive and negative tests retain receiver
proofs, concrete-only interface restrictions, stored callable signatures,
source generic counts, aliases, package values, imports, reexports and shadows.

An initial negative test mistook legal typed-pattern mismatch for an error;
the corrected case uses an incompatible function return. A namespace prototype
misclassified package-held values and remains separately recorded. The first
context mutation passed because same-module checker inference masked the disabled
lowering step; the imported-module control fails independently. Six other built
mutants exercise receiver arity, source generic counts, namespace provenance,
import transport, concrete receiver restrictions and implementation obligations.
These diagnostic corrections do not change normative outcomes. The first four
follow-up launchers lacked their unchanged work_monitor module and produced no
timing data. Their setup errors and the support-file recovery are retained;
the predeclared source/settings are unchanged. Two completed follow-ups also
failed their metadata step because the copied harness source was missing. Their
original reports are archived, and metadata recovery verifies an identical
encoding of every original timing/source field; the incorrect Go warmup
metadata is retained alongside its record-backed correction. No measured payload is rerun. The copied analysis also retained primary-window
count constants; its preserved failure is corrected by reading the predeclared
sample/warmup counts with all original gates unchanged.

Outside the fixture score, higher-kinded alias qualification passes on the JVM
but exposes checker substitution and alias lookup failures in Go. The direct
open Tag.tag(box) probe runs in both trusted Go modes but fails JVM lowering;
both Go checkers reject it too. These comparisons remain uncertified, including
the omitted owner-argument rule, and are retained for the next frontend review.

The preceding complete 46-case grammar result retains its unchanged source
identity. Parser and canonical AST are unchanged. Native disassembly checks
JIT-visible i64 bodies and callback carriers; six Java runtime class controls
are byte-identical. The preceding await profile remains historical diagnostic
evidence about channel commit/locking, with no new scheduler optimization claimed.

See [the implementation note](../../design/graalvm-qualified-interface-checker.md)
and [PLAN](../../../PLAN.md) for remaining work.
