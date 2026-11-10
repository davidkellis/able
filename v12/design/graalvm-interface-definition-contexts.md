# Interface definition contexts and checked integer lowering

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Interface identities and declaration scope

Dependent base expressions and concrete method signatures now resolve type names
in the interface's defining package. Generic interface instantiations retain that
package as well. Private aliases and nominal names from the declaration cannot be
reinterpreted as unrelated same-spelled names in an importing implementation.
Base lookup uses the canonical class registry after resolving the type, including
instances reached through transparent aliases that are absent from the caller's
local spelling map. Name resolution still precedes registry lookup.

Implementation headers may use parameterized interface aliases. The lowerer
keeps their applications intact until implementation parameters are concrete,
then invokes the shared alias resolver for substitution, declaration scope,
arity and bounds. It does not manufacture a new interface or nominal conversion.
Non-interface targets and incorrect alias arities remain errors.

Default method bodies retain the interface owner's function context, including
private helper functions. Implementation-template application and generic method
specialization preserve that context instead of overwriting it with the package
that implements the interface. Explicit method bodies keep their implementation
context. Dispatch slots still use the captured dictionary, preserving overrides.

The new cross-package fixture combines nested generic aliases, a private type
alias in a signature, a conflicting local nominal name, dependent comparison
bases, and a default method calling a private helper. The canonical AST schema
and full v12 spec are unchanged.

## Shared Go reference corrections

Both Go modes now expand unresolved interface aliases in implementation headers
through their existing canonical alias machinery. Existing interface values keep
the identity already used by prelude constraints and dispatch. This matters for
the bootstrap/kernel Clone aliases: a first attempt changed their registration
identity and broke the persistent-map fixture. The failed full-suite logs are
retained; the corrected registration preserves those existing identities.

Inherited interface argument matching substitutes the concrete Self pattern and
interface parameters before comparing a base application. Base conformance
checks use the same substituted applications. Candidate base paths use separate
trial binding maps, so a failed path cannot constrain the next one. Direct
interface matching keeps its existing path. Both reference modes exercise the
new shared fixture, including its dependent Compare argument and default body.

## Primitive remainder and a withdrawn counter experiment

Euclidean remainder by a positive constant power of two uses a primitive mask,
including for negative signed inputs and unsigned 64-bit values. Both operands
still emit normally, preserving literal-fit validation and effects. Zero,
negative divisors and wider carriers retain ordinary lowering; in particular,
signed-minimum remainder by -1 still raises overflow. These are primitive
operator rules, independent of any nominal type or workload name.

An exact current Go overlay disables remainder masking while retaining the
interface fixes. It runs the same JVM tests and independently rebuilds. Negative
and boundary tests cover effects, signed minima, unsigned high-bit divisors,
zero and overflow. Masking simplifies bytecode; the measurements do not establish
a general steady-speed improvement.

A separate experiment proved that a final `i = i + 1` in `while i < n` cannot
overflow when both condition operands have the same integer type and i is a
nonescaping local with no other writes. Captures, other writes, mixed widths,
non-strict bounds and nested updates rejected its proof. Its behavioral tests
passed, but the five-cohort run regressed array 4.64%, UFCS 13.93% and partial
callables 2.65% against the preceding JVM. Other rows improved: array folds
29.32%, overloads 15.17% and pipes 15.20%. Those gains cannot hide the misses.

The counter optimization was withdrawn. Production counters retain overflow
checks. Exact overlays reconstruct both experimental measured binaries from
current source, including the removed module; all raw results are retained.
The counter-boundary tests remain, covering captured mutation, intervening
writes, mixed widths, nested loops and checks after a loop. Earlier single-cohort
pilots are provisional and excluded from the primary scorecard.

## Canonical stdlib source correction

The installed 0.1.0 source and canonical checkout both returned built-in DivMod
directly from unsigned FloorOps methods declared to return nominal DivModResult.
The spec distinguishes those types. The compiler continues to reject that
return. The canonical external stdlib now explicitly constructs its declared
result from the quotient and remainder; its new test checks both widths, the
unsigned maximum and division-by-zero behavior in both Go modes.

The installed/pinned source remains unchanged. Numeric fixtures using that pin
continue to retain its source failure. An isolated canonical-source Int128 probe
advances to the existing ambiguous to_string member call; this is not reported
as a successful application. There is no per-structure lowering or structural
conversion between the two result types.

## Conformance and evidence

The harness accepts `--runs N`, retaining every execution and requiring every
one to match. A future fixture happened to pass once without a task-logic change;
three-run checking reproduces its mismatch. The single-run report is retained
as provisional rather than credited as a correctness improvement.

With three executions per compiled fixture, the current corpus passes
**177/317**: 119 compile failures, four mismatches, ten unverified diagnostic
cases and seven unverified setup cases remain. The frozen preceding compiler
also runs through the same repeated harness. All preceding 316 inputs and 174
passing fixtures are preserved. Two existing IteratorEnd pattern fixtures now
pass with the corrected imported identity; the new interface fixture also passes.
All 227 numbered spec headings still require normative coverage review.

Final tests, repeated conformance, warmed comparisons, compiler overlays and
source inventory use the prefix
`v12/docs/perf-baselines/2026-10-25-graal-contracts-`.

The current JVM short suite passes in 30.592s and vet passes. Both full Go
reference suites pass (151.101s and 93.501s including command overhead), and the
new fixture passes explicitly strict checking in both modes. The canonical
numeric test passes in both modes with explicit canonical/kernel roots and an
isolated Able home. A broad candidate sweep passes compiler/JVM/parser/reference
packages and retains the existing admission-count and lazy-result timing
assertions; the latter passes its isolated check in 0.717s. The root wrapper
validates 317 seeded entries, then stops at the existing evidence-ledger assertion.

Compiler: `/var/tmp/ablegraal-v12-contracts-final2`.
SHA-256: `9a7f00f5df41fdeb94fde2b0085986f114d05ce9c23a47c5a42aa36fc9323431`.
Snapshot: `/var/tmp/able-graal-contracts-final-source`.
Production, the disabled-mask control and both withdrawn experiment binaries
independently rebuild to matching digests. Previous checkpoints remain immutable.

## Warmed measurements

Five alternating cohorts use fifty warmups and ten timed samples, retaining all
**24,000 warmup and 4,800 timed checksums**. The 22 original rows retain their
frozen Go controls; generator rows use the frozen preceding generator controls.
Source compilation, launch, first definition and warmup are separate. Current
generator/future diagnostic traces contain no Able compilation during measured
samples, and primary samples have no threefold first-sample discontinuity.
Virtual-thread allocation counters remain unavailable.

**14/24** meet 1.02 in this run. Ten miss:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.58916 |
| text_array | 1.15982 |
| wide_array | 1.57044 |
| float_arithmetic | 1.37553 |
| wide_text_array | 1.34655 |
| spawn_handoff | 1.16744 |
| ufcs_pattern | 1.47207 |
| function_overloads | 1.71965 |
| pipe_calls | 1.03341 |
| generator_linear | 1.26197 |

Spawn_yield and union_payload retain current/previous JVM ratios of 1.02929 and
1.03110. The tested baseline and disabled-mask Program classes match. Current
spawn_yield, UFCS and pipe Program classes also match those controls. The pipe
row's prior 15/24 versus current 14/24 classification crosses a narrow timing
threshold without a Program bytecode change; no favorable run replaces a miss.
These diagnostics do not prove an optimization causes every timing difference.
No representative application parity or universal 1.02 result is established.

## Remaining work

Full v12 and application parity remain open. Continue remaining declaration and
contextual typing, iterator composition, dynamic values, Awaitable registration,
kernel/stdlib, IO, host interop and test-tooling coverage. Reconcile source pins
with canonical stdlib corrections without altering frozen reference inputs.
Inspect each performance miss and retain regressions alongside gains.

When resuming, distinguish declaration-scope name lookup from implementation
selection, preserve default-body ownership through specialization, and test
aliases through imported implementation headers as well as value annotations.
Use repeated runs for scheduling-sensitive conformance and verified warmup for
timing. Neither a lucky scheduler run nor a compilation event is steady evidence.
