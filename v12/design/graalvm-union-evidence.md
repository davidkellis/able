# Generic union evidence and persistent collection execution

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## What now executes

The unchanged PersistentMap/PersistentSet fixture now passes with the selected,
frozen canonical and corrected canonical stdlib inputs. It checks hash collisions,
builders, independent persistent updates/removes, membership, union and intersection.
No container-specific lowering branch or stdlib/kernel change supplies this result.
PersistentMap application performance against equivalent native Go remains unmeasured.

The prior missing-Hash failure came from reconstructing a nominal container from a
generic union field whose type arguments had lost their captured implementations.
After that fix, successive exact failures exposed erased implementation Self,
missing empty-array contexts and inference from a concrete union alternative.

## Shared nominal and kernel changes

Generic union values retain semantic arguments and alternatives. Canonical union
layouts retain declaration identity, evidence-erased substitutions and physical
tag/carrier shapes. Cached applications project fresh alternatives from the active
arguments in declaration scope; cached layout existence never authorizes a fresh
caller's bounds. The existing declaration/caller constraint helper checks union
bounds before cache reuse, including dependent obligations once arguments exist.

Generic union/member inference uses declaration-local parameter maps. A concrete
alternative can constrain generic arguments. A fixed alternative such as Empty
contributes no missing type arguments; later operands or a declared result must
supply them. Completed signature/type checks still reject incompatible or
unconstrained calls. Canonical declaration pointers prevent same-spelled imported
union templates from being confused.

Patterns, payload access/conversion, residual alternatives, composition and callable
paths use the current value's alternative metadata. Inline/inferred unions retain
per-value alternatives too. Storage caches do not retain the first caller's private
selection. Nested evidence keys, erasure, merges and flow joins include alternatives.
These are compiler metadata changes; JVM runtime union storage remains unchanged.

Implementation methods now retain the selected implementation target's semantic
receiver arguments when its carrier matches Self. This fixes the tested constrained
generic receiver, including PersistentMap's Iterable.each/for_each path.

Known nominal/union result alternatives supply field contexts before local
initializers resolve. Separately, otherwise untyped empty Array literals/new/
with_capacity initializers can infer their element from later push operands in
the same lexical block. This is the language/kernel Array boundary, not a named
stdlib-container exception. The inference uses ordinary element joins, leaves
allocation/write evaluation order intact, skips deferred bodies and shadowed
blocks/patterns conservatively, and retries only an unresolved initializer.
Normal argument and mutation checks remain. Broader backward/alias inference is open.

## Regression evidence

A new shared exec fixture covers union fields, constrained implementation Self and
concrete-alternative argument inference. It passes strict checking/evaluation in
both Go modes and executes through the native Go compiler with fallbacks disabled.
The full Go interpreter suites pass (tree 110.082s, bytecode 109.531s); focused strict
checks were repeated after the fixture helper was renamed. The full JVM short suite,
focused private/negative/runtime-order tests and vet pass.

During fixture development, a free helper called rebuild collided with an interface
method of the same name. The helper is now repack so each tested call has a unique
candidate. Initial source/matrices and diagnostics remain retained; final matrices
use the final fixture. No method-resolution tie rule changes in this phase.

Three-run corpora: **247/361 selected; 283/361 frozen/corrected canonical**.
All 360 earlier fixture inputs and passing statuses remain. The newly passing
pre-existing case is the persistent map/set fixture; the new union fixture also
passes. All 227 numbered spec headings still need normative review. The root wrapper
validates 361 seeded entries, then retains its existing evidence-ledger failure.

The binary is reproducible using both local and default Go caches. Eleven selected
programs compile five times with identical complete class images. The normative
spec, parser/AST/generated frontend assets, both kernel copies, selected stdlib and
external/frozen canonical inputs remain unchanged.

## Performance evidence and limits

Every emitted class matches the preceding field-evidence compiler on all 39 existing
static benchmarks and all 39 dynamically installed benchmark programs. Inputs,
native controls and runtime classes remain frozen. No new timing was taken for
identical executable images; this phase claims no runtime optimization.
Source paths contribute to generated implementation identities, so twelve rows
change names when moved to a different comparison workspace even with the same
compiler. An additional check compiles at the exact archived source paths and
compares every class to the preceding report, without changing any old input
or artifact. Both the new-workspace compiler comparison and this archived-path
comparison retain all 39 static/dynamic rows.

The last measured warmed score remains **17/39 at <=1.02x native Go; 22 miss**, from
`2026-10-26-graal-field-evidence`. Its 40,000 excluded-warmup and 8,000 timed checksums,
all raw samples/misses, allocation-counter limitations and diagnostic traces remain
unchanged historical measurement evidence, not a new measurement of this compiler.
The new persistent-collection program gains no unmeasured performance pass.

The largest recorded String source miss crosses Array u8's long storage, UTF-8 byte
copy/decoding and the reverse byte snapshot. Profile those primitive conversions
and allocations before selecting a representation/escape improvement. Preserve
immutable String snapshots and validation; do not remove semantics to improve ratios.

## Open work and next step

The successful two-private-package generic union test returns 7,107 repeatedly.
A stronger test adding a constrained generic interface implementation still rejects
the second package with conflicting captured implementations. Its exact source,
compiler identity and diagnostic are retained in private-impl-probe.json.
Implementation eligibility/materialization still caches by physical receiver;
complete specialization by captured proof identity and dictionary selection without
exposing either package's private implementation to fresh consumers.

Runtime selection of heterogeneous private proofs, broader interface/union/default
contexts, generic inference, iterator-only map spreads, PersistentQueue/List,
host/IO/extern, scheduler/error/dynamic value/type ABI and handle lifetime remain
open. Earlier Go private Score/private-key map gaps and the pending indexed-assignment
result decision remain. Full v12 and the universal performance target remain unmet.

Compiler: `/var/tmp/ablegraal-v12-union-evidence-final`.
SHA-256: `13342402396b82697683e1064a4b543c3fdd4aec4f687dfb535252f1cb86beb4`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-26-graal-union-evidence-`.
Source snapshot: `/var/tmp/able-graal-union-evidence-final-source`.

Process lessons: project proof metadata through every nominal layer, including
unions and implementation Self; infer fixed union alternatives without inventing
type arguments; preflight the final shared fixture before full matrices. Keep
unresolved private-implementation cases as explicit failures and distinguish
bytecode identity from a fresh speed measurement.
