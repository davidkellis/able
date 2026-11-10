# Pure body proofs on transported callable values

Date: 2026-11-04
Status: implemented for closed bounded primitive lambdas; full v12 remains open

## Contract and scope

Sections 6.10 and 12.2.2 require runtime-created functions to keep their ordinary
semantics when spawned. The caller evaluates the callable and arguments once,
in order, and finishes preparation before submitting the body. Raised body
failures belong to the Future. A function type alone says nothing about whether
its body blocks, observes task context, or accesses mutable state.

The compiler already permits child-first completion for small closed pure
bodies. Transporting a lambda through an open callable boundary previously lost
that proof and allocated a virtual thread for every invocation. Preserve the
proof on the actual compiler-generated lambda implementation instead. This is
an execution optimization, with no new language rule or nominal-type shortcut.

## Proof and transport

`callable_task_proof.go` checks the emitted body's primitive signature, absence
of captures and free names, permitted operators, and the existing bounded AST
cost. It excludes source calls, callbacks, loops, nominal access, casts, typed
locals, explicit returns, and dictionary-dependent contracts. Arithmetic is
width-aware and still performs its ordinary overflow/division checks.

The only admitted calls are reserved wrapping/saturating integer operations on
direct integer parameters. Their implementation is a language primitive kernel
boundary. A nominal method with the same name does not qualify. Checked integer
operations return a union and remain outside this proof. Pipes can invoke Apply;
they and nominal divmod results are excluded explicitly.

A proved lambda class implements `OpenSpawn.PureFunction`. Shared function
interfaces, named-function proxies and ordinary adapters receive no marker.
After caller preparation, the producer passes the captured native callable to
`OpenSpawn.deferred`. That factory inspects the actual object's proof on every
preparation, producing a private `PurePrepared` instance only when justified.
The open call site's signature cache never stores a scheduling decision.

`Futures.start` sends these prepared bodies through the existing pure child-first
lane. Such a body neither exposes partial shared effects nor creates independently
runnable work. All unknown, stateful, blocking or task-context-dependent bodies
continue through JVM virtual threads. Completed partial construction can use the
same lane: its task returns the already-constructed value without invoking it.

Runtime ABI/cache inventories include the new marker and private prepared class.
They share ownership across dynamic class loaders. Replacing a definition with
a blocking body therefore does not inherit the previous body's proof, even when
both values share the same complete function signature and consumer call site.

## Validation

Selected compiler SHA-256:
`e7c3a077eb063476aa13b81d8dbc415e832a7442ecaa89873fe5eb561326bfea`.
The cold rebuild is byte-identical. All 5617 live and frozen inputs match;
12 changed/new inputs relative to the preceding member-result checkpoint.

- Full JVM inventory: 1322 passing roots, 3113 terminal passes and two skips.
- Full strict Go interpreter modes: 3260 terminal passes and three skips each.
- Parser/checker/AST/driver/dynamic-package checks: 835 passes and one skip.
- Scoped vet passes. Passing test leaves are below one minute; maximum 21.39s.
- Full exec corpus: 491/510 pass, nine compile failures and ten unverified
  diagnostic cases. Every preceding 508 source/oracle/status entry is unchanged;
  `12_29_open_member_spawn` and `12_30_callable_task_proofs` both pass twice.

Proof controls include captures, globals, live helper calls, lexical shadows,
callbacks, nominal lookalikes, task context, pipes, divmod, loops and over-budget
bodies. Result controls retain u8/u128 wrapping, false, void, completed-task
cancellation, failed status, memoized explicit failure, and the original raised
division error through implicit observation.

The relink control replaces a pure callable with a channel-blocking callable,
then a pure callable again, through one consumer call site. It must report
Pending before release. The JVM test uses an unbuffered channel. The shared
fixture uses an initially empty capacity-one channel: it still blocks the task,
while its release in main avoids an existing Go serial-entrypoint blocking-send
gap. The initial capacity-zero Go failures are retained separately.

The native Go AOT comparison stalls in its default serial Future bridge, before
printing the first result. A 20s test-only stack diagnostic records the caller
in `FutureValue.Await` and an idle compiled serial executor. This resembles the
preceding fixture's separate wait; the root cause is not established. No AOT
production change, executor override, oracle change or skip hides it.

The repository wrapper still stops at three historical bytecode evidence/spec
fingerprint failures. A prototype deeply nested expression also exceeded the
test budget and was terminated; the final cost-bound control uses flat statements
and runs in 0.08s. These failed checks are outside the passing census. Deep
expression compilation cost remains separate work.

## Performance and limits

The unchanged runtime-defined open-callable spawn workload now qualifies at
0.064950x matched native Go time, excluding warmup, with a descriptive paired
95% interval of 0.047187–0.083172. All five cohorts and their upper interval meet
1.02. Both compiler versions have clean JIT timing phases and active Graal guest
workload methods. The preceding compiler measures 1.243414x native in this same
window. Exact flags, warmup, both retained windows and checksums are in
`../docs/perf-baselines/2026-11-04-graal-callable-task-proofs.md`.

This qualifies one pure callable workload, not concurrent application throughput
or all programs. The historical 5/11 qualifications and 132 checksum rows belong
to earlier compilers. They were not rerun or transferred. Full spec coverage,
the 227-section normative review and the universal warmed target remain unmet.

The source spec, Go runtime/checker/AOT production, parser, AST, canonical and
archived stdlib, native benchmark sources, and frozen workspaces are unchanged.
This optimization does not settle general union-with-void coercion, inferred or
top-level propagation, nil/void Error implementations, or qualified dynamic headers.

## Handoff and process

Raw evidence: `/var/tmp/able-graal-callable-proofs-zs5ogq3s`.
Machine-readable results: `../docs/graal-callable-task-proofs-2026-11-04.json`.
Verified archives/compression and session-only cache cleanup are indexed there.
Frozen wrappers point into their own temp paths. Use fresh wrappers and cache
directories, and decompress copies outside sealed workspaces for reanalysis.

Keep scheduling proofs attached to immutable implementations, never transport
signatures. Inspect every other lambda-class emitter when changing its API.
Use flat AST-size controls to test a cost bound; deeply nested expressions also
measure unrelated compiler recursion. Exclude all ancestor prefixes when counting
terminal tests. Preserve all timing cohorts under normal host activity; distinguish
candidate/native qualification from a compiler comparison with a dirty old phase.

Next: qualify remaining workloads and realistic concurrent/IO applications,
profile mutable indexed transport and remaining task costs, complete generic/open
inference contexts, align IndexError's u64 fields across declarations/runtimes,
and investigate the separate native AOT serial Future wait. Keep invalid or stale
corpus oracles distinct from missing language support.
