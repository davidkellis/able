# GraalVM kernel Array metadata fields

Date: 2026-10-27
Status: retained implementation; full v12 and universal native parity remain open

## Representation boundary

The canonical kernel declares `Array.length` and `Array.capacity` as i32.
Sections 6.8, 6.10's compiled ABI contract and 6.12.2 require observable Array
length/capacity and ordinary identity/aliasing. The JVM already owns a typed
kernel Array representation, but field access rejected that representation.

`kernel_array_fields.go` projects these two fields from the existing logical
size and backing-array capacity, returning i32 through the existing primitive
carrier. Reads evaluate their receiver once. Mutation through existing
push/pop/clear/reserve operations remains visible through aliases. Field reads
take priority over a same-named UFCS function; explicit method calls retain
their normal dispatch. No new runtime map, callback or allocation is required.

This is an existing language/kernel representation boundary, selected by the
canonical declaration's `kindArray`, not a nominal type's spelling. An ordinary
user struct named Array keeps the shared nominal field lowering. It receives
neither this representation nor these projection rules.

Metadata writes, raw integer storage handles and representation destructuring
remain unfinished. This change does not choose defaults for uninitialized raw
slots or change indexed-assignment success results.

## Shared field lowering

Move member loading into `lower_member.go` and use one field-type query from
inference and emission. Optional Array metadata fields now follow the same
safe-navigation and optional-result flattening as struct/String fields.

The shared safe-member emitter also preserves its incoming JVM operand stack
at both branch joins. Previously it replaced the prefix with an empty stack
or a lone outcome. Calls such as `combine(7, values?.length)` must retain their
already evaluated arguments in both the nil and present cases. Tests cover
those cases and nested optional struct/Array fields.

## Verification and reference findings

The two existing assignment fixtures that read Array.length now pass. New
fixture `06_12_33_array_metadata_fields` passes JVM and both strict Go modes
with an explicit canonical kernel import. It checks i32 argument compatibility,
reference aliases, method/field priority, receiver effects, packed/reference
backing capacity, nested optional values and operand-stack prefixes.

Stronger JVM tests retain ordinary nominal fields on a user struct named Array.
Reference trials of that declaration produced 0/0 in the tree-walker and a
missing-field failure in bytecode. A renamed kernel constructor import passed
JVM/tree-walker but failed bytecode. Those exact sources and results are retained
under `/var/tmp/able-graal-array-fields-reference-*`; they are unresolved
reference findings, not claimed fixes. Unimported constructor trials also remain
recorded; the shared fixture uses the explicit kernel API.

Canonical conformance is 314/379: 39 compile errors, 10 diagnostic-unverified,
11 setup-unverified and 5 output mismatches remain. All 378 preceding fixture
inputs and all 311 preceding passes are preserved. No compiler panic occurs.
Regex scanner compaction still rejects an ordinary field read on an optional
Span; Array metadata does not resolve that separate context.

JVM short/vet and both full strict Go interpreter packages pass. The root
wrapper validates 379 seeded fixtures and retains its performance-ledger
failure. No Go interpreter production, parser/AST, normative spec or canonical
stdlib source changed. Every changed code file remains below 1,000 lines.

Compiler `/var/tmp/ablegraal-v12-array-fields` has SHA
`a8e58f6c32f6a773103507b5666ba004e915b1ad1fdec3da07718ae83e968fd2`;
its frozen-source rebuild matches. JVM short passes in 97.909 s and vet passes.
Both full strict Go packages pass in 99.926 s / 98.724 s.

## Measurement and provenance

The unchanged 44-row frontier passes 27, with seventeen misses. The two
unchanged scalar variants also miss: 27/46 overall, nineteen misses. String
takes 0.804201x native Go, await 0.986634x and handoff 1.226730x. The mixed-scalar
and source-backed variants take 1.498464x and 1.410530x. No speedup is attributed
to this semantic change or to variation between measurement windows.

All 100,000 excluded warmup and 95,000 timed checksums match. Source programs,
native controls, adapters, counts and cohorts are unchanged. Ordinary rows use
200 warmups / 100 samples / five alternating cohorts; await retains its longer
window. Execution and GC remain timed. No checks, builds or broad source copies
overlap primary timing. Raw controls, parent/dynamic JARs, source views and
first-definition costs remain retained.

The complete source/dependency inventory and accepted/previous rebuilds are in
`v12/docs/perf-baselines/2026-10-27-graal-array-metadata-source-manifest.json`.
The prior assignment checkpoint and its rejected experiments remain immutable.

## Next work

Finish kernel metadata writes and handle interchange with explicit storage and
uninitialized-slot semantics. Complete general optional/union field contexts,
the remaining dynamic/host ABI and compile failures, and the 227-heading spec
review. Keep the reference findings and every performance miss visible.
Full v12 and universal 1.02 remain unmet.
