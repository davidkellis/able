# Dynamic indexed reads and stored callable values

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Sections 6.10, 7.4.1 and 14.1.1 require runtime-defined code to use values whose
types become known at execution. The preceding compiler preserves those values
in locals, fields and captures, but cannot index or invoke an unknown receiver.
This change adds producer-owned native operations to the existing semantic value
carrier. It also handles returned nil/Error values through the ordinary outcome
flow. The AST, parser and language specification are unchanged.

## Producer-owned operations

A semantic leaf can carry a generated ValueView with Index and callable
capabilities. An Array uses the existing native array-read lowerer; a nominal
Index uses the existing protocol candidate selection and method invocation.
An inherent get method does not replace the Index protocol selected by bracket
syntax. Apply implementations use the same nominal machinery as other methods.
There are no branches for particular user or stdlib containers.
Capability inventory reads already available protocol evidence. Packing a value
does not instantiate unrelated generic implementations or turn an explicitly
unmaterialized foreign proof into apparent nonconformance.

An indexed receiver evaluates once, followed by its key. The receiver's implicit
Future value view is requested before evaluating the key. The actual producer
projects the key to its declared parameter type and packs the ordinary !T
result. Returned Errors remain values; raised Errors follow rescue. Results
retain native storage and the producer's identity, formatting and decoding.

Unsuffixed integer arguments use a transient literal marker at an unknown
Index/call boundary. The producer adopts its declared numeric context with
checked range conversion. Explicitly typed stored integers keep their widths
and cannot silently narrow. The marker is a generated constant, not an arbitrary
precision arithmetic representation for hot program values.

## Calls and partial application

A stored callee and all arguments evaluate once in source order before callable,
arity or parameter checks. A distinct invokedynamic site links to the producer's
exact typed bridge. Its bounded inline cache guards the producer operation view;
steady calls use MethodHandles with explicit parameters. Argument arrays and
reflective lookup are confined to cold linkage. Rebinding a variable changes the
next call; an already evaluated callee and previously created partial retain
their original receiver.

Underapplication creates an ordinary native partial class containing the
selected receiver and converted prefix. Its remaining complete function type is
preserved. This includes zero-prefix partials and chained prefixes. Omission of
the final nullable parameter invokes the function with nil before partial
application is considered. Overapplication reports a runtime error after all
argument effects. These are the rules in §7.4.1, not a fixed-arity-only subset.

Equivalent function interfaces from different class loaders require a consumer
facade even after the complete semantic function key matches. The facade exposes
the consumer's native signature and calls the original producer bridge. The
existing signature guard remains mandatory, including parameter widths. Packing
a facade under the same full key recovers its original semantic packet, keeping
aliases stable and avoiding chains of adapters on repeated boundary crossings.

## Outcomes and Futures

An open outcome dispatcher examines actual nil/Error alternatives instead of
treating every semantic packet as success. It uses the normal propagation and
or machinery; false remains a successful value, and or does not catch raised
Errors. Impossible alternatives in dynamic code receive runtime projections
rather than a static rejection of the entire function definition.

A semantic packet marks an enclosing optional/result boundary separately from
its Future observer. Handling a successful indexed Future removes the outer
outcome without joining that Future. Handling a Future that itself produces an
outcome requests its producer-owned value decoder. Blocked-task tests distinguish
these operations, including argument effects that release a blocked task.

## Class dependency closure

Nominal field accessors can introduce function views, partial classes and
projection helpers after the first class emission pass. A final support-class
drain collects newly registered structs, arrays, unions, interfaces, native
function interfaces, foreign views and generated helpers until no new class is
added. Archive closure must follow code generation by all nominal codecs. The
existing callable-field fixture exposed the missing-class regression and now
guards it; a separately built mutation that removes the drain must fail it.

## Validation and remaining work

The dated evidence record supplies compiler identities, complete suite results,
corpus statuses, checksum checks and independently qualified warmed timings:
[2026-11-01 evidence](../docs/perf-baselines/2026-11-01-graal-dynamic-index-values.md).
Earlier measurements remain scoped to their original compilers and workloads.

Unknown-receiver indexed writes/updates and member invocation remain open, as do
runtime-dependent Index/Apply overload contracts, unmaterialized generic
protocol discovery, generic dynamic exports,
retired nominal generations and relative namespaces. Erased non-Apply interface
lenses for functions, wider native Array index contracts and fully dynamic
typing still need work. None is covered by a passing read/call benchmark.

Go reference differences remain explicit: Future outcome/value views, runtime
parameter checks, complete function-pattern signatures and combined dynamic
protocol lookup. The shared fixture includes agreeing cases; separate exact
programs preserve the differences instead of changing their expected results.
Full v12 conformance and the universal warmed <=1.02 native Go target remain
unmet.

## Implementation lessons

- Keep caller operands on the JVM stack when they need no temporary storage.
  Body-only temporary locals can invalidate zero-iteration loop frame joins.
- Preserve an outer outcome before asking a Future for its implicit value.
- Evaluate all call arguments before checking any of their parameter contracts.
- Claim recursive helper names before emitting their bodies, and close the
  support-class dependency graph after nominal field codecs have run.
- Complete semantic function identity does not imply JVM interface identity
  across class loaders. Adapt only after checking the full semantic contract.
- Freeze each changed compiler revision before measuring it. Retain failed
  suite runs and unranked pilots; never transfer their scores to a later build.
- Select the Go test engine with `-args -exec-mode=bytecode`; the test harness
  defaults to treewalker and does not read ABLE_EXEC_MODE. Preserve a mistaken
  run as rejected mode evidence, then run the correct engine explicitly.
