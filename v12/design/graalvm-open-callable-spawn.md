# Open callable spawn on GraalVM

The v12 §12.2.2 call preparation rule also applies when the caller only knows
that the callee is a runtime value. Previously these direct/indexed targets
failed compilation with “spawn target is not callable”. The new path stages
the callee and all arguments once, in source order, then asks the producer to
prepare native captures before submitting the body to `Futures.start`.

The producer owns parameter conversions, nullable defaults, Apply dispatch,
and partial construction. A complete call captures the converted native
arguments in a zero-argument thunk. An incomplete call resolves to its partial
callable without executing its eventual body. Call preparation failures reach
the caller's rescue; user body exceptions belong to the Future. No user code
runs under the inline-cache publication lock. Open member/safe-member targets
and explicit generic open targets remain outside this change.

The executor remains the existing JVM virtual-thread executor. Unknown open
bodies never receive the closed non-suspending inline/bounded policies. Channel
parking and cancellation tests exercise real task suspension. This provides
fibers on JVM carrier threads; it does not establish native Go performance.

Task results retain their completion boundary marker. A task returning a
pending Future resolves to that handle; an outer `value() or { ... }` must not
observe the inner task. The initial unmarked prototype deadlocked a channel
control, while the ordinary-call control passed. Marking the prepared task's
actual result fixes that boundary without changing general FieldValue/Future
observation. Void remains successful, false does not trigger `or`, nil remains
a returned failure, and returned Error payloads preserve aliases.

## Validation and limits

Focused coverage exercises runtime eval and producer-defined callables,
Apply values, indexed callee snapshots, all-argument evaluation before
conversion, omitted nullable arguments, partials, zero arity, wide values,
void/nil/false, body failures, pending Future arguments and results, cancellation,
and returned user Error identity through alias mutation. The shared exec fixture
runs in both Go modes and the JVM. No AST, parser, canonical stdlib, archived
stdlib or frozen workspace changes are required.

A stronger Error control initially retained an untyped `or` result before
calling `message`; that form exposed a separate open-method inference gap.
The final control inspects the Error in its typed handler before and after
producer mutation. An ordinary-call control reproduces the untyped Error
method failure on both preceding and current compilers. An explicitly constructed built-in IndexError returned by
a dynamic lambda also fails an ordinary call on the preceding compiler; it
remains recorded rather than being treated as an open-spawn regression.

## Performance work

The new representative row spawns and joins a dynamically obtained callable
100 times per invocation. An independent native Go implementation snapshots
the function value and argument, runs the body in a goroutine, and synchronizes
completion with a channel. Both sum the same values; every warmup and timed
result is checked. Installation, compilation, launch and warmup are excluded
from the steady-state ratio and retained separately. The other nine existing
rows use unchanged source recipes and fresh timing on this compiler.

An indexed-write bounds-minimum trial was not selected. Five paired cohorts
returned a trial/previous interval spanning 1 and the final optimized loop still
occupied 1192 machine-code bytes. All production bounds changes were restored.
Startup allocation samples are not evidence of warmed allocations; the inspected
optimized known loop contained neither allocations nor calls. Private-channel
round trips do not qualify shared-task spawning.

Final results and remaining work are recorded in the dated validation and
performance reports. Full v12 and universal warmed 1.02x remain open gates.

## Further optimization experiment

A recording started after 200000 warmups retained 1449 allocation samples and
301 execution samples. Observed sites include virtual threads, FieldValue,
thread-local context, Future tasks, partial thunks and Prepared wrappers.
OpenCalls.target also appears in execution stacks: deferred thunk preparation
asks its view for an invocation handle on every submission. Samples identify
sites for investigation, not causal percentages or exact per-task bytes. The
largest sample weights exceed several GiB; recording instrumentation and
sampling history make those totals unsuitable as warmed allocation counters.

A four-file candidate supplied the producer's exact invocation handle as a
class-file constant. Focused semantics, actual loaded bytecode and a cold
rebuild passed. The initial 200000-warmup comparison retained ForkJoinPool
compilation in two timed phases. A second unchanged comparison with 500000
warmups had all ten JVM phases clean, but the paired trial/previous interval
was 0.628601–1.318802. No speed gain was established, so all four production
files were restored. Both trials, the candidate source/binary and diagnostics
remain retained; none replaces the selected compiler's 1.239832x spawn result.

Next, isolate task context and producer thunk transport with representative
batch sizes and matched native controls. Consider a native Callable capture
that avoids the thunk/value/prepared wrapper chain, preserving conversion
order, result markers, task identity across parking, cancellation and aliases.
Do not infer non-suspension from an erased callable signature or select a new
execution policy merely because a benchmark body is small.

Validation: `../docs/graal-open-callable-spawn-2026-11-04.json`.
Measurements: `../docs/perf-baselines/2026-11-04-graal-open-callable-spawn.md`.
