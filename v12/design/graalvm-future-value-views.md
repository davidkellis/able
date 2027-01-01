# Expected future values and serial call stacks

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Date: 2026-10-27
Status: retained subset; full v12 and universal native parity remain open

## Expected views

Section 12.3 requires a Future T to remain a handle when the expected type accepts
that handle, and to wait for its memoized payload when T is needed. Previously a
conditional selecting Future Left/Future Right reached a typed Error declaration
as a union of handles. The assertion failed and left its binding undefined in
the JVM and both Go modes. The checked minimal source now prints both payloads'
messages on all three paths. Keep the before/after source, JARs, commands and logs.

The JVM lowerer now computes and emits a value view for the selected alternative.
Future observation uses the existing memoized wait and exception path; union tags
retain their actual leaf identity. Option/Result success lanes convert their
payloads and preserve nil/Error lanes. The original operand-stack prefix survives
conversion, including mixed-width arguments and failures. It never joins an
unselected alternative or silently reclassifies a returned Error as a task failure.

Expected future types have a separate, scoped field rather than borrowing literal
hints. Child operations receive their own expected context; callers' Future return
types cannot leak into numeric arguments. Accepted Future/interface/sum handle
contexts remain nonblocking. Unit-discard assignability is not handle subtyping:
an explicit void binding waits for a Future void. Explicit typed Future patterns
inspect the handle before matching. Unsupported broader runtime values, generic
proof transport and contextual combinations still require work.

Go typed assignments, argument coercion and returns use a shared expected-value
helper. A compatible handle remains unchanged. Otherwise the existing observation
path waits, tests the terminal status and re-raises a stored original failure.
Explicit value()/Failed diagnostics retain FutureError behavior. The original
raised value is retained in internal failure metadata, without changing the
resolved payload or introducing a second result wrapper. Assignment expressions
return the observed RHS; both ordinary pattern and bytecode slot paths agree.
Identifier/interface captures keep their already selected dictionaries.

## Serial reference correction

New serial execution exposed an older nested-call defect: a channel operation
unwound a source method/function while its task was suspended. Resumption could
lose self, underflow a bytecode stack or replay effects. The independent new
serial fixture uses explicit value() calls, so the old failure does not depend on
the new implicit conversion. Its preceding tree output contains an error and
only one counter step; bytecode loses a sender result. Both now produce the same
five expected values as the JVM.

Serial interpreted tasks now use the runtime's existing stack-preserving runner.
The scheduler still owns queue order and task status; only the task's Go call
stack remains suspended. Native channel send/receive retry the same registered
waiter after resumption. Bytecode await also uses the existing stackful yield
handshake. Ordinary goroutine-executor scheduling stays in its existing path.
Task-status failures pass through async boundaries without being wrapped again.
There is no per-container compiler lowering or JVM interpreter bridge.

Keep the failed native-observer wrapper and initial stackful experiment. Merely
calling the explicit observer did not preserve the suspended stack. The first
stackful prototype still allowed channel calls to return the resumable-yield
signal, leaving a completed runner to be resumed and timing out. Channel retries
and the bytecode await bridge are necessary. The initial runner edits are
reconstructed for diagnosis; no matching failed test-binary claim is made. Diagnostic experiments are not
performance results. Test helpers also need names that cannot accidentally win
UFCS overload resolution over the methods being tested.

## Coverage and results

Fixtures 12_17, 12_18 and 12_19 cover unlike alternatives, accepted handles,
unselected pending tasks, memoized alias mutation, typed arguments/returns and
assignment values, Option/Result lanes, void, original repeated failures, returned
Errors, cancellation and serial nested send/receive/yield. The first two run with
the goroutine executor and also have explicit serial tests. JVM regressions add
expected-context isolation, direct handle patterns and multi-slot call operands.
Each added test completes in under one minute.

Final compiler bae9592ac9fb8a1eba249f623b498f4af0d0085a636b771a39d0b134ea008ea1
passes JVM short/vet and has matching direct and frozen-source rebuilds. Short
mode still omits six native Go parity groups. Both full strict Go interpreter
packages pass, as do the focused future/serial/channel/await/mutex groups.
Canonical conformance is 328/387: every one of the previous 384 input hashes and
325 passes remains, without compiler panic. Thirty-three compile errors, ten
diagnostic-unverified, eleven setup-unverified and five output-mismatch cases
remain. The full 227-heading normative review is still open. The root wrapper
validates 387 seeded fixtures/388 directories, then retains its historical
performance-ledger failure. Do not weaken that ledger or suppress old misses.
No normative spec, parser/AST, typechecker, kernel or stdlib source changed.
Indexed-write result policy remains pending.

Both intermediate compilers f39db8d8 and 06f0e1a7 have matching reconstructed/
frozen-source builds. Retain their source versions and raw checks, including the
first handle-matching failure. The Go reference CLI has its own complete source
closure; a Graal-only overlay is insufficient for that separate artifact.

## Performance evidence and next work

Recompile the exact retained static and runtime-generated sources from the
preceding complete 48-workload window, using their original source contexts and
module roots. All 298 JARs, including source-backed packages, have identical entry
contents. Archive compression/order bytes are a separate property. No Java
runtime helper or benchmark/control source changed. Keep the historical 27/48
window, twenty-one misses, 104,000 excluded warmup and 97,000 timed checksums.
The closed/open structural pilots' preceding ratios remain 0.811909x/0.801309x Go.
No fresh timing or speedup is claimed by this semantic correction. Newly supported
language cases are not credited as passing native performance workloads.

Source/evidence inventory and binary reproductions:
`../docs/perf-baselines/2026-10-27-graal-future-value-views-source-manifest.json`.
Parent manifest: 5b1183f21b5a4ef256901a87166b5e4a8c7b8e02c410da676a64367cb5d70aa6.

Next complete open values/nominal ABI and Error projections, remaining raw
synchronization/host IO, broader future contexts and scheduler lifecycle. Verify
all canonical/spec gaps and profile the remaining native misses. Full v12 and
the universal 1.02 limit remain unmet.
