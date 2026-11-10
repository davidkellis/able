# Checked assignment stores and Future results

Date: 2026-11-04
Status: selected; full v12 and universal warmed 1.02x remain open

Dynamic source now returns a diagnostic Error when a simple assignment cannot
satisfy a known field or explicitly declared binding contract. The destination
retains its previous value. This extends the open-field correction to native
known-layout fields and typed locals, parameters, captures and module globals.
Successful assignments return the converted value, as required by §5.3.

The compiler stages the RHS once and uses a generated conversion helper with
the existing nominal projection machinery. The helper catches only the internal
AssignmentMismatch marker and returns an Outcome. On success the caller unpacks
the native value and commits the store; on failure it returns the diagnostic
Error. Keeping the exceptional conversion edge in a separate method preserves
existing JVM operands, including arguments and array elements already evaluated.
Field conversion, including required Future observation, precedes receiver
evaluation. Operand, task and invocation exceptions keep their raised channel,
identity and payload. Ordinary casts, arguments and returns retain their
existing boundary behavior.

Provably compatible stores keep contextual inference and direct native stores.
Empty arrays and unannotated lambdas still receive the destination context.
Binding contracts use resolved lexical identifiers, so a typed binding does not
constrain an unrelated shadow or prevent unannotated dynamic storage changing
type. Direct dynamic calls in typed declarations use existing staged assertions;
unions containing void retain the pre-existing conversion policy. A Never RHS
on a known field keeps its control transfer. No special nominal name, container,
benchmark or interpreter callback was added to lowering.

Assignment results also need the existing semantic outcome marker. Without it,
postfix ! or an or handler can implicitly observe a successfully assigned Future
instead of inspecting the assignment's value-or-Error result. Both open-field
and staged checked results now retain Future handles. The intermediate compiler
prints assigned and then times out on the original gated pending-Future probe;
the selected compiler reports Pending, releases the task and receives 7. Nine
controls cover known/open fields and bindings with !, typed ! and or.

Both Go modes now return their existing binding mismatch diagnostic without
storing through named or captured bindings. The shared fixture covers fields,
captures, globals, parameters, converted successes and raised operands. Some
bytecode pre-location conversions remain outside this correction; do not infer
complete assignment parity from these paths.

## Validation

Full JVM: 1286 passing roots, 2929 passing terminal tests and two terminal skips;
maximum terminal duration 25.70s. Both full strict Go modes pass 3236 terminal
tests with three skips each; maxima 40.94s and 29.71s. Frontends pass 828 terminal
tests, including all 473 checker tests. Fifty affected native Go compiler tests
pass. Final scoped vet passes. Terminal counting excludes every ancestor of a
nested test, not just its immediate parent; every individual test is under a
minute. The final three-file JVM correction leaves the independently completed
Go interpreter, frontend, fixture and native compiler inputs unchanged.

Corpus: 482/501. All preceding 500 sources, oracles and statuses are unchanged;
the nine compilation failures and ten diagnostic cases remain. The 227 numbered
normative reviews remain incomplete. All 126 short checksum workloads pass with
252 warmup and 1260 sample payloads. All preceding 330 benchmark inputs are
unchanged; the new four-input checked-store workload brings the scope to 334.
Short timings remain unranked. The root wrapper retains three historical spec
fingerprint failures. The prior full native Go compiler audit and its four known
failures were not repeated. No historical evidence was rebased.

Compiler 92d498298c40b1e7547ca42224b2f7cbe7b250bd53ee06d558b61fffebcd5380
matches a cold frozen rebuild byte-for-byte. All 5556 live/frozen source inputs,
formatting and changed-code size checks pass. No spec, AST, parser, canonical
stdlib, archived stdlib or frozen workspace source changed in this correction.
Superseded compiler builds, invalid test drafts and failed diagnostic setup are
retained separately.

## Performance and limits

Five of six base windows qualify on the selected compiler: Future polling
0.135268x Go, field writes 0.187049x, returned open-field mismatches 0.219366x,
result propagation 0.619343x and wrapped await 0.835299x. All five cohorts and
descriptive interval upper bounds meet 1.02, with Graal-compiled guest methods
before timing and no overlapping whole-phase JIT activity.

Checked field/local failures plus successful increments average 0.600979x in
the base window, but one cohort is 2.154267x and its interval misses. A single
3.564974ms JVM sample strongly affects that 100-sample cohort; a different native
cohort also contains a 5.270464ms call. Neither sample is discarded. A separately
declared longer window uses 200000 excluded JVM warmups and 10000 samples per
cohort and qualifies at 0.346004x, interval [0.283936, 0.407535]. The base window
used 20000 warmups and 100 samples. The unchanged harness's periodic hold follows
each samples records, so its frequency changes too. This is a measurement study,
not evidence of a compiler speedup or a replacement for the retained miss.

All seven selected-compiler windows remain: six qualify and all 35 phases are
JIT-clean. All 4453500 excluded warmup and 304000 sample payloads match. An
earlier intermediate compiler has six additional retained windows, including
an await cohort/interval miss; those scores do not transfer. Normal host activity
is allowed, with no quiet-host admission or outcome-based sample deletion.

Virtual ThreadMXBean allocation values are -1, not zero. A separate JFR recording
retains 10000 successful checksums, sampled FieldValue/MessageError allocations
and GC pauses, with ThrowableTracer frames in allocation stacks. Instrumented
execution averages about 543us per call and differs materially from the ordinary
windows. Sampled weights are estimates and this recording cannot identify the
cause of the earlier uninstrumented pause. Retain this profiling limitation and
investigate exception construction under instrumentation before making allocation
claims.

## Next work

Complete remaining indexed/compound and pre-location checked conversions and
dynamic declaration/inference contexts with explicit order and failure-channel
controls. Extend contextual spawn, generic Apply and retained value inference;
complete dynamic generic exports and repeated-eval ownership/reuse. Review all
normative sections and the retained corpus cases. Qualify the remaining checksum
workloads and representative concurrent, IO and host applications on the selected
compiler. General tasks still use virtual threads; native-host progress beyond
the tested IO boundaries needs application coverage.

General coercion into unions containing void, inferred/top-level propagation,
nil/void implementing Error and qualified dynamic package headers remain open
language questions. This correction does not decide them. The retained bare
value-returning or-handler draft also exposes an older void-return inference
shape gap; its explicit do block control passes.

Validation: ../docs/graal-checked-assignment-stores-2026-11-04.json.
Measurements: ../docs/perf-baselines/2026-11-04-graal-checked-assignment-stores.md.
Raw evidence: /var/tmp/able-graal-checked-stores-9agwbf2j.

After checkpoint processes stopped, removed 3.66 GiB apparent (3.76 GiB allocated)
from private Go/cold/extern caches and scratch. Observed filesystem free space
increased 0.56 GiB amid other activity; that delta is not the reclaim estimate.
Sources, compilers, testmains, failed drafts, runtime classes, profiles and every
raw measurement remain. The hashed cleanup inventory is retained. Use fresh
scratch/caches for the next checkpoint and leave this evidence sealed.
