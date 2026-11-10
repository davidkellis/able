# JVM lexical bindings, expression values, and source diagnostics

Date: 2026-10-23
Status: retained implementation; full v12 and native Go performance gates open

At this lexical/value checkpoint, the exec-corpus result was 86/286 passes, up from 40 at the preceding
numeric checkpoint. There are no regressions among the preceding passes.
The remaining cases are 188 compile failures, one observable mismatch, ten
unverified diagnostic cases, and one unverified setup case. All 227 numbered
spec headings still require normative coverage review. Neither a feature
inventory nor this corpus result establishes full v12 conformance.

Raw evidence: `../docs/perf-baselines/2026-10-23-graal-lexical-values-verified-conformance.json`.
No shared fixture, expected output, or normative spec text was changed.

## Lexical identities and deferred bodies

`resolve_bindings.go` and `resolve_expressions.go` resolve lexical value names
before specialization/emission. Each parameter/local receives a unique
compiler identity. Public symbols, type names, fields, and labels retain
their source identities. Identifier nodes are copied when needed so field
shorthand cannot accidentally rename a field through a shared AST pointer.
Generated names contain `$`, which source identifiers cannot contain.

RHS expressions resolve before the LHS introduces bindings. `:=` introduces
names in the current scope; `=` updates the nearest existing binding or
introduces one when absent. Blocks, conditional arms, match/rescue clauses,
and loop patterns establish their lexical scopes. A conditional's bindings
do not extend into its sibling else/elsif branches. Runtime access remains
ordinary typed JVM locals/cells; this adds no runtime environment lookup.

Prescanning is idempotent and defers lambda bodies to their own functions.
Capture discovery uses the shared AST walker, covering loops and other
constructs omitted by the inherited hand-written visitor. Captured loop and
match pattern bindings receive fresh cells for each iteration/evaluation.
Escaped closures therefore retain the binding from their own iteration.

## Values, truthiness, and assignments

`void` has a singleton JVM value carrier, separate from a JVM method's `V`
return descriptor. A void-returning call can be assigned, passed, or printed;
an expression coerced to void still runs its effects before being discarded.
Nil has an ordinary reference carrier. Both work in fields/arrays/captures
through the same value machinery as other lowered types.

Conditions and `!` implement truthiness. `&&` and `||` return the selected
operand and preserve reference identity. Mixed results use anonymous union
layouts with semantic type identities, rather than promoting logical
operands numerically. Conditional/match joins coerce into their common
carrier. The later module tranche corrects two errors here: a missing else
contributes nil, and joins preserve distinct numeric types rather than
arithmetic promotion (spec 8.1.1/8.1.2 E1). See
`graalvm-modules-conformance.md` for the corrected implementation and tests.
Control-transfer branches do not
contribute an implicit tail value. Some control-transfer value contexts are
still explicitly unsupported.

Assignments return their assigned value. Plain field/index writes evaluate
the RHS before their receiver/index. Compound assignments resolve the
address and read its old value before the RHS, using independent generated
temporaries for nested operations. They then use normal arithmetic,
coercion, and assignment rules. This prevents a nested assignment from
overwriting an outer operation's shared scratch slots.

Destructuring stages a complete match before committing. Success returns
the original RHS reference; failure returns a falsy PatternMismatchError,
including statement position, and leaves existing bindings unchanged.
Definite-assignment tracking for newly introduced pattern names after a
failed match remains incomplete; do not infer initialized values from the
assembler's verifier initialization.

For loops support destructuring/typed patterns, return an Error value on
pattern mismatch, and carry break values through their result join. Range
elements retain their integer type, comparisons respect unsigned values,
and an inclusive final endpoint exits before an increment can wrap. General
while-loop values, arbitrary nonlocal transfers under operand-stack values,
and cleanup on every control-transfer path still need an effects/flow audit.

## Function inference and nominal scopes

Omitted top-level function returns are inferred from final values and explicit returns.
Forward dependencies and specialized generic returns use the same inference
context. Recursive return inference without an annotation is still rejected.
Typed-parameter/zero-parameter lambdas infer their result, and nested lambda
method identities are reserved before compiling their bodies.
Resolved callable signatures survive declaration collection until the whole
artifact is emitted, including consumers declared after their callers.

For unannotated local lambda parameters, the adapter consumes positive
callable facts from the canonical Go typechecker. Its monomorphic constraint
conflicts remain errors. This is a cold compiler pass, not a dynamic callable
fallback or a claim that all typechecker diagnostics are integrated. Generated
annotations can retain a resolved nominal identity without re-resolving a
source spelling in another package.

Package compilation now prepares union declarations. Aliases, templates,
and nominal method templates have a package context, and union layouts have
a separate registry by JVM identity. Dependency union classes and generic
specializations include their package prefix. Selective/renamed/qualified
union imports preserve this identity; privacy applies to unions and aliases.
Type declarations/signatures that require imported types before the current
link phase, alias exports, and general recursive declaration graphs remain
incomplete. A dependency's main is compiled under its package identity and
does not execute as the entrypoint. Entry functions reject private, generic,
or nonzero-parameter signatures.

Generic struct instantiation reserves its nominal identity before resolving
fields. An exact recursive application reuses it instead of exhausting the
Go stack. A growing recursive specialization receives an explicit unsupported
error. General recursive and mutually recursive nominal graphs still need
declaration/specialization work.

## Cold source diagnostics

Generated methods include LineNumberTable entries whose site IDs map to
file/line/column positions in `META-INF/able-source-sites`. Source contexts
restore after emitting child expressions, so an operator failure identifies
the operator expression and a caller frame identifies the invocation.
Loaded modules retain their canonical node-origin paths.

The entrypoint reports uncaught Able/numeric errors with the primary source
position and caller notes. Unexpected JVM failures retain their stack trace.
Dynamic loaders have unique names and register their own artifact's source
table during publication, avoiding parent-first resource collisions. Runtime
helper/cache validation includes Diagnostics.class. Reflection is confined
to extracting a user Error's message on the uncaught error path, including
errors originating in another class loader. No location probe, map lookup,
or reflection is inserted into hot Able calls.

The remaining observable corpus mismatch is
`06_01_compiler_ensure_error_passthrough`: the program prints its cleanup log
and exits 1, but its manifest expects no stderr. The JVM prints the division
error and source location, as spec 15.3 requires. Retain this mismatch until
the fixture/reference diagnostic behavior is reconciled; do not suppress
the error or rewrite the expected output to clear the report.

## Scalar array forwarding

After the existing complete escape/use proof, a straight-line store may
forward its staged RHS to a later read of the same scalar array/index. The
index must be a pure expression of integer constants and immutable primitive
parameters, with the same typed structure. Every parameter assignment,
including destructuring, disqualifies that parameter. Captured cell parameters,
deferred execution, calls, unknown effects, control flow, and intervening
writes conservatively disable/reset the fact.

The original store still checks the full index and performs the mutation.
The read reuses that store's unique RHS temporary. No address/RHS effects,
exceptions, reference identities, or aliasing behavior are dropped. The
ordinary array path remains available, and no named nominal container or
workload receives a lowering rule.

The control compiler differs only by replacing the call to
`planScalarForwards` with a comment through a Go build overlay. Retain all
kernel ratios, cold costs, hashes, and raw cohorts. Faster boolean kernels
do not clear the other performance rows or establish application parity.

## Verification and remaining work

Focused tests cover scope/shadowing, captures, operand-returning logic,
void/nil, assignment order/results, atomic patterns, return/lambda inference,
package identities, recursive layout termination, source diagnostics,
for-pattern results/captures, full-width range endpoints, and forwarding
invalidation/bounds. Short JVM tests and vet pass. The Go comparison retains
two explicit unavailable oracles: its compiler omits the Euclidean division
error message and raises failed statement destructuring. Both have active
independent spec-output tests on Graal; neither counts as passing parity.

The repository wrapper still fails the inherited static-boundary frontier
hash census (recorded `96dcfc3a...`, current `c5077f06...`). Historical evidence
and unrelated dirty semantic-runtime changes remain untouched.

Module storage/initialization, early import linking, and forward nominal
reservation were subsequently added; see `graalvm-modules-conformance.md`.
Shared dependency/search-path resolution remains next.
`compileLoaded` still constructs `driver.NewLoader(nil)` and needs shared
dependency/search-path resolution for canonical stdlib/kernel and explicit
module paths, rather than a backend-specific dependency search policy.

Finish bidirectional/flow typing, 128-bit and remaining numeric rules, dynamic
values/callables/nominal interchange, full scheduler/kernel/stdlib/IO/host
support, and diagnostic/tooling coverage. Profile remaining array-selection
and float conversion costs on verified representative workloads. Both full
spec coverage and every warmed native Go ratio <=1.02 remain required.

Process lessons: preserve lexical and nominal identity before lowering; use
the canonical AST walker to avoid capture omissions; reserve recursive
nominal identity before traversing its fields; keep cold diagnostic metadata
out of hot execution; and separate unavailable reference behavior from a
passing conformance claim. Build immutable compiler binaries before running
reports, and time them only after correctness/build work has finished.
