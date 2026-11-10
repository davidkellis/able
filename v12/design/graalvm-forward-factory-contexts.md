# GraalVM forward factory and kernel argument contexts

Date: 2026-10-27
Status: retained implementation; full v12 and universal native parity remain open

## Concrete local contexts

Sections 4.1.6 and 7.1.4 infer invariant rank-1 parameters from arguments and
expected result shapes, including assignment destinations. No local becomes
polymorphic: each inferred initializer must have one fully bound type.

When ordinary initializer inference stalls, inspect later assignments to
already-known bindings. A direct use supplies that destination type. A field
projection supplies invariant constraints on the initializer's nominal factory
arguments. Combine every usable constraint, reject conflicts or missing
parameters, and solve fields in their defining package. Alias qualifiers retain
their ordinary argument ordering/fixed-argument validation. A direct complete
destination can supply phantom parameters absent from projected fields.

This uses the existing nominal templates and representation machinery. No
List, Vector, queue or other container name receives special lowering. Deferred
function/lambda/generator/spawn bodies do not supply these forward contexts.
Already-resolved initializers keep their concrete type. Initializers, field
reads and writes retain their original execution order and effects.

## Match arms

Bound sibling values can constrain a still-unresolved empty array/factory arm.
Reserve all patterns first so their binders are available. Probe only bound
values and limited context-dependent expressions; do not speculatively scan
blocks with unbound locals. Preserve each successfully scanned arm's own type
before joining the overall result. Inference and emission reuse it.

That last step matters for `identity(1)` beside an f64 arm: inference must retain
the original i32 alternative instead of retrying its generic parameter under
the aggregate numeric union. Ordinary result joins and final coercions still
preserve every alternative required by section 8.1.2. Statement/value matches,
nil-eliminating facts and control transfers retain their existing scope.

Match guards are scanned/emitted through the condition helpers, clearing the
body/result context. Arguments without a known parameter type also clear the
outer call's result context. Native Array/Channel constructors supply their
declared capacity parameter context in both scanning and emission. Thus a
nested `identity(1)` supplies an i32 capacity, rather than inheriting an Array
or Channel result type.

## Kernel contexts

Native kernel Array push/set/write_slot entries now supply their element type
while scanning arguments. The write_slot emitter uses the same expected type
and ordinary coercion machinery as other typed writes, allowing generic empty
values, contextual primitive literals and nominal union alternatives. Index
and value effects still execute once in order; width, concrete-type and bounds
checks remain. The existing indexed-write result decision is unchanged.

This is the canonical kernel carrier boundary, selected by kindArray. Ordinary
nominal receivers continue through their resolved callable signatures. No
nominal type's spelling selects these rules.

A Channel constructor can use an available concrete result context during
inference, including a field of a generic nominal result. Tentative inference
does not publish that context into the constructor cache. Normal typed emission
records the selected constructor as before. Integer handle interchange and
heterogeneous raw channel payloads remain unfinished.

## Verification and reference findings

Focused tests cover reordered aliases, multiple projected parameters, phantom
parameters completed by direct destinations, conflicting/fixed/explicit types,
deferred and unrelated uses, generic kernel arguments, ordered effects,
unsigned bounds, sibling factories and exact numeric alternatives.

New shared fixture `07_19_forward_factory_contexts` checks 26 output lines.
Both Go modes pass it with strict fixture checking. It imports the stdlib Array
helpers for set. An isolated alias-qualified source produces all 26 expected
lines on JVM and fails in both Go modes with Undefined variable Swapped. The
CLI reference probe explicitly skips typechecking; the earlier strict fixture
trial also reached that runtime failure. Exact sources/commands remain retained.
JVM alias coverage remains in the focused tests; the shared fixture uses the
original type qualifier. No Go production, parser/AST, normative spec or
canonical stdlib source changed.

The original List/Vector and channel/mutex/concurrent-queue fixture sources
remain unchanged. Their expected runtime output now matches on the candidate.
The first List error exposed further missing contexts in Vector; none of those
intermediate changed errors is counted as a conformance pass.

Candidate 58d409a9 passes the initial suites/corpus but is rejected after review:
it accepts a guard whose generic parameter is inferred from the unrelated match
body and rejects a valid generic capacity expression. Isolated before/after
probes establish both failures. Keep its whole first timing window, source
inventory and byte-identical rejected rebuild as separate evidence.

Corrected compiler `/var/tmp/ablegraal-v12-factory-guards` has SHA
`2e30886cd2b7339ef15b2a7bcd53207c385b1642c46896333f742620b328cbe4`.
Its frozen-source rebuild matches. JVM short passes in 102.974s, vet passes,
and full strict Go interpreter packages pass in 104.971s / 104.648s. The focused
run including the native Go parity table passes in 97.117s; the final focused
short run passes in 0.668s. The root wrapper retains its performance-ledger
failure after 381 seeded fixtures. All changed Go files stay below 1,000 lines.

Canonical conformance is 320/381. All 380 preceding inputs and all 317 preceding
passes remain preserved, with no compiler panic. The two older library
failures and new shared fixture pass. Remaining: 35 compile errors, ten
diagnostic-unverified, eleven setup-unverified and five output mismatches.
The 227-heading normative review remains unfinished. Full v12, runtime/ABI
completion and universal 1.02 native parity remain open.

## Measurement and provenance

The corrected 44-row frontier passes 26, with eighteen misses and no failed
benchmarks. Both scalar variants also miss: 26/46 overall, twenty misses.
String takes 0.837815x native Go; handoff takes 1.208621x. Await's primary
1.029931x miss stays counted. Mixed scalars and source-backed variants take
1.482093x and 1.423528x. No speedup is attributed to this semantic change or
ordinary variation between measurement windows.

Every 100,000 excluded warmup and 95,000 timed checksum matches. Programs,
native controls, adapters and oracles remain unchanged. Ordinary rows use
200 warmups / 100 timed samples / five alternating cohorts; await retains
1000 / 5000. Execution and GC remain timed. No verification tests, builds or
broad copies overlap primary timing. Raw controls, source views, parent/dynamic
JARs and first-definition costs remain retained.

Rejected scope candidate 58d409a9 passes 27/46 in its separate whole window.
That result does not replace the corrected compiler's primary 26/46 result.
Its frozen source and matching rebuild remain available, alongside before/after
scope probes. Earlier changed List/Vector error messages and source/API trial
failures remain diagnostics, not accepted checkpoints or speed comparisons.

The complete source/dependency inventory and accepted, preceding and rejected
rebuilds are in
`../docs/perf-baselines/2026-10-27-graal-forward-factory-contexts-source-manifest.json`.

Next: complete remaining optional/union/pattern contexts, general operator
registration, host/extern and dynamic ABI, raw sync handles and metadata writes.
Preserve the Go alias finding and every performance miss. Finish diagnostics/
setup verification, the remaining compile failures and normative review before
claiming full v12.
