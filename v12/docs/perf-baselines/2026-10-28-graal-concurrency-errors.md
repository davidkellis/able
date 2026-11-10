# Canonical synchronization errors and protected frames — 2026-10-28

Compatibility is 366/407 with the current frozen canonical library and 353/407 with
the older library, preserving all 406 preceding inputs and every preceding pass. No
fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The latest accepted preceding window remains 50/57,
with seven misses. Current performance is unverified. Full v12 and universal warmed
execution within 1.02 times native Go remain unmet.

Compiler: /var/tmp/ablegraal-v12-concurrency-errors-wrapped
SHA-256: 54f08269574bcb9a2c01285a444b16e53f6148e4ec62bacdf400b4406c21897a
Reference: /var/tmp/able-graal-concurrency-errors-go-ref
SHA-256: 6dcd16ab2049b42333e8ae1807219a630f0f7395adf51bbc60fb8bf772dc9797

## Changes

Kernel failures select providers by declaration-owned able.concurrency identity.
Ordinary constructors, field shapes and message/cause bodies are preserved.
Known constant-message/nil-cause, empty canonical payloads share checked runtime
class identities; other source bodies retain ordinary nominal translation.
Same-named user errors remain unrelated and import aliases preserve identity.
Factory cache identities include provider classes.

Runtime diagnostic wrappers preserve operation-specific messages while exposing
the original source payload through Error.value. Concrete rescue, ordinary
match and outcome patterns recover that payload. Whole-Error and Error-containing
union patterns retain the wrapper. Rethrow preserves the original raised value.
The successful kernel path remains a direct typed JVM call. These are language
error-construction boundaries, with no named-container fast path.

Await introduced emitter temporaries after protected-range entry. Rescue/ensure
handler and join frames previously claimed those locals existed even on edges
before their stores. Scoped frame trimming fixes verification while preserving
named/scanned locals, live values, cleanup and early returns. No global assembler
frame policy or blanket runtime initialization is introduced.

[Design and remaining scope](../../design/graalvm-canonical-sync-errors.md).

## Correctness evidence

Final JVM short suite, both full strict Go interpreter packages, checker and vet
pass. All 1,093 official Unicode 16 cases pass both Go modes and the final JVM.
The new 22-line shared fixture passes both checked Go CLIs and verified JVM
execution. Additional checked explicit-union probes agree across all three modes.
Frozen-parent before/after probes reproduce the rescue/ensure verifier failures
and show both corrected programs pass with unchanged source.

Focused tests cover aliases, unrelated user names, custom fields/message/cause,
class-byte independence, rethrow, Error-containing unions, outcome patterns,
dynamic imports before/after canonical providers, success/failure, live long
prefixes, nested rescue, cleanup and early return. Individual new tests stay
below one minute. The Go production sources and canonical stdlib are unchanged.

The first direct-payload implementation changed the old raw-channel fixture's
operation messages. Both failed full-suite logs are retained; the accepted wrapper
preserves the original oracle. Other development records preserve wrong-package
setup, unsupported chained propagation, rethrow/block setup, a malformed Go test
insertion and /var/tmp being used incorrectly as a reference package root.

The frozen Go checker rejects the original shorthand Result rescue probe; it is
not a checked parity pass. Its explicit-union variant passes all checked modes,
and the JVM retains the shorthand-result regression. General dynamic nominal ABI
and custom provider payload shapes beyond the supported constructor contract
remain open. Some legacy fixtures are intentionally invalid or scheduler-specific;
compatibility counts are not complete normative review.

The repository wrapper still fails its historical performance-ledger assertion
(expected current, observed invalidated). This is not a successful repository-wide
gate. Preserve all compile/output/diagnostic/setup gaps and the 227-heading review.

## Performance evidence

No fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The latest accepted preceding window remains 50/57,
with seven misses. Current performance is unverified.

The same 57 workloads, source/native controls, adapters, frozen libraries, JVM
flags, versions, CPU affinity and sampling budgets are retained. Admission requires
60 continuous idle seconds and waits at most 120 seconds after semantic gates.
A process-tree observer records unrelated Go build/test or javac/rustc activity
and rejects an overlapping timing window. No performance pass is promoted from
an unavailable, incomplete or contaminated window. Source capture and rebuilds
occur after this admission/measurement stage.

The adjacent source manifest binds final compiler/reference reconstruction,
source/dependency layers and successful/failed evidence to their hashes. The
preceding dependent-method checkpoint and all arithmetic trials remain intact.
No speedup is attributed to these correctness changes.
