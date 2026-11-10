# Dynamic ParseError values

Dynamic eval and definition APIs now preserve parser diagnostics across the
compiler subprocess. Previously the JVM received only a human diagnostic and
returned a message-only Error. `case error: ParseError` could not inspect it.
The original compiler and failing control remain in
`/var/tmp/able-graal-parse-errors-wzpc3znq`.

The shared Go parser attaches UTF-8 byte offsets and end-of-input metadata to
its existing ParseError. Line/column diagnostics and syntax acceptance remain
unchanged. Encoding failures also carry byte spans. Missing tokens at EOF and
unfinished constructs mark incomplete input. A mismatched closing delimiter or
an invalid trailing backslash cannot be repaired by more input and does not
acquire the incomplete flag merely because an ERROR node reaches EOF. This
check walks parser tokens rather than introducing another source lexer.

The compiler's optional `-dynamic-diagnostic` output writes a versioned record
containing the original parser message, start/end offsets, and incomplete flag.
It uses base64 for the message, keeping embedded punctuation/newlines separate
from the record structure. Human diagnostics remain available on stderr.
Only parser failures produce this record; unresolved names and lowering errors
retain their ordinary Error category.

The JVM validates the record before returning a diagnostic carrier. Generated
code then constructs ordinary native ParseError and Span objects. The boundary
does not reconstruct source spans from diagnostic text or from the normalized
unit containing retained declarations. Definition compilation no longer adds a
synthetic main before parsing the caller's source; the declaration compiler
already supplies that entry after parsing succeeds.

ParseError and its Span use the existing mechanism for language-defined runtime
errors. Canonical `able.core.errors` declarations receive the shared classes
only with the required fields and Error implementation. Field ordering is
normalized without changing named-field semantics. Their generated class bytes
match the bootstrap forms. User types named ParseError or Span retain ordinary
nominal identity. Span participates in runtime ABI checks so independent dynamic
loaders keep the same nested payload type. These are diagnostic boundaries
defined by §11.3.2, not optimizations for arbitrary named nominal types.

The API returns its diagnostic normally, preserving operands already on the
JVM stack. Its error construction uses an emitter-owned temporary outside the
preallocated arithmetic area and does not overwrite a caller's scratch
reference. Joins drop the conditional temporary. Focused controls cover the
long-padding and stack-map failures found during implementation; all rejected
runs remain alongside the final results.

Tests cover direct typed matches, Error.value, message/cause methods, numeric
span types, Unicode and CRLF offsets, incomplete input, malformed closing
delimiters, BOM rejection, propagation, existing operands, package-state
recovery, redefinition, local name collisions, and independent dynamic loaders.
For example, `fn broken(` reports bytes `[0,10)` and incomplete input;
`π := 1\n]\n7_i64` reports bytes `[8,9)` and complete-but-invalid input.

The richer Java definition helper returns an Object. Its existing host test
oracle now checks that the representation-sharing failure is a String before
checking its original message. An initial oracle compile failure and the
successful corrected replay are retained; the assertion was not removed.

Full v12 conformance and universal warmed execution within 1.02x native Go
remain open. Relative dynamic package routing, generic exports, remaining open
value/callable contexts, and the rest of PLAN.md still need implementation.
The Go interpreters retain separate raw-tree dynamic diagnostic logic; their
full suites and explicit comparison probes are reported separately from JVM
spec controls. Passing existing interpreter suites does not establish that
every dynamic error form agrees across runtimes.

Reference controls require separate source directories. Earlier attempts put
standalone programs together, causing package assembly to combine their main
functions. Their ambiguity diagnostics cannot establish a runtime bug. The
isolated parse controls match 4/10 outputs in each Go mode with either executor.
The sixteen preceding eval controls match 6/16 with the default serial executor
and 8/16 with goroutines. Pending-Future progress matches with goroutines.
Remaining differences include error identity, incomplete-input/BOM spans,
empty/declaration-only eval, output conventions and return-contract handling.
Keep actual and expected streams, including unsuccessful attempts.

The legacy definition-success carrier still needs reconciliation with the
spec's !nil declaration and its nil-propagation rule. A maintainer clarification
was requested; this work does not silently change that success contract.

The scheduler and worker lowering are unchanged by this work. Tasks continue to
use virtual threads and the existing proven bounded-task lanes. A fresh kernel
task timing still misses the target. Further scheduling work must preserve
caller-side argument preparation, shared mutation, errors, cancellation,
memoization, wakers and progress; the Array-mutating workload cannot inherit a
pure-worker proof.

Raw evidence: `/var/tmp/able-graal-parse-errors-wzpc3znq`.
Selected compiler: `ac9d1dfbb92e8cc0e93a8df33f7a6a323c1c4f3ee3e379fb589ad43e64b00372`.
Source overlays and an independent matching cold rebuild are retained there.
