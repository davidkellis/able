# Compact wide division, dependent closures and indexed updates

Status: implementation, cross-runtime validation and complete performance window
recorded. Full v12 and universal 1.02 remain unmet.
The mission remains full v12 and warmed execution at most 1.02 times equivalent
native Go. The preceding checkpoint is
`graalvm-ratio-dependent-bounds-and-reductions.md`; it passed 50/57 measured
means and 361/402 current-library fixtures. Those results do not establish full
v12 or universal speed parity.

## Language decisions and correctness

The maintainer selected preserving the original getter Error in compound
indexed assignment. Section 14.1.1 now states that RHS, receiver and key execute
once, in that order; a getter Error skips arithmetic and the setter. Successful
writes return the computed RHS passed to the setter, and setter failures remain
inspectable Errors. Tree-walker, cached bytecode and JVM paths have coverage for
Error identity, repeated cached calls, order, side effects and setter failure.

The JVM resolver retains its lexical staging block. Each specialized generator
plans a protocol-result match independently, preventing mutation of shared
generic ASTs. Getter parameter types provide key context; the selected operator
provides callable RHS context before staging. Native arrays retain their
existing lowering and escape/range proofs. General native-array outcome
interoperability is still open.

Generic anonymous functions now serialize self/forward-bound constraints in
their canonical callable scheme. All binders are registered before resolving
requirements. Existing nondependent requirement identities are unchanged.
Tests cover alpha equivalence, aliases, caller name collisions, capture,
monomorphic projection and rejection of incompatible schemes. Generic methods
remain separate open work; this does not relax family invariance.

No canonical AST or grammar changes are required. Shared fixtures are
`05_03_index_compound_results`, `06_03_wide_euclidean_loops` and
`07_19_dependent_closure_bounds`.

## Primitive arithmetic

Wide integers already use two long limbs. Cold formatting/conversion can use
BigInteger; the measured arithmetic did not use it. General division now
recognizes divisor one and the domain where both high limbs are zero and both
low limbs are nonnegative. This domain uses native quotient/remainder; the
existing checked full-width path handles every other input. The independent
oracle preserves its original random sequence and adds a separate compact
sequence, for 627,535 checks.

The compiler versions a closed primitive recurrence `x,y = y,x%y` with the same
domain guard. Proven private i128/u128 locals stay in native long slots during
the loop and are written back on exit. Other inputs execute the original loop.
Captures, nested functions, handlers, iterators and spawning disqualify the
whole enclosing function. Backedges retain scheduler polling. An independent
4,402-case oracle checks signed/unsigned boundaries, negative/full-width
fallback, quotient overflow, final y and an operand-stack prefix.

Selection uses primitive types and syntax, with no nominal, function, module or
benchmark name special case. Canonical Ratio continues through shared nominal
translation.

## Experiments and process

All raw evidence uses `/var/tmp/able-graal-compact-division-`. Numeric trials
compile against the preceding frozen frontend, overriding only the numeric
sources. Newly added live Go files must be hidden explicitly in such overlays;
an old overlay does not automatically hide them. One failed overlay build is
retained separately and contributes no performance result.

Separate quotient/remainder accessors regressed every Ratio cohort and were
removed. A two-limb multiplication fast path did not help and was removed.
The accepted compact division, divisor-one and guarded recurrence changes
improved all five Ratio cohorts in their respective paired trials. A
divisor-one branch within the native recurrence also improves all five paired
cohorts, with mean after/before 0.975649 and 1.310573 times native Go. This is
still a performance miss.
Paired trial gains never substitute for the complete final timing window.

The first full Go run rejected an unsuffixed minimum-i128 literal in the new
fixture before entering the loop. Explicit i128/u128 boundary suffixes make
the fixture pass the checked reference CLI. Keep that failed initial run; final
full checks and conformance reports must use the corrected fixture.

Final validation, counts, hashes and remaining work are recorded in
`../docs/perf-baselines/2026-10-28-graal-compact-division.md`. General dynamic/nominal ABI, generic methods,
contextual/eval and host/async gaps, the public String iterator-size decision
and the 227-heading normative review remain open.
