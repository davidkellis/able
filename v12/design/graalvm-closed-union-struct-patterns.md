# Closed-union struct patterns on GraalVM

Date: 2026-10-27
Status: retained implementation; full v12 and universal native parity remain open

Sections 5.2.3 and 5.2.4 permit unnamed destructuring. A closed union with
several compatible nominal shapes must not select the first layout or require
a nominal name solely because several alternatives contain the requested
fields. The compiler now plans the matching alternatives independently. It
uses the shared nominal field machinery, including concrete generic arguments
and captured implementation evidence. No nominal spelling selects a fast path.

Each field binding receives the ordinary flow join of the matching field
types. At execution, tag tests select the concrete alternative; nested patterns
test its original field type before a successful identifier binding is coerced
to its planned join. This order preserves narrow integer guards instead of
widening away the runtime alternative. Annotations and nested whole-field
bindings use the same typed-pattern machinery. Guard failure proceeds to the
next clause; nested mismatch never retries another nominal alternative for the
same union tag. Pattern cells are renewed before each match, retaining the
existing closure-capture ownership rules. Operand-stack prefixes survive joins.

Named fields ignore unmentioned fields. Positional alternatives require the
exact arity and use field positions, including the unnamed all-identifier form
that the parser represents with named entries. Missing shapes and primitive/nil
alternatives fall through. Generic instances retain separate nominal identity.
The existing conservative residual coverage remains; no open interface is
declared exhausted by enumerating known implementations.

This tranche covers match patterns over closed alternatives. Assignment
destructuring continues through its existing atomic planner. Open interface
shapes, existential Error fields/value payloads, general dynamic nominal ABI,
and shape-independent runtime values remain unfinished. A union containing an
open interface does not enter this closed-world planner. Those cases still
fail explicitly rather than silently omitting future implementations.

## Verification

New shared fixture `05_16_unnamed_union_struct_patterns` checks ten output
lines on both strict Go interpreter modes and JVM: distinct named shapes,
missing fields/nil, false guards, generic instances and positional fields.
Focused JVM tests also cover nested arrays, type annotations, exact width
guards, incoming stack values, captures of nested/whole bindings, duplicate
fields and explicit rejection of unsupported open-interface shapes.

The JVM short suite passes in 116.016s, with the six native parity groups
skipped as usual; vet passes. Both full strict Go interpreter packages pass
in 115.293s / 114.250s. Their focused shared-fixture runs pass in 0.074s /
0.073s. Canonical conformance is 321/382. Every preceding 381 fixture input
and all 320 preceding passes are preserved, with no compiler panic. Remaining:
35 compile errors, ten diagnostic-unverified, eleven setup-unverified and five
output mismatches. The root wrapper retains its historical performance-ledger
failure after validating 382 seeded fixtures. No normative spec, parser/AST,
Go production, kernel or canonical stdlib source changed. All changed Go
source files remain below 1,000 lines.

The entry investigation confirmed the current normative contract is zero
arguments and void (§15); no argument/result ABI change was made. An older
pipe fixture uses parameterless-main `#inc`, conflicting with §7.6.1's lexical
first-parameter rule. It remains a failure, not a reason to weaken that rule.
The indexed-write result policy remains unresolved; no policy was changed.

## Performance evidence

Compiler `/var/tmp/ablegraal-v12-union-shapes` has SHA
`7cc6e514340e4fc35b814b0e4cb94ceb76ccd8a622ebc937a2f8dd1dc4b840b2`.
All 94 preceding static/dynamic JARs have identical entry contents across the
46 previously measured programs, including the source-backed package artifact.
The first comparison supplied the wrong dynamic source anchor and found only
source-context metadata differences; its script/log/output remain retained.
The corrected comparison reproduces `-context-entry` and the source-package
compile command, then checks every entry and records both whole-JAR hashes.
Whole-archive hashes differ because archive entry order is not deterministic;
no class or metadata entry differs in the corrected comparison. The previous
26/46 measurement remains historical; no fresh aggregate score is claimed.

The new independent dynamic structural-pattern pilot uses the existing
DynamicBench harness and ordinary native Go nominal pointer/type-switch code.
Both select a nominal value by input parity, project its field and branch on
divisibility by seven. An independent integer oracle checks 750003071428 for
one million iterations. All 2,000 excluded warmup and 1,000 timed checksums
match across five alternating CPU-0 cohorts, using 200 warmups / 100 samples
per implementation per cohort and the existing JVM flags. Launch, compilation
and initial dynamic definition are outside samples; GC and execution remain
timed. No tests, builds or broad copies overlap primary timing.

Native Go averages 1,432,588.76 ns; JVM averages 2,647,294.01 ns, a ratio of
1.8479092422866696. This is a retained performance miss. Every JVM cohort
misses 1.02. Virtual-thread allocation counters remain unavailable; do not
claim allocation elimination from those records. The accumulated evidence
covers 47 programs with 21 misses, combining the historical unchanged 46 and
this new pilot. It is not one fresh 47-program timing window. No optimization
gain is attributed to this semantic change.

Source/evidence inventory and matching compiler rebuild:
`../docs/perf-baselines/2026-10-27-graal-closed-union-struct-patterns-source-manifest.json`.

Next: profile checked arithmetic, inlining and repeated shape tests on the
new miss; build an open structural/payload ABI with real semantic type metadata;
finish raw synchronization handles, host IO/extern support, dynamic values,
remaining compile failures and the normative inventory. Full v12 and the
universal 1.02 native limit remain unmet.
