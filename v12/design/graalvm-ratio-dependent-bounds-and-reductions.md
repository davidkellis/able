# Ratio protocols, dependent function bounds, and checked reductions

Date: 2026-10-28
Status: partial v12; the universal warmed 1.02 target remains open.

## Language decision: assignment results

The maintainer selected the RHS value for a simple single-location assignment,
including indexed writes. Section 14.1.1 now distinguishes the `IndexMut.set`
method's `!void` result from the assignment expression's `!Value` result.
The assignment returns the saved argument on setter success, or the setter's
Error on failure. It evaluates RHS, receiver, and key once, in that order.
It never calls the getter to read the location back. A setter may transform its
argument without changing the assignment's result. Direct `set` calls keep
their existing result. The existing destructuring RHS/error rule is unchanged;
this decision does not introduce a collection of result bindings.

Graal's statement-only protocol lowering now also handles value consumers.
Both branches preserve the surrounding JVM operand stack. Successful results
use the ordinary outcome conversion, preserving Error/nil/payload semantics.
The new shared 05_03_index_assignment_results fixture agrees with both checked
Go interpreters, which already implement this success adaptation. Dedicated
JVM tests cover wide stack prefixes, nested writes, failure propagation and
direct setter calls. Custom compound indexed updates and native-array outcome
interoperability still require further work.

## Dependent named-function bounds

Named generic functions now retain constraints mentioning their own type
parameters until argument and expected-return inference finish. All binders
are known before constraints are classified. Specialization resolves the
constraint in the function's declaration scope using the completed binding
map, then selects implementation evidence in the caller's scope. This handles
`T: Add T T`, forward references such as `T: Add U V`, and equivalent where
clauses without confusing a binder with a global type alias.

The Go typechecker also predeclares every binder before converting constraints.
Positive/negative tests cover contextual return inference, missing/wrong
evidence, caller-private implementations, declaration aliases shadowed by the
caller, and overloads with legally different parameter shapes. Generic methods
and generic closures still need dependent-bound support; their existing
diagnostics remain explicit.

Two valid programs expose separate Go runtime limitations: multiple instances
of one operator interface for a receiver can be ambiguous, and a constrained
shaped generic overload can select the plain fallback. Their failed programs
are retained in the evidence. The shared fixture uses separate receiver types;
the stronger JVM tests retain those cases. A runtime-constraint prototype was
rejected after it broke valid inherited/captured stdlib evidence. The production
Go runtime guard file is restored byte-for-byte to the preceding checkpoint.
No existing fixture input or oracle is weakened.

## Canonical Ratio operators

The canonical external able-stdlib connects its existing normalized,
i128-backed Ratio helpers to ordinary Add, Sub, Mul, Div, Neg, Eq and Ord
implementations. Ord supplies the inherited PartialOrd operation through one
dictionary, avoiding duplicate method candidates. Comparison uses exact cross
products. Negation still rejects an unrepresentable normalized result.

No Ratio-specific compiler branch is introduced. The old numeric Ratio fixture
now passes, and a new shared fixture covers arithmetic, reduction, generic
operator evidence, aliases, ordering, zero denominators and overflow.

The additional canonical_ratio performance workload runs shared Able source
through these protocols. Its independent native Go control uses the same
normalized arithmetic on a bounded input domain: intermediate numerators are
at most 2706 and denominators at most 105. Python Fraction independently checks
every input and the complete checksum. This adds coverage without changing any
of the preceding 56 benchmark sources, controls, adapters or oracles.

## Checked reduction lowering

For a private increasing i64 counter and invariant bound, the compiler can
bound the remaining additions by C. Guards require 0 <= counter < bound <=
2^30 and an initial sum in [-2^62, 2^62-1]. It chooses
L = 2^(62-ceil(log2(C))). Every prefix of at most C terms in [-L,L] stays in
i64 because C*L <= 2^62. The limit uses leading-zero counting, without division.
An unsigned offset interval recognizes [-L,L] even at wrapping endpoints.
An out-of-range term disables the fast path before the current addition and
uses Math.addExact thereafter. Existing capture, mutation, loop-control and
scheduler barriers remain intact.

For floating casts of arithmetic expressions, convert first and test
`((r+1) & 0x7ffffffffffffffe) == 0`. This selects exactly converted results
-1, 0, Long.MIN_VALUE and Long.MAX_VALUE. Every saturating JVM conversion and
NaN conversion is covered. Those cases reload the original floating carrier
and use the complete IEEE checked cast, including the valid exact minimum.
All other results are already valid. The original f32/f64 carrier and operand
stack prefix survive both paths.

The cast result check is a cost choice, not a new semantic range assumption.
Simple loads and call results keep the smaller input check. Arithmetic inputs
use the result check even in helpers later inlined into guarded reductions.
The initial global result-check trial regressed mixed dynamic scalar pilots
by about 3% and 5.5%. The arithmetic-input choice avoids imposing that code
shape on casts of returned dynamic values. An initial loop-local restriction
was discarded: the arithmetic helper is only inlined later by Graal. Raw
f32/f64 boundary and randomized tests exercise both forms.

Adaptive reduction alone was rejected: Graal duplicated the floating formula
for the guard and the conversion, slowing the pilot by about 49%. Combining
adaptive reduction with the cast result check removed that duplication and
unrolled the scalar loop; all five paired float cohorts improved, with a mean
after/before ratio of 0.831460. Checks and exact fallback remain in the generated
code. Paired diagnostic timings are distinct from the final acceptance window.

The final float artifact matches all 131 parent classes and all five generated
child class sets of the improving trial. A post-window diagnostic retains the
same 1247-byte final loop shape. Its primary mean is nevertheless 1.464083x Go,
with substantial cohort variation; the cause is unestablished. Preserve both
results. The complete primary window passes 50/57 means, with seven misses and
zero benchmark failures. Canonical Ratio is 2.446909x Go. These observations
do not establish stable float performance or universal 1.02.

## Validation and handoff

The dated `2026-10-28-graal-ratio-dependent-range` baseline and source manifest
bind the final compiler/reference, frozen libraries, successful/failed trials,
source snapshots, raw records and reproducible builds. Keep the old frozen
library roots for all preceding performance inputs; the new Ratio workload
uses the new frozen canonical library.

Continue remaining performance misses with decoded JIT evidence, general wide
primitive arithmetic, dynamic/nominal ABI, contextual/eval and host/async gaps.
Resolve the public String iterator-size API and complete the review of all 227
numbered spec headings. Corpus compatibility does not establish full v12.
