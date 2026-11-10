# Spawned call targets and channel waiters

The JVM resolves a spawned call through the ordinary callable machinery before
creating the task. This extends §12.2 to ordinary and generic methods, qualified
and named implementations, interface views, Apply implementations, callable
fields, bound method values, exported method functions and lexical UFCS. Generic
callbacks receive the selected parameter context. An expected Future supplies
one layer of result context, including a method that itself returns a Future.

The task captures the selected receiver/callee and converted arguments in caller
evaluation order. Its generated Callable invokes the selected native target
directly. Existing partial-call plans supply selection and capture metadata;
complete spawned calls create no intermediate bound-method closure. UFCS keeps
receiver evaluation before the lexical callable while placing the callable first
on the JVM invocation stack. Interface views preserve their captured producer
dictionary and private implementation evidence. Nominal lowering remains shared.

The scheduler continues to use JVM virtual threads. These additional call shapes
use the general task path, including cancellation, result memoization, raised
errors and Future payload conversion. Existing proofs for bounded direct calls
retain their scope. Mutable receiver aliases and captured callback storage remain
live after submission.

## Grammar and AST

`spawn receiver(box).work<T>(argument())` previously parsed with only
`receiver(box)` inside the spawn. The method access applied to its Future.
Likewise, a returned callable such as `spawn factory()(7)` was split early.
Spawn now has unary precedence while its operand consumes the complete call.
Explicit parentheses keep `(spawn work()).value()` outside the spawn operand.
Block operands retain their existing structure. The AST mapping is unchanged.

Grammar corpus cases established the parse shape before parser AST tests and
compiler execution tests. Three existing concrete corpus trees acquire the
unary wrapper; their canonical AST JSON remains byte-identical. The full grammar
corpus passes. Generated C assets were rebuilt with a fresh Go cache and a forced
parser rebuild, preserving the preceding cache and its closed-input artifacts.

## Channel notification cost

The first unchanged-source warmed pilot of a runtime-defined generic method
worker took 1.099280 times the equivalent native Go program. Diagnostic JFR
samples concentrate in virtual-thread park, mount and unmount paths. Inspection
found that registering every unbuffered receiver broadcast the channel condition
to all preceding receivers. Returning from receive also repeated the broadcast
already performed by queue consumption or delivery. A readiness barrier with
many receivers amplified these unnecessary transitions.

Registering an ordinary receiver now notifies select registrations directly.
Removing a receiver does the same. A receiver registration cannot complete an
ordinary blocked send: such a send has already enqueued a value, which receive
consumes before registering. It cannot complete another receive. Delivery,
buffer queue changes, sender completion and close retain their condition
broadcasts and published readiness count. Cancellation retains lock ownership,
receiver removal, committed rendezvous checks and select notifications.

The same pilot after this general channel-kernel correction measures 0.346796
times native Go. Both pilots remain unqualified diagnostics. The candidate's
formal paired timing windows use the frozen compiler and unchanged workload.
No receiver type, nominal container or benchmark name receives a compiler rule.

The Java channel oracle checks 64 blocked receivers with partial delivery and
close, queued senders on buffered and unbuffered channels, a select sender woken
by a new receiver, interruption cleanup and nil payload identity. JVM language
tests exercise the normal await, cancellation and channel paths as well.

## Evidence and open work

The final raw frame is `/var/tmp/able-graal-spawn-methods-qualified2`. Its
experimental parent is `/var/tmp/able-graal-spawn-methods1`, based on the sealed
`/var/tmp/able-graal-hkt-qualified2` checkpoint. Four original programs pass both strict Go
modes and fail the parent JVM compiler. The new shared exec fixture covers
fourteen explicit outputs across call forms, aliases and memoization. JVM tests
also exercise static and runtime-defined modules, caller ordering, callable-field
selection before argument mutation, private producer dictionaries, malformed
contracts, cancellation and raised errors.

The paired benchmark creates 64 generic method tasks with a captured callback,
readiness and release channels, a checked scalar loop, and Future joins. Native
Go uses goroutines, the same channels, callback work and arithmetic. An independent
closed-form checksum covers count controls including zero. Every measured and
warmup invocation is checksummed. Warmup, process launch and source compilation
are excluded from the reported execution times. Normal background host activity
remains permitted by the user's instruction.

Two Go differences remain visible. A minimal source without a Channel import
passes the JVM intrinsic boundary while the Go checker requires an import; the
shared fixture uses the canonical explicit import. More significantly, a raised
argument in `spawn box.work(argument())` reaches the enclosing JVM rescue, while
both Go modes return a Future and report the failure through that Future. This
extends the existing evaluation-order question. The shared fixture makes no
claim about that unresolved failure timing. Source §12.2 and ordinary-call
ordering need a reconciled rule before changing the reference runtimes.

Generic Apply methods, fully open dynamic targets, safe/partial contexts,
arbitrary host blocking and complete concurrent applications require further
work. Existing compatibility failures include historical fixture/spec conflicts;
they require individual review. Passing this feature's tests does not establish
full v12 conformance or universal warmed performance within 1.02 times native Go.

The initial diagnostic JFR process produced a valid recording, but JFR startup
messages caused the benchmark's JSON report parser to fail. The recording and
failure are retained. Its samples support investigation only. Final timing
qualification separately reviews complete recursive JIT logs and every cohort.

## Final validation and build-cache recovery

The final compiler's fresh timing mean for the generic method worker is
0.321774 times native Go. All numeric speed gates pass for this row. Its fifth
JVM phase retains ForkJoinPool.runWorker class-check deoptimization and
recompilation, so the complete row remains unqualified. The scalar worker has
four dirty scheduler phases; callback forwarding has output-path JIT; overloaded
callbacks have two cohort ratios above 1.02 and a wide paired interval. Ten of
fourteen names qualify. Every window remains retained.

The first full Go suites exposed an extern-plugin internal/goarch ABI mismatch.
An isolated extern directory alone reproduced it. Normal archives in the initial
Go cache have the same action ID but a different content ID from archives built
under the frozen overlay; plugin archive identities agree. Initializing a fresh
cache after closing the source overlay fixes the focused host test and both full
suites. It also changes compiler/reference binary identities. The final candidate
therefore receives fresh JVM/Go suites, compatibility, checksum and all fourteen
matched timing windows. No experimental timing score transfers to it. A separate
cold cache reproduces both final binaries byte-for-byte.

Keep one Go cache per closed source view. Complete grammar generation and close
the overlay before populating that cache. Preserve prior caches and source
closures when diagnosing an ABI mismatch. Build environment and source-position
metadata can affect plugin compatibility even when source hashes agree.

Four isolated selected regression mutants are detected. Two earlier scan-only
mutants remain undetected by their chosen probes and are preserved in the
experimental frame; they are excluded from the successful control count.
The grammar, fixture, runtime/stdlib inputs and complete checks are bound by the
adjacent dated source manifest. Full v12 conformance remains unestablished.

## Clarified call preparation rule

The user has selected native Go argument timing. Section 12.2.2 now explicitly
requires evaluation of the callable/receiver and argument expressions in the
caller before submitting the invocation or returning a Future. Preparation
failures create no task. Only the prepared body runs asynchronously. An explicit
spawn block defers its whole contents, including nested calls and arguments.
Graal follows the caller rule; both Go runtimes now align call preparation and
parameter conversions. This supersedes the earlier open timing question. See
`graalvm-spawn-preparation-and-partials.md` for the implementation and validation.
