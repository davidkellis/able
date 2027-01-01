# Typed futures and synchronization on the JVM

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Date: 2026-10-24
Status: implemented subset; full v12 and performance gates remain open

The shared exec corpus passes 108/290 fixtures, up from 95/287. All previous
passes remain green. There are 163 compilation failures, four output mismatches,
ten unverified diagnostics, and five unverified setup cases. The three new
fixtures also pass on the Go tree-walker and bytecode interpreter. Passing this
corpus would still not establish coverage of every normative spec requirement.

Evidence uses `2026-10-24-graal-future-protocol-` under
`../docs/perf-baselines/`. The previous identifiers/encoding and scheduler
checkpoints remain unchanged. The checked compiler and the subsequent bounded
task optimization have separate binary hashes, conformance reports, and timing
records. Measurements cover kernels, not representative application parity.

The final compiler is `/var/tmp/ablegraal-v12-future-protocol-final2`, SHA256
`2e673356686c8bbe4211477684e0bdf30282a3f8221b66faaf8ef2d910c3f64d`.
Its source snapshot is `/var/tmp/able-graal-future-protocol-final-source`.
The source manifest records dependencies, canonical stdlib input hashes, build
settings, verification, and evidence hashes. Pre-branch and pre-fixture reports
remain separate from the final corpus and timings.

Final validation: JVM short suite 21.521s; Go interpreter package 79.028s;
bytecode exec fixtures 17.711s; parser/moduleenv/driver and vet pass. The grammar
has 33 active passes and two explicitly held keyword cases. Native spawn parity
passes with explicit `value() or {...}`; the implicit form still hits the
reference compiler's Future/integer error. The repository wrapper fails its
historical performance evidence-ledger checked-selection equality before Go
suites; its full log is retained without rewriting historical acceptance data.

Five cohorts of ten warmups and ten timed samples produce 1,200 verified checks
per phase across native Go/JVM. Six of twelve rows miss 1.02: array 1.623x,
text_array 1.156x, wide_array 1.574x, wide_text_array 1.358x, float 1.389x, and
blocking handoff 9.942x. Pure tasks take 0.216x Go time and bounded yielding tasks
0.737x. Allocation counters on virtual threads remain unavailable, not zero.

## Typed task boundaries

`Future T` metadata carries its actual payload type. Named/generic functions,
function values, and inferred blocks can receive and return the supported
primitive, string, nominal, function, array, result, and unit representations.
Arguments and the callee are evaluated in the spawning caller before launch.
Their JVM locals are allocated during prescan, including category-two values;
only the Callable/Future boundary boxes primitives. Module fields, parameters,
ordinary fields, aliases, assignments, and generic specialization preserve
Future metadata rather than assuming every payload is i64.

Untyped function parameters use the existing specialization pipeline, with
derived annotations on a cloned definition. Hidden parameter types do not count
as explicit source type arguments. Structural inference can recover arguments
from supported kernel type constructors and instantiated nominal layouts. This
is not a general dynamic-value fallback, higher-kinded inference implementation,
or permission for per-container lowering rules.

Unannotated bindings and returns retain handle types. Blocks, if/match result
arms, inferred arrays, discarded handle expressions, and Future-typed fields
retain handles too. A context requiring the payload performs the join. Printing
a handle uses the Go interpreters' `[future]` spelling; it does not wait. This
also records a reference discrepancy: the native Go compiler prints `<future>`.
Its earlier typed i64 Future assignment failure remains a separate limitation.

## Explicit results and implicit evaluation

Explicit `value()` returns `!T`. A returned `!T` is preserved without another
result wrapper. A task returning an Error resolves normally and retains that
Error value; it does not become a failed task. Failed/cancelled observations
produce a language FutureError. Failed observations use the Go interpreter's
`Future failed: ...` message, while failed status retains the underlying detail.
Cancellation returns an error value; it does not throw from explicit `value()`.
An internal observation carrier keeps arbitrary JVM operand-stack prefixes
intact when choosing success versus failure.

Implicit payload evaluation uses a different entry point: it rethrows the
original memoized task failure, as required by §12.3. Cancellation becomes a
raised FutureError. Existing `or`, propagation, match, and error-interface
operations handle explicit results. Result handling now preserves stack
prefixes, and rescue binds an Error rather than an untyped carrier object.
The existing void-entry propagation convention preserves the actual Error for
rescue instead of exposing the old host `dynamic failure` exception. General
composite nil/Error propagation and compatible enclosing-union returns remain
unfinished.

Canonical Pending/Resolved/Cancelled/Failed and FutureStatus have stable JVM
identities distinct from ordinary source structs of the same spelling. Status
does not wait or call user-defined `message()` code. Its cold failure-detail
path reads stored strings/fields; formatting arbitrary custom errors and nominal
exchange across dynamic loaders
still need a complete policy.

## Channels, mutexes, and await

The former ArrayBlockingQueue prototype is replaced with a lock/condition
runtime. Zero-capacity channels rendezvous; buffered channels drain after close.
Blocked senders/receivers are woken by close and cancellation. A presence wrapper
distinguishes a transmitted nil from no received value. Try operations commit
under the channel lock. Mutex ownership follows Go's semantics, permitting a
different task to unlock, with cancellation-aware waiting and typed unlock
errors. Host kernel failures are converted to language Error values on raised
paths, while successful operations remain direct typed calls.

Expected `Channel T` annotations can determine constructor payloads without a
later send. Explicit imports of only the supplied Channel/Mutex capabilities
also work in loaded packages. This is an explicit kernel boundary, not nominal
container recognition. The loader still collects sibling files and dependency
packages; a multifile test guards against bypassing that graph. Other kernel
imports continue through ordinary lowering and remain largely unsupported.

Future await arms preserve uniform supported payload types. Channel/mutex arms
retry a lost commit race without invoking the callback or blocking on the losing
resource. Cancelling a parked await interrupts its wait and retires the worker.
The fairness cursor uses floorMod across overflow. Callback methods now use the
ordinary function prologue, so pattern and task locals have initialized verifier
types on every branch. Nested callback IDs are reserved before lowering bodies.

This is still a partial await implementation: it accepts a literal arm array;
callbacks are restricted to i64 results and have incomplete capture support.
Arbitrary Awaitable/iterable implementations, registration/waker cancellation,
mutual rendezvous between await-only arms, and heterogeneous result joins remain
required work. Polling and retry are not evidence of the full §12.6 protocol.

## Bounded task optimization

The existing eager pure-task proof remains bounded by the expanded AST cost and
rejects loops, recursion, captures, globals, effects, unknown calls, and nominal
dispatch. A separate lane allows only the intrinsic zero-argument future_yield
and future_cancelled helpers in addition to that closed primitive subset. Source
functions or globals shadowing a helper reject the proof.

These bodies may run in a permitted child-first schedule. The contextual lane
installs its own task context and restores its parent; it cannot publish its
handle before completion. Neither lane creates independently runnable work or
needs a pending-queue entry. Direct eager execution retains FutureTask terminal
publication, cancellation-after-completion behavior, and memoized exceptions,
without its independent runner claim. Exception traces stop at the task boundary.
Blocking, captured, effectful, recursive, or unbounded bodies still use an actual
virtual thread. A new blocking channel-handoff benchmark forces this path and
remains in the performance inventory even if the bounded rows improve.

## Frontend and verification lessons

`ch.receive() or {...}` previously parsed as a generic struct literal whose type
contained `or`. A grammar corpus reproduction preceded the fix. Type-identifier
contexts exclude operator/control keywords while retaining `fn` callable types
and `Iterator` syntax. Declaration/member keyword APIs remain unchanged; the
blanket §6.9 keyword-policy contradiction is still unresolved. The parser was
regenerated and Go was forced to relink it. The active grammar suite passes 33
cases; two blanket-keyword negative cases remain held.

The JVM verifier caught two additional omissions: Future locals needed reference
initialization on paths that skip a loop body, and await callbacks needed the
same pattern/local prologue as ordinary functions. Preserve these regressions
when changing emission. Handler-only locals must not leak their types into
normal-path stack maps; use preinitialized scratch slots or prescan allocation.

The final audit also found three compiler stack-underflow panics when the final
if arm raised and an earlier arm produced a value. The common join now restores
the surviving arm's stack type. A focused String/result regression covers both
the successful value and exception paths; the fresh corpus has no compiler panics.

Three existing fixture sources incorrectly used `or` to catch `raise` (one also
used `! or`). Section 11.3 explicitly makes exceptions orthogonal to Result and
requires rescue. Their intended fallible branches now return ordinary Error
values, with unchanged expected output. Both Go interpreters exercise the
corrected sources. A separate JVM test asserts that a raise in a Result-returning
function still escapes `or` and is caught by rescue. The old sources/reports are
retained in the pre-branch/pre-fixture evidence rather than rewritten as passes.

Another frontend gap remains: the competition test required spaces in
`while i < 100`; `while i<100` reached a generic/type ambiguity. The test uses
the unambiguous spelling. General expression/type disambiguation is not complete.

## Remaining gates and next work

Three newly reachable fixtures assume the Go harness's default SerialExecutor
ordering: async_spawn_combo, future_fairness_cancellation, and
future_handle_value_view. The preemptive JVM runtime differs in initial output
order or cancellation races. They remain recorded mismatches; the harness does
not rewrite expectations or force production scheduling to imitate a serial
fixture mode. An optional deterministic executor is separate work. The existing
ensure_error_passthrough mismatch also remains: its expected stderr is empty
despite the required unhandled-error diagnostic.

Complete custom error details/identity, method spawning, nested Future contexts,
general interfaces and kernel source, Awaitable registration/capture/result
types, dynamic values beyond the i64 ABI, remaining numeric and control-flow
rules, canonical stdlib/IO/host/tooling coverage, and the normative audit. The
retained native compiler and repository-wrapper failures remain documented in
the preceding handoff; they were not relabeled as successes here. Performance
work must retain the blocking handoff and add verified applications while
addressing every row above 1.02, rather than averaging misses away.
