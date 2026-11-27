# Java host externs and opaque primitives

The JVM backend now selects `extern java` bodies and emits direct, typed JVM
calls to generated host adapters. This implements a host boundary for the JVM
backend; it does not complete the IO/FS/OS/process/terminal stdlib ports or full
v12 conformance. Existing Go-only declarations require a Java counterpart or an
Able fallback before they can execute on this backend.

## Contract and architecture

The authority is spec 4.2.1, 14.1.7 and 16. Grammar coverage for `java` passed
before adding the canonical Go `HostTargetJava` enum and parser mapping. Both Go
interpreters parse the same nodes and continue selecting their Go bodies.
Section 16 now records the Java target and its core mappings. No indexed-write
result policy was selected; that separate language decision remains pending.

`host_java_select.go` selects concrete Java signatures in the defining package,
resolves aliases, rejects duplicate bodies, and replaces matching Able
fallbacks. Parameter names and return types cannot distinguish overloads;
explicit fallback results must agree. Ordinary overload selection, visibility,
package exports and JVM naming remain shared with Able functions.

`host_java_types.go` generates conversions for the strict core set. Signed
integers use Java byte/short/int/long; u8 uses byte in two's complement (so
Array u8 is a bulk-copied byte[]), u16/u32 use wider positive carriers, and
u64/i128/u128 use BigInteger. Returned ranges, chars and
String Unicode sequences are checked. Option uses nullable boxed values; a
unit singleton preserves `void` versus `nil` in value contexts. Result captures
host exceptions, with Java void bodies for `!void`. Plain host failures raise
ordinary Able Errors. Array conversion recursively copies input and output,
including optional/nested arrays, so retained Java references cannot mutate
Able storage.

`host_java_compile.go` compiles adapters against the emitted class archive.
Both the Program forwarding method and its host body are static typed calls;
no reflective invocation, Go runtime call or bytecode interpreter runs on this
path. Prelude imports and package-level helper types are ordinary Java code.
Non-core nominal signatures and generic externs are rejected and require
explicit adapters, as section 16 requires. No stdlib/container name selects a
compiler shortcut.

`IoHandle` and `ProcHandle` are explicit primitive/kernel boundaries, not
nominal structs. Their typed JVM wrappers compare/hash the wrapped host object
by identity, format placeholders and clone the same wrapper. Re-wrapping one
host object preserves equality. Canonical Display/Clone/Eq/Hash dictionaries,
arrays, nominal fields and semantic field projections retain these types.
They acquire no Ord or Default implementation and cannot reveal host fields.
Runtime ABI metadata includes the opaque carriers for loader consistency.

Runtime-defined and source-backed dynamic packages reject extern bodies in
their own package while permitting ordinary static imports. `Dyn` supplies the
compiler's `-dynamic-source` mode rather than relying on a source-text scan.

## Correctness findings

The initial blocking probe deadlocked: the bounded-spawn proof saw the
extern's empty internal AST placeholder as a pure body and ran it inline.
Extern signatures now fail that proof. A latch-based host call suspends with
one virtual-thread scheduler carrier, and another Able task releases it.
`future` observer behavior remains on the shared runtime path.

The first full JVM corpus exposed another regression despite passing the
short suite: materializing every emitted class as a filesystem file failed
for existing long interface-view names. The rejected compiler and its corpus
report are retained. The final adapter compiler uses a JAR classpath, preserving
the existing JVM class-name ABI. A >255-character class-name test prevents
reintroducing this filesystem restriction.

The shared fixture also exposed missing Go reference semantics. Both modes
previously displayed `[host_handle]` and compared newly wrapped handles as
unequal even when their host object matched. Shared runtime identity/hash and
placeholder operations, primitive capability lookup, type information and
typechecker proofs now cover the two primitives. Go providers must supply a
non-nil reference object (pointer, map or channel); value payloads, slices and
closures must be boxed by their host provider. The fixture print adapter uses
the same opaque placeholder, so it does not hide production formatting gaps.

An early fixture helper named `hash` shadowed `value.hash(state)` through Go's
ordinary in-scope function lookup. The helper is named `digest`; this work does
not change the broader UFCS lookup policy. Raw failed test logs remain evidence
of development iterations, not accepted conformance results or reproducible
compiler artifacts.

The ordinary checked CLI found a second type-resolution path that still
resolved explicit `IoHandle`/`ProcHandle` type arguments as nominal structs.
This produced diagnostics saying "IoHandle, expected IoHandle" for imported
generic methods even though the fixture harness passed. The shared type
reference resolver now retains primitive identity. A regression fails with the
old resolver overlay and passes after the correction; the complete shared
fixture also runs through both ordinary checked CLI modes. Direct CLI print
uses the same opaque placeholder as Display. Preserve the initial rejected CLI
and intermediate print output, rather than presenting those runs as passes.

## Validation and retained evidence

Accepted compiler: `/var/tmp/ablegraal-v12-java-host-cli-fixed`, SHA-256
`3b37e1616ffc83c931dc54f67984a618f173d145a1aa87e18a76acb0614d6ee3`.
The direct rebuild matches byte for byte. The rejected directory-classpath
compiler is retained as `/var/tmp/ablegraal-v12-java-host-candidate`, SHA-256
`2f9371c009d8d96a34f814ad30014fbbfa22c0a045567c1962170d31c0856c51`,
with a matching reconstruction from its single production-source difference.

The full grammar corpus passes 41 cases. Forced parser relinking, focused host
tests, parser/AST/runtime/typechecker packages, vet and both full strict Go
interpreter packages pass. The raw logs retain each package duration; these are test durations, not
benchmark results. The root wrapper still fails its historical
`test_current_ledger_matches_checked_selection` check after validating 388
seeded fixtures and 389 directories.

Final canonical conformance is 329/388, with all 387 preceding source inputs
and 328 passes preserved and no compiler panic. Thirty-three compile failures,
ten diagnostic checks, eleven setup checks and five output mismatches remain.
The rejected compiler passes 297/388 and introduces long-filename failures;
its entire corpus report is retained, not substituted for the accepted result.

A fresh quiet window measures the unchanged 48-workload corpus: 28 pass and 20
exceed 1.02x native Go. Every 104,000 excluded warmup and 97,000 timed checksum
matches, and each report's compiler hash and checksums were independently
revalidated. Closed/open pattern rows take 0.799363x / 0.778798x Go. The host
boundary has no benchmark-specific rule; this window does not attribute an
optimization gain to the semantic change. The preceding 27/48 result remains
historical. No separate host-operation performance pilot is claimed. The measured compiler
is `/var/tmp/ablegraal-v12-java-host-final` (affd785c), before the final Go
reference type-argument correction. All 298 static/runtime JARs regenerate with
identical entry contents under accepted compiler 3b37e161, including source-backed
packages. This is an artifact-equivalence proof, not another timing window;
archive compression/order bytes can differ.

Raw logs, corpus reports, every benchmark row/artifact and source inputs are
recorded by
`../docs/perf-baselines/2026-10-27-graal-java-host-externs-source-manifest.json`.
The checkpoint retains the prior source/artifact chain and the new Go CLI
production closure. Development failures (including early test-source errors)
are diagnostic evidence, not matching compiled benchmark candidates.

## Next work

Canonical stdlib source remains in external `../able-stdlib`; its Go and
TypeScript host bodies have not been ported here. IO's nominal IOError,
filesystem records and process structures need explicit mirrored/serialized
adapters or core-only host operations wrapped in Able. Preserve their typed
errors, ownership and blocking semantics. Do not add compiler branches for
those nominal names or implicitly expose generated nominal representations.

General open values/calls/upcasts, nominal/proof transport, Error.value
provenance, scheduler lifecycle and the other canonical failures remain open.
Representative fixture passes do not discharge the 227-heading normative
review. Warmed native-Go parity remains a measured requirement; the previous
27/48 result and its twenty-one misses are historical evidence only.
