# Floating contexts for integer literal syntax

Date: 2026-10-27
Status: verified implementation increment; full v12 and performance gates open.

Section 6.1 permits unsuffixed integer literals to adopt a floating context.
The JVM now selects the concrete f32/f64 carrier through scalar, optional,
result and unambiguous closed-union contexts. Integer alternatives retain
their existing priority. Explicit suffixes remain fixed, and stored integer
values receive no implicit conversion. Typed floating declarations also
provide generic result context.

Integers round directly to f32 rather than through f64. The integer
1152921573326323713 distinguishes the two routes. Unary minus applies after
float adoption, preserving negative zero. The shared Go checker now records
that adoption through outcome contexts, and both Go runtimes use direct f32
rounding. Bytecode raw-i32 and fused constant-return lowering consult checked
literal facts instead of selecting a carrier solely from literal syntax.
These are lowering-time checks, with no extra per-operation dispatch.

An initial draft broadened unannotated if-arm context to floating anchors.
Spec §8.1.1 explicitly preserves i32|f64 for `if c {1} else {2.0}`. That draft
was reverted before the final compiler. Additional shared cases preserve both
the integer and floating arms for f32 and f64. Declared floating result contexts
continue to adopt integer syntax. No normative spec, AST, grammar or canonical
stdlib change is part of this increment.

An audit also separated typed-pattern conversion temporaries from destination
and staged binding slots. Conversion computes privately before a single
destination commit. A planning test verifies all three slots are distinct.

The final compiler is
`9b0c883056966d79e200f9787978313d7fd7a243ff0230397911ed1e1cfb4845`.
JVM short passes in 74.409 seconds; checker tests, vet and matching rebuild pass.
Full strict Go packages pass in tree-walker/bytecode modes in 104.894/93.458
seconds with the same production sources and the then-13-case new fixture.
The final expanded 17-case fixture passes targeted strict checks in both modes.
New fixture 06_01_integer_float_context covers rounding, signed zero, generic
results, nominal fields, arrays, early returns and optional/union contexts.

Fresh conformance passes 265/373 selected and 301/373 in both canonical roots.
All 372 preceding inputs and pass sets are unchanged. The old numeric context
fixture also changes from compile failure to pass. There are no compiler panics.
Canonical results still include 47 compile errors, 10 diagnostic-unverified,
10 setup-unverified and 5 output mismatches. All 227 numbered spec headings
remain an unverified normative inventory; fixture counts do not establish full
v12 coverage. Native Go AOT exposes a general addressability failure when
taking the address of a field on a temporary Point value. The root wrapper
validates 373 seeded entries, then fails the historical performance-ledger check
before its Go suites. These failures remain recorded.

A new dynamic float-context pilot covers generic return inference, optional
f32 results, two rounding boundaries, negative zero and checked integer casts.
It uses the ordinary dynamic source compilation lane and an equivalent native
Go control. Its independent integer oracle models ties-to-even with a 1024-step
period. Odd weights prevent opposite rounding errors cancelling in the checksum.
All 2,000 excluded warmup and 1,000 timed checksums match across five cohorts,
200 warmups and 100 samples per runtime/cohort. Native Go averages 1,461,459.724
ns and the JVM 2,013,813.466 ns: 1.377946606x, missing the 1.02 limit. Launch and
source compilation are excluded; regular GC remains included. The earlier
unweighted draft, compiler and failed harness build are retained separately.
The preceding 43 workload inputs are unchanged; no aggregate 44-workload score
is established.

Continue general runtime and dynamic ABI coverage, the normative review and
optimization of measured misses. Preserve checked overflow, rounding, identity,
concurrency and observable effects. Full v12 and universal 1.02 remain incomplete.

The immutable [source manifest](../docs/perf-baselines/2026-10-27-graal-float-literal-contexts-source-manifest.json)
records the layered snapshot, reproducible compiler, retained failures, source
hashes and all timing records. Earlier checkpoint evidence remains unchanged.

Subsequent native Go AOT correction: field selection now groups unary
address/dereference receivers, so a temporary nominal value's field remains
an ordinary selector. Floating unary negation materializes a typed operand
before applying minus; Go constants otherwise lose IEEE negative zero. These
shared nominal/primitive rules now pass all 17 fixture checks in native AOT.
Broader member/field/struct/float/unary short regressions pass in 33.163 seconds.
The initial grouping of every receiver failed a generated-source shape check;
grouping the unary operators that require it preserves direct ordinary access.
The original build failure and then-exposed negative-zero mismatch are retained.
This correction follows the immutable checkpoint above, whose recorded failures
and sources remain unchanged.
