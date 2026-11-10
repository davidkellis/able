# Dynamic nil, void and scalar truthiness

The JVM dynamic boundary now transports nil and void arguments, accepts
contextual nil/void results, formats those results and observes primitive
truthiness without asserting an integer result. Sections 4.2, 6.10 and 6.11
govern this work. Full v12 and universal warmed 1.02x native Go remain open.

## Semantic boundary

Nil uses the Object carrier but has an explicit `nil` declaration/site tag.
An arbitrary Object-shaped result cannot impersonate nil. Void parameters
use the existing Unit carrier and shared singleton. A JVM void return is
adapted to that singleton when a value context needs it.

Section 4.2 permits any expression to coerce to void by discarding its value.
The cold linker therefore binds argument/result discard adapters for supported
primitive lanes. It still evaluates the original argument/target once. Nil
and void remain distinct: an actual void cannot satisfy a nil assertion.
The first draft incorrectly demanded an error for nil-to-void; its tests were
corrected against this explicit rule before acceptance. Other numeric,
character and nominal boundary restrictions remain intact.

Formatting and direct condition/negation consumers do not assert the target's
return type. The linker binds an appropriate formatter or truth adapter for
the actual supported primitive result. False and nil are falsy; zero, empty
String and void are truthy. Redefinition relinks these consumers along with
ordinary typed calls. Unsupported shapes replace a former valid target with
the existing throwing target, and later valid definitions can repair it.

The steady call path has no name-map lookup, reflection, argument array or
new scalar carrier allocation. Reflection resolves Unit only during cold
linking; method-handle adapters bind the existing singleton.

## Complete runtime class inventory

The runtime ABI manifest previously ran before Unit was inserted into the
JAR. Although its inventory named Unit, the class was absent at hashing time,
so a dynamic loader could create another Unit identity. An isolated Java
probe records different parent/target Unit classes and rejection of a valid
unit argument. Generate the runtime manifest after every class is inserted.
Only the existing runtime-owned, hash-validated class inventory can share;
user nominal declarations retain their ordinary identity rules.

## Reference alignment and patterns

The Go shared coercion helper previously left a nil argument unchanged for
a void parameter. It now returns the void value for discard coercion in both
execution modes. Full testing exposed an important distinction: a typed match
pattern must inspect the actual value, rather than discard it. Keep void
patterns exact and perform discard coercion for typed assignments/calls.
The existing unit literal fixture keeps its original nil/void match oracle.
The rejected broad-coercion reference binary is reconstructed exactly and
retained separately from the accepted reference.

The reference formats void as `<void>` in printing and `[void]` in
interpolation, while the JVM uses `void`. The raw comparison remains recorded.
The shared semantic fixture observes equality, truthiness and effects without
asserting a common unspecified void rendering. JVM tests retain direct
formatting coverage. Existing dynamic narrowing/fatal-diagnostic differences
remain separate gaps.

A full Go run also reproduced a race in the old immediate `spawn { 0 }`
cancellation fixture. The task could finish before cancel, legitimately
returning its value. The revised task cooperatively waits for cancellation;
the same error oracle now applies before completion under either scheduler.
The previous source/module/manifest and failing log are retained. The parser
exports the revised AST; both Go modes exercise serial and goroutine cases
for 20 repetitions. No future runtime behavior is changed.

## Verification and measurement

Tests cover typed and inferred nil results, unit identity through two dynamic
compilations, mixed parameters, argument effects, void coercion, exact nil
assertions, warmed incompatible replacement/recovery, direct formatting,
conditions and negation. A new cross-thread oracle changes nil/void/bool/integer
definitions and checks typed parameters/results, truth and formatting. Each
void phase must perform exactly 15,000 effects. The preceding scalar oracle
retains all phases and its exact 40,000-effect assertion.

The final focused JVM checks pass in 11.312s and the full JVM short suite in
257.219s. Full Go reference packages pass in 94.485s / 93.531s, and final vet
passes. Identical final fixture sources agree across all three checked CLIs.
Early tests, the mistaken void rule, the broad match regression, the invalid
full-test flag and the cancellation race remain captured. The fresh root
wrapper still fails its inherited performance-ledger assertion after 395
seeded entries; it is not a passing repository-wide check.

Ported conformance is 350/395 and compiler-only is 342/395. All 394 preceding
fixture inputs and their respective passes remain intact, with no compiler
panic. Eighteen ported compile failures, six output mismatches, 21 unverified
diagnostic/setup cases and all 227 numbered normative-heading reviews remain.

The new benchmark compares dynamically compiled nil/void transport and void
parameter coercion against native Go nil pointers and an empty unit value.
Both controls may inline and eliminate identity/discard work. It adds one
boundary pilot to the unchanged preceding 55 workloads; it establishes neither
general application parity nor the cost of arbitrary dynamic values. The
one-warmup smoke is diagnostic. The complete quiet window preserves every
preceding input, oracle, flag, affinity and budget, including await's longer
window. All speed misses and cohorts remain visible.

## Remaining work

Uncontextualized dynamic results still select the existing i64 lane. A draft
new fixture using `identity(v)==v` exposed that limitation; its accepted form
uses the explicit void context this work implements. General result inference,
operand-returning dynamic logical expressions, nominal/erased values, outcomes,
interfaces, callbacks and general eval values still require implementation.

The Ratio fixture's Add failure reflects a missing canonical source protocol
declaration, rather than authorization for a Ratio-specific compiler branch.
Legacy concurrency error fixtures rely on Go short-name matching of user
homonyms; preserve the nominal-identity boundary and those failures. Complete
these surfaces, the remaining semantic/lifecycle/host gaps and normative
review. The indexed-write result question remains unresolved.

Final performance, immutable source/dependency snapshots, matching compiler
and reference rebuilds and raw records:
`../docs/perf-baselines/2026-10-28-graal-dynamic-absence-values.md`.

## Final checkpoint

Compiler SHA-256: `f436a279c932ac81a8ab258d58ccd663a87109951876c06defac846581e0dea5`. The quiet window passes 47/56 means,
with 9 misses and all 120,000 warmup / 105,000 timed checksums valid.
Every preceding comparison input remains; 0 classifications change.
The nil/void boundary pilot averages 0.141837x Go. Matching compiler and
reference rebuilds, the rejected reference trial, raw cohorts and immutable
source/dependency snapshots are bound by the linked source manifest. Full v12
and universal warmed 1.02 remain unmet.
