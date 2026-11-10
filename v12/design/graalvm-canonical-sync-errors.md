# Canonical synchronization errors and protected-expression frames

Status: final focused/JVM short, both strict Go packages, checker/vet, Unicode,
compatibility and source reconstruction checks recorded. Full v12 and universal
warmed 1.02 remain unmet.

The preceding frozen checkpoint is `graalvm-dependent-generic-methods.md`.
Preserve its compiler/reference/source inventory and all failed timing evidence.
The last accepted complete timing window remains the compact-division compiler's
50/57 result. Do not promote a current compiler without a fresh accepted window.

## Kernel error construction

The Channel and Mutex files belong to the single `able.concurrency` package;
file names do not introduce `.channel` or `.mutex` package identities. Canonical
provider selection uses the declaration's full module identity and error name.
A local or imported user type with the same short name never becomes a kernel
provider. Import aliases do not alter the defining identity.

The constructor boundary selects ordinary declaration layouts after the package
graph has loaded. Empty payloads and the existing message/details String shapes
use ordinary nominal constructors. Custom provider message/cause bodies remain
source methods. Unsupported payload shapes produce a diagnostic, rather than a
fabricated object with silently missing fields. Kernel error factory identities
include the selected providers, just as numeric factories retain their evidence.

The six standard constant-message/nil-cause, empty-payload providers have
compiler-owned canonical class identities. Their source bodies and field shape
are positively checked before normalization. Their class bytes are independent
of an artifact-local Program and identical across importing contexts. Custom
bodies or fields retain normal nominal translation and loader-local identity.
These are explicit language/kernel error-construction boundaries, not shortcuts
for named nominal containers. General dynamic nominal ABI remains incomplete.

A first implementation returned the canonical payload directly as Error. Full
validation caught a regression in the old raw-kernel fixture: operation-specific
messages such as `close of nil channel` became the source payload's `nil channel`.
That implementation and both failed full-suite logs remain retained.

The accepted representation separates the runtime diagnostic from the payload.
KernelError implements Error, keeps the original operation message and delegates
cause/value to the original source payload. It is compiler-owned transport in
the checked runtime ABI. The successful kernel path still uses direct typed JVM
calls; construction/boxing is confined to the failure path.

Concrete Error patterns unwrap this transport in the shared pattern emitter,
including rescue, ordinary matches and result alternatives. Whole-Error,
catch-all binding and Error-containing union patterns retain the diagnostic
wrapper. Explicit `.value` returns the original payload. Rethrow keeps the
original raised wrapper and operation message. Payload methods/fields retain
normal semantics. The same machinery serves static and runtime-loaded code.

## Protected-expression locals

A valid await inside rescue or ensure previously failed JVM verification. Arm
construction introduces emitter temporaries after entry to the protected range.
A handler can be reached before those stores, so its frame cannot claim the
late locals are initialized. Both regressions reproduce on the frozen preceding
compiler, with the same source accepted by the checked Go runtimes.

Rescue/ensure now retain the entry local count at handler, cleanup continuation
and result joins. Named/scanned locals are already initialized at function entry;
late emitter temporaries are discarded from these frames and must be written
before a subsequent read. This does not restore the rejected global exception-
frame change, move source evaluation or add blanket runtime initialization.
Tests cover success, failure, live long prefixes, nested rescue, cleanup and
early return. The exact before/after verifier results are retained.

## Cross-runtime checks and development evidence

The new shared `12_20_canonical_sync_errors` fixture checks raw calls, typed
methods, await failures, payload identity, source messages/causes and explicit
construction in 22 output lines. Both checked Go modes and the JVM agree. The
old raw-kernel fixture retains its operation-specific messages. JVM probes also
cover import aliases, unrelated name collisions, custom fields/bodies/causes,
canonical class-byte identity, rethrow, Error-containing unions, outcome matches
and dynamic loaders with and without an earlier canonical import.

The frozen Go checker rejects an additional shorthand-result probe because it
infers the rescue body as i64 | Error and does not accept Result i64. Its explicit
union variant passes both checked Go modes and the JVM. Keep the rejected
original probe separate; do not call it a checked parity pass. The JVM retains
its positive shorthand-result test. This is a remaining reference-checker gap.

Initial probes used a nonexistent subpackage, a chained propagation expression
unsupported in that context, and a bare rethrow where a statement block was
needed. A Go test insertion also landed inside a raw Able source string; the
file was rewritten with complete function boundaries. All failed logs remain.
Append new tests after the entire Go function, not a brace in embedded source.
Standalone reference probes need their own package directory; using /var/tmp
as the package root made the loader traverse unrelated protected directories.

Final results, compiler identities, source reconstruction and timing status are
recorded in `../docs/perf-baselines/2026-10-28-graal-concurrency-errors.md`.
