# Callback inputs through overload groups

Callback inputs now infer through overload groups and simple package-qualified
forwarding. Known other arguments and available generic bounds remove incompatible
candidates; every remaining viable declaration must agree on the full input
contract. Stored closures, sibling lambdas, nullable defaults, Future projection,
native results and private implementation choices retain checked behavior.
Nested inference shares an active bounded probe, fixing a reproduced compiler
stack overflow without defining rejection as a language rule. General tasks
remain Java virtual threads; scheduler, IO and await class images are unchanged.

The new runtime-defined forwarded-overload workload averages
0.078722x native Go runtime after 50000 excluded JVM warmups.
6 of eight initial current-compiler windows meet every cohort and upper
interval gate. The separate forwarding follow-up, with a 200ms excluded settling
period during warmup, meets those gates. 7 of eight measured
workloads have a qualifying window; every initial observation remains retained.
Retained misses or unqualified rows: callback_forwarding, fiber_worker_batches.
40 of 45 JVM measured phases are JIT-clean. Normal background activity remains
permitted. All 115 checksum workloads pass; 107 have no current-compiler timing
window. Older measurements retain their own compiler and workload scope.

All 1170 JVM roots pass or skip across four complete batches:
2321 passing leaves, 6 skips, maximum leaf 34.91s.
Both full strict Go fixture suites pass (221.724s / 212.815s;
3273 / 3273 pass events). Four built regression controls,
36 independent count controls and twelve repeated original JVM executions pass.
The initial bytecode run exposed a cancellation-test race; a test-only barrier
passes 200 repetitions, with the original failure retained and both full suites rerun.
All 294 preceding benchmark inputs remain unchanged; three are added. Four
parent-failing sources execute their independently expected outputs. Four
closed builds are byte-identical; scoped vet passes.

Compatibility is 463/485, preserving all 484 preceding fixture sources, oracles
and reviewed statuses. Eight normative reviews remain partial, 219 unverified,
none fully certified. Both Go modes agree on the new shared static fixture;
the original combined probe retains their runtime-defined String/i64 contract
failures. Arbitrary receiver/nested qualified forwarding, open callable and
dynamic contexts, retired executable/proof graphs, broad host/concurrency
coverage and universal native speed remain open. The root runner retains three
historical spec-fingerprint failures. The spec, Go runtime implementation and 543 external
runtime/stdlib inputs are unchanged. Full v12 and universal warmed <=1.02 native
Go runtime remain unmet.

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | JIT qualification | Gates |
|---|---:|---:|---|---|
| forwarded_overloads | 0.078722 | 0.077787–0.079660 | normal_host | met |
| overload_callbacks | 0.924419 | 0.863290–0.986876 | normal_host | met |
| callback_forwarding | 0.093256 | 0.089839–0.096804 | unqualified | miss |
| wrapped_await | 0.915134 | 0.853252–0.982065 | normal_host | met |
| dynamic_retired_unions | 0.461915 | 0.437187–0.487956 | normal_host | met |
| dynamic_retired_nominals | 0.544860 | 0.306286–0.836842 | normal_host | met |
| dynamic_helper_results | 0.105525 | 0.073880–0.134793 | normal_host | met |
| fiber_worker_batches | 0.992484 | 0.794164–1.198308 | normal_host | miss |
| callback_forwarding (200ms settle) | 0.091167 | 0.086015–0.096569 | normal_host | met |

Selected compiler SHA-256: f3f738db223f0c5012eec1c97502f2e15bb2786306fcfc988c7875146572aee7.

Each row uses five alternating paired cohorts on CPU 0, 100 excluded native Go
warmups, 50000 excluded JVM warmups and 100 samples per implementation/cohort.
An initial launcher missed the unchanged nested harness exception class and
failed before JVM samples. Its failure, commands and generated artifacts are
retained; the aborted Go-only cohort has no retained raw stdout or paired result.
Fresh complete windows use distinct directories and retain each process stdout.
The original eight windows use the preceding timestamp harness. The follow-up
adds a 200ms nonblocking carrier hold after 40000 excluded workload calls, then
runs the final 10000 excluded workload warmups. All five original forwarding
phases overlap ForkJoinPool.runWorker compilation; they remain unqualified.
The follow-up repeats all five cohorts with the predefined settling protocol,
without selecting or discarding cohorts. The -Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m
settings match the preceding checkpoint. All 2263500 window payload calls are
checksummed. Recursive JIT queue, nmethod, trap, invalidation and task-span
review uses a 2ms clock margin. Every JVM phase contains Graal/JVMCI Program
methods. Every miss and unqualified cohort is retained. No quiet-host admission
is imposed: the maintainer permits normal background activity, which remains
informational. Timings begin after this checkpoint's own broad checks and smokes.
No short smoke or earlier compiler's mean supplies a qualification for this one.
The worker mean is 0.992484x, but its first paired cohort is 1.281443x and the
upper interval is 1.198308. The clean-JIT window therefore misses the required
cohort/interval gates; background activity does not remove that result.

The new program is introduced only at runtime. Both implementations reduce one
million stored closure calls through ordinary generic/forwarding helpers. The
closure captures a small record and returns i64. Native Go uses no artificial
inlining barrier. The independent checksum is n*(n-1)/2+7*n, also checked at 0,
1, 2, 17, 1024 and 1000000. Wrapped-await and virtual-worker count controls retain
their own shapes and formulas. Launch, first compilation/installation and warmup
are recorded separately and excluded from steady execution. The original seven
workload inputs are unchanged; the one-million bound belongs only to the newly
introduced program. All 115 short smoke timings remain unranked.

Focused tests cover numeric/text overloads, callback position, final nullable
defaults, explicit generics, Future value projection, stored and aliased closures,
mutable captures, generic/nominal results, forwarding chains, ordinary/dependent
bounds, sibling lambdas, simple package aliases and caller/declaration private
proofs. Full semantic input vectors must agree; the ordinary matcher still checks
bodies/results, specificity and invariant monomorphic storage. The AST/parser,
nominal translation, Java runtime and external stdlib remain unchanged. Five
runtime JARs retain native step(long) and callback call(long) methods. Six runtime
class controls match the immutable parent byte for byte.

Four built mutant compilers remove one mechanism each: overload-group support,
known-argument filtering, available bounds, or qualified lookup. Each selected
positive source first executes its independent output; the mutant then fails to
infer the callback input. The old compiler rejects all four original sources;
the selected compiler independently executes 159, 167, 153 and 163 three times
each with full JVM verification. Both Go modes agree on the first two originals;
the original result/stored cases retain their reference differences. The shared
five-line static fixture agrees across all three runtimes and executes three
additional JVM runs. Its earlier combined static/runtime-defined source remains
retained: Go passes the first five lines then fails its dynamic half, while the
JVM produces all ten. That source/oracle was not overwritten by the separate
static fixture.

An exploratory compiler crashed with a fatal Go stack overflow on a cyclic
sibling-lambda inference source. Its binary, exact source and full stderr remain
retained. Sharing the active probe across temporary/stored contexts now bounds
that work. The unanchored case finishes with an ordinary diagnostic, and the same
shape with an explicit result anchor compiles and executes its nonrecursive path.
The safety regression accepts future successful compilation as well as an
ordinary diagnostic; it does not require a language-level rejection.

The initial full bytecode suite retained one failed cancellation test:
TestFutureCancelBeforeStart used future_yield() to try to delay a task returning
42, but the goroutine could legally resolve before the caller requested cancel.
Section 12.2 makes cancellation a request, not retroactive cancellation of a
completed task. A test-only native channel barrier now prevents the task from
proceeding until RequestCancel has been issued. Its Cancelled/status/value
assertions are unchanged; no runtime semantics or production code changed.
The corrected test passes 100 repetitions in each mode; both complete reference
suites are rerun. The original full failure and unchanged assertions remain
retained. The JVM compiler rebuild after this test-only edit is byte-identical.

All 484 preceding corpus sources, expectations and reviewed statuses are
unchanged. A successful raw observation cannot erase a historical unresolved
scheduler-order mismatch. Nine compile errors, three output mismatches and ten
unverified diagnostics remain. Eight scoped normative reviews remain partial;
compatibility counts are not a language-completion percentage. The unchanged
root wrapper fails three historical spec-fingerprint tests. All passing leaves
are below one minute; the full JVM inventory is divided into four complete
balanced batches. The conformance/smoke drivers use two independent workers.

Design: v12/design/graalvm-forwarding-groups.md. Raw checkpoint:
/var/tmp/able-graal-forwarding-groups1. Adjacent evidence and source manifest bind
the selected compiler, sources, controls, every timing window and remaining gates.
Full v12 and universal warmed native Go parity are still unproven.
