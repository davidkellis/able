# JVM source resolution and task scheduling

Date: 2026-10-24
Status: retained implementation; full v12 and performance gates remain open

The final exec corpus passes 94/286 fixtures, up from 93, with no preceding
pass regressions or compiler panics. Remaining results are 176 compile errors,
one output mismatch, ten unverified diagnostics, and five unverified setup
cases. All 227 numbered spec headings still need normative coverage review.
These results establish neither full v12 support nor the requested performance.

Evidence uses the `2026-10-24-graal-resolution-scheduler-` prefix under
`../docs/perf-baselines/`: `conformance.json`, `conformance-delta.json`,
`cohorts.{json,md}`, `one-carrier.json`, and `source-manifest.json`.
The immutable compiler is
`/var/tmp/ablegraal-v12-resolution-scheduler-verified`; its source snapshot
is `/var/tmp/able-graal-resolution-scheduler-source`.

## Shared source selection

`internal/moduleenv` now owns the CLI's manifest, lockfile, override, package
cache, environment, source-root, and embedded-kernel path selection. The CLI
keeps thin adapters; the JVM frontend uses the same policy before selecting
its standalone or module-loading path. A standalone source file therefore
still checks manifest/lockfile and canonical-stdlib collisions. Runtime
source passed directly to `compileSource` does not acquire ambient imports.

The shared stdlib installer fetches the existing pinned `v0.1.0` tag, checks
its package name and version, stages the package manifest and source tree,
and atomically installs the canonical version directory. Concurrent installers
can reuse the completed install. Existing caches and overrides retain their
selection policy. An environment stdlib satisfies discovery without creating
a competing cache; an already installed competing cache remains visible and
is rejected by canonical-root collision checks. Tests isolate `ABLE_HOME`
rather than relying on the developer having an empty cache.

Embedded kernel sources moved from `cmd/able/embedded/kernel` to
`internal/moduleenv/embedded/kernel`; there is one authoritative embedded copy.
The JVM loader marks its backend as providing kernel capabilities, suppressing
automatic kernel-source inclusion. An explicit kernel import still loads its
source and may expose unsupported lowering. This option does not establish
that the JVM implements the complete kernel.

Canonical stdlib candidates require a manifest declaring `name: able`.
A workspace directory merely named `able` is not a stdlib package. A kernel
search directory below a workspace also cannot promote its parent directory
to a stdlib root. Driver tests retain explicit kernel import behavior and
cover both root-classification failures.

The conformance runner now sets `ABLE_SOURCE_ROOT_ONLY=1`, matching the Go
exec-fixture harness, before applying fixture-specific environment overrides.
Without this isolation, the repository CWD is recursively indexed, including
archived language workspaces. The initial unisolated pilot failed at source
discovery; it was not used to count language passes. Shared fixture sources,
manifests, expected output, and the language contract are unchanged.

## Task context and future helpers

`Futures.java` supplies shared task context, registration, cancellation
observation, value waiting, yielding, and diagnostic draining. Dynamic class
loaders share this runtime class, so a dynamic function called by a task
observes that task's context. Entry main executes on a virtual thread without
acquiring a spawned-task context. The public yield/cancellation helpers
therefore still raise canonical Able `FutureError` outside a spawned task.
Source/local bindings can shadow helper names normally.

The preemptive pending-task helper returns `0_i32`, as permitted by §12.2.4.
`future_flush()` waits for runnable registered tasks, skips its own task, and
can return when remaining tasks are blocked. It remains a diagnostic helper,
not a synchronization operation. Tests use channels/latches and Future values
for functional synchronization.

Implicit value evaluation re-raises the original memoized task failure. A
cancelled/interrupted wait becomes an Able `FutureError`; the interrupt flag
is restored. Cancellation is best-effort and idempotent. Raw handle inference
is preserved for handle methods; value-context inference now matches the
emitted i64 value view. These corrections do not complete the Future protocol:
arbitrary result types, status variants, the complete `!T` explicit value
contract, generic handle annotations, and general await behavior remain open.

## Virtual threads, fairness, and bounded execution

Generated entry main now runs through a virtual-thread entry class. The
benchmark host honors the artifact's entry-executor metadata, so measured
language functions use the same thread model. Old artifacts without metadata
retain their platform-thread measurement. Cold source initialization runs
before main and before dynamic publication.

A virtual thread performing an unbounded CPU loop can otherwise occupy the
only carrier indefinitely. Generated source functions with loops reserve a
private loop budget. Backward jumps, including continue paths, decrement it;
after 1,024 backedges they yield if Able tasks are pending. Spawn/lambda and
generated callback bodies own their own budgets. These checks are separate
from the public helper's asynchronous-context requirement.

A JVM `SwitchPoint`, exposed through a constant invokedynamic call site,
guards this bookkeeping. Before the first spawn, optimized code can remove
the budget updates. Starting the first task invalidates the assumption,
including already linked call sites; later-linked sites observe polling
enabled. It stays enabled, avoiding repeated invalidation for every short
task. A direct counter on every backedge was measured and rejected because
it slowed unrelated kernels; its raw measurements are retained as a control.

One-carrier tests cover a busy worker while main resumes to cancel it, and a
busy main while a worker makes progress. The preceding virtual-entry compiler
times out on both; the retained compiler completes both. Separate runtime
checks warm a linked polling guard, invalidate it at first spawn, and verify
both the existing and a newly linked guard. This is bounded backedge yielding,
not proof that every concurrency/host boundary meets §12.

Small pure primitive-only tasks may execute eagerly, returning an already
terminal Future handle. The proof rejects all captures and globals, loops,
recursive call graphs, unknown calls, context/blocking operations, printing,
nominal dispatch, and non-primitive values. It caps expanded call-graph AST
cost at 1,024: a loop-free DAG can execute exponentially many calls. Each call
is charged separately, with memoized callee cost. This is a permitted
child-first schedule: the body has no observable effects or context access,
cannot publish its handle, and has bounded execution cost. Failure remains
memoized until observed; cancellation after resolution has no effect. Tests
exercise repeated failure observation and cancellation of a completed task.
Such a task adds no runnable work and does not invalidate the polling guard.

The Future object is retained; eager evaluation may allow subsequent JVM
escape analysis. `spawn_roundtrip` measures this optimized pure case. The
separate `spawn_yield` row calls `future_yield()` and always uses the real
asynchronous path, with a matched native Go `runtime.Gosched()` operation.
It must remain visible even when the pure case is much faster. The proof
must be revisited if primitive operations acquire user-defined dispatch or
new host effects; the current primitive lowering invokes only bounded numeric
operations.

The final five-cohort comparison retains 2,200 warmup and 2,200 measured
checksums across eleven rows and four implementations. Six rows miss <=1.02
native Go time. The pure-task row takes 0.24694x Go time; the actual yielding
task row takes 5.81075x. Remaining misses also include the numeric/text array
and floating rows (1.15206-1.59493x). Raw results and per-row times are in
`2026-10-24-graal-resolution-scheduler-cohorts.{json,md}`. Virtual-thread
allocation counters are unavailable, recorded as -1/null rather than zero.

Two executor candidates were rejected. A fork/join queue allowed a waiter
to claim bounded tasks, but left completed queue entries to drain, producing
large sample outliers. Removing claimed entries through a thread-pool queue
was slower in five paired cohorts. Those raw pilots are retained, along
with the direct-counter control; no pause or missed row was discarded.

## Validation and remaining work

The full JVM short suite passes in 20.045s. The native Go comparison suite
was split by subtest name into two groups (46.546s and 23.556s); four additional
comparison groups pass in 3.158s. The two previously documented unavailable
error/pattern oracles remain skipped. Shared moduleenv and driver tests, CLI
path/lock/override integration tests, and vet pass. The Go exec fixture harness
also passes across the reference runtimes. No individual new test exceeds
one minute; all implementation files remain below 1,000 lines.

The broader short Go run passed the CLI, driver, interpreters, moduleenv,
semanticruntime, and programlower packages. It still fails the inherited
benchmark-admission feature-count assertion (23 versus 21), and the aggregate
compiler package hit a six-minute timeout; its interrupted test passes alone
in 6.553s. This is incomplete broad-suite validation. The repository wrapper
still stops at the inherited static-boundary frontier hash mismatch; its
content-addressed evidence was not rewritten to conceal that failure.

The next correctness work is the complete Future/status/value contract and
kernel/stdlib lowering, full contextual/flow typing and declaration graphs,
128-bit and missing primitive rules, dynamic value/callable/nominal exchange,
and IO/host/tooling. The isolated `Channel` examples also expose incomplete
element-type inference across closure bodies and incomplete nullable equality.
Passing the existing corpus would still require reviewing all normative spec
requirements, including negative cases. Performance work must retain every
missing/mismatched reference and add verified application workloads; kernel
timings cannot establish the universal native Go target.

The helpers target Java 21 bytecode and were executed on GraalVM JDK 25.0.4.
Runtime behavior on a JDK 21 with monitor pinning has not been established;
cold source initialization currently uses a synchronized method.

A parser gap was also reproduced: `fn looped(n:i64)->i64 {n}` followed by
`fn main(){t:=spawn looped(1); print(t)}` fails with a parser syntax error;
`looping` also fails, while `xloop` succeeds. Keyword-prefix identifiers must
retain their full identifier token. This is shared-parser work, not a reason
to add a JVM-only AST workaround or claim the existing grammar corpus proves
all identifiers work.
