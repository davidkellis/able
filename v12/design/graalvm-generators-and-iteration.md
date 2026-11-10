# Generators and iteration on the JVM

Date: 2026-10-25
Status: partial v12 implementation; conformance and native Go gates open.

## Execution and representations

Generator literals produce native typed iterator families. Element and
`IteratorEnd` identities participate in the family identity. Payload fields,
body callbacks and driver methods have concrete JVM signatures. Union results,
interface views, default methods, generic methods and callable capture reuse
the shared nominal machinery. The canonical AST schema is unchanged.

The general body runs lazily on a Java virtual thread. A `next()` request
resumes execution until a yield or termination; yielding publishes the typed
payload and suspends the producer. Ordinary Able calls and callbacks can yield
without an interpreter, reflection or per-yield argument arrays. Sequential
consumers see live lexical captures. Reentrant calls raise a language Error.
Original exceptions retain their producer stack and acquire the consumer's
source call chain when crossing the suspension boundary.

Driver stop uses a private, stackless control signal. Able rescue does not
catch that signal; ensure still unwinds. Close of a suspended producer waits
for cleanup, is idempotent, and leaves subsequent next calls exhausted. Closing
an unused generator does not execute its body. Invalid escaped driver calls
fail before changing the stored payload.

The active consumer's Future context follows execution onto the producer and
changes when another task resumes the iterator. The pending-task registry
tracks the currently executing producer while it owns that context. Interrupt
handling clears the interrupt while waiting for shutdown and restores it on
exit, avoiding a spinning parked consumer. Cancellation remains cooperative.

## Direct continuations and fusion

A linear body with only direct top-level yield/stop calls can use a typed
continuation on the consumer thread. Its program counter and persistent locals
use the existing typed closure cells. Each literal evaluation renews those
cells. Escaping drivers, callbacks, cleanup and nested control flow retain
stackful execution. The shared iterator object still checks reentrancy and
terminal state; choosing a linear body does not remove those requirements.

A separate ownership proof can fuse one private generator with a for consumer.
The declaration and for must occur in the same lexical block, and the entire
function must contain exactly those two references to the binding. Aliases,
captures, further next/close calls and consumer transfers reject fusion. Only
linear producers and simple identifier/wildcard patterns qualify. Producer
effects still run at consumption, in yield order, with the original lexical
bindings; typed callbacks execute the consumer body at each yield. This removes
the unobservable iterator object and its suspension/union protocol. It does not
depend on a nominal container name or a particular benchmark expression.

The primary comparisons include exact Go-overlay controls: one disables direct
continuations, and one disables fusion. They run the same generator tests as
production. Earlier exploratory binaries lack a complete source snapshot and
remain provisional pilots; they are not relabeled as these controls.

## Ordinary iteration and shared storage

Generator values implement the source Iterator interface, adopting its ordinary
default and generic methods. Protocol for loops lower through ordinary calls,
patterns, loops and ensure(close). They evaluate the source and each next result
once, close on completion/error/break/return, and preserve pattern mismatch as
an Error-valued loop result. Typed interface views also forward cleanup when an
older Iterator declaration omits close. This is a language iteration boundary,
not a special lowering for a named user collection.

Array push/set and scalar array storage previously checked assignability without
emitting the corresponding interface conversion. Storing a native generator in
an Array of Iterator views exposed the omission as ArrayStoreException. All
these storage paths now invoke shared coercion. Tests also cover unrelated user
interfaces, mutation and alias identity.

The Go reference generator's public close previously requested shutdown and
returned while ensure could still be running. Close now joins a suspended
producer; driver stop/close only request shutdown to avoid waiting on their own
execution. Active/reentrant shutdown does not join. The former polling cleanup
test now requires cleanup before a suspended close returns. The new shared
fixture checks lazy callbacks, live captures, idempotent close and an unused
generator in both Go modes.

## Verification and evidence

The corpus passes **168/313**: 124 compile failures, four output mismatches,
ten unverified diagnostic cases and seven unverified setup cases remain.
All preceding 312 fixture inputs and 163 passes are preserved. Four old failures
now pass: compiler iterator literals, yield/end behavior, iterator pipelines and
reentrant diagnostics. The new callback/capture/cleanup fixture also passes.
All 227 numbered spec headings still require normative review.

Focused JVM coverage includes callback suspension, live and loop captures,
inference/context, ordinary Iterable defaults, interface storage, nullable,
unit, float and wide payloads, stop/return/exception cleanup, pattern failure,
escaped drivers, reentrancy, Future context, cancellation and 2,000 consecutive
handoffs. Full suites, primary timings and artifact inventories are recorded
under `v12/docs/perf-baselines/2026-10-25-graal-generators-`.

The final JVM short suite passes in 30.106s and vet passes. Full Go reference
suites pass in 141.849s and 93.203s (the latter with bytecode fixture mode).
The new fixture passes explicitly strict checking in both modes without
diagnostics. Focused Go cleanup/fixture race checks pass. The broad short sweep
retains the admission-count failure (23 versus 21) and a timing assertion in the
unchanged lazy-result feasibility test; that timing test passes an isolated
rerun. Compiler, JVM and interpreter packages pass in the sweep. The repository
wrapper validates 313 seeded entries, then stops at the existing evidence-ledger
assertion before its Go suites. Failed logs remain part of the evidence.

Compiler: `/var/tmp/ablegraal-v12-generators-final1`.
SHA-256: `998767cc51107a57c97ed904389e68736edd8ce016bfa8f8a32cab32708b5755`.
An independent rebuild produces the same compiler digest. Previous checkpoints
remain immutable.

## Warmed measurements

Five alternating cohorts use ten warmups and ten timed samples. All **3,700
warmup and 3,700 timed checksums** match. The 22 preceding rows compare Go,
the frozen pipe compiler and current; two generator rows additionally compare
exact stackful-only and direct-only compiler controls. Compilation, launch,
first definition and warmup are excluded from steady timings and retained
separately. Virtual-thread allocation counters are unavailable.

**13/24** meet 1.02. Eleven miss: array 1.59495, text_array 1.17306, wide_array
1.57035, float_arithmetic 1.39437, wide_text_array 1.33620, spawn_handoff
10.38718, ufcs_pattern 1.44845, union_payload 1.03300, function_overloads
1.72642, generator_linear **70.71827**, and generator_callback **564.68236**.
All 22 earlier JVM A/B ratios remain within 1.02; UFCS/pattern improves 6.2%
against that JVM baseline. No application parity is established.

Native generator controls use Go iter.Seq with ordinary range consumption;
the Go optimizer inlines the linear producer and its consumer. No artificial
call barriers or allocations are added. Fusion takes 0.01492x stackful time
and 0.09291x direct-continuation time on the linear kernel, but remains far
above the native Go limit. General callbacks retain handoffs and show no
material gain. These controls require Go 1.23 or newer.

Adding new dispatch cases to the Go control changed the measured cost of an
old row. The first complete run's 14/24 result remains provisional. The final
run uses the frozen preceding Go sources for all 22 old rows, and the new
generator controls only for the two new rows. Native source hashes and both
runs are retained. Union payload's apparent pass in the first run is not an
Able optimization; it still misses with the frozen control.

Final inlining logs include the fused producer and consumer callbacks. A
separate platform-thread allocation diagnostic measures zero bytes for 10,000
fused linear generators, versus 7,280,000 bytes for the direct-only control
(728 bytes per generator). That probe is not a timing gate or a measurement of
stackful producer allocations. Continue inspecting checked arithmetic and
generated machine code rather than attributing the fused miss to allocations
already eliminated in that diagnostic.

Process lessons: first exercise suspension, capture identity and cleanup through
the shared language machinery. Keep context inference independent of deferred
execution. Require an explicit ownership/escape proof before dropping a runtime
protocol. Freeze native control sources before extending a benchmark dispatcher,
and retain failed/provisional runs when that extension changes an old timing.

## Remaining requirements and next work

This is not full v12 conformance or native Go parity. General callback suspension
still requires thread handoffs. Extend efficient continuations beyond linear
bodies, inspect allocation and checked arithmetic costs after fusion, and retain
the strongest equivalent Go producer/consumer controls. No artificial call
barriers, allocations or removed checks may improve the ratio.

Complete Iterator protocol coverage for inherited/composite interfaces, older
nominal implementations without close, and general callable-pool precedence.
The selected pinned stdlib's Iterator defaults omit lifecycle cleanup and its
StringBytesIter adds size outside the selected Iterator declaration; imports now
reach that rejection instead of the missing-generator barrier. The pinned regex
source still names undeclared replacement variants. Preserve these source/pin
failures; do not synthesize nominal declarations or silently change the pin.

The parser currently rejects the standalone void literal in expressions;
`Iterator void` itself parses, and the unit-payload test uses `do {}`. No parser
or spec text was changed in this tranche. Remaining contextual/flow typing,
declaration/coherence, dynamic values beyond the i64 ABI, Awaitable,
kernel/IO/host/tooling and representative application work remains open.

Keep production scheduling distinct from deterministic reference fixture
ordering. Preserve the three scheduler-order mismatches and the ensure stderr
oracle conflict. Use the written pipe-prepending rule for JVM work while the
unchecked Go bound-method pipe discrepancy remains unresolved.
