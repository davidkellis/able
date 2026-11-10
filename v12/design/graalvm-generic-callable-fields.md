# Generic callable fields and await registrations

Checkpoint: 2026-10-30. Continue from
[wrapped Apply fields](graalvm-wrapped-apply-fields.md). Full v12 conformance
and universal warmed execution within 2% of equivalent native Go remain unmet.

Runtime-defined fields containing generic function values now take priority
over colliding methods/UFCS when both alternatives have a common specialized
signature. This follows the existing callable-field rule in §9.4. Optional and
Result wrappers retain their actual value until typed selection; returned
Errors remain results rather than causing fallback. Receiver and callable
selection precede argument evaluation, including partial calls and arguments
that replace the stored field. No new non-callable-field policy is introduced.

The implementation reuses ordinary generic call inference and partial-call
parameter completion. A partial capture carries its specialization environment
on a private view of the callable declaration. Source type arguments and
constraint evidence survive even when absent from the JVM parameter/result
signature. Reusing one generic value with different specializations does not
mutate the original value. Independent tests distinguish factories whose
implementations have identical JVM signatures but different returned values.

Result payload inference now accepts an ordinary success value as evidence
for its inner parameter, while an Error supplies no payload evidence. This
also fixes independent `Box !T` and nested optional/Result constructors; it is
not a special case for field invocation. Synthesized receiver names use the
ordinary unique-name allocator so nested planning cannot reuse an outer
receiver name before its plan is published. Explicit type arguments are
consumed by the typed field/fallback adapters before the resulting ordinary
call is emitted.

Twenty-one independently specified dynamic programs cover optional/Result and
nested wrappers, explicit arguments, receiver/callee snapshots, partials,
safe navigation, live f64/void prefixes, lexical/generic/named fallback,
captured values, contextual lambdas, zero-argument specialization, returned
and argument Errors, nested calls, and constraint evidence. All 42 Go CLI
probes agree on the original reference. The first sixteen JVM probes fail in
fifteen cases before the correction; the argument-Error case already passes.
Expanded and isolated preceding-source failures remain evidence. Three
independent tests cover unused explicit parameters, constructor inference and
partial-call constraint evidence. Focused and broader callable groups pass.

The new shared fixture `exec/13_26_dynamic_generic_field_priority` combines the
21 programs in one dynamic package, retaining 67 independent expected output
lines. Its token-aware renaming preserves string literals. Both direct Go
runs and the repeated JVM audit pass. All 429 preceding fixture sources,
oracles and statuses remain unchanged.
The coverage index keeps the same parsed entries with one entry per line,
bringing this modified data file below 1,000 lines.

The first full Go run times out in the existing typed-await rendezvous fixture.
The Go executable and runtime source at that point are unchanged from the
preceding checkpoint. Deterministic regressions establish several underlying
protocol defects: installing an opposite channel arm does not wake its peer;
readiness can change between polling and registration; both evaluators cancel
registrations before a woken readiness probe; and a reused channel awaitable
shares one mutable registration. Same-task send/receive arms also appear ready
to rendezvous with each other, and a pending operation can incorrectly make
an arm for another channel or operation appear ready.

Both Go await loops now keep registrations through the next readiness probe
and commit. A missed probe refreshes one-shot registrations for another wait;
completion and cancellation retain their cleanup paths. Native channel arms
create independent cancellation handles, notify opposite tasks when installed,
and probe readiness again after installation. Task ownership excludes a
task's own alternatives from rendezvous readiness and notifications. Pending
operation checks match both operation and channel under the channel lock.
These changes follow §12.6's wake/recheck/commit protocol; no spec change or
fixture output migration is needed. The original 10-minute timeout and six
deterministic pre-fix failures are retained. The final unit tests also cover
concurrent reuse and pending-operation isolation. Targeted race checks pass,
broader await/channel tests pass three repetitions, and the unchanged typed
await parity fixture passes thirty repetitions.
Final review corrects the test's failure guard to raise a typed Error, as
§11.3.1 requires. Exact final tests reproduce seven failures on the original
production source, including channel isolation and both execution modes.

This repair does not establish atomic selection among every set of competing
multi-channel arms or complete scheduler conformance. Keep reservation,
cancellation and fairness review open; one active registration is a readiness
advertisement rather than proof that an arbitrary collection can commit
atomically. No JVM scheduler policy changes in this checkpoint.

Compiler:
`1659bbd9aff43c5ae96a1aa421a5a0bd9b55a7e4df7221d4c0adcc2c55e02134`.
Reference:
`aa1a15a609b0b282696f578d84d98f157e9e28426c4d674c16009db8370d248c`.
The Go await repair changes the reference hash and leaves the JVM compiler
hash unchanged. The final overlay maps 6,380 paths, retaining two preceding
deletions. Twelve selected Go files are formatted and shorter than 1,000 lines.
Frozen, closed and workspace builds reproduce both executables. Parser/AST,
canonical stdlib and the v12 specification are unchanged.
Inherited overlay mappings also contain archival documentation and fixture
data. Go compilation inputs match the workspace; runtime fixture/spec inputs
are separately hashed in the canonical report and selected-source snapshot.

The full JVM short suite passes (520.469s package). After the await repair,
both full strict Go interpreter suites pass (152.756s tree-walker and 152.882s
bytecode package times), as do checker/vet and all 1,093 Unicode cases. The
JVM suite, repeated compatibility audit and checker results are retained
against unchanged compiler/test inputs; Go suites, vet and Unicode are fresh
against the final native runtime. Validation and timing are recorded in
[the dated evidence](../docs/perf-baselines/2026-10-30-graal-generic-callable-fields.md)
and its companion source manifest. Compatibility is 395/430: eleven compile
errors, ten unverified diagnostics, three output mismatches and eleven
unverified setup cases remain. All 227 numbered spec headings still need
complete normative verification. Passing related fixtures does not complete
that review. The root wrapper retains its separate performance-ledger failure.

All 67 checksum smokes pass against this compiler, checking 200 excluded warmup
and 1,000 timed results. The 152 preceding benchmark inputs are unchanged;
three files add a generic stored-function/method-collision workload with a
matched native Go control. The control stores a concretely specialized Go
function value or nil every eighth iteration. It selects that value before
arguments and uses the same arithmetic as Able. The independently derived
million-iteration checksum is 500004750000. The preceding compiler fails the
same workload, producing 499992500000 instead of 500004750000 during warmup.
Short checksum runs do not establish warmed performance.

The full 67-workload timing plan retains all preceding controls and windows:
1,000 excluded warmups, five cohorts, and 100 timed samples per cohort (5,000
for await). A complete window checks 670,000 warmup and 116,000 timed results.
The final attempt fails continuous quiet admission because unrelated Go build,
service-test and migration-test jobs remain active. No full-window measurement
starts and no unrelated process is changed. The earlier controller correctly
takes no measurements when its required Go suite fails validation.

A separate new-row diagnostic verifies all 10,000 excluded warmup and 1,000
timed checksums. Raw mean execution is 108207.682ns for Able and 2098629.416ns
for native Go, or approximately 0.051561 times Go. This runs after failed
admission and is explicitly unranked. It establishes neither a qualified score for this row
nor the complete workload frontier.

Continue heterogeneous callable/value/union/arity dispatch, dynamic nominal
interchange and namespace/protocol scope, the preserved Array checker lookup
gap, remaining compatibility failures, and normative review. Existing separate
namespace-local Apply and canonical-import preload failures remain distinct.
No accepted score from another compiler establishes this compiler's limit.

Process lessons: retain generic bindings beyond the carrier signature and
keep each specialization private. Test explicit arguments that cannot be
recovered from parameters/results. For await, preserve the registration that
establishes readiness until the probe and commit, close the poll/register
window, and distinguish task alternatives from independent peers. Preserve
timeouts and deterministic reproductions before changing synchronization.
