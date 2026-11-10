# Nominal iteration and iterator cleanup contracts

Date: 2026-11-08 (local session date)

Strict Graal iteration now accepts custom nominal Iterator/Iterable implementations
through visible protocol evidence, including generic substitution, constraints,
specificity and ambiguity. Renamed interface imports retain canonical declaration
identity, and required-method validation uses that retained declaration.

Both Go reference runtimes now return actual void for iterator/generator
completion and preserve raised close failures through loop exits, inline returns,
await collection and the host-driver snapshot. Nested cleanup and Error identity
are covered. Yielded nil remains a value; existing one-shot terminal state stays.
No broader coercion, propagation, close-retry or namespace rule was chosen.

Fresh scope: JVM 235 roots/263 subtests and Go
424/150; full runtime 141, binding 7 and checker 339
roots pass, without skips. All 554 strict exec IDs pass per Go mode/harness
(2216 explicit passes). Both AST modes pass 183 IDs plus 54 scheduler children
under the existing warn policy. Scoped vet and 13 actual-checkout roots plus
four actual fixture passes pass. The longest selected JVM root is 42.45s.

JVM corpus: 535/554 pass, nine compile failures and ten default unverified
diagnostic cases. All prior 553 source/oracle/status records remain unchanged;
all ten strict diagnostics pass separately. Six frozen-compiler/input controls
separate nominal iteration and canonical alias fixes. The original wrapper keeps
three inherited budget/admission failures; they are reported separately.

Complete pipe: 169748.962 ns versus 101605.908 ns for
standalone handwritten native Go, 1.670660x after excluded warmup. All five
cohorts remain; clean JIT windows: True; this row
qualifies: False. Full v12 and universal warmed <=1.02x
remain unmet. No older row qualification or speed attribution transfers.
General tasks still use virtual threads.

The prior exact-artifact allocation probe reports approximately 666 KB per
65536-byte pipe call. Copy counters show one write and 17 reads including EOF;
repeated partial-write copying is not observed. These are diagnostics, not
elapsed-time attribution or qualification of the selected compiler.

Heavy jobs use the original 3 GiB/2 GiB high/zero-swap runner, 128 pids and
an 8 GiB host reserve. Observed pre-publication peak: 1.466 GiB; no OOM
observed. Removed owned rebuildable cache allocation: 1.917 GiB.
All 6110 selected actual inputs match; 26 code/fixture paths changed. No edits
were made to frozen predecessors, archives or the canonical external stdlib.

Next: overloaded interface slots/dispatch, remaining foreign/polymorphic graphs,
kernel storage/metadata boundaries, nominal-derived iteration and the normative
acceptance matrix. Measure general host conversion/IO/loop costs against native
Go while preserving copies, identity, cancellation and scheduling progress.
Audit legacy Go AOT Close callers separately. Nonnullable slots, nullable omission
and the wider void-union/propagation/Error/field-collision questions stay open.

Workspace: `/var/tmp/able-graal-iterator-costs-blcenmd7`. Selected compiler: `235e987b55e0eb847c5edbf79864873086c245de2354a4bd27a492729cfd0dd9`.
Design: `v12/design/graalvm-iterator-cleanup-contracts.md`.
Validation: `v12/docs/graal-iterator-cleanup-contracts-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-iterator-cleanup-contracts.md`.

## Why these changes are required

The generator driver API in §6.7 declares yield and stop to return void.
The public iterator lifecycle in §§6.12 and 14.1.2 closes input on normal,
early and error exits; ensure retains its normal exception behavior. The
JVM already preserved raised cleanup failures, but both Go reference runtimes
discarded errors from adapted closers. Their native close/yield success values
were nil, so applying postfix ! could terminate a function after a successful
operation. The shared fixture now exercises the existing language contracts.
No normative spec text or canonical external stdlib change is needed.

Language-facing native iterator close and generator yield now produce actual
void through both boxed and raw calls. Yielding nil remains a normal element.
IteratorHostDriver gains an optional error-returning finalizer; its callbacks,
retained semantic roots and closed state survive the explicit host snapshot.
FinalizeErr takes precedence when present; the legacy host Close entrypoint
remains available. Language calls use CloseWithError and preserve the original
error instead of reconstructing it from its message.

Tree-walking loops and await-arm collection report cleanup failures from their
deferred closers. Bytecode iterator close, finalization and inline return unwind
report them after restoring their control/call state. Nested cleanup runs inside
out and the outer cleanup failure overrides the pending inner exit, as ensure
does. The compact return optimization remains available for inert frames;
real cleanup drivers use the ordinary return path that can report failure.
A blanket compact-return guard initially failed an existing optimization test;
the narrowed guard passes it without losing cleanup errors.

Generator close waits for producer cleanup and reports its failure. A failure
already reported by next is not replayed by close. Existing sequential,
one-shot terminal state is retained, and restoring an already closed driver
does not execute its finalizer again. This does not decide broader retry or
concurrent-close policies for arbitrary user implementations.

## Nominal iteration and renamed declarations

Strict checking previously rejected a custom Cursor with an Iterator impl.
For and await now infer its element through visible implementation evidence,
using normal target substitutions, constraints, specificity and ambiguity
selection. A named implementation is not chosen implicitly, and a similarly
shaped type without a protocol implementation remains rejected. The lowering
uses the existing nominal protocol machinery; no container-specific branch
was added.

Review also found that impl metadata stored the locally imported interface
alias rather than the interface declaration's identity. An impl of a renamed
Iterator now retains the canonical declaration. Implementation validation uses
that retained declaration, including required-method checks, even when the
original local interface name is absent or hidden. Direct generic, alias,
constraint, specificity, ambiguity and missing-method controls cover this.

The shared exec fixture covers normal completion, break, return, body failure,
nested cleanup, Error identity, actual void completion, idempotent generator
close after a cleanup failure, and nil elements. A separate strict JVM root
uses a renamed Iterator import. Go runtime, host binding and await-collection
roots cover the error-returning driver boundary directly.

## Performance investigation scope

The allocation and copy probes use the preceding sealed constructor-checkpoint
pipe JAR, whose SHA and class/resource map are retained. They are diagnostics,
not qualification of this compiler. The unmodified-artifact allocation probe
uses the JDK's process-wide approximate all-thread allocation counter after
80000 warmups and checks four batches of 2000 calls. It reports about 666 KB
per complete 65536-byte operation. Every call checks checksum 8189175.

A private ProcessIO class override counts calls and byte capacities without
changing selected sources. Each operation performs one write and 17 reads,
including EOF. The read byte buffers total 69632 bytes, returned read shorts
131072 bytes, input write shorts 131072 bytes, and written payload 65536 bytes.
This does not support repeated partial-write copying as the explanation of this
row. Neither allocation counters nor the predecessor's JFR sampling weights
establish elapsed-time attribution. The JFR weights are interval estimates,
not measured object sizes; sampled iterator dispatch does not prove per-element
allocation. The public Java u8 ABI and required host copies remain intact.

The current compiler receives a separate complete native-Go comparison. All
cohorts and normal background activity remain. Historical row qualification
and probe timings do not transfer; this correctness change is not credited
with an unmeasured optimization.

## Remaining work and boundaries

Complete overloaded interface slots and dispatch (the valid shared Formatter
overload fixture remains a concrete next target), remaining foreign/polymorphic
callable graphs, kernel storage/metadata boundaries, and the normative coverage
matrix. Raw corpus nonpasses include target-specific and statically invalid
inputs; nine compile failures are not nine independently established missing
language features. Continue auditing nominal-derived iteration and remaining
legacy checker assumptions through ordinary protocol evidence.

Investigate general host conversion, IO and generated-loop costs with measured
elapsed-time controls, preserving identity, required copies, cancellation and
scheduling progress. General tasks continue to use virtual threads. The Go AOT
renderer still emits legacy Close calls and needs its own cleanup audit; this
checkpoint covers the two Go interpreters and the JVM checking/runtime surface.

Uninitialized nonnullable Array slots, nullable generic omission, general
coercion into void-containing unions, inferred/top-level propagation, nil/void
implementations of Error and non-callable field collisions remain unchosen.
The selected nil/Error propagation, converted assignment results, false/void
success, returned-failure or, raised-exception rescue, caller-side spawn argument
preparation and lexical # rules remain unchanged. No broader rule was chosen.

Earlier failed test/import attempts, the compact-return guard failure, the
interrupted validation before alias review, and the alias failure before
canonicalization remain separate evidence. The pre-canonical compiler/source
snapshot is retained. Frozen predecessor workspaces, archived stdlib and the
canonical external stdlib are untouched. Every changed code and new design
file remains below 1000 lines; existing historical logs remain intact.

The original wrapper first caught a missing exec coverage-index entry. The new
fixture is now indexed. This metadata-only amendment preserves every compiled
input and fixture oracle, is recorded in coverage-amendment.json, and receives
a fresh coverage-gate/wrapper check; the full passing suites are not repeated
for the catalog entry alone.
