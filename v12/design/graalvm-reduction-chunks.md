# Guarded scalar reduction chunks

Status: implemented and validated; qualification is scoped to the recorded workloads.
Parent: `/var/tmp/able-graal-virtual-io1` (sealed).
Working evidence: `/var/tmp/able-graal-loop-chunks1`.

The preceding concurrent-worker diagnostic takes about 3.36 times native Go
runtime. A diagnostic with polling removed is still about 1.9 times Go; removing
polling is unsafe and is never an eligible implementation. Widening its work
budget gives a similar result. Those experiments separate scheduling cost from
arithmetic/loop-shape cost without changing the benchmark or Go reference.

The compiler recognizes a private signed-i64 unit-counter loop with one additive
reduction and an invariant signed bound. This extends the existing bounded
addition proof. It does not depend on a function name, parameter count/position,
container identity, benchmark, or expected result. Calls, control transfers,
shared/captured storage and nominal operations are excluded. Small-method/code
limits bound duplication and branch offsets. Unproven loops retain ordinary
lowering.

The existing entry guard proves `0 <= counter < bound <= 2^30` and an initial
sum in `[-2^62, 2^62-1]`. With `C = bound-counter`, it computes
`L = 2^(62-ceil(log2(C)))`, ensuring `C*L <= 2^62`. The new guard proves every
term lies in `[-L,L]`. Consequently every reduction prefix, not just the final
sum, fits signed i64.

A term can be invariant, the counter, counter plus an invariant in either order,
or either subtraction of the counter and an invariant. For an additive term,
the invariant must lie in `[-L-counter, L-(bound-1)]`. For either subtraction,
it must lie in `[bound-1-L, counter+L]`. Invariant-only terms require `[-L,L]`.
The guard calculations themselves fit i64 under the existing counter/bound
proof, even if the source operation would overflow. A failed guard takes the
original checked loop before any source operation or store is moved.

The admitted path splits the loop into chunks no larger than the current
scheduler work budget. Its inner loop contains the original scalar assignments
and unit counter write, using the whole-interval arithmetic proof. It polls at
each chunk boundary and resets the work budget. The last short chunk may poll
earlier than the original loop; source scheduling order is not strengthened.
Every original store and its evaluation order remain in place. Hidden term
scratch is reused for the chunk endpoint only after per-term checking becomes
unnecessary. No AST evaluator, nominal carrier or copied aggregate participates.
Before any asynchronous spawn, the ordinary loop remains selected.

`Futures.poll` retains bounded work checks, but requests a virtual-thread yield
only after a one-millisecond per-thread time budget expires. Explicit public
`future_yield()` behavior is unchanged. Very short CPU workers can finish within
that time budget; an unbounded source loop still gives other runnable tasks an
opportunity to progress. Task identity, cancellation, Future publication and
blocking filesystem behavior remain unchanged.

Ninety executable cases compare every observable scalar prefix against an
independent arbitrary-precision oracle. They cover six term shapes, reversed
conditions, empty and negative-start ranges, chunk boundaries, signed extrema,
term overflow and accumulation overflow. The shared fixture checks six results
in both Go interpreters and the JVM. A reversed upper-guard mutation builds and
runs, but fails the same fixture numerically; this demonstrates the guard is
needed. A single-carrier peer-progress control passes on the candidate and fails
on the explicitly ineligible no-poll compiler. Earlier draft parser/import/Go
async-context failures remain in the raw logs.

Two initial full Go treewalker runs exposed a timing-sensitive cancel-status
assumption in `12_21_future_payload_abi`. The fixture now accepts Pending or
Cancelled after a best-effort request, explicitly observes the value, then
requires final Cancelled and both alias cancellation Errors. Expected output is
unchanged. The complete JVM and both Go suites pass on that frozen correction.
Both failed runs and five earlier focused replays remain retained. Production
Go scheduling is unchanged.

Earlier worker JIT warnings cluster within the two-millisecond margin around the
end of measurement and involve virtual scheduler parking. The timing harness
now prewarms a nonblocking carrier hold and holds its carrier for 20ms after the
last sample before its existing sleep. The hold is outside every timed call;
program inputs, Go code, checksum, source warmup counts and the clock margin are
unchanged. A fresh parent-compiler worker control uses the same harness, keeping
its old unqualified record immutable. Any actual measured-phase compilation or
invalidation still prevents qualification.

The combined early diagnostic is about 0.54ms against Go's 0.61ms. This is not a
qualified performance claim. The selected source and package discovery are frozen through the complete JVM
suite and independent quiet cohorts with recursive JIT-phase checks. Final
results below supersede that early diagnostic without reclassifying it.
Full v12 and universal warmed runtime within 1.02 times native Go remain open.

The compiler now emits guarded chunks for private signed-i64 reductions.
Whole-loop interval proofs remove inner arithmetic checks only when every prefix
is safe. Original scalar stores and evaluation order remain; failed guards use
the checked JVM loop. Chunk boundaries retain bounded scheduler polls, and a
one-millisecond virtual-thread budget avoids remounting short CPU workers.
General spawn still uses virtual threads. No benchmark or nominal-type rule is
introduced.

The coordinated 64-worker workload now measures 0.912142x
native Go (phase_clean). A fresh preceding-compiler control
using the same teardown guard measures 3.402634x
(unqualified); its historical unqualified record is unchanged.
Of twelve selected windows, 12 are phase-clean and 12 meet every cohort
and the upper descriptive interval limit of 1.02. All 270 benchmark inputs are
unchanged. The remaining 96 checksum rows have no inherited speed qualification.

Full JVM short passes (778.413s,
2270 pass events). Both fresh strict Go suites pass
(221.592s treewalker, 211.460s bytecode;
3261 pass events each). All 108 checksum workloads,
twelve boundary-count controls, ninety arithmetic-prefix cases and the six-line
shared fixture pass. A reversed guard mutation fails numerically; the no-poll
control fails single-carrier peer progress. Frozen rebuilds are byte-identical,
scoped vet passes and every passing leaf test takes less than one minute.

Two earlier Go treewalker runs retained a cancel-status failure. The existing
Future payload fixture assumed an immediate Cancelled state after a request.
Its two static/dynamic checks now accept initial Pending/Cancelled, then require
Cancelled after explicit value observation, preserving both alias Error checks
and every expected output line. Production Go behavior is unchanged. The final
full suites use this corrected fixture; all failed runs remain retained.

Conservative source compatibility is 457/479. Of the preceding 478 fixtures,
477 retain their source, expectation and reviewed status; only the documented
cancellation fixture source changes, with its oracle/status preserved.
Nine compile failures, three output mismatches and ten unverified diagnostics
remain. All 227 normative heading reviews are unverified, and the root runner
retains three historical spec-fingerprint failures. The specification and
external runtime inputs are unchanged. Full v12 and the universal warmed 1.02
native Go target remain unmet.

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-reduction-chunks.md).

## Affine reductions before polling activation

The partial-callable checkpoint exposes a separate arithmetic miss. Constructing
a callable result can complete child-first without enabling task polling. Its
subsequent private reduction consequently used the checked scalar fallback,
despite satisfying the existing whole-prefix proof. Diagnostic JFR samples put
1003/1023 samples in that arithmetic worker.

For a private i64 counter plus/minus an invariant offset, the compiler now lets
the existing interval guards select the proved chunk loop before polling is
enabled. The proof, original scalar stores, checked fallback and chunk-boundary
polls are unchanged. Bare counters and invariant-only terms keep their existing
selection policy. This decision follows primitive expression shape, with no
nominal-type or workload-name condition.

The arithmetic-prefix test shares an independent BigInt oracle across two
contexts: a live blocked task enables polling, and pure partial construction
leaves polling inactive. Each context checks 102 cases, including empty loops,
chunk boundaries, offset/accumulator overflow and the interval-bound boundary.
The existing single-carrier peer-progress test still checks scheduler fairness.

The first implementation is sealed at `/var/tmp/able-graal-reduction-qualified2`:
all 1218 JVM roots pass or skip, with 2576 passing leaves; all 122 checksum rows
and 120 count controls pass. Eight completed primary windows contain forty
JIT-clean phases. Seven qualify, including partial callables at 0.144163x Go;
overload callbacks miss at 1.153518x. Seven later planned windows never started
after the next general proof improvement was identified. Every completed
observation is retained. The preceding 1.692417x partial-callable miss remains
sealed in the spawn-preparation record.

## Unrelated deferred bodies and private locals

Lambda/function syntax formerly rejected a loop proof even when the deferred
body could not access its private counter, bound or accumulator. Capture slots
already reject escaping locals. An additional conservative syntax check now
rejects references to the relevant loop bindings before skipping a deferred
body's writes. Lexical resolution gives distinct names to distinct bindings.
Iterator, spawn, nested-loop and control-transfer barriers remain unchanged.
No nominal type or callable name participates in this selection.

The independent callback-prefix oracle checks overflow before either the term
or accumulator is committed, callback counts and final counter values. Adversarial
callbacks mutate the counter, accumulator or bound. Compound assignment retains
the existing RHS-first behavior: an RHS that sets the accumulator to i64 maximum
must still overflow on the subsequent addition. The initial test draft incorrectly
expected the earlier accumulator value; the corrected test agrees with the
existing assignment regression and changes no assignment lowering.

The first syntax-only prototype failed the existing closure-boundary unit test.
The revised syntax guard passes that test without changing its expectation.
A separate three-cohort pilot measures 0.115603x Go; that is diagnostic only.
Full checks and all fifteen fresh primary windows completed at
`/var/tmp/able-graal-private-lambda-qualified2`, as recorded below; neither
predecessor's timing scores transfer to this compiler.


## Qualified checkpoint and portable concurrency observations

The selected compiler `defeae12f33432c1e21005f9ddc4b9e73f19400f4e874eb94be59f5d623a3644`
passes all 1220 JVM roots and both full strict Go suites. Twelve of fifteen fresh
windows qualify; all fifteen mean ratios meet 1.02. Partial and overload
callbacks measure 0.141331x and 0.126896x Go. Wrapped-await cohort limits and two
worker JIT phases remain visible failures. All 122 checksum rows pass; 107 remain
untimed. Full v12 and universal performance remain unestablished.

The old async-combination and fairness fixtures assumed a specific queue order.
Their revised channel handoffs preserve every output line while ordering the
observations explicitly. Cancellation waits for entry and cleanup. Both full Go
modes, 120 three-runtime repeats and sixty additional JVM fixture runs pass.
Nested handoff drafts still hang in both Go CLI modes while completing on the
JVM; the selected main-level handoff and buffered cancellation path avoid that
reference-runtime defect. Those drafts remain evidence for follow-up, not a JVM
restriction. No scheduler implementation or stdout oracle changed here.

Six paired diagnostic controls demonstrate required static/target rejection
rather than missing features; compatibility classifications remain conservative.
The original float fixture's `0.0 / 0.0` must raise by §6.3.2. A valid NaN control
uses fractional power and supplies empty-map type arguments. Preserve negative
sources and valid controls before changing legacy expectations or language rules.

Final record: [private loop callbacks](../docs/perf-baselines/2026-11-03-graal-private-loop-callbacks.md).
