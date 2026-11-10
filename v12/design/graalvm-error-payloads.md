# GraalVM Error payload identity

Status: implemented payload transport; full v12 and native-Go parity remain open.
This follows `graalvm-java-host-externs.md` and spec 11.3.2–11.3.3. The
canonical parser/AST, normative spec and external stdlib are unchanged.

## Behavior and representation

An Error-typed value's `.value` now exposes the original language error
object through the existing semantic field-value carrier. Rescue, assignment
and rethrow keep the same nominal object and live fields. Matching the payload
recovers its concrete type; mutating a nested field is visible through aliases
held before the raise. The carrier retains type identity, field projection,
truth and formatting rather than inventing a second representation of errors.

The generated Error interface has a default `$errorValue` method returning
semantic nil. Ordinary generated nominal Error implementations override it
with a projection of `this`. Message-only host errors inherit the nil default.
If a concrete Error struct declares a field named `value`, ordinary concrete
field access still reads that declared field; Error-typed access reads the
payload. FieldValue/nil equality tests its semantic kind in either operand
order. Safe access on `?Error` returns that same nil-capable carrier, avoiding
an extra successful Option containing nil for an absent or payload-less error.

Bounds and substring helpers already constructed language-owned IndexError
and RangeError classes. Importing the canonical declarations previously
produced different classes, so matching an operation's error against the
imported type failed. Those two explicit language/runtime constructor
boundaries now share their canonical nominal identity. The normalization
requires the exact `able.core.errors` provider, compatible fields, and a
positive proof of its message/cause bodies. A different provider body falls
back to ordinary nominal lowering. Unrelated user types with the same short
names remain unrelated. Named field declaration order does not change the ABI.
This is a language error-construction boundary, not a container fast path.

Canonical and bootstrap IndexError/RangeError class bytes are identical under
the selected provider. Their implementations cannot call an artifact-specific
Program class, because static and dynamically loaded code share them. Runtime
ABI registration checks the shared classes. A dynamic package that imports the
canonical errors can therefore match a bounds failure even when the parent
only loaded the bootstrap provider. Width/signedness metadata is preserved:
the selected canonical stdlib currently declares IndexError fields as i64,
while the spec describes u64. The error message formatter now honors each
field's signedness, including u64 values above the signed range. This does not
change the selected stdlib's public field types or resolve that API gap.

## Validation

Accepted compiler: `/var/tmp/ablegraal-v12-error-payload-unsigned-fixed`, SHA-256
`232494013255afa18cf8323cabec4385b3cb4a16cdd680597f16412f1e005ba9`.
Its direct rebuild matches byte for byte. Measured compiler `52c9fb3f` is
retained with its pre-correction source: the unsigned regression demonstrated
that its message printed u64 max as -1, despite preserving the payload bits.
The earlier candidate `600b1088` predates the safe-access correction and is
retained with an exact source-overlay rebuild. Its corpus fixture had ten
output lines; the final fixture adds three nullable receiver checks. Neither
report is substituted for the other.

The new shared fixture checks concrete declared fields, catch-all payload
matching, aliases, nested mutation, rethrow, standard arithmetic/bounds errors,
host nil and nullable access. Both complete strict Go interpreter packages
pass (121.124s tree-walker; 120.165s bytecode), and both ordinary checked CLI
modes produce the thirteen expected lines. No Go production source changed.
JVM short passes in 164.297s; focused payload/dynamic-ABI tests and vet pass.
The new unsigned message regression fails before the correction and passes
afterward. Each new individual regression test stays within the existing short
per-test runtime limits. Parser/AST structures did not change.

Final canonical conformance is 331/389: all 388 preceding inputs and 329
passes are preserved, the existing standard rescue/rethrow fixture now passes,
and the new fixture passes. There are no compiler panics. Thirty-two compile
failures, ten diagnostic checks, eleven setup checks and five output
mismatches remain. The root wrapper still fails its historical
`test_current_ledger_matches_checked_selection` check after validating 389
seeded fixtures and 390 fixture directories.

A fresh quiet window measures all 48 unchanged representative workloads: 29
meet the warmed 1.02x native Go limit and 19 miss it. All 104,000 excluded
warmup and 97,000 timed checksums match. Closed/open pattern rows take
0.817251x / 0.805339x Go. Every row is retained, including misses; no
optimization gain is attributed to the semantic changes or timing variation.
Launch, source compilation and initial dynamic compilation remain outside
the warmed score. The preceding host-boundary 28/48 result stays historical.

The window measured compiler `52c9fb3f`, before the unsigned-message fix.
All 298 static/runtime benchmark JARs regenerate with identical entry contents
under compiler `23249401`, including source-backed packages. The measured
sources and artifacts remain available separately. This audit is not a second
timing window or a claimed speedup.

The source snapshot, frozen-source rebuilds, raw checks, all timing reports
and artifacts are recorded by
`../docs/perf-baselines/2026-10-27-graal-error-payloads-source-manifest.json`.

Development logs retain the initial assembler null-type failure, nominal
identity mismatch, malformed fixture match arms, Go host-error signature and
fixture print-adapter mismatch, the invalid import-selector test syntax, and
the unsigned message failure. These corrected development failures are not
accepted conformance passes.

## Remaining work

Raw Channel/Mutex kernel integration motivated this prerequisite, but is not
implemented here. General erased values still need argument/result and
nominal/proof transport; adding `.value` does not establish all Any behavior.
Complete raw synchronization and canonical host IO/adapters using shared
semantic boundaries, preserving cancellation, payload identity and blocking.
Retain the existing extern exclusion from eager spawn proofs.

The remaining corpus failures, diagnostic/setup verification, scheduler
lifecycle, metadata widths and the 227-heading normative review remain open.
Indexed-write result policy is still pending: the references return the RHS
on success, while spec 14.1.1 specifies !void. This work makes no language
decision on that conflict. Full v12 support and universal warmed 1.02x native
Go performance are not established.
