# GraalVM function groups and nullable calls

Date: 2026-10-25
Status: partial implementation; full v12 and the 1.02 native Go gate remain open.

## Retained implementation

Ordinary function names now retain their declaration groups (§7.7). Concrete
and generic candidates share applicability and specificity rules with the
member callable pool. Tested cases cover concrete-over-generic selection,
instantiated nominal shapes, constraint containment, arity, aliases, no-match
and ambiguity diagnostics. Return types do not distinguish declarations.
Overload JVM identities use a reserved internal spelling, so legal source
function names cannot collide with generated overload methods.

Nullable final arguments are completed with nil (§7.4.1), without modifying
the caller's AST or inserting defaults at other positions. Coverage includes
free/generic functions, inherent/interface methods, callable fields, function
values, UFCS, and spawn arguments. Required-argument partial application is
still incomplete. Contextual literal/generic inference and all polymorphic
call combinations remain broader work.

Direct, qualified, renamed, UFCS, and spawned calls retain declaration scope
and typed JVM signatures. Selected static overloads become direct calls;
selection does not add a runtime registry or boxed argument array to them.
Named and package-qualified function values can use a complete callable
context; returned function values retain that signature. An overloaded value
without such a context is rejected rather than silently choosing a declaration.
Module function-valued bindings are callable through package aliases. Private
siblings are filtered when a public overload name is imported.

Runtime-defined source uses the same compiler. The new benchmark defines an
overloaded helper graph dynamically and invokes its typed `step` entry. This
does not complete dynamic overload values, arbitrary dynamic payloads, or the
current i64 import ABI.

## Shared reference corrections

Both Go modes now supply omitted nullable lambda parameters. Free generic
overload candidates validate their instantiated argument shapes and constraints
without publishing one candidate's inferred arguments to another. Strict
constraint supersets break otherwise equivalent generic signature ties;
incomparable bounds retain ambiguity. The existing broader reference scoring
and inherent/interface priority policy remain to be reconciled with all cases.

Package and implementation namespace qualification resolves namespace symbols
before broad UFCS functions can intercept them. Singleton definition values
retain ordinary value-call behavior. Successful typed/destructured module
bindings are published to the runtime package namespace. The canonical AST is
unchanged; no container or benchmark name selects a lowering rule.

## Validation and limits

The corpus passes **152/307**. All preceding 304 fixture inputs and passes
are preserved. The three new fixtures pass on the JVM and in both Go modes.
Remaining results: 134 compile errors, four mismatches, ten unverified
diagnostics, and seven unverified setup cases. No compiler panic is recorded.
All 227 numbered spec headings still require a normative coverage audit.

Full Go reference runs pass in 82.550s and 81.224s with bytecode fixture mode;
the fresh JVM short run passes in 28.120s. Parser, driver, runtime, module
environment, typechecker test suites, and vet pass. Seven additional static
import output controls pass; setup semantics remain unverified in the corpus.
The repository wrapper validates 307 seeded fixtures, then fails its inherited
evidence-ledger checked-selection assertion before running Go suites.
The independent `go test -short ./...` sweep finishes with one failure:
`TestCurrentSemanticFeatureSupportMatchesLiveSelector` expects 21 capabilities
while the inherited semantic executor advertises 23. Its selector, capability
list, and assertion are unchanged by this tranche. Every other package passes,
including the compiler and semantic executor. The sweep is not green.

Passing runtime fixtures does not establish complete static checking. The
new import control retains two Go checker diagnostics: contextual selection of
a returned overload value, and a typed module binding omitted from checker
exports. Runtime package publication is fixed; these checker gaps remain.
The shared nominal-shape fixture supplies explicit struct type arguments:
the Go reference lacks constructor inference metadata in its unannotated case.
The JVM's implicit-construction case remains covered independently.

## Warmed performance

The preceding nineteen kernels use native Go, the frozen cleanup/scope
compiler, and the retained compiler in five alternating cohorts, with ten
warmups and ten timed samples each. The new `function_overloads` row uses
native Go/current with the same cohort and sampling counts; the predecessor
cannot compile that row. All **2,950 warmup and 2,950 timed checksums** match.
Compilation, launch, first definition, and warmup are retained separately and
excluded from timed execution. Virtual-thread allocation counters remain
unavailable, not zero.

Twelve of twenty rows meet 1.02. Eight miss: array 1.37944, text_array 1.15248,
wide_array 1.54669, float_arithmetic 1.38784, wide_text_array 1.35771,
spawn_handoff 11.37310, ufcs_pattern 1.46099, and function_overloads 1.69881.
There is no application-level or full-language speed claim.

Most retained/baseline kernel ratios are within 1%, but the primary handoff
run is 11.7% slower than the frozen compiler. Do not hide that result behind
an average. Separate controls show timing variation; wide-text-array and
interface-composition class images are identical across the compared builds.
The handoff Program image differs in default-local initialization order.
Scheduling cost and artifact-order variation remain investigation targets.

## Rejected scratch-initialization experiment

Generated tiny functions contain roughly 100 bytecode bytes of scratch defaults.
An experiment removed initializations for unread scratch locals, adjusted
verifier frames and source/branch offsets, and preserved switch alignment.
Its full JVM short suite passed in 27.995s. Five-cohort controls verified all
450 warmup and 450 timed checks but showed no warmed improvement: overload
1.00445x, array 1.01497x, and handoff 1.01292x the retained build. It was reverted.

Both experiment and restored compiler reproduce their saved binary hashes.
Raw override sources, the added experimental file, test output, and timings
are retained. JVM logs show overload leaf helpers being inlined; native Go
optimization logs show its corresponding helpers inlining without artificial
call barriers. Smaller source bytecode alone did not improve optimized work.

## Provenance and next work

Compiler: `/var/tmp/ablegraal-v12-overloads-final2`.
SHA-256: `8a418059f6aab3b63d0fc31c8069594b4cf1f51af8bd0159a3c8dcbabcbb2546`.
Snapshot: `/var/tmp/able-graal-overloads-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-function-overloads-`.
The capture includes the actual pinned stdlib cache, canonical sibling reference inventory,
actual/embedded kernel, compiler dependencies, controls, and experimental source
overrides. Preceding checkpoints remain immutable.

Continue runtime-polymorphic overload dispatch and values, required-argument
partial application, cross-category call composition, complete generic/where
inference and visibility/coherence, and the two checker gaps. General
iterator/stdlib/kernel lowering, Awaitable, dynamic values and namespaces,
remaining flow/numeric contexts, and verified applications remain open.
Preserve the pending field/method collision and keyword decisions.

Use generated and optimized code to identify a measured cost before changing
representations. Retain failed hypotheses and real timing regressions. Shared
fixtures should isolate the intended rule while recording unrelated reference
limitations, rather than changing expectations to accommodate them.
