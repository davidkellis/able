# Dynamic indexed compound updates

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

The preceding compiler reads unknown receivers but rejects indexed compound
updates in runtime-defined functions. Sections 6.10 and 14.1.1 require those
updates to preserve the native operation order and result. This addition uses
the existing semantic value transport and producer-owned protocol machinery.
The AST, parser, v12 specification and Go interpreter sources are unchanged.

## Native producer bridge

The producer's ValueView now supplies set(receiver,key,value) when it has a
matching materialized Index/IndexMut contract. Key and element types must agree;
the setter must return !void. Arrays use the existing native set_result method.
Nominal values invoke the selected ordinary protocol method. A same-named
inherent method never replaces the bracket protocol. Inventory does not force
unrelated generic implementations. No named container receives a special case.

The bridge adopts a contextual unsuffixed key literal, checks key/value
conversions, calls the native setter once and uses finishNativeIndexWrite.
A successful write returns the converted stored argument; a setter Error is
returned unchanged. There is no getter readback after writing.

## Evaluation and transfer

The resolver has already normalized compound updates and resolved lexical
bindings. The new plan reuses its resolved RHS, receiver and key, keeping those
operands on the caller's JVM stack. Ordinary RHS expressions evaluate first.
Pure unsuffixed integer constants receive their numeric context in the operator
helper, just as on the native path. The receiver evaluates once and requests
its implicit Future value view before the key runs.

The helper calls get once. If it returns Error, the original semantic packet
returns immediately, before observing the RHS Future or invoking arithmetic or
set. Otherwise the existing checked dynamic primitive/String arithmetic runs;
the result is passed through the native setter bridge. Returned Errors and
raised Errors continue through ordinary or/rescue lowering respectively.

An operand may return from its enclosing function. Such expressions use the
transfer emitter, which admits Never. The statement path must not discard a
Never value; it has no operand on the JVM stack. The initial focused failures
caught both errors and remain in the evidence workspace.

## Test scope

Nine exact programs cover alias mutation and converted results, custom Index
and IndexMut, shared getter/setter Error identity, checked narrow/wide/floating
arithmetic, loops including zero iterations, Future operands/receivers,
redefinition, effect order, raised failures and returns from all three operands.
Five programs agree across all three runtimes and form a 41-line shared fixture.
The other four retain Go differences: narrow arithmetic/overflow checks, Future
RHS value views, Future receivers and raised receiver/key ordering. Expectations
are not weakened to the current Go behavior.

Seven built mutations remove update lowering, setter publication, nominal
setter invocation, getter Error handling, converted result selection, correct
stored value or operand-transfer lowering. Each fails its intended probe.
A receiver-observation mutation had no effect because earlier lowering already
enforced the observed behavior; it is excluded from the accepted controls.

## Performance and limits

The workload replaces an Array producer before warmup, then a separately defined
dynamic consumer updates four cells with index & 3 and sums them. The native Go
reference uses ordinary inlinable factories and []int64 with the same count
guard, update loop and final sum. It has no artificial dynamic dispatch or
noinline directive. The independent checksum is n*(n-1)//2; eight boundary
counts include zero and both ends of the accepted million-element domain.

Actual Graal machine code inlines the semantic/protocol helpers into native
long[] accesses. The checked add still contains an overflow branch. This is
not evidence of zero allocations everywhere; the virtual-thread allocation
counter is unavailable (-1). Separate narrowing/unrolling Java probes are
unranked exploration, not a production optimization or accepted timing.

The dated record contains three independently admitted timing windows on the
selected compiler, including remeasurement of the prior read/call workloads.
A phase-clean measurement may still fail 1.02. The mutation row currently does.
Do not remove numeric checks or slow the native Go reference to pass the gate.

General simple writes still need a language decision: the current specification
orders conversion before evaluating the address, yet an arbitrary dynamic
receiver may be the only way to discover its element type. A proposed exception
would evaluate the raw RHS, receiver and key once before target-dependent
conversion in dynamic code. It has not been adopted or implemented here.

Dynamic nominal operators, unknown member calls, runtime-dependent protocol
overloads and unmaterialized generic proofs remain open, along with the broader
backlog in PLAN.md. A fixture compile error can also be a correct mandatory
static rejection with a stale runtime-error oracle; corpus counts alone do not
classify missing features. Full spec conformance and universal speed are unmet.

## Handoff

Evidence: [2026-11-01 record](../docs/perf-baselines/2026-11-01-graal-dynamic-index-updates.md).
The frozen compiler and overlay, closed source guard, full JSON test logs, exact
programs, mutation attempts, corpus comparison, benchmark inputs and phase/JIT
records live in /var/tmp/able-graal-dynamic-index-writes1. The published source
manifest links the immutable preceding dynamic-index-values layer. Cold root
class equality does not establish cold dynamic-compilation reproducibility.

Use the custom Go test CLI argument -args -exec-mode=bytecode; ABLE_EXEC_MODE
does not select the test harness engine. Preserve historical evidence and all
pre-existing dirty files. For the next implementation work, start with the
pending simple-write conversion decision or general nominal operator dispatch;
keep the checked numeric loop performance failure visible in either case.
