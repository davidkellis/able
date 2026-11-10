# Inherent parameter inference through shared specialization

Omitted parameter types on inherent functions now specialize through the same
pipeline as ordinary functions. Explicit source type arguments remain separate
from synthesized argument types in direct, static, partial and unbound method
calls. Owner constraints, private declaration scope, Future handles, typed
results and argument effects remain preserved, including runtime-defined code.
Full v12 conformance and universal warmed execution within 1.02x Go remain unmet.

## Scope and rules

The compiler already derives private type parameters for omitted ordinary
function parameters without changing the shared AST. Inherent method collection
did not apply that step: a valid existing Go-style `fn keep(self:Self,value)`
failed with `parameter value needs a type`. Reuse that function transformation
before collecting the method signature. Explicit `Self` and `fn #` still determine
instance eligibility; an unannotated first parameter does not gain receiver sugar.
No method body, parser field or canonical AST representation changes.

Synthesized `$argument_...` parameters receive types from arguments and callable
contexts. They never consume an explicit `<>` argument. Filter them when checking
method and static-factory source arity, bind explicit arguments to source names,
and keep all parameters available to inference. Partial method contexts use the
same source-name filter. Unbound method-value binder normalization retains the
implicit prefix so an implementation detail cannot become a public type argument.
Existing owner/method shadowing, specificity and captured-proof rules still apply.

All calls use the shared typed method specialization and nominal translation
machinery. No Java runtime dispatch, reflection, new value carrier or named-type
fast path is introduced. There is no per-call inference in generated JVM code.
The AST, parser, Go runtime sources, canonical stdlib and normative spec remain
unchanged. Section 9.3 treats inherent functions like ordinary functions;
section 7.1.1's general annotation wording still needs a complete inference audit.
This checkpoint aligns existing accepted Go/free-function forms and does not
certify every omitted-parameter or body-driven inference context.

## Verification

Fresh full JVM short passes (620.846s, 1872 pass events). Both fresh full strict
Go interpreter suites pass (296.510s treewalker, 283.852s bytecode; 3208 pass
events each). Scoped vet and both byte-identical closed rebuilds pass. All 81
checksum smokes pass with 195 unchanged inputs, 162 warmup and 810 sample
checksums. Legacy compatibility is 422/455; every preceding 454 fixture source,
oracle and status is unchanged. The added shared fixture produces the same
24 lines across all three runtimes.

Twenty-four independent static/dynamic programs pass on the selected JVM,
including verifier-backed executions. They cover multiple argument types,
explicit generics plus implicit trailing arguments, static and copied factories,
receiver/result contexts, bound and unbound partials, shorthand, handles and
single receiver/argument effects. Imported tests also exercise renames, a private
home helper, caller evidence and rejection of a missing owner constraint. Negative
checks reject attempts to supply synthetic argument types explicitly.

Three isolated mutations remove method inference, count synthetic arguments as
explicit, or expose their normalized unbound names. Each fails the targeted
regression without a Go build failure. The original small reproducer fails on
the preceding compiler and produces its independent four-line oracle on the
selected compiler.

The broad suites and canonical run use frozen revision 1. Final revision 2
restores the coverage index's preceding order and appends only the new entry;
all logical entries are identical to revision 1. All existing entry contents are
unchanged. Both closed rebuilds are byte-identical, and a final focused JVM
fixture replay passes. Original revision 1 and the order correction are retained.

## Reference differences retained

Strict output agreement for the 24 extra probes is 11/24 on each Go mode.
Six probes fail on Go `Self` construction, four differ on owner/method explicit
static-factory arity, one is rejected by the static callable-context checker,
and two differ only in nonnormative Future debug spelling (`<future>` versus
`[future]`); both keep the handle and obtain 13. These are not JVM regressions.
Their raw outputs remain separate from the shared common-behavior fixture.

Three initial shared-fixture drafts expose static-factory arity, `Self`
construction and a dynamic static-factory namespace ambiguity in the Go
references. All three drafts pass on the selected JVM. Preserve their source
and failures. The shared fixture uses inferred factory arguments, an ordinary
nominal constructor spelling, and distinct dynamic declaration names so it
isolates the common method-inference behavior without hiding those differences.
No failed source or expected output was overwritten in the retained evidence.

The remaining legacy results are 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified cases. Several compile errors
reject invalid v12 source or unsupported host-specific bodies; this compatibility
count is not a normative completeness score. All 227 normative heading reviews
remain unverified. The root runner retains its three historical native-hot-tier
spec-fingerprint failures; no historical evidence has been rewritten.

## Performance boundary and continuation

At identical source paths, all 81 existing benchmark entry JARs have exactly
the same logical entry bytes when compiled by the preceding and selected
compilers. ZIP-level bytes can differ. The first cross-directory comparison
also differs in source-location resources and import-site path constants;
`arithmetic-program.diff` retains that distinction. Entry-payload equality does
not qualify runtime-generated bodies or steady execution. Current short timings
are unranked; all earlier speed qualifications and misses retain their original
compiler/workload identities. No new performance qualification is claimed.

Complete remaining callable contexts, body-driven inference and method/function
parameter annotation rules; review owner/method source generic arity, `Self`
construction, dynamic namespace selection and static callable contexts against
the full spec. Continue shared carrier/named-union/cycle/literal planning,
heterogeneous partials and captured proofs, generic/nominal and namespace
boundaries, control transfers and JVM resource limits. Profile and qualify the
remaining native misses on their actual hot targets. Keep prior Future/function
pattern-shape and bytecode indirect-callee differences open.

Previous [interface optimization](graalvm-interface-pattern-alias-checks.md).
[Dated evidence](../docs/perf-baselines/2026-10-31-graal-method-parameter-inference.md).
