# Kernel declarations in the shared callable pool

Section 9.4 gives inherent methods priority over interface methods only when
their parameter signatures and specificity tie. It gives no such priority over
UFCS functions. The preceding compiler excluded native kernel declarations from
ordinary selection to avoid recursively calling their generated export bodies.
That also hid real overload candidates: a generic UFCS function could silently
replace an equally specific inherent kernel method.

Canonical kernel declarations now enter the ordinary callable pool. Selection,
callback argument inference, spawned calls, bound values and partial application
share the same declarations and specificity rules. Concrete UFCS overloads can
win; equally specific generic UFCS overloads remain ambiguous. Explicit interface
views keep their interface dispatch. Return types do not break ties.

The generated kernel export has a private compiler flag identifying its carrier
delegation body. Only that body's member emission bypasses source lookup and uses
the existing kernel emitter. Source functions cannot acquire this flag. Export
aliases preserve it through method specialization and callback inference, so a
local function with the carrier operation's name cannot hijack delegation. No
nominal container name selects a new lowering rule. Primitive helpers without
source declarations retain their existing intrinsic adapters.

Partial-member probing also preserves selection failures. If no probe produces
a candidate, its ambiguity diagnostic is returned rather than being replaced
with an unrelated unknown-field error.

Ambiguity has a distinct compiler error type. Other failed probes remain
tentative: a callable result's surrounding argument context can suggest an
arity that does not belong to the member itself. The first candidate retained
all probe errors and broke a valid runtime-defined `values.get(n)(prefix)`
partial. Its failing full-run output remains archived. The correction preserves
only genuine selection ambiguity and keeps that existing regression test.

Static and runtime-defined controls cover ordinary, spawned, bound, partial and
safe calls; concrete, incompatible and generic UFCS signatures; lexical captures;
interface ties; renamed kernel exports; and unannotated callback forwarding.
Both Go reference modes independently pass the seven positive programs. The
retained generic-UFCS audit already reports ambiguity in both modes.

## Virtual-thread bookkeeping

General tasks still start independently on JVM virtual threads. A diagnostic
profile of repeated spawned kernel calls showed that normal task entry replaced
the pending registry's thread with the very same logical virtual thread already
registered by start(). Task entry now skips that replacement when it owns the
scheduled thread. A host that claims FutureTask.run() on another thread still
updates the registry. The execution claim, completion notification, cancellation
and pending-task removal stay in place.

The scheduled thread is published before Thread.start() and cleared after the
execution claim. Its fresh, noninheritable task-local context has no prior value
to fetch or restore: that thread terminates when the runnable returns. Borrowed
threads still save and restore their context. Generator context handoffs retain
their separate registry updates. Public runtime controls exercise scheduled and
borrowed execution, cancelled parents, child cancellation isolation, bounded
tasks, repeated run() attempts and completion wakers on one carrier.

The first isolated profile recorded 5934 CPU samples, including 445 containing
ConcurrentHashMap.replace. With the redundant replacement removed, the next
profile recorded 5498 samples and none containing that call. Both checked
75,600,000 as the aggregate result. Diagnostic elapsed time fell from
10,539,391,709 to 9,732,815,641 nanoseconds. These profiles do not qualify a
native-Go ratio. The later context change requires the matched timing campaign
and full correctness run recorded separately.

One initial profiling attempt failed dynamic installation because its compiler
environment was absent. Its output remains separate from the successful runs.
An initial full-suite plan was also aborted with an empty inventory while test
discovery was still building. The replacement plan requires exactly 1232 roots
and runs four complete balanced batches without short mode.

The first timing/checksum launch was interrupted after its kernel measurements
completed. Those records were recovered and reviewed without resampling. That
candidate's later validation and timing were stopped after reproducing the
partial-call regression. The corrected candidate uses fresh source, build
caches and a separately declared timing campaign. A checksum preflight also
caught a mistakenly rewritten ancestor filename before executing any workload;
the ancestor reference was restored and its original error log retained.

Further supervisor terminations left incomplete test transcripts while some
children continued running. Those attempts do not establish suite completion.
The final supervisor starts in a separate session and records each actual
command exit status. Its four complete batches pass all 1232 roots or their two
specified skips: 2795 passing leaves, maximum leaf 23.62 seconds. Future sustained
validation should use detached supervisors with durable status files from the
start; do not infer success from a living child or a partially written log.

Future changes should distinguish source-visible callable selection from trusted
carrier delegation. Never resolve a recursion problem by hiding a declaration
from all source callers. Profile scheduler costs before changing execution
policy, and test task context on borrowed threads as well as owned threads.

Evidence is retained under `/var/tmp/able-graal-kernel-pool1`. Full v12 review,
remaining callable forms and the universal warmed 1.02x native-Go target remain
open; a successful pool repair does not establish those broader claims.

## Additional Result-consumer audit

Five exploratory programs isolate another existing dynamic linkage gap. A plain
i64 call, forwarding a Result, and an explicit `or` handler all define and return
7. The valid definition `fn value()->!i64{7_i64}; fn run()->!i64{value()!}` fails
with `Illegal method name "$able$call$Lable/prog/Outcome;"`. The operand consumer
places a raw JVM object descriptor in an invokedynamic name. Repair naming and
consumer linkage together; an error handler is a control, not a language fix.
The corpus remains unchanged, and this additional failure is not counted as a
passing conformance check. See `result-link-audit5.json` in the evidence frame.

The first broader propagation probes were inconclusive: their definition phase
failed, so their caught invocation errors did not exercise the intended return
contract. Preserve that distinction. Before tightening definition-time checking,
also reconcile section 11.2.2 with section 6.10's dynamically typed new items.
Successful paths alone cannot establish failure propagation or return contracts.
