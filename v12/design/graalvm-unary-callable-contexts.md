# Unary numeric unions and declared callable contexts

This checkpoint extends the preceding numeric-union compiler. Full v12 and
universal warmed execution within 1.02 times native Go remain unmet.

## Unary lowering

Anonymous numeric unions support negation and integer complement through the
ordinary primitive emitter (§6.3.2). The active variant keeps its concrete type;
unsigned and signed overflow use existing checked helpers, as do 128-bit values.
Float negation preserves width, NaN and signed zero. Named unions keep their
Neg/Not protocol dispatch. Logical negation keeps its existing truthiness path.

The scanner reserves the original value, concrete alternative slots and result
before frame layout. The emitter evaluates the source once, dispatches on its
immutable tag, runs the normal unary operation and rejoins the original union
layout. Zero-iteration exits therefore have initialized locals. There are no
new runtime cells, interpreter fallback, per-container paths or AST node types.
Planning ignores a unary expression whose placeholders belong to a deferred
lambda. Primitive and logical unary scanning retain their preceding paths.

## Callable scope

Section 7.6.3 assigns placeholders to the smallest expression expecting a
function. `use((@+1),7)` must call use with a lambda argument; it must not turn
the entire call into another lambda. The old visible-placeholder walk and
fallback search captured arguments already owned by a declared function slot.

Both searches now consult the existing parameter-only declaration contexts.
Known local function values and unambiguous package functions share the rule.
These contexts do not choose overloads using result types. Inner callable
arguments become explicit lambdas before collecting an outer lambda's arity or
rewriting its placeholders. Thus `outer(two((@1+@2),@1))` has independent inner
arity two and outer arity one. The original expression remains the cache key
for generic truthiness placeholders after nested expressions are copied.
Mutable captures, returned functions and operand-returning logic remain covered.

Generic/overloaded/method contexts not supplied by the declaration-context
helper still need review through the shared target matcher. This correction
is not a claim that all polymorphic callable boundaries are implemented.

## Two-case switch lowering

Every integer selector is either zero, one, or outside the two-case domain.
For a 32-bit selector, `(index & -2) == 0` holds exactly for zero and one.
The assembler uses that complete domain guard followed by a zero test instead
of a two-entry tableswitch. Every other value still reaches the original
fallback, including negative indexes and both signed extremes. This is a
general bytecode switch rule, independent of union names or benchmark inputs.

Local conditional branches reach short trampolines; outward jumps use goto_w
so distant case bodies retain the original switch's reach. Operand-stack
prefixes and frame snapshots are preserved. Verified execution checks legal
and illegal selectors, a category-2 prefix and a target beyond 32KiB. Removing
the invalid-index mask fails that test. No carrier ABI or runtime class changes.

The original unary/callback primary averages 1.072721x native Go. A general
constant-product trial passes 988 arithmetic boundary cases and six evaluation
controls in static and dynamic programs on all three runtimes, but its
1.067749x result overlaps the original cohort interval and still misses 1.02.
It remains unselected. With binary switches the primary averages 0.885893x Go;
all five cohorts and the descriptive interval meet 1.02. The final compiler
and measured trial binaries are byte-identical. Unranked assembly inspection
of the actual warmed argument-specialized body shows cold call sites fall
from nine to three. Allocation accounting is unavailable; do not infer a
universal speed result from this workload.

## Evidence and reference gaps

Sixteen unary cases run in static and runtime-defined code: all 32 exact
programs agree with both Go modes. The new shared fixture has 80 output lines
and covers checked signed/unsigned/wide failures, width identity, floating
behavior, single evaluation and loop frames. Twenty callable-scope programs
have independent v12-based expected values and pass the JVM. Both Go runtimes
retain different behavior on these exact probes; record their actual outputs
and errors rather than counting them as agreement.

An original static i128-minimum return into i64|i128 is rejected by the Go
checker, while its dynamic form and JVM execution raise the expected overflow.
That source and diagnostic remain in unary-exact4. The positive overflow test
uses an explicit i128 local before returning it; the same mathematical minimum
still reaches negation. A signed-zero draft used division, but Able raises on a
zero divisor. The selected probe uses a negative floating exponent to observe
negative infinity instead. Failed drafts remain with their source and logs.
Six supplementary exact OverflowError handlers and a nominal union Neg/Not
control pass the JVM; their actual Go type/pattern/nominal differences remain.
Invalid contextual placeholder arity is rejected with an arity diagnostic.

The expanded product trial's original dynamic probe exceeds a source-line
scanner limit in the Go loader and the JVM constant-pool UTF-8 string limit.
Concatenating smaller literals across lines permits the same arithmetic probe
to execute. Keep both original failures as resource-handling gaps; do not
count them as arithmetic failures or silently replace their evidence.

The new runtime-defined benchmark passes a numeric union to a typed placeholder
callback, complements it, observes its width, and negates/weights the result.
The native Go control uses the same bounded integer arithmetic. An independent
complete-cycle/tail oracle verifies every invocation. All 185 preceding input
hashes are retained; two new workload inputs bring the inventory to 187.

Broad validation, counterfactuals and phase-reviewed primary timings are in the
[dated record](../docs/perf-baselines/2026-10-31-graal-unary-callable-contexts.md).
No Java runtime, Go interpreter/checker, parser/AST or stdlib production changes
are selected. The spec is unchanged. Captures/control-flow writes, callable
proofs, generic/nominal interchange, namespaces, JVM resource diagnostics and
the normative audit remain open, alongside every prior native-speed miss.
