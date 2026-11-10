# Original producer bindings in imported defaults

Status: scoped correctness increment, 2026-11-07. Full v12 conformance and
application execution within 1.02x equivalent handwritten native Go remain open.
This increment has 91 fresh passing JVM test roots and all 533 strict shared
fixtures passing in each Go interpreter. It does not replace the preceding
comprehensive compiler/corpus/performance checkpoint.

## Behavior and implementation

An imported interface default could use its original type declarations but
could not call a private helper or access a primitive package cell. Such names
must retain their producer's executable scope, rather than falling through to
consumer names or builtins. This follows lexical scope, private visibility and
whole-symbol dynamic replacement (§§6.10, 9.4, 13.5).

The cold compiler restores only needed, explicitly typed, nongeneric,
nonoverloaded primitive helper signatures. These are internal binding
descriptions, not copied implementations. Calls resolve a retained declaration
capability and link to the original package's private symbol. Compatible helper
redefinitions update named calls; producer initialization is never replayed.
Primitive globals reuse their original typed dynamic slots, preserving reads,
writes and sharing with the producing package.

Function values and prefix partials capture their selected executable target.
Both Go reference interpreters confirm that old values keep the old target
after replacement, while fresh values select the replacement. A cold native
facade getter validates the complete primitive signature and supplies an
immutable callable value per selected version. Descriptor parsing, capability
search and facade construction stay out of hot function-value lookup. An
incompatible replacement fails when a fresh value is requested; it does not
invalidate saved values or prevent later repair.

Producer namespaces track importing call sites weakly. The importing constant
pool owns the call site and its native facade; publication can retarget live
sites without retaining every retired consumer loader. A focused Java control
checks relinking, value snapshots, incompatible replacement/repair and garbage
collection of retired caller loaders and both call-site kinds.

A separate applicability fix keeps a zero-parameter free function out of UFCS
receiver candidates. Previously, such a name could hide a real method on an
open dynamic receiver. The failure reproduces on the sealed predecessor and is
covered by the shared callable-capture fixture.

General spawned helpers retain independent JDK virtual-thread tasks. The
compiler does not treat an imported signature placeholder as proof of a pure
body or bounded borrowed task. A single-carrier blocking-channel test checks
this distinction. Widths, unsigned values, characters, float results, false,
actual void/nil and a raised Error's original mutable payload have coverage.
No AST shape or named-container lowering exception was added.

## Validation and evidence

The selected compiler is `compiler6-producer`, SHA-256
`6c4cfaa4d4fa381545e6b02c6f868e4f9da9927b851a57ebd45f6031ad9d0756`.
`producer-source4.json` binds 5,976 inputs, with 19 changed and 11 new production
paths relative to the sealed portable-concurrency checkpoint. Source SHA-256:
`0f2c712211e69fa4dcf4259671baac4898f141310ef201911b9e5f398160dda9`.
Workspace: `/var/tmp/able-graal-array-capacity-gaitha2j`.

Scoped vet, compiler/test-binary builds and 88 fresh surrounding/new JVM roots
pass. Three additional canonical Array/definition controls pass, for 91 total;
the longest root is 20.03 seconds. The 533 strict exec/parity fixtures
pass in both Go modes in 24 fresh batches. Prior fixture bytes and Go runtime,
checker, parser and canonical stdlib implementations are preserved.

Earlier cold Array controls hit an existing 30-second Java deadline, including
an exact predecessor replay. The final three controls pass without changing
their deadlines or assertions. A separate Error-comparison control reproduces
the predecessor's incompatible-dynamic-comparison diagnostic and remains an
unresolved general comparison issue. Failed mechanical drafts and withdrawn
architectures are retained separately from accepted validation.

The actual repository wrapper still stops at the same three inherited
`BytecodeNativeHotTierBudgetTests` fingerprint/admission failures. Failure
names and expected/actual spec fingerprints match the sealed predecessor.
The two earlier staged Go fixture reports are explicitly invalidated: their
checkout had no repository marker and no fixtures were discovered. Accepted
replay5 runs from the actual checkout and verifies all expected fixture names
for each harness and mode, rather than relying only on root exit codes.

The last comprehensive checkpoint remains the sealed portable-concurrency
compiler: 1,552 JVM roots, compatibility 512/531, and 38/41 qualified native-Go
rows. Those counts and performance qualifications belong to that compiler.
They are not a fresh full-suite or application qualification of this increment.
Its rendezvous/pipe descriptive ratios were 1.390x/3.350x and remain unresolved
application costs. Its new application windows also retained timed JIT activity.

All accepted build/test/timing jobs use the original shared bounded runner with 3 GiB maximum memory,
zero swap and an 8 GiB host reserve. No OOM occurred; peak observed memory is 1.247 GiB.
Cleanup removed 1.949 GiB allocated in two owned Go
build caches, including the fresh cache used for the corrected fixture run.
Frozen predecessors, archived workspaces/stdlib and canonical stdlib are
unchanged. Array-capacity, direct-host-store and packed-u8 ABI experiments were
withdrawn: retained comparisons did not establish a qualified useful win.
Their source/compiler/raw records remain historical evidence, not selected code.

## Native Go comparison

The new workload defines a producer and consumer at runtime. Each measured loop
iteration calls an imported default, invokes its original private helper and
updates the counter. The reference is direct handwritten Go compiled with
native `go build`, using concrete methods and an inlinable helper. It is not
Able-to-Go output. Both execute one million iterations and validate the
independent checksum 500000500000000000.

The accepted fresh five-cohort replay uses 40,000 excluded JVM warmup calls, 100 excluded native-Go warmups and 1,000 measured calls per implementation/cohort. Mean elapsed time is 433,561 ns for Graal and 593,321 ns for native Go: **0.730736327x native Go**, with paired descriptive 95% interval **0.694387299–0.769160302** and maximum cohort ratio 0.747141997. All five timed JIT windows are clean, active Graal guest methods are verified, and every cohort and upper interval meets 1.02. All 200,500 warmup checksums and 10,000 measured checksums pass. This qualifies only this narrow row on the identified compiler.

The earlier complete 20,000-warmup replay is retained at 0.781556260x and remains unqualified: one cohort contains output-library JIT events. The fresh replay repeats all cohorts with a longer initial warmup; no program, native reference, harness, JVM profile, host policy or timing gate was changed. The older static-forwarding compiler and its short unranked comparison are withdrawn and do not establish the selected compiler's speed.

Every cohort, checksum, raw sample, JIT XML and compiler/reference identity is
retained. Normal background host activity is allowed. Timing excludes process
launch, definition and recorded initial warmup; it cannot establish universal
performance or full spec coverage.

## Remaining work

- Extend original executable dependencies through general static imports,
  aliases/unions/nominals, generic and overloaded helper schemes, and primitive
  helpers used through UFCS. Unsupported producer names stay reserved and fail
  explicitly; they must never bind to consumer names or builtins.
- Complete unloaded source initialization, mixed retained generations,
  binding-kind/type changes, recursive owner graphs and foreign capabilities.
- Run a new comprehensive current-compiler JVM/frontend/corpus audit and map
  every normative v12 surface to coverage. Preserve the remaining compile and
  diagnostic differences rather than inferring completeness from test counts.
- Profile real rendezvous and pipe costs and requalify the representative native
  Go application corpus on the selected final compiler, including dynamic and
  concurrent programs.

General coercion into unions containing void, inferred/top-level propagation,
and user implementations of Error for nil/void remain unresolved. This change
does not select broader rules for those questions. Existing !void completion,
assigned-value results, returned-versus-raised failure handling, eval results,
Future handles and host void/nil distinctions remain their existing contracts.
