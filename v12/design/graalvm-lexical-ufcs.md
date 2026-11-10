# Lexical UFCS callables

Compatibility is 372/412 with the current frozen canonical library and 359/412
with the older library; all 411 preceding fixture inputs, expected outputs and
passes are preserved. No fresh timing window is accepted. No continuous idle
admission on the shared host; no measurement started. The last accepted
preceding score remains 50/57; current 59-workload performance is unverified.
Full v12 and universal warmed execution within 1.02 times native Go remain
unmet.

Sections 7.4.3 and 9.4 admit callable names actually in lexical scope. Resolving
only module declarations omitted local named functions, function parameters and
first-class aliases. The resolver now records each member site's lexical binding
without changing its public property spelling or the canonical parser AST.
Capture analysis treats that metadata as a lexical read, including implicit
first-parameter syntax. Primitive length optimizations consult the same lookup.

Lexical signatures compete with methods in the shared callable pool. Fields keep
their existing priority. A local binding shadows the module free-function name;
distinct inherent and lexical declarations retain the usual specificity and
ambiguity rules. Generic calls reuse callable-family specialization, constraints,
ambient substitutions and concrete projection adapters. There is no new runtime
map, argument boxing or reflective JVM call.

Evaluate the receiver, load the selected callable, then evaluate the arguments.
An argument that reassigns that binding must not replace the already selected
callee. Bound and partial values evaluate captures in that order as well, while
their typed invocation loads the callable before the captured receiver. Both
one-slot and two-slot receiver carriers are covered.

A module can re-export an inherent method through a global value alias. Deduplicate
that original declaration only when the initializer directly names the same
method and the defining module never writes the binding again. Imported writes
are already rejected. Retain the alias load and uninitialized-binding check;
preserve the inherent signature's specificity and interface tie break. Distinct
callables and mutable aliases do not receive an identity assumption. Broader
runtime alias-identity dispatch remains open.

The Go checker retains bound receiver constraints through generic inference,
explicit type arguments and first-class values. UFCS overload deduplication uses
the original receiver signature, and specificity includes it. Dropping the first
parameter must not merge `T` and `Box T`, or infer the wrong explicit runtime
type argument for a more-specific overload.

The bytecode reference uses its ordinary environment-backed method pool when a
lexical callable must be visible to dot lookup. Recognize declarations, aliases,
callable parameter/assignment annotations and checked callable results; do not
disable flat frames merely because an ordinary field shares a local value name.
Resolve these callees before evaluating arguments. Its direct-call fallback also
checks arity before preparing injected arguments, and preserves source arguments
when a tentative bound call does not match. This prevents a partial fallback
from prepending its receiver twice. JVM dispatch remains typed.

Validation preserves all preceding fixture inputs and expected outputs. The new
09_14 fixture covers checked Go and verified JVM execution. Focused cases cover
generic bounds, receiver-only inference, explicit conflicts, factory-produced
values, capture, mutation order, bound/partial values, intrinsic overrides and
inherent specificity/ambiguity.

One positive JVM unit test had a local alias `read` and an inherent `read` with
identical signatures, then called `#read`. The tree-walker already reports the
required ambiguity; preceding JVM and bytecode paths missed it. Preserve its
original source and failed run. Rename that unrelated alias in the positive test,
keep its expected output, and add an explicit negative ambiguity case. No shared
fixture source or oracle is changed for this correction.

Preserve all intermediate failures. The first full JVM run exposed that collision;
the first canonical check exposed duplicate method re-exports. The first full Go
run exposed over-broad frame fallback and lost UFCS receiver specificity. Targeted
rechecks include every failing collection, option/result, grapheme, function-group
and dictionary fixture, generic field-plan tests and persistent sorted-set slot
proofs. Final complete runs must supersede those failures.

Continue inferred local recursive returns, local overload declarations,
uncontextualized overloaded values, broader mutable alias identity, dynamic and
nominal interchange, erased evidence, eval/context and host/async gaps. The
227-heading normative review and public String iterator-size decision remain
open. Preserve all 59 performance comparisons and their 130 source/harness
controls. Exclude recorded warmup; require quiet admission and whole-window
observation before accepting timing evidence.

Process: preserve immutable candidate sources and reproducible compiler/reference
builds before broader checks. Re-run against the final source version, not a
mixture of an old test binary and a newly built dynamic compiler. Distinguish a
test's aggregate package duration from each bounded executable case. Use actual
file discovery before reading source and use complete fixture test paths when
selecting regressions.

[Preceding implementation](graalvm-local-named-functions.md).

[Exact artifacts and validation](../docs/perf-baselines/2026-10-28-graal-lexical-ufcs.md).
