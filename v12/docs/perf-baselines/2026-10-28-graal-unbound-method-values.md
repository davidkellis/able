# Unbound method values and speculative inference — 2026-10-28

Compatibility is 370/410 with the current frozen canonical library and 357/410 with
the older library. Of 409 preceding execution-fixture inputs, 408 are unchanged; one
wrapper is corrected with its original source and failing complete matrices
retained. Every unchanged preceding pass is preserved. No fresh full timing window
is accepted. No continuous idle admission on the shared host; no measurement
started. The last accepted preceding window remains 50/57, with seven misses.
Current 59-workload performance is unverified. Full v12 and universal warmed
execution within 1.02 times native Go remain unmet.

Compiler: /var/tmp/ablegraal-v12-unbound-method-selected2
SHA-256: 67629c442880a7d931764bdad2ab6e6d16d174cc9c11e9d4cc77af7fc6471a81
Reference: /var/tmp/able-graal-unbound-method-go-ref
SHA-256: 6dcd16ab2049b42333e8ae1807219a630f0f7395adf51bbc60fb8bf772dc9797
Parent source manifest: 2026-10-28-graal-empty-generic-values-source-manifest.json
Parent SHA-256: 24e7562ac0daf0bf2e86b1493e06258ed497082314c8ba64d08b6d121acede97

## Changes and contract

Single-target unbound inherent method values reuse polymorphic callable families
and the ordinary receiver matcher. A signature-only view separates owner and
method binders, substitutes Self and retains constraints, aliases and lexical
scope. The original method body and emission queue remain authoritative.
Call-site evidence includes the actual receiver and its forwarded dictionaries.
Concrete callable contexts also select monomorphic and overloaded method exports.

A shared JVM family is an ABI, not the source declaration's inference metadata.
Each static callable type retains its own explicit binder rules. Family-owned
adapters share code for equivalent concrete projections, with caller-selected
proof identities included in their cache keys. The success path uses typed JVM
calls; no reflective invocation, Go runtime value or per-operation interpreter
is introduced. Nominal handling is general, without named-type exceptions.

The lambda probe now restores source call type arguments as well as declaration
metadata. Ordinary contextual lambdas are inferred after concrete arguments and
the expected result. This fixes imported callback calls and preserves narrow
result/array contexts. Repeated field::_ discards do not create bindings; real
duplicate binding names remain rejected. Canonical AST, grammar, stdlib sources
and normative v12 text are unchanged. Rules: sections 4.1.5–4.1.6, 5.2.2, 7.1,
7.4.3, 7.5, 7.7, 9.3–9.5.

[Implementation and next work](../../design/graalvm-unbound-method-values.md).

## Validation and corrections

Final focused/JVM short, both full strict Go interpreter packages, checker and
vet pass. The new shared fixture and the existing canonical test-harness/reporters
fixture pass both checked Go CLIs and -Xverify:all JVM execution. All 1,093 official
Unicode cases pass all three modes. The root wrapper retains its historical
performance-ledger failure (expected current, observed invalidated).

Frozen before/after probes reproduce static binder interference, imported lambda
probe pollution and repeated field discards. Corrected sources agree across both
checked Go modes and the selected JVM. Broader JVM tests cover reassignment with
named generic functions, partial calls, result inference, shadowed binders,
qualified/renamed imports, private declaration helpers, missing evidence and
caller-private receiver/projection dictionaries in both first-use orders.

The first c3a203ca candidate fails five existing JVM tests. Its complete source,
binary, logs and diagnostic smoke are retained. Source-local binder metadata
exposed adapter class-name collisions; adapters now belong to their ABI family
and include proof identities. Restoring call syntax exposed eager lambda binding;
contextual lambdas now wait for result inference, also restoring required array
classes. The complete final JVM suite supersedes that failed candidate.

The legacy unit and shared interface-context tests wrapped value.empty() in a
non-generic function also named empty. Section 7.7 makes that wrapper win the unified pool, causing
recursion; speculative inferred type arguments had masked it. Rename both test wrappers to absent, preserving the expected output and
member-context check.
A separate regression verifies the specified non-generic UFCS precedence.
The shared fixture changes only the wrapper name; its oracle is unchanged.
The complete original-input matrices remain archived: 369/410 with the current
library and 356/410 with the older library, including the recursion mismatch.
A permanent JVM test now also executes the corrected shared source.

The UFCS probe is a reference difference, not checked parity: with an explicit
u8 literal, both checked Go modes and the preceding JVM print 0; the selected
JVM prints the specified 1. The original unsuffixed literal is rejected by the
Go checker as Array i32 versus Array u8. Keep both probes separately. An initial
callback CLI probe lacked a closing brace and is retained as a setup failure;
the exact checked source variant passes all three modes. Preserve the malformed
Go-test insertion, trace diagnostics and incomplete-prefix focused selection.

The final inventory has 48 of 227 headings without a mapped fixture and
49 without a passing fixture. A fixture mapping is not normative
review. Uncontextualized overload families, captured named generic values,
general dynamic/nominal ABI and erased evidence, remaining contextual/eval and
host/async lowering and the full heading review remain open.

## Performance and reproducibility

No fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The last accepted preceding window remains 50/57, with
seven misses. Current 59-workload performance is unverified.

All 127 preceding benchmark source/control hashes match. Add a 59th workload
using held/reassigned generic method values on ordinary nominal receivers,
including two receiver instantiations and runtime compilation. Its native Go
control uses generic receiver methods and ordinary optimizable branches; it
does not simulate JVM carriers. An independent closed-form checksum checks all
warmups and samples. Preceding 58 comparisons and budgets are retained.

The selected artifact's diagnostic smoke averages 0.612079 ms
versus 0.376310 ms native Go (1.62652746 times Go).
All 400 warmup and 10 timed checksums match. This is not an admitted timing
window or a speedup claim, and it misses 1.02. The superseded c3a smoke remains
separate. Initial compilation/install, excluded warmup and measured execution
are recorded separately in raw reports.

Acceptance admission requires 60 continuous idle seconds, bounded by 120 seconds,
then a whole-window process observer. Unavailable, incomplete or overlapping
windows are retained without promotion. Source freezing and reconstruction run
after admission/measurement. The adjacent manifest binds the selected compiler,
unchanged reference, rejected c3a candidate, new native Go control, inherited
trials, source/dependency layers and successful/failed evidence to their hashes.
