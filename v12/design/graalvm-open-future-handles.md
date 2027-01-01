# Native handle methods on open Futures

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Checkpoint: 2026-11-04. This closes the open-Future member lookup failure from
[open field writes](graalvm-open-field-writes.md). Full v12 and universal warmed
execution within 1.02× native Go remain unestablished.

## Handle lookup precedes observation

`holder.task.status()` used to observe the task while looking up `status`.
If the task awaited an action from the caller, lookup deadlocked before the
caller could release it. The retained preceding-compiler probe prints `created`
and reaches its eight-second deadline. This contradicts §12.2.3 and §12.3.2:
`status`, `value` and `cancel` use a handle. Only invoking `value` waits.

A producer-owned semantic Future view now exposes those three native members.
Their bound values capture the actual task and its complete payload contract.
They implement the ordinary native function interface, using the same status,
explicit value decoder and cancellation emitter as statically typed Futures.
Open calls use the existing typed call-site machinery; reflective target lookup
remains on cold linkage. The hot body has no symbol lookup, argument array,
interpreter callback or Go runtime bridge.

The capability belongs to the language's built-in Future handle boundary. It
does not select a fast path by a nominal type's name. Ordinary nominal fields
retain their shared projection and mutation rules. A Future's native handle
methods take precedence over similarly named fields on its eventual payload;
after explicit value extraction, payload members retain ordinary resolution.
Unknown members still use the pre-existing value view. The scoped UFCS fallback
continues to accept raw handles without implicitly observing them.

Safe calls ask whether the raw view provides the requested member before
performing an implicit value observation for the nil check. This preserves
nonblocking safe status/cancel calls and skips a genuinely nil receiver.
Bound-member lookup captures a handle once. Argument expressions run in their
ordinary order; arity checks occur afterward, before invoking the handle body.

## Errors and value boundaries

Explicit `value()` uses the existing `!T` protocol and FutureError diagnostics.
Implicit value use still rethrows the task's raised exception. A task merely
returning an Error remains Resolved and exposes that Error unchanged. No new
exception interception or propagation rule was added.

Tests cover pending/resolved/failed/cancelled states, direct/bound/safe calls,
wrong arity and argument effects, retained callbacks, native function projection,
producer replacement from integer to String payloads, nested Future handles,
void versus nil, Error payload aliasing, and payload-field/UFCS precedence.
The tests also retain the previous setter/Future and scoped-UFCS controls.

Two initial exception tests used differently inferred spawn-block payloads
under invariant declared Future types. Their failed drafts remain; explicitly
typed task functions exercise the intended exception contracts without choosing
the broader contextual spawn-block inference rule.

The shared fixture uses an empty buffered gate. This guarantees Pending before
release and works in both Go fixture harnesses. An initial unbuffered version
exposed the Go serial executor's existing "send would block outside of async
context" behavior. Native JVM controls still use unbuffered gates, including
cancellation and caller progress. No reference-runtime scheduler was changed.

## Measurement scope

The new workload polls a gated Future field from a separately compiled dynamic
extension. Its native Go oracle polls the equivalent task's completion channel.
Both create one task during setup and count pending observations; neither
creates a task per timed poll. Compilation, installation and warmup are excluded
from the warmed comparison and retained separately. This is a handle-inspection
workload, not a concurrent application-throughput qualification.

An initial benchmark draft reused a global name and failed installation. Its
unscored attempt remains. The corrected source uses distinct stored/extension
bindings. A subsequent window was unqualified because a ForkJoinPool.runWorker
compilation spanned its timed phase. A separately predeclared longer fixed
warmup retains that window and changes no source, native oracle, sample count,
cohort or normal-host admission policy. Final dispositions and every miss belong
to their exact compiler and warmup scope.

Validation and closure:
[checkpoint JSON](../docs/graal-open-future-handles-2026-11-04.json).
Measurements:
[dated record](../docs/perf-baselines/2026-11-04-graal-open-future-handles.md).
Raw workspace: `/var/tmp/able-graal-open-futures-z8k83sj9`.
Use fresh scratch and caches for subsequent work; preceding evidence is sealed.

## Remaining work

Complete the existing contextual spawn-block inference, fully open spawned
targets, generic/dependent callable contexts and remaining nominal method
selection. Preserve Future argument invariance while improving inference.
Checked assignment mismatch failure channels still need reconciliation with
§5.3 without swallowing exceptions from RHS/receiver evaluation or Future
observation. Generic exports, repeated-eval compilation reuse, diagnostic and
normative review, representative applications and broader channel/IO/native-host
performance remain open.

The qualified dynamic-header question under §6.10/§13.2 and the wider
union-with-void, inferred/top-level propagation and nil/void Error-implementation
questions remain undecided. This change does not resolve those language rules.
