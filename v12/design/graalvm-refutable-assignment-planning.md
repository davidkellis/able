# GraalVM refutable assignment planning

Date: 2026-10-27
Status: retained implementation; full v12 and the universal native limit remain open

## Runtime mismatch and storage

Sections 5.2.7 and 5.3 permit refutable declarations and assignments. A known
nominal, arity, nested shape or type mismatch does not authorize rejecting the
program. The RHS still evaluates once, before the failed pattern produces its
falsy Error value. Existing destinations retain their values; new destinations
remain undefined until a subsequent successful write.

`pattern_assignment_plan.go` separates these facts from ordinary field
lowering. A proven mismatch takes the existing runtime mismatch branch after
RHS evaluation. Its lexical declarations still undergo duplicate-name and
new-name checks. Binding types come from the requested nominal layout or an
annotation, rather than the layout of a differently named subject. No field
load or commit executes on the impossible path.

Potentially failing patterns initialize newly introduced bindings as undefined
cells, using the existing checked-read machinery. The staged checks precede
all destination writes. Re-entering a declaration creates fresh cells, so an
escaped closure keeps its iteration's storage. Existing bindings keep their
cells, and proven irrefutable patterns retain ordinary direct locals. This
applies to Array length checks, nested patterns, literals and typed guards,
as well as statically impossible struct patterns.

An excess unannotated positional field has no inferable field type. Its name
remains pending until an annotation, an explicit literal type, a String/bool/char
literal or an ordinary scanned write supplies a type. Constraints use resolved lexical IDs
and do not evaluate source expressions or inspect deferred bodies. This
avoids inventing an integer or nominal carrier for an unknown type. An earlier
read/capture works when the independent constraint is available. A read with
no available type still receives an explicit unsupported diagnostic; general
bottom/uninitialized-value inference remains unfinished.

Primitive representation destructuring remains outside this change. A
same-type primitive representation cannot be misclassified as an impossible
nominal pattern. Generic layouts continue to use shared nominal evidence.
The final proof requires an exact supported struct/Array subject. Unsupported
union/interface/primitive subject projections remain compiler errors, and
literal checks remain runtime checks. A regression rejected compiler c1b2c535's
broader classification: unsupported String/union subjects are not evidence of
an impossible pattern. That candidate's timing window is retained separately.

## Verification and reference findings

The two original nominal/positional mismatch fixtures now pass. New shared
fixtures `05_03_refutable_assignment_storage` and
`05_03_refutable_assignment_undefined` pass JVM and both strict Go modes. They
exercise RHS effects, atomic updates, later writes, loop captures and a fatal
read of a newly undefined binding. JVM tests additionally exercise nested and
statically impossible guards, deferred types, captured undefined reads,
duplicate declarations and successful/failed/successful loop iterations.

The first shared trial exposed existing parity gaps and is retained under
`/var/tmp/able-graal-pattern-assign-reference-*`. Go lets an undefined-name
error escape `rescue`, while the JVM catches it. Go also ignores a struct
field's separate `TypeAnnotation` in the tested destructuring shape; an
explicit parenthesized TypedPattern correctly guards the same value. The
shared guard test uses that explicit AST form. These findings are not counted
as resolved; neither Go production source nor parser/AST/spec was changed.

The initial independently defaulted numeric constraint was unsound: a later
unsuffixed `4294967296` in an i64 return context became an i32 binding. Compiler
9e368bb6 and its full timing window are rejected. The corrected pass leaves
unsuffixed numeric literals in their ordinary context. The regression requires
both the wide integer and integer-to-f32 return contexts, matching ordinary
JVM bindings. Go instead defaults the unsuffixed literal to i32 and overflows
even with a write annotation; the shared fixture uses explicitly suffixed
literals and this context difference remains open. The initial f32 test used an unsuffixed floating
literal, whose default f64 correctly does not adopt f32; that failed test log
is retained separately from the corrected integer-context regression.

Canonical conformance is 311/378: 41 compile errors, 10 diagnostic-unverified,
11 setup-unverified and 5 output mismatches remain. All 376 preceding fixture
inputs and all 307 preceding passes are preserved; no compiler panic occurs.
The root wrapper verifies 378 seeded fixtures and still fails its existing
performance-evidence ledger check. It is not green. The 227-heading normative
review, general dynamic/nominal ABI and remaining runtime gaps are unfinished.

Compiler `/var/tmp/ablegraal-v12-pattern-assign-scoped` has SHA
`d7951dc8b093fc28084d91c004dd72ae4a42cea167c70fe51ff4550385810f92`.
Its frozen-source rebuild matches. JVM short passes in 98.052 s and vet passes.
The full strict Go packages pass in 120.449 s / 119.914 s; these checks are
reused after the final JVM proof narrowing because every interpreter and
fixture source hash is unchanged. Both rejected compilers and timing windows
remain separate evidence.

## Measurement

The final compiler passes 27/44 unchanged frontier workloads. Both unchanged
scalar variants miss, giving 27/46 overall and nineteen misses. String takes
0.827802x native Go, await 0.982125x and handoff 1.156827x. The mixed-scalar and
source-backed variants take 1.490351x and 1.436090x. No optimization gain is
claimed for this semantic change or for timing variation between windows.

All 100,000 excluded warmup and 95,000 timed primary checksums match. Counts,
native controls, programs and adapters are unchanged: ordinary rows use 200
warmups / 100 samples / five cohorts, with the retained longer await window.
Execution and GC remain timed. No checks, builds or broad source copies
overlap the accepted window. Raw native controls, parent/dynamic JARs, source
views, first-definition costs and every trial window are retained.

The dated source manifest is
`v12/docs/perf-baselines/2026-10-27-graal-refutable-assignment-source-manifest.json`.
It records the complete source/dependency inventory and separate accepted and
rejected artifact provenance. Full v12 and universal 1.02 remain unmet.

## Next work

Complete uninitialized-binding inference and primitive/union subject pattern
support; review undefined-error and field-annotation parity. Address the
remaining compile errors with general runtime/lowering changes, retain every
diagnostic/setup/output failure, and continue native-control measurements.
Keep indexed-assignment and dynamic-definition result decisions separate;
this work does not resolve those specification questions.

Array metadata is a concrete next step: `05_03_bytecode_assignment_patterns`,
`06_01_compiler_assignment_patterns` and `14_24_regex_scanner_compaction` still
reject field access. The canonical kernel declares `Array.length` and
`Array.capacity` as i32. Preserve that representation contract, metadata
mutation/aliasing and source methods through the language kernel boundary.
