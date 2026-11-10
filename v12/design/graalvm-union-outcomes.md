# GraalVM union resolution and outcome flow

Date: 2026-10-25
Status: partial implementation; full v12 conformance and the 1.02 gate remain open.

## Retained implementation

Union identities are reserved before alternatives are resolved. Nested named,
inline, and generic union alternatives flatten through shared machinery;
duplicate alternatives retain one tag. Forward references and recursive generic
unions through struct fields reuse the reserved nominal identity. Transparent
union cycles and expanding generic recursion report unsupported diagnostics
instead of recursing indefinitely. Those diagnostics do not establish that the
corresponding source programs are invalid under the language specification.

Union assignment and construction now use the same variant eligibility rule.
A concrete Error/other implementer can enter an interface alternative, as
required by §4.6. Existing generic payload identities and mutable struct
references remain intact. Constructors set immutable discriminants and payloads.
All construction, narrowing, conversion, text, truth, and iterator consumers use
the shared ABI. No container or benchmark name determines lowering.

`!` and `or` recursively inspect named unions and both shorthand orders
`?(!T)` / `!(?T)` (§11.2). One propagation unwraps the success value and returns
on either nil or Error. Failure values are converted to the enclosing function's
return representation instead of returning an incompatible Outcome carrier.
`or` skips its handler on success, supports Error-implementing concrete union
alternatives, joins differing success/handler result types, and preserves early
returns and operand-stack prefixes. A unique compatible struct alternative can
supply an omitted struct pattern name. Multiple matching nominal alternatives
still require an explicit name in this implementation.

Numeric guards admit whole-type widening, including safe integer/float widening,
and reject narrowing even when a particular value happens to fit. Union guards
consider each compatible alternative. Residual bindings retain the appropriate
carrier after a widening guard. Unreachable guard continuations now receive
verifier frames; an impossible numeric guard must fail normally, not produce a
VerifyError. General pattern/existential/coherence coverage remains incomplete.

## Reference corrections

Both Go modes now prevent numeric typed-pattern fast paths from silently
narrowing integer/float values. Other uses of the older general runtime type
matcher are not claimed to be corrected. The existing fast-path test for a u64
pattern now starts with u32, exercising whole-type widening. Its previous i32
input incorrectly admitted a type containing negative values into an unsigned
guard. An independent JVM control still accepts the explicit `7_i32 as u64`
conversion and rejects the implicit guard.

Explicitly typed Go functions now return the original propagated Error when
accepted by their return type. The tree-walker tracks callable return context;
the bytecode path uses program return metadata, including its fused array-get
path. Nested lambdas establish their own context. Propagation remains distinct
from `raise` / `rescue`. Unannotated/top-level legacy behavior remains unresolved.

Two new shared fixtures cover union payload identities/aliases/recursion and
composite propagation/handler effects. All 300 preceding fixture inputs are
unchanged. Five existing fixtures gain passes, and no preceding pass is lost.
The current corpus result is **145/302**: 136 compile errors, four output
mismatches, ten unverified diagnostic cases, and seven unverified setup cases.
All 227 numbered normative spec headings remain unverified as a complete audit.

## Representation experiments

The first experiment generated native primitive fields plus separate typed
reference fields. A second layout shared the reference lane and packed bool
with the integer lane. Both layouts preserved the tested semantics, but their
warmed primitive-union kernel was slower than the tagged reference layout.
The first also slowed generic nominal UFCS/pattern code. Independent five-cohort
A/B controls retain those results; the experimental compilers remain frozen.

The retained layout uses one tagged reference payload, immutable fields, typed
factory signatures, and native primitive carriers outside the union boundary.
Boxing bytecode alone does not prove an allocation cost after Graal optimization.
A separate platform-thread diagnostic measures zero allocated bytes in all five
steady samples for both kernels across baseline, rejected typed, and retained
layouts. These are diagnostic platform-thread results. Production virtual-thread
allocation counters remain unavailable; they must not be reported as zero.
Native Go optimization diagnostics confirm that the new select/union helpers
inline into its run loop. JVM inlining logs retain the corresponding generated
methods. No artificial Go call barrier was added.

The production scorecard uses nineteen kernels, five alternating cohorts, ten
warmups and ten measured samples per native Go/baseline/current implementation.
Compilation, launch, and warmup are excluded from measured execution. Per-row
results and all raw checksums appear in the adjacent evidence. All 2,850 warmup
and 2,850 timed checksums match. Twelve of nineteen rows meet 1.02; seven miss:
array 1.59362, text_array 1.16731, wide_array 1.48491, float_arithmetic 1.37984,
wide_text_array 1.31402, spawn_handoff 10.15889, and ufcs_pattern 1.46945.
The new primitive-union row is 0.77790. The retained build is within about 1.8%
of the frozen predecessor on these kernels; this is preservation of its current
speed, not achievement of the native Go gate on the seven misses. Kernels do
not establish representative application parity or full v12 support.

## Validation and provenance

The retained JVM short suite passes in 26.462s. Full Go reference runs pass in
88.907s and 88.513s with bytecode fixture mode. Focused propagation/new-fixture
runs pass in both modes. Parser, driver, module environment, runtime, and vet
checks pass. The repository wrapper validates 302 seeded fixtures, then fails
the inherited evidence-ledger checked-selection assertion before its Go suites.
Historical evidence was not rewritten to change that result.

Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-union-outcomes-`.
The source manifest records the exact retained compiler, source snapshot,
Go inputs/environment, source hashes, raw experimental layout sources, selected
pinned stdlib cache, canonical sibling reference inventory, and actual plus
embedded kernel sources. Previous checkpoint binaries, snapshots, and evidence
remain immutable.

The compiler still selects `/home/david/.able/pkg/src/able/0.1.0/src` for the
pinned stdlib. Existing invalid implicit regex payload declarations remain
visible failures; no dependency root was switched or cache source edited.
Seven additional static import outputs pass, while setup semantics remain
unverified in the main corpus.

## Open controls and next work

The independent specification controls deliberately retain two additional gaps:
propagating nil exits an ensure-protected function before cleanup, and a nil
`or` failure stores null for its error capture instead of leaving that name
unbound. These controls are misses, not successful conformance evidence.
The numeric guard and Error-propagation/rescue controls pass. Unsupported
transparent cycles and missing payload constructor declarations remain visible.

Complete ensure cleanup for returns, propagation, and other transfers; implement
conditional error binding, including captures. Finish shorthand/named-union
interchange, nested truthiness, transparent/expanding recursion, inferred return
propagation, and general multi-alternative patterns. Continue ordinary overloads,
optional parameters, visibility/coherence, kernel/stdlib, Awaitable, and dynamic
value/namespace coverage. Preserve the pending field/method and keyword decisions.

Use generated/JIT code and representative matched programs to address the
remaining array, float, scheduling, and UFCS costs. Retain a representation
change only after semantic controls and warmed comparisons justify it. A source
layout that appears more primitive can produce worse optimized code.
