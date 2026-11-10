# Imported spawn capture and private primitive loops

Date: 2026-11-05
Status: selected implementation passes bounded validation and measured controls; whole-language work remains

## Caller preparation and task execution

Section 12.2.2 requires the caller to evaluate the callee and arguments once,
left to right, including parameter conversions, before returning a Future.
Only body execution belongs to the task. A block spawn continues to execute
the entire block asynchronously. Returned Errors and raised exceptions keep
their existing channels.

Direct imported function spawns previously failed as unknown names. They now
capture an immutable declaration snapshot through the existing invalidatable
symbol site, before argument effects. Replacing the declaration inside an
argument cannot change the selected body. Generic requests use that same
template snapshot and the actual semantic argument types. Namespace imports
and ordinary local live bindings use the same mechanism.

Each producer publishes checked preparation factories alongside its existing
argument decoders. A factory converts supplied values into native captured
fields and returns a Callable that invokes the original Program method.
Partial construction and omitted final nullable arguments use the ordinary
rules. An eight-shape guarded site links these factories; a warmed call needs
no reflection, declaration-resource read or linkage argument array.

Result checks run inside the Callable, so a bad result fails the Future rather
than raising during caller preparation. Local declarations retain the same
known payload contract as ordinary live calls. The initial full sweep caught
two existing Array/Channel Future-handle regressions when this contract was
erased. Retaining the declaration's known payload contract corrects that loss without
weakening handle invariance or confusing Future handles with their values.
A surrounding container hint never supplies a task payload contract; only an
explicit Future expectation does. Existing indexed-Future tests caught this
context leak in a later full batch.
Placeholder planning retains precedence over direct named capture; the existing
shared partial fixture catches this routing boundary. A separately retained
typed imported-placeholder probe passes.

The shared Go spawn preparer now resolves a DynRef when selecting the callee,
before argument effects. Both Go modes previously selected a replacement
declaration after evaluating the arguments. Existing parameter coercions also
reject a known primitive mismatch in the caller. This does not change general
nominal checking or ordinary call timing.

## Execution policy and profiling

General tasks continue to use virtual threads. Producer task classes may carry
the existing closed, bounded pure-call proof through a shared Callable marker.
That proof rejects live helper calls, free names, captured dictionaries,
effectful conversions and extern/kernel delegates. It does not classify a
runtime-defined function as pure merely because its initial body looks simple.
A replacement-helper regression parks on a channel and checks normal progress.

The first generic/open worker measurements missed the target. A retained JFR
profile identified the guest primitive loop and scheduler registry checks.
Moving the registry check behind its existing time guard worsened the warmed
result; that scheduler change was rejected. Futures.java retains the preceding
implementation exactly. The failed timing windows remain unqualified evidence.

The selected optimization instead chunks a proved private primitive loop.
It requires a nonnegative signed-i64 unit counter, an invariant signed bound,
private scalar bool/i64 locals and no escaping cells, nominal operations,
nested loops, transfers or live calls. Only existing reserved primitive integer
operations are admitted. A checked fallback handles other starting states.

The chunk limit is counter + min(bound - counter, remaining scheduler budget),
which cannot overflow under the entry proof. Every source operation and store
is retained. The budget still decrements after each completed iteration, so an
arithmetic exception preserves completed-prefix accounting. Polling occurs at
the same quantum boundary; a short final chunk retains its remaining budget.
The inner loop loses the per-iteration budget branch. Existing specialized
reduction/index paths keep precedence. No source name, nominal container or
benchmark name selects this optimization.

Independent arithmetic oracles check every prefix, wrapping and checked
operations, boolean paths, near-maximum bounds, negative fallback and
1023/1024/1025 boundaries. Negative proofs inspect emitted bytecode; a single
carrier test checks peer progress. An open operand of a known primitive integer
method now uses the existing checked semantic projection before the operation.

## Validation and measurements

The shared fixture exec/12_32_imported_spawn_capture covers target replacement,
generic arguments, void/false/Future results, partial calls and caller failure.
Focused JVM cases additionally exercise argument order, setter/completion Error
payloads, visibility, body failures, invalid types and live helper replacement.
Both Go modes have direct, namespace and generic callee-snapshot regressions.

Full JVM: 1359 roots/3342 terminal passes, 2 skips. Each strict Go mode:
3276 passes/3 skips across all 1688 roots and 16 fresh exec batches.
Frontends: 835 passes/1 skip. All preceding IDs/statuses remain;
every terminal case is below one minute. Scoped vet and a byte-identical cold
build pass. Corpus: 496/515, preserving the previous 514
source/oracle/status entries. The new 12-line shared spawn fixture passes.
All 5675 live/frozen inputs match; 31 changed/new inputs; eight old seals match.

The new shared fixture fails native Go AOT compilation with undefined label
__able_tmp_286. The auxiliary native Go AOT fixture exits 1; the required root wrapper
exits 1 with three historical spec-fingerprint failures. Their complete diagnostics are retained separately in
`separate-evidence6.json`. Earlier native AOT array aliasing, completion/label
and serial-Future gaps remain tracked. Historical wrapper fingerprints remain
separate from the passing selected JVM/Go inventories.

Serialized jobs retain 3 GiB hard/2 GiB high/no swap and an 8 GiB host reserve.
Peak observed scope: 1.519 GiB, no observed OOM. Reclaimed 6.085 GiB
of owned caches/scratch, verifying each raw member before removal. Failed
prototypes remain unselected. Source8/compiler10 is the selected corrected pair.

The new native-Go comparisons cover many tiny imported calls and generic/open
private scalar workers. Native Go uses goroutines/channels, its ordinary generic
function and the same arithmetic oracle. Every cohort and raw checksum is
retained under normal host activity. Initial compilation, launch and excluded
warmup are distinct from timed calls. A new compiler needs fresh measurements;
the corrected candidate cannot inherit earlier qualifications.

## Remaining work

Full v12 conformance and the overall warmed 1.02x goal remain unfinished.
A definition with two public i64/bool overloads remains unavailable through
dynimport in the retained spawn probe; an ordinary-call control is recorded
separately to identify the shared publication boundary.
Retained generic callable values, additional foreign proof/executable graphs,
repeated-eval compilation reuse and bounded artifact ownership, remaining
dynamic/contextual typing, normative review and concurrent/IO applications need
further implementation and qualification. An inferred local producer with an
explicit Array(Future i64) consumer passes its retained probe. Calling get on the
unannotated imported Array result still reports "field access requires a struct"
on both this compiler and the preceding compiler; both controls are retained.
The new scalar workers do not qualify general concurrent applications.

General coercion into unions containing void, inferred/top-level propagation,
nil/void implementing Error and qualified dynamic package headers remain explicit
questions. This change selects no broader language rule. Parser, canonical AST,
checker, native Go AOT, spec and canonical/archived stdlib remain unchanged.

Evidence workspace: /var/tmp/able-graal-imported-spawn-dc7uvrea.

Fresh warmed JVM/native: scoped_predicate 0.205104x (qualified); eager_operator_returns 0.080867x (qualified); call_operand_returns 0.079582x (qualified); open_callable_spawn 0.059317x (qualified); foreign_predicate 0.203778x (qualified); foreign_mixed_format 0.169031x (qualified); dynamic_generic_exports 0.210232x (qualified); dynamic_generic_open 0.221896x (qualified); imported_spawn_call 0.000691x (qualified); imported_spawn_generic 0.147294x (qualified); imported_spawn_open 0.148892x (qualified).

Validation: `v12/docs/graal-imported-spawn-2026-11-05.json`. Measurements: `v12/docs/perf-baselines/2026-11-05-graal-imported-spawn.md`.
