# 2026-11-02 — Callable-value input inference

The selected compiler fixes the six retained callback-input programs without
changing their expected outputs. Full v12 conformance and universal warmed
<=1.02 native Go performance remain unmet.

Compiler: `6da07586f0451051fd428bb7f323509d4aa72948400c4f7eea527632f6077dc3`. Raw frame: `/var/tmp/able-graal-callable-inputs1`.
The adjacent source manifest binds selected inputs, source closure, compiler,
audit, compatibility, tests and all retained raw artifacts.

| Workload | Able / native Go runtime | All cohort and interval gates |
| --- | ---: | :---: |
| member_forwarding | 0.086278 | yes |
| forwarded_overloads | 0.078230 | yes |
| overload_callbacks | 0.895614 | yes |
| callback_forwarding | 0.097186 | yes |
| wrapped_await | 0.967255 | yes |
| dynamic_retired_unions | 0.516001 | yes |
| dynamic_retired_nominals | 0.583411 | yes |
| dynamic_helper_results | 0.081625 | yes |
| fiber_worker_batches | 0.908391 | yes |
| callable_forwarding | 0.292617 | yes |

Each row uses five alternating paired cohorts, 100 measured samples per cohort,
CPU 0, -Xbatch and one active JVM processor. JVM warmup is 50000 excluded calls,
100000 for the worker; native Go warmup is 100 excluded calls. An excluded
200ms carrier hold precedes the final 10000 JVM warmups. Every warmup and sample
is checksummed. Recursive JIT queue, nmethod, trap, invalidation and compilation
span checks use the unchanged timestamp harness and a 2ms clock margin. Every
measured phase must retain a Graal-compiled Program body. Normal background
activity is permitted by the user. No cohort is removed.

The new benchmark uses v12's standard Apply Args Result declaration. Both
implementations store the loop position on the same mutable concrete receiver,
then call its one-argument callback method through a field. The stored callback
retains a nominal offset capture. Go uses ordinary methods and closures, with
no artificial noinline or interface penalty. Native reference builds clear the
compiler-build Go overlay. Boundary counts and an independent bounded arithmetic
closed form check both implementations. The unpublished expanded Apply variant,
its inputs and its development measurements remain separately retained.

Callback inputs now infer through checked callable objects, Apply-valued fields,
closed and generic function values, safe calls, explicit outcome handlers and
supported dynamic wrappers. Field priority, protocol identity, native results,
monomorphic storage and argument effects retain their checked behavior. Generic
closure field initialization and outcome-probe scan state are corrected. General
tasks continue to use virtual threads; scheduler/runtime classes are unchanged.

The new runtime-defined callable-field workload averages 0.292617x native
Go after 50000 excluded JVM warmups. 10 of ten measured workloads meet every
cohort and upper interval gate. The worker uses 100000 excluded JVM warmups;
other rows use 50000, native Go 100. All five paired cohorts remain recorded.
50 of 50 selected JVM measured phases are JIT-clean. Normal background
activity remains permitted. All 117 checksum workloads pass; 107 have no
current-compiler timing window. Earlier results keep their original scope.

All 1186 selected JVM roots pass or skip across four complete batches:
2404 passing leaves, 6 skips, maximum leaf 28.08s. Both full strict Go fixture
suites pass (465.255s / 444.760s; 3277 pass events each, 3163 leaves each).
Parser/typechecker and scoped vet pass. Five built regression controls, 60
independent count controls and eighteen repeated original JVM executions pass.
All 300 preceding benchmark inputs remain unchanged; three are added. Closed
rebuilds are identical.

Compatibility is 465/487, preserving all 486 preceding fixture sources, oracles
and reviewed statuses. Ten normative reviews are partial, 217 unverified,
none certified complete. Invalid combined-fixture drafts, the interrupted run,
initial compiler panics and the unpublished benchmark variant remain recorded.
A separate private-Apply declaration-home difference from both Go runtimes is
retained for review. Three historical root spec-fingerprint failures remain.
The spec and 543 external runtime/stdlib inputs are unchanged. Full v12 and
universal warmed <=1.02 native Go runtime remain unmet.

The new shared fixture passes three independent JVM executions. Every original
probe passes three executions separately; both Go modes agree on its output.
Two additional package/lexical-safe probes agree across runtimes. A separate
private-Apply implementation produces 457 on the JVM while both Go modes fail
its call; that declaration-home comparison remains open. The shared fixture
oracle does not absorb it. Initial invalid combined-fixture drafts and the
interrupted full run remain distinct from the complete selected validation.

The source spec, Go AST, parser/grammar and scheduler are unchanged in this
tranche. Complete Go parser and typechecker suites pass. The preceding full
46-case grammar result retains its source identity. Five mutations remove each
new mechanism independently and are detected; all selected test leaves stay
under one minute. Runtime class controls and native disassembly verify that
checked dynamic bodies and callbacks use native i64 methods with the existing
virtual-thread runtime.

The scoped review marks no normative section complete. Remaining work includes
generic Apply methods, open receiver/local-flow contexts, dynamic declaration
and proof graphs, numeric boundaries, broad host/concurrency behavior and the
remaining representative performance corpus. See
[the implementation note](../../design/graalvm-callable-inputs.md) and
[PLAN](../../../PLAN.md).
