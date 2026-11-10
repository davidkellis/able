# Shared storage for destructuring and outcome values

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. This extends [computed shared storage](graalvm-shared-computed-storage.md).
See the [dated evidence](../docs/perf-baselines/2026-10-31-graal-shared-pattern-storage.md)
for the selected compiler, full checks, primary measurements and frozen inputs.

## Language contract and implementation

Sections 5.2, 5.3, 6.3 and 7.2.3 require destructuring to stage the RHS, preserve
lexical binding identity and retain captured mutable locations. Simple assignment
returns its converted stored value; destructuring retains its aggregate result.
Explicit pattern annotations continue to constrain and convert the bound leaves.

The existing lexical planner now indexes every first declaration and subsequent
write by pattern leaf. Mixed declarations retain existing bindings while adding
new ones. Later declarations do not replace the first declaration's annotation.
The shared-storage planner asks the ordinary pattern scanner for each projected
leaf type in a separate frame. It infers the RHS using the current target types,
then clears target bindings before scanning a metadata-only synthetic declaration.
The probe creates no values, real owner slots, initializer effects or captures.

Shared storage admits initial optional, result and anonymous union values. It
expands their semantic leaves before forming the storage union, exposing nil and
Error to typed destructuring and preserving Error alias identity. Numeric widths
remain distinct, including widths inside these initial carriers. Ordinary
annotations retain their conversions. Named union carriers remain outside this
new initial-carrier admission; no nominal protocol special case is introduced.

Rest-array lowering fills a fresh shallow copy before publishing through normal
binding conversion. This supports a rest binding whose later writes require union
storage. The JVM category-1 dup_x2 form preserves the raw array beneath arraycopy
arguments and arbitrary lower stack prefixes, including category-2 values. The
existing category-2 helper keeps its original meaning. Both declaration-rest and
match-rest callers propagate conversion diagnostics.

## Controls and lessons

Twenty-four programs each run as static and runtime-defined source. They cover
array/nested/renamed struct patterns, later writes, dependencies, mixed declarations,
annotations and converted leaves, aggregate result aliases, failed writes, raised
RHS values, fresh rest copies and shallow aliases, numeric/outcome alternatives,
Error identity, wide operand prefixes and escaping captures with separate lifetimes.
Two extra guard programs cover nil rejection through typed array destructuring and
self-updates whose RHS must see the preceding type. All 52 JVM programs pass.

Both Go modes agree on 50. Their undefined-read probes terminate where the JVM
catches the read using rescue and continues. This is recorded as an observed
runtime difference, without inferring a new spec decision. The 102-line shared
fixture contains the 46 main programs that agree across all three runtimes; four
additional guard programs agree separately. Distinct dynamic Error type names
isolate the previously recorded Go namespace identity difference.

Seven mutations remove write collection, shared binding allocation, leaf
projection, outcome expansion, target-frame clearing, rest conversion or the
correct stack form. Each causes the expected semantic/lowering/stack failure,
without a Go build failure. Removing the annotation shortcut alone still passes:
canonical resolver/emitter checks enforce it independently. Preserve that mutation
as a nonisolating control and do not count it as evidence for the shortcut.

Struct pattern renaming uses `::`; `:` is an annotation. Initial invalid probes
were probe errors. Updating the array-tail helper also requires updating its
match caller. JVM dup_x2 forms depend on the top operand categories; a lower wide
prefix is a useful regression control. Preserve the original build/stack failures.
The first timing coordinator failed on a parent report path before any measurement;
the corrected retry admitted and completed the preregistered primary plan.

## Performance and continuation

The runtime-defined benchmark binds `[value] := [0_i32]`, captures the binding,
and alternates computed i32/i64 writes. The callback weights the active width by
three or five. Native Go uses the matching one-element destructuring seed, tagged
numeric value, callback, update and reduction. Both restrict the count to zero
through one million; independent arithmetic-series sums check each call.

The clean primary averages 0.809236x native Go after excluded warmup. This qualifies
only the new workload and selected compiler. The 80 checksum smokes validate
results, not the universal speed goal. Older measurements keep their identities.

Continue named/future/interface/callable initial carriers, type-growing cycles,
unsuffixed mixed-width literals, generic/nominal proofs, namespace publication,
JVM resource limits and all 227 normative heading reviews. Preserve the undefined-
read differences, prior Go checker/namespace gaps, historical root failures and
all native-speed misses. No AST/parser, Java runtime, Go interpreter/checker,
canonical stdlib or normative spec production change is selected.
