# Callback-body checking in overload resolution

Overload candidates now check callback bodies against their own input/result
context before specificity selects a winner. Generic inference keeps derived
lambda annotations private to each candidate. The initial function list owns
specializations also discovered by the early type walk, preventing duplicate JVM
methods without merging distinct declarations. Native results, captures, void
callbacks, nested generic context, imports and private implementation choices
retain checked behavior. General tasks still use virtual threads; Java scheduler,
IO and await classes are unchanged.

The runtime-defined overloaded-callback workload averages
0.911105x native Go runtime after 50000 excluded JVM warmups.
6 of seven longer-warmup windows meet every cohort and upper interval gate.
Retained misses or unqualified rows: callback_forwarding.
30 of 35 JVM measured phases are JIT-clean. The first seven windows,
with 20000 excluded warmups, are retained separately: scheduler compilation
overlapped two workloads. Normal background activity remains permitted.
All 114 checksum workloads pass; 107 lack current-compiler timing qualification.
Earlier results retain their own compiler and warmup scope.

All 1162 JVM roots pass or skip across four complete batches:
2283 passing leaves, 6 skips, maximum leaf 31.62s.
Both full strict Go fixture suites pass (458.255s / 436.454s;
3271 / 3271 pass events). Four built mutation controls,
36 independent count controls and nine repeated original JVM executions pass.
All 291 preceding benchmark inputs remain unchanged; three are added. Four
parent-failing programs execute their independent expected results. Closed
rebuilds are byte-identical and scoped vet passes.

Compatibility remains 462/484, with all 484 preceding fixture sources, oracles
and reviewed statuses unchanged. Eight normative reviews are partial, 219
unverified, none fully certified. Both Go runtimes retain strict-checker and
trusted-execution callback-return differences on the original probes. Typed-pattern mismatch probes preserve §5.2.7’s Error result and absent binding.
Arbitrary overloaded forwarding, stored/open callable contexts, runtime-dependent
selection, retired executable/proof and Error/interface graphs, broader host and
concurrency coverage, and universal native speed remain open. The root runner
retains three historical spec-fingerprint failures. The spec, Go interpreters and
543 external runtime/stdlib inputs are unchanged. Full v12 and the universal
<=1.02 runtime goal remain unmet.

Initial windows: 20000 excluded JVM warmups

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | JIT qualification | Gates |
|---|---:|---:|---|---|
| overload_callbacks | 0.929008 | 0.897124–0.961876 | unqualified | miss |
| callback_forwarding | 0.108337 | 0.075987–0.140349 | unqualified | miss |
| wrapped_await | 0.979254 | 0.950559–1.007707 | normal_host | met |
| dynamic_retired_unions | 0.458678 | 0.430129–0.489136 | normal_host | met |
| dynamic_retired_nominals | 0.555618 | 0.506746–0.609824 | normal_host | met |
| dynamic_helper_results | 0.080738 | 0.077244–0.084256 | normal_host | met |
| fiber_worker_batches | 0.907322 | 0.865401–0.950646 | normal_host | met |

Longer warmup: 50000 excluded JVM warmups

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | JIT qualification | Gates |
|---|---:|---:|---|---|
| overload_callbacks | 0.911105 | 0.873729–0.949289 | normal_host | met |
| callback_forwarding | 0.093113 | 0.089689–0.096579 | unqualified | miss |
| wrapped_await | 0.943266 | 0.910698–0.976548 | normal_host | met |
| dynamic_retired_unions | 0.456638 | 0.447800–0.465634 | normal_host | met |
| dynamic_retired_nominals | 0.571268 | 0.560513–0.582191 | normal_host | met |
| dynamic_helper_results | 0.079972 | 0.077273–0.082682 | normal_host | met |
| fiber_worker_batches | 0.908552 | 0.876147–0.940790 | normal_host | met |

Selected compiler SHA-256: fc558a046be8ec36312658194eb10cc626192ad778c8c8549f0a17e2a9763703.

Each window uses five alternating paired cohorts on CPU 0, 100 excluded native
Go warmups and 100 samples per implementation per cohort. JVM warmup is 20000
in the initial batch and 50000 in the complete repeat. The unchanged timestamp
harness runs with -Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m.
All 2471000 window payload calls are checksummed. Recursive JIT queue, nmethod,
trap, invalidation and task-span review uses a 2ms clock margin; 58
of 70 measured phases are clean. Each phase contains Graal/JVMCI-compiled Program
methods. Initial ForkJoinPool.runWorker compilation overlaps sampling in the new
callback workload and forwarding control. Every row was repeated with the same
predefined longer warmup; no initial cohort or miss is removed or merged into
the repeated samples. No quiet-host admission is imposed. Background activity
is permitted and informational, as directed by the maintainer.

The benchmark source is introduced only at runtime. Each implementation captures
a small record in a callback and reduces its i64 result through the selected
ordinary helper in the same 10000-iteration loop. Native Go uses an ordinary
generic function and closure without noinline barriers. The independent checksum
is n*(n-1)/2+7*n, also checked at 0, 1, 2, 17, 1024 and 10000. Worker and wrapped-await
count controls retain their separate shapes. Launch, installation, compilation
and all warmup remain outside steady samples with separate raw records.
All 114 short smokes are correctness evidence with unranked timings.

Focused static/runtime tests cover both overload orders, concise lambdas,
explicit inputs, stored scalar/nominal results, mutable captures and effects,
void callbacks, nested generic result inference, methods and UFCS. Separate
imported tests check private aliases and different private implementation choices.
Negative cases retain explicit return contracts, ambiguity and ordinary
specificity despite an incompatible enclosing result context. The AST, nominal
translation and native callable ABI stay shared; no container or workload name
selects these rules. Five runtime JARs retain native step(long)->long bodies
and callback call(long)->long methods. Six runtime class images match the parent.

Four built mutant compilers are detected by positive tests or the independent
151-output source: omit callback body checking, candidate isolation, nested result
context or initial function emission ownership. The old compiler fails all four
retained source probes; the selected compiler executes 97, 97, 109 and 151.
Three original programs execute independently three times each under full JVM
verification. The Go original trusted runs still report expected-bool/actual-i64
return errors. Those differences remain unmodified rather than becoming v12 rules.

The first focused test run exposed duplicate native methods after selecting the
correct callback result. That failed JAR and diagnostics remain retained; the
general ownership fix removes only identical declaration pointers from the
pending queue after the initial list owns them. An early negative test incorrectly expected a
typed-pattern mismatch to fail compilation. Section 5.2.7 instead requires an
Error result and absent binding; reading that binding later correctly fails.
A captured-result control prints mismatch in both versions. The final negative
checks an explicit function return boundary. No fixture source, expected result or reviewed status
was rewritten to improve the compatibility census.

The conformance driver calls the unchanged fixture checker with two independent
workers; the smoke driver runs two independent benchmark processes. Timing waits
for this checkpoint's own broad checks and smokes. All compilation/execution
conformance limits remain 50 seconds, and every passing test leaf is below one
minute. Nine compile errors, three output mismatches and ten unverified diagnostics
remain in the census. Corpus counts are not a language-completion percentage.
Full v12 and universal warmed native Go parity are still unproven.

Design: v12/design/graalvm-overload-callbacks.md. Raw checkpoint:
/var/tmp/able-graal-overload-context1. Adjacent evidence and source manifest bind
the compiler, sources, independent checks, every window and remaining gates.
