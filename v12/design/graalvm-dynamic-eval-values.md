# Dynamic evaluation values and namespace state

The previous compiler forced `dyn.eval` through an `i64` function and did not
lower `dyn.Package.eval`. An original String control failed its numeric
projection; the package control failed compilation. Both sources and their
diagnostics remain in `/var/tmp/able-graal-dynamic-eval1`.

Evaluation now parses the complete module through the existing declaration
compiler. Its generated `$eval` function owns the executable module body and
returns the last value; declaration-only and empty bodies return void. Binding
resolution still treats the body as module code, so assignments use persistent
package storage rather than accidentally creating function locals. Imported
modules retain ordinary eager initialization. The synthetic entry is not
published as a public dynamic package symbol.

The declaration snapshot retains callable names separately from replacement
groups. This lets an evaluation find retained nongeneric functions, including
private functions, without replaying the initializers of variables. Calls use
the existing package-owned local linker. New definitions and value/type
replacements update that retained name set. The
implicit `dyn.eval` namespace shares state across calls, and package eval uses
its package's state and inherited source-resolution context.

Functions written beside package variables are kept like all others: a later
unit compiles them again, and they call the newest version of what they name.
When one of them does not compile against new text (a replaced function has
another result type), that unit links to the compiled ones instead, and the
calls that do not fit raise when they run.
The exception is a unit with a variable whose type is a struct that implements
Error. Later units cannot take over such a variable, so the functions of that
unit stay as they were compiled, and replacing one is not seen by the others.

The runtime invokes the entry through a native method handle and its existing
producer-owned semantic encoder. No scalar return descriptor is guessed. The
result retains its language type, nominal identity and callable captures. Its
outer outcome marker preserves a pending Future until the consumer requests a
value; evaluation does not hold the package publication monitor while executing
the Able body. Scheduling continues to use ordinary virtual tasks.

Explicit eval values carry a compiler-only dynamic-value marker. Their physical
ABI and type identity remain the shared semantic-value representation. Field
reads, indexed reads and callable invocation use runtime checks;
opaque native transport still requires its existing checked static projection.
The marker survives stored dynamic global metadata. This distinction avoids
weakening static native boundaries merely to support an explicit dynamic API.

Returned failures remain ordinary values. Raised user Errors retain their
original payload through the existing error encoder. Reflection is limited to
this cold API failure edge. Message-only failures become ordinary message Errors.
Parse and lookup/compilation failures are inspectable, but typed ParseError
identity, UTF-8 spans and end-of-input metadata remain open.

An additional consumer control reproduced a false compile-time rejection in
`fn value()->!i64 { dyn.eval("7_i64")! }`. Failure dispatch now remembers whether
a failure came from an unknown semantic value. Only those unknown alternatives
receive deferred return-contract checks. A known outer Error or Option nil still
requires a compatible static return type. The positive value, returned Error,
actual incompatible nil and both known static rejections have separate checks.

Retained callable names also need open result inference in the evaluator. A
stateful definition returning String reproduced a second scalar guess: eval
requested `()long` from `()String`. The evaluator's direct dynamic calls now
infer the existing semantic-value result instead. Controls cover retained
String, bool, Array, void and pending Future results, including a subsequent
operator and channel-ordered release. Ordinary function inference is unchanged.

Focused tests cover scalar widths, String, bool, nil, void, arrays, nominal
values, returned callables, shared captures, private bindings, redefinition,
single initialization, evaluation order, inspectable failures and a pending
Future released through a channel. Original Go CLI probes are retained alongside
their actual outputs; they do not establish parity. Empty eval currently returns
nil and exits early through propagation in both Go modes, while package probes
hit an overload ambiguity.

The original runtime-cache test exceeded its budget during repeated cold Java
builds. It is split into five bounded tests for reuse, corruption, compiler
identity, unavailable storage and concurrent publication. Verified current
runtime classfiles supply the controlled external compiler output. Compiler
processes, cache files, invocation counts and JVM executions remain real. The
wrapper forwards version/property queries so native JNI discovery is exercised.
All five focused tests pass below nine seconds; original failed attempts remain.

The new benchmark creates its stored callable through eval, then invokes it in
a loop. Native Go uses an equivalent stored function value. Both sum
`2*index+1`; an independent oracle is `max(count,0)^2`. Static and dynamic prefix
controls cover -3, 0, 1, 3, 8, 17 and 64. Creation, compilation and warmup are
outside timed calls. The matched benchmark does not establish failure-path or
general eval performance.

Full v12 and universal warmed 1.02x native-Go performance remain unestablished.
Relative package routing, wildcard imports, general runtime-dependent overloads
and generic exports, open methods/constructors, typed ParseErrors and the other
roadmap gaps remain open. Dated validation and performance records bind the
selected compiler, sources, exact execution coverage and every measured cohort.

The retained kernel-task miss was profiled with its exact current consumer JAR.
The diagnostic checks 75600000 across warmup and two million recorded calls.
Its 5634 CPU samples concentrate in virtual-thread scheduling, waiting and task
registration: runContinuation 1731, Task.run 904, awaitDone 773 and map putVal
648 inclusive samples. Counts overlap. No map replace sample occurs. Futures
and Task bytecode match the preceding final kernel-pool compiler; an older
development profile used different Task bytecode. This diagnostic does not
qualify performance or establish a causal timing comparison.

The workload spawns an Array mutation and immediately waits. It is not a pure
scalar worker. Investigate general bounded, non-suspending immediate joins while
preserving argument preparation, mutation, task/error identity, cancellation,
wakers and scheduler diagnostics. Do not apply pure-worker batching to it without
the corresponding proof. Evidence: `profile1/summary.json` in the raw frame.

Check typed external consumer return contracts before freezing a compiler, in
addition to direct API calls and successful benchmark bodies. Preserve rejected
candidates and interrupted runs; count only complete selected test partitions.

Validation: `../docs/graal-dynamic-eval-values-2026-11-03.json`.
Measurements: `../docs/perf-baselines/2026-11-03-graal-dynamic-eval-values.md`.
