# GraalVM cleanup transfers and conditional error scopes

Date: 2026-10-25
Status: partial implementation; full v12 and the 1.02 performance gate remain open.

## Retained behavior

`ensure` now runs cleanup on the tested normal and exceptional completions,
explicit returns, nil/Error propagation, loop breaks/continues, and labeled
breakpoint exits (§§11.2–11.3). Return values are saved before cleanup changes
locals. A jump runs only the cleanups whose lexical scopes it exits. Inner
loops that remain inside a protected region do not run its cleanup early.

Cleanup continuations live outside their own protected exception ranges. A
cleanup raise can therefore reach an outer rescue/ensure without running the
same cleanup twice. Nested continuations chain outward in lexical order.
Return continuations discard abandoned operand prefixes; loop and breakpoint
continuations retain their destination prefixes, including JVM wide values.
Reachable rescue/handler branches join their result types, while branches that
return or raise contribute no result. The AST contract is unchanged.

An `or` Error handler binds its error name; a nil handler leaves that name
unbound (§11.2). The compiler resolves private handler syntax separately for
the two paths. A nil handler can see a same-named outer local or global
function. Closures capture the corresponding lexical binding. A truly missing
binding can be captured without being read; reading it later reports an Able
undefined-variable error rather than a JVM null-pointer failure. Missing cells
use a checked read; ordinary reference cells keep their existing direct loads.
Each activation of a captured Error handler gets its own cell, so callbacks
created by successive loop iterations retain different errors.

Returned function values can now be called directly, including `choose(x)()`.
The common function-value ABI evaluates the callee once and then arguments
left to right, with argument coercion and arity checks. Member calls continue
through the shared callable selection machinery.

## Shared reference corrections

The new fixtures exposed two independent bytecode reference failures. The
lowerer created an `or` handler environment but emitted an exit instruction
with a zero scope count. Assignment after the handler therefore changed the
handler's captured error instead of the outer variable. The handler scope is
now included in lexical scope accounting for normal completion and loop jumps.

Protected expressions evaluated by nested bytecode VMs can produce a return
signal. `or`, `rescue`, and `ensure` now apply that signal to the current
inlined function frame, allowing its caller to continue. Previously the signal
could escape the caller. These are general scope/return corrections; neither
the JVM nor the reference changes select on fixture, variable, or container
names.

## Validation

The exec corpus passes **149/304**: two preceding rescue/ensure fixtures and
two new fixtures gain passes. All preceding 302 fixture inputs are unchanged;
no previous pass regresses and no compiler panic is recorded. Remaining
results: 134 compile errors, four output mismatches, ten unverified diagnostics,
and seven unverified setup cases. The 227 numbered specification headings still
need a normative coverage audit.

New fixtures cover saved/nested returns, cleanup raises, nil/Error propagation,
wide operands, breaks/continues/breakpoints, conditional lexical lookup,
deferred missing bindings, per-activation captures, direct returned-function
calls, and bytecode caller continuation. They pass both Go fixture modes and
the JVM. The full Go interpreter suites pass (86.142s in each recorded run);
the JVM short suite passes in 31.307s. Parser/driver/runtime/module environment
and vet checks pass. Additional static import output controls pass all seven
cases; manifest setup execution remains unverified in the corpus.

The repository wrapper validates 304 seeded fixtures, then fails the inherited
evidence-ledger checked-selection assertion before its Go suites. Existing
historical evidence and the old ensure-error fixture's missing stderr oracle
were preserved.

## Warmed performance and provenance

Nineteen existing kernels run in five alternating cohorts, with ten warmups
and ten timed samples per native Go/baseline/current implementation. All 2,850
warmup and 2,850 timed checksums match. Compilation, launch, and warmup are
excluded from timed execution and retained separately. Production virtual
thread allocation counters remain unavailable.

Twelve rows meet 1.02. Seven miss: array 1.58979, text_array 1.16305,
wide_array 1.58288, float_arithmetic 1.36859, wide_text_array 1.34802,
spawn_handoff 10.20365, and ufcs_pattern 1.42477. The new compiler preserves
the frozen union/outcome compiler's speed on these kernels. These measurements
do not establish the performance of all newly supported cleanup/capture paths,
representative applications, or the complete language.

Compiler: `/var/tmp/ablegraal-v12-ensure-or-final`.
SHA-256: `c8fef93f2167953e32c3c847bc2dd55fc0442548310e07dd22ae0b2422d2b290`.
Source snapshot: `/var/tmp/able-graal-ensure-or-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-ensure-or-`.
The source manifest captures Go build inputs, parser/native inputs, current
reference sources, the selected pinned stdlib cache, canonical sibling
reference inventory, and actual plus embedded kernel sources. Preceding
checkpoint binaries, snapshots, and evidence remain immutable.

## Remaining work and process lessons

Complete control transfers in arbitrary value contexts, inferred propagation
returns, all conditional binding/forward-capture contexts, mixed interface
Error detection, and the broader dynamic/iterator cleanup contracts. A missing
conditional binding currently uses an Error-shaped placeholder; arbitrary
uses with other inferred types need a general unresolved-binding design.
These tests do not establish every possible cleanup/control combination.

Continue ordinary overloads, optional arguments, visibility/coherence,
transparent/expanding unions, kernel/stdlib, Awaitable, and dynamic value and
namespace coverage. Keep the outstanding field/method collision and keyword
decisions visible. Address array, float, handoff, and UFCS costs using generated
and optimized code and matched application controls.

Use the exact executed handler trees for return/capture/spawn analyses. Keep
exception ranges and transfer destinations lexical. A reference mismatch can
be a reference bug: compare the actual scope lifetime and frame ownership to
the specification before changing the JVM expectation. A nil-presence Boolean
is a clearer shared oracle than incidental host formatting of a nil argument.
