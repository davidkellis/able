# JVM module values and declaration contexts

Date: 2026-10-23
Status: retained implementation; full v12 and native Go performance gates open

The exec corpus now passes 93/286 fixtures, up from the preceding verified
86. No previous pass regressed. Remaining results are 177 compile failures,
one output mismatch, ten unverified diagnostic cases, and five unverified
setup cases. Newly compilable setup fixtures remain unverified, rather than
counting as passes. The final corpus has no compiler panics. All 227 numbered
spec headings still need an integrated normative coverage audit.

Evidence is under `../docs/perf-baselines/2026-10-23-graal-modules-`:
`conformance.json`, `conformance-delta.json`, `cohorts.{json,md}`, and
`source-manifest.json`. No shared fixture, expected output, normative spec,
archived workspace, or external stdlib source was changed.

## Module storage and initialization

Module values use native typed JVM static fields, with compile-time binding
identities shared by all importing functions. Local allocation, capture
analysis, and array scalar replacement exclude these fields. Closures read
the current module field directly; they do not capture a copy of its value.
Array identities and shared mutable values retain ordinary heap storage.
Imported bindings are read-only, while their underlying objects retain normal
mutation semantics.

Executable top-level statements become a private initialization function.
The loader's dependency order determines initialization order, with each
package initialized once before entry main or dynamic publication. Dependency
main functions remain ordinary functions and never run as entry points.
Only entry main has the public, non-generic, zero-argument, void requirement.

Initialization is an explicit cold method, called inside the entry error
handler and before dynamic definitions publish. It deliberately runs outside
JVM class initialization: a task spawned during a JVM class initializer could
otherwise wait forever while calling back into that class. A per-field flag
detects reads before the field's declaration has executed. Such reads raise
an Able Error with the reference runtime's undefined-variable message;
primitive zeroes and null JVM defaults are not exposed as initialized values.

This is partial module support. Shared dependency/cache/lockfile/override and
canonical stdlib/kernel search-path selection remain absent from
`compileLoaded`, which still calls `driver.NewLoader(nil)`. Module cycles,
all declaration graphs, and the full namespace/export contract are not
established by these tests.

## Declaration ownership and nominal identity

Imports are linked before collecting local field and function signatures.
Structs reserve their nominal identity before resolving their fields, so
forward references, recursive fields, and fields referring to declared unions
do not depend on struct source order. A class registry retains layouts by
their JVM identity; it does not infer representation from a container name.

Imported aliases and generic struct/union/function templates retain their
defining package. Explicit arguments resolve in the caller, while template
bodies, private aliases, and constraints resolve in the defining package.
Package JVM prefixes encode the complete package name as hexadecimal bytes,
avoiding collisions between dotted and underscore-separated source names.

Specialization may be demanded during typed lowering when the preliminary
declaration walk lacks sufficient facts. Integer specialization keys preserve
width and signedness, and floating keys preserve f32/f64. A shared registry
deduplicates demanded function instances across package contexts. This does
not establish full higher-kinded, recursive inference, generic interface,
overload, or flow-typing support.

## Correctness findings and primitive conversion

The previous tranche's missing-else value was wrong: spec 8.1.1 requires nil.
Branch joins also preserve distinct numeric types (spec 8.1.1/8.1.2 E1), rather
than applying arithmetic promotion. New tests exercise nullable conditional
results, truthiness, and typed matches that distinguish numeric widths.

The corpus exposed two compiler panics. Captured future handles now allocate
their capture cells before their initial store. Checked and saturating i64
operations use the existing primitive numeric helper, preserving surrounding
operand-stack values during interpolation and overflow handling. Wrapping
i64 arithmetic remains primitive JVM arithmetic. The affected corpus cases
now reject explicitly at the still-unsupported `future_flush` and i128
surfaces. Focused supported cases execute and have regression tests.

Float-to-i64 casts now check IEEE magnitude bits on the common path and
handle the exceptional boundary separately. Exactly -2^63 is valid; +2^63,
out-of-range values, infinities, and NaNs remain overflow errors. A JVM test
checks 12,372 conversions using explicit boundaries and deterministic random
bit patterns, covering f64, f32, and an existing operand-stack prefix. The
performance control replaces only this lowering with the preceding two
floating comparisons; the adjacent patch reproduces that control.

## Warmed performance evidence

Five independent alternating cohorts verify 1,800 warmup and 1,800 timed
checks across nine kernels, native Go, the previous compiler, the cast-only
control, and the current build. The float conversion change improves its
kernel in every paired cohort: 1.0498x overall, or about 4.7% less elapsed
time. It still takes 1.3998 times native Go time. Other changes below 1%
are treated as noise.

Five kernels still miss the <=1.02 gate: array 1.5779x, text_array 1.1608x,
wide_array 1.5559x, wide_text_array 1.2930x, and float_arithmetic 1.3998x.
The other four measured rows are within the target. This bounded dynamic-call
kernel set does not establish representative application or full-language
performance. Compilation, process launch, first definition, and warmup are
excluded from the steady timing and retained separately in the JSON.

## Verification and process lessons

The full short JVM suite passes in 15.531s. The main native Go comparison
group passes in 50.959s with its two previously documented unavailable error
oracles. Additional native comparisons for module primitive rebinding,
packages, nested Euclidean expressions, and scalar arrays pass in 3.570s.
Vet passes. Every JVM Go/Java source file remains below 1,000 lines.

An attempted additional Go compiler oracle exposed another reference compiler
bug. For `items := [1,2,3]` at module scope followed by `items[1] = 9` in main,
the Go-compiled program printed 2; the JVM printed the spec-required 9.
Module-array mutation remains an active JVM expected-output test. The passing
module Go comparison covers primitive rebinding, and makes no array-parity
claim. Do not change JVM semantics to match that compiler bug.

The repository wrapper still fails the inherited static-boundary census:
recorded frontier hash `96dcfc3a...`, current frontier hash `c5077f06...`.
Historical evidence and unrelated dirty semantic-runtime changes remain
untouched. No wrapper bypass or historical report rewrite was added.

Preserve immutable compiler builds before running a corpus or benchmark.
Inspect compile stderr for internal panics even when the harness correctly
classifies those cases as failures. Use package ownership for declarations,
and reject scalar/capture optimizations for static-field bindings. Compiler
correctness changes need fresh conformance evidence before performance claims.

Next share dependency/search-path resolution with the existing CLI, complete
the remaining declaration and contextual/flow type rules, primitive widths
and operations, dynamic value/nominal interchange, scheduler/kernel/stdlib,
IO/host/tooling behavior, and representative application benchmarks. The
9-kernel warmed suite is bounded evidence; it cannot establish full-language
performance or clear the <=1.02 native Go gate for untested applications.
