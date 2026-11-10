# 2026-11-03 — Open constructor interface namespaces

The selected compiler implements concrete qualified constructor receivers.
Full v12 conformance and universal warmed <=1.02 native Go remain unestablished.

Compiler: `4683241d97902d296ff9499934f042a357000582ddbc665da858dfd126ec7a66`. Raw frame: `/var/tmp/able-graal-hkt-qualified2`.
The adjacent source manifest binds the immutable sources, compiler/reference,
checks, compatibility review, complete timing records and retained artifact index.

| Workload | Able / native Go runtime | All qualification gates |
| --- | ---: | :---: |
| member_forwarding | 0.078915 | pass |
| forwarded_overloads | 0.078783 | pass |
| overload_callbacks | 0.912003 | pass |
| callback_forwarding | 0.085964 | pass |
| wrapped_await | 0.921071 | pass |
| dynamic_retired_unions | 0.422085 | pass |
| dynamic_retired_nominals | 0.558317 | pass |
| dynamic_helper_results | 0.079574 | pass |
| fiber_worker_batches | 0.906225 | no |
| callable_forwarding | 0.280877 | pass |
| static_forwarding | 0.079904 | pass |
| qualified_callbacks | 0.911659 | pass |
| hkt_namespaces | 0.914306 | pass |


Open qualified constructor-interface calls now infer owner arguments from
concrete receivers and captured dictionaries. Explicit trailing constructor holes
preserve bound nominal prefixes across shared checking, both Go runtimes and JVM
lowering. Method generics retain their source arity. Namespace identity, shadows,
private proofs and interface-static restrictions have independent controls.
Production concurrency continues to use JVM virtual threads.

All 1203 JVM roots pass or skip across four complete batches:
2476 passing leaves, 6 skips, maximum leaf 37.68s.
Both full strict Go suites pass (786.638s / 766.188s;
3283 / 3283 pass events). Parser, typechecker,
scoped vet and one-process checker/CLI/interpreter integration controls pass.
Five built regression controls, 96 independent count controls and repeated
verifier-backed original/fixture executions retain their records. Closed compiler
and reference CLI rebuilds match.

Fresh warmed windows qualify 12/13 measured workload names.
The new runtime-defined constructor workload averages 0.914306x native Go;
its complete qualification result is pass.
All 120 checksum workloads pass; 107 remain untimed on this compiler. All 309
preceding benchmark input hashes are unchanged; three new inputs are added.
Every timing window retains five alternating cohorts and 10000 samples per
cohort, with excluded/checksummed warmups. 64/65 JVM timed phases
are JIT-clean. Normal background host activity remains permitted.

Compatibility is 468/490, preserving all 489 preceding fixture sources, oracles
and reviewed statuses. Normative review is 15 partial, 212 unverified, none
certified complete. Three historical root spec-fingerprint failures remain.
The v12 spec and 543 external runtime/stdlib inputs are unchanged. Generic
constrained constructor receivers, nontrailing holes, phantom owner inference,
Go runtime alias lookup, general namespace flow, dependent statics, dynamic ABI,
broader concurrency/host applications and the remaining normative inventory
remain open. Full v12 and universal warmed <=1.02 native Go remain unestablished.

Windows failing complete qualification: fiber_worker_batches.

The worker mean is 0.906225x native Go, maximum cohort 0.945717x and interval upper bound 0.943667x. All numeric speed limits pass. It remains unqualified because the fifth timed JVM phase contains continuation/scheduler traps, invalidations and recompilation. These include VirtualThread.runContinuation/submitRunContinuation, ForkJoinPool.poolSubmit/runWorker/signalWork and FutureTask.awaitDone. Activity starts about 0.305s into its 5.776s timed phase; it is not loop teardown outside the clock margin. No additional resampling replaces this window. The complete trace and worker-final-diagnosis1.json remain retained.

Every window uses CPU 0, -Xbatch and one active JVM processor. Go excludes 100
warmups; JVM excludes 50000 except callback_forwarding (1000000) and
fiber_worker_batches (200000). These counts were declared before measurement.
Each implementation retains every warmup and sample checksum. JVM compilation,
queue, nmethod, trap, deoptimization, invalidation and complete compilation spans
are reviewed against the entire timed phase with the unchanged 2ms clock margin.
Graal-compiled Program methods must exist in all 65 measured JVM phases. Every
cohort ratio and the paired descriptive 95% interval upper bound must be <=1.02.
No resampling replaces a miss, and no speedup is inferred solely from a new window.

The unchanged timestamp harness prewarms its carrier guards, holds the carrier
for 200ms before the last 10000 warmups, and applies periodic post-record 20ms
holds outside measured calls. The same harness source and nested classes are
copied before launching each window. Monitoring is informational; no quiet-host
admission or pause of unrelated jobs is required. Native Go builds clear overlay
flags and retain the actual source inputs. Short checksum smoke timings are
unqualified.

The new Able workload defines Feed A for M _ and its generic method at runtime,
then calls Feed.feed<i64> with a concrete generic receiver and an inline lambda
capturing a mutable nominal offset. Go uses the corresponding generic receiver,
free function and inline closure. Neither side adds a noinline boundary or an
artificial runtime interface. Independent count controls check n(n-1)/2+7n;
worker controls use their separate triangular reduction oracle.

The shared fixture prints nine specified results, including qualified and
ordinary lookup on a constructor with a fixed String prefix, method generics,
method values and captured views. Its sources and oracle are additional inputs;
no preceding fixture or expectation is edited. Original direct Tag.tag programs
now pass both strict and trusted Go modes and three independent JVM executions.
The alias probe passes the JVM but retains Go runtime I64Tag lookup failures.
Those distinctions remain outside the fixture score.

Earlier drafts exposed same-file declaration confusion, a missing Go receiver
prefix and a missing coverage status. Their failed observations and corrected
runs remain retained. One development trusted-runtime launcher used an
unsupported flag; the corrected launcher uses run --skip-typecheck. The first
constructor mutation build reached its build-process timeout; continuation
retains the completed earlier controls and finishes the remaining mutants.
The first full Go suites also expose bare-constructor lookup, inherited plain
Self substitution and fully applied constructor regressions. Focused and full
suites are repeated after the general corrections. The first runtime-only
correction preserved Graal binary identity, but the later checker correction
changes it. This selected compiler receives fresh JVM/Go suites, checksum runs
and all 13 timing windows. Previous candidate records remain in the indexed
parent experiment. No timing score transfers between compiler binaries.
These corrections do not change any source oracle or timing gate.

Parser, canonical AST, Java runtime classes, production scheduling and external
stdlib are unchanged. Implementation selection uses shared nominal translation
rules. This tranche certifies concrete trailing-hole receiver cases only; it
adds no rank-2 or arbitrary higher-kinded language feature. Generic constrained
receiver checking, arbitrary hole placement, method-only constructor arguments,
owner inference from other arguments, namespace flow and full coherence remain
open. Compatibility counts are not a language completion percentage.

See [the implementation note](../../design/graalvm-open-constructor-namespaces.md)
and [PLAN](../../../PLAN.md) for remaining work.
