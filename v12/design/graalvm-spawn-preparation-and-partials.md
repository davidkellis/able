# Spawn call preparation and callable results

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

The maintainer selected native Go argument timing on 2026-11-03. Section
12.2.2 now defines caller-side preparation explicitly:

```able
task := spawn work(read_file())
## Evaluate read_file in the caller, then submit work's prepared invocation.

task := spawn do { work(read_file()) }
## Submit the block; both calls execute in its task.
```

The callable or method receiver is evaluated once before the argument
expressions, which run once in left-to-right order. Preparation may block.
Required parameter conversions occur in the caller before submission. A raised
operand failure or preparation failure reaches the caller and creates no task or
Future. A returned Error remains an ordinary argument subject to the parameter
contract. The body runs asynchronously and reports its failures through the
Future. This follows the callable/argument timing of
[Go statements](https://go.dev/ref/spec#Go_statements); Able's Future value views
and partial application remain Able semantics.

Captured scalar arguments preserve their values. Captured nominal objects,
arrays and closures retain their ordinary aliases; argument capture does not
deep-copy them. A submitted task may start independently of Future observation.
Explicit block operands retain lexical capture and defer their entire contents.

## Go runtime alignment

Both Go runtimes previously evaluated the entire spawned call in its task.
They now prepare a private callable target in the caller, evaluate and retain
the operands, normalize bound methods/Apply/overloads/partials, and prepare
parameter types and conversions before scheduling the body.

The bytecode VM emits the operands in the caller's instruction stream.
`PrepareSpawnCall`, `SpawnPreparedCall`, and `SpawnValue` preserve the selected
callee and completed arguments on its stack across suspension. Captures escape
VM scratch/slot storage, and array ownership crosses a Future escape barrier.
Conversion progress is retained when observation suspends. Block spawn retains
its cached lowered program.

Prepared invocations use the existing `RunCompiledFuture` entry point. Its
stackful serial-executor continuation preserves yields, child task context,
cancellation and error handling. Function bodies continue through the selected
tree-walking or bytecode execution mode. The helper's name does not mean that
the Go interpreters become native compilers.

Preparing a generic parameter needs all of its explicit type bindings, even
when body-use analysis omits those bindings from the body environment. The
conversion tests caught a Future payload being left as a handle by that
optimization. Preparation now builds the complete parameter binding environment, including receiver type parameters.

The bytecode architecture inventory classifies the three new operations as
required concurrency semantics. Historical opcode measurements are retained;
their dynamic operation counts are not rewritten.

## JVM callable results

`spawn add(5)` has an ordinary partial-call result. Its Future contains the
remaining callable; creating or repeatedly observing that Future does not
execute `add`'s body. Placeholder calls follow their ordinary ownership rules.
The JVM captures the result of ordinary partial/placeholder construction and
uses the existing Future payload encoding. Runtime-defined local functions
retain their producer's ordinary partial-construction path.

Returning an already constructed callable has no user body to run. This task
can use the existing pure child-first completion path. Other tasks continue to
use JVM virtual threads or the existing proved scheduling paths. No native
thread is introduced per callable result.

Partial construction inside a dynamic loop exposed a JVM frame error: raw
capture staging allocated locals after the prologue. A zero-iteration edge
then reached a frame that claimed those locals were initialized. Partial raw
stages are now allocated during scanning. Stages reuse the typed capture slot
when the raw type already matches it. All raw operands survive before later
capture conversions run.

Generic callable storage requires a further distinction: contextual inference
can describe its eventual monomorphic adapter while emission still holds the
generic family carrier. Raw staging preserves that family carrier until the
ordinary conversion creates the adapter. Four existing callable-field
tests caught the first candidate's incorrect staging type. Their failures and
that candidate's completed timing windows remain in the experimental frame;
the corrected compiler has a separate identity and measurements.

An early generic specialization walk also tried to bind a Future handle
directly to an explicit payload parameter. Future arguments now defer that
early walk to typed call preparation, which selects handle versus payload from
the parameter contract. Incompatible payloads still fail compilation.

## Validation and measurement scope

Shared fixtures `12_25_spawn_partial_calls` and
`12_26_spawn_call_preparation` cover callable results, receiver aliases,
memoization, callable selection before argument mutation, caller failures,
parameter conversions and block deferral. Runtime tests add yielding operands,
callee failure, scalar snapshots, handle parameters and native bound partials.
JVM checks exercise both static and runtime-defined source, including loop
zero-iteration and nonzero controls and invalid payload/return contracts.

The matched `spawn_partial_callbacks` workload captures method receivers and
loop seeds, constructs callable results, then invokes all callbacks. Native Go
uses ordinary closure factories, with no imposed goroutine overhead for pure
construction. Both implementations execute the same bounded arithmetic loops;
an independent closed form checks their results at multiple counts. Dynamic
definition, launch and warmup are recorded separately from timed calls.

No nominal type or workload name receives a compiler lowering exception.
Passing these tests or this benchmark establishes neither full v12 conformance
nor the universal warmed 1.02x native-Go target.

Remaining work includes fully open and safe spawned targets, generic Apply
contexts, arbitrary host concurrency and complete normative review. The Go
placeholder builder still gives the whole call ownership of
`spawn work(5, @ + 7)` when `work` expects a callable argument; section 7.6
instead gives that smaller expected callable expression ownership. The JVM
regression is retained and that case is excluded from the shared oracle until
the Go runtimes align. The saved block-propagation draft also exposes missing
JVM inference for an unannotated spawn block containing `!`; the shared deferral
fixture uses explicit `or { err => raise err }` handling.

Handoff frames: `/var/tmp/able-graal-spawn-partials1` (experiments and first
candidate) and `/var/tmp/able-graal-spawn-partials-qualified2` (corrected
candidate). Dated measurements and source manifests bind their exact compiler
identities; observations are never transferred between them.
