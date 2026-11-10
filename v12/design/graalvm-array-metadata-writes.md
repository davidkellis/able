# GraalVM Array metadata writes and grouped cleanup

The canonical kernel Array is an existing language storage boundary. Its i32
metadata is projected onto typed backing plus logical size. The setters retain
reference identity and use ordinary primitive conversions before evaluating the
receiver. Length truncation, nullable growth, reservations, aliasing, converted
assignment results, evaluation order and rejected-write atomicity have focused
controls. Growth reuses existing kernel slot initialization machinery; this does
not settle general uninitialized nonnullable slots.

Open values use the existing producer-owned capability view. ValueView gains a
field-assignment hook with a null default, preserving nominal fallback. Array
views check the required conversion and call their native setter. Static paths
keep native carriers. This is a kernel boundary, not a named-container fast path.

The grammar already distinguishes explicit grouping. AST mapping previously
moved rescue/ensure onto the RHS even when parentheses enclosed the assignment.
Checking grouping before erasing wrappers preserves the monitored write. No
AST node or grammar change is needed; ungrouped forms retain RHS handling.

Invalid Go metadata writes previously returned plain host errors that bypassed
rescue. Both engines and exported MemberAssign now raise an Able Error carrying
the original diagnostic. The shared fixture checks cleanup, returned-vs-raised
failure channels and unchanged backing. Completion APIs, indexed assignment,
transparent unions and Future behavior are unchanged. Canonical external stdlib
needs no source edit for this increment.

Typed Array length/capacity writes now preserve aliases, converted i32
assignment results and RHS-before-receiver evaluation. Capacity writes reserve
backing without truncating values. Negative counts raise catchable Errors and
leave stored values intact. Producer-owned dynamic projections update the same
Array. Ordinary structs named Array retain ordinary nominal field lowering.
The shared AST mapper preserves grouped assignments under rescue/ensure;
ungrouped forms keep RHS handling. Both Go modes and MemberAssign now expose
invalid metadata counts as raised Able Errors. General tasks continue to use
JVM virtual threads, with unchanged polling budgets.

Final source8 freshly passes 18 JVM roots/18 subtests,
334 Go roots/128 subtests and 113 parser roots.
The existing keyword-policy parser skip remains explicit. The preceding source6
270 JVM roots/426 subtests retain their earlier scope;
only three Go reference implementation files and one Go test differ. They are
not counted as fresh final-source8 unit passes. All 550 strict exec fixtures
pass per Go mode and official harness (2200 explicit passes). All 183 AST fixture
IDs plus 54 scheduler children pass per mode under the existing explicit warn
policy. Four native grammar corpus cases pass. JVM compatibility is 531/550:
nine raw compile errors and ten default diagnostic-unverified cases remain;
all ten exact strict diagnostics pass. Prior 549 sources/oracles/statuses stay
unchanged. Scoped vet, an identical selected compiler rebuild, actual-checkout
focused checks and the new fixture in both Go modes/harnesses pass. The original
wrapper retains the same three inherited budget/admission failure labels.

The directly measured complete 65536-byte pipe averages 230060.269 ns
versus 148822.189 ns for independently written standalone native Go:
1.545873x. All five cohorts and normal host activity remain. All
1600500 recorded warmup and 40000 measured checksums pass.
Initial warmup is excluded and recorded separately. JIT-clean windows: False;
all five have active regular level4 JVMCI guest entries. The descriptive paired
native-ratio interval is [0.947660, 2.191644]. Every measured JAR
class/resource is pinned. No older qualification transfers. No performance gain
is attributed to these semantic changes. Full v12 and the universal <=1.02x
target remain unmet.

All expensive jobs use the original serialized runner: 3 GiB max, 2 GiB high,
zero swap, 128 pids and 8 GiB host reserve. Pre-publication peak observed memory
is 1.573 GiB; no OOM is observed;
12 scopes lack final event samples. Source8 pins
6090 inputs, including 6088 actual selected source files. Frozen v10/v11,
archived stdlib, canonical external stdlib and preceding sealed evidence remain
untouched. Owned rebuildable caches are cleaned; raw evidence remains.

Next: finish storage-handle interchange, metadata compound writes and open
read_slot/kernel fallbacks; reconcile uninitialized nonnullable slots and Go
metadata assignment conversions without silently choosing a broader rule.
Complete normative/foreign/producer coverage and Go iterator-close failure
propagation. Profile the actual optimized guest body and construction, host
and polling costs before optimizing; qualify representative native-Go programs.
General void-union coercion, inferred/top-level propagation, nil/void Error
implementations and non-callable-field collision questions remain unchosen.

Retained intermediate scopes and process lessons:

- Initial Java wrappers referenced a deleted parent temporary directory; only
  the new wrappers were corrected. Parent evidence stays untouched.
- Checkpoints 2/3 accidentally built stage1. Those binaries do not validate
  their newer snapshots; parser2 ran no matching test and is not a pass. Final
  builds use explicit frozen paths, test-name discovery and root pass events.
- Source4 exposed the missing open field hook. Source5 then reached unsupported
  open read_slot. The metadata control now inspects the initialized element via
  existing indexing; general open read_slot remains unfinished.
- Source6 passes the broad JVM selection; the official Go fixture reveals the
  uncatchable metadata errors. Source7 fixes those errors. A raw native Go test
  also lacks read_slot without a source import; source8 inspects its unchanged
  element with supported indexing. Failed logs and all snapshots remain.
- A copied identity-helper output name overwrote one intermediate identity JSON.
  The final compiler8/source8 proof is correctly identified as identity8.json;
  the original intermediate JSON is not claimed preserved. Its bounded run and
  compiler6 rebuild remain. Prefer explicit stage/output parameters to text rebasing.
- Do not count the earlier 270-root JVM scope as fresh final-source8 validation.
  Keep skips, default diagnostics, old timing and failed trials separate.

The prior Go AOT Error.cause and legacy input-borrow findings remain open.
This increment does not resolve every v12 ambiguity or qualify every program.
