# Able Graal prototype

Current increment: Graal test-command adapter invoking the canonical testing APIs.
  Fresh JVM 230 roots/108 subtests; shared Go 41/10; all 559 corpus outcomes preserved.
  Complete pipe: 1.564199x standalone native Go; <=1.02x remains unmet.
  Canonical Spec repeat/shuffle/parallel now work on all runtimes (2026-11-09 follow-up).
  Selective-import Expectation.to: fixed by the approved type-directed method lookup (pending implementation).
  Consumer dictionaries, nominal/callable ownership and application misses remain.
  Wider void/propagation questions remain explicit; virtual threads are preserved.
  Handoff: v12/design/graalvm-test-command.md.
An earlier Array header-promotion phase remains unshipped: 3.208835x native Go with uncertain
paired gain. Fresh profiling confirms push is already inlined; 85 prototype
roots and all 540 prior corpus outcomes preserve compatibility. Actual code and
its older qualifications retain their scopes. See [phase experiment](../design/graalvm-private-array-phases.md).

Qualification harness: [TimestampedBench.java](TimestampedBench.java). Source checking: [off/warn/strict](../design/graalvm-source-checking-modes.md). Validated: [scoped generic members](../design/graalvm-scoped-generic-members.md).

Earlier checkpoint entries below retain their original compiler and workload scopes.

Generic specialization and inferred/semantic keys now retain complete callback
signatures even when JVM interfaces erase parameter details. Generic functions,
records, factories, methods and nested callbacks preserve distinct input types.
Full v12 and universal warmed 1.02x native Go remain unmet.

Full JVM short and both fresh strict Go suites, scoped vet and identical closed
rebuilds pass. Compatibility is 425/458 with all preceding 457 sources/oracles/
statuses unchanged. All 83 checksum smokes pass with 199 inputs, preserving all
197 preceding inputs; short timings remain unranked. The shared fixture checks
76 lines. The new runtime-defined callback-record workload measures 0.171212x native Go,
with a descriptive paired 95% interval of 0.169677–0.172759. All five cohorts
and the upper interval meet 1.02 on this compiler.
Current [handoff](../design/graalvm-complete-callback-keys.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-complete-callback-keys.md).
Earlier checkpoints retain their original compiler/workload scopes.

```sh
python3 -B v12/graal/bench_dynamic_callback_keys.py --compiler current=/path/to/ablegraal --warmups 10000 --samples 100 --cohorts 5 --cpu 0 --output /var/tmp/callback-keys.json
```

Equivalent complete callable signatures now bridge inferred/declared anonymous
union layouts, including nested callbacks, options/results and captured state.
Complete parameter equality prevents erased optional signatures from bypassing
conversion. Thirteen negative cases preserve invariance. Full v12 and universal
warmed 1.02x Go remain unmet.

Fresh full JVM/strict Go suites, scoped vet and identical closed rebuilds pass.
Compatibility is 424/457, with all preceding 456 sources/oracles/statuses intact.
The new common fixture checks 70 lines; all 82 checksum smokes pass with all 197
benchmark inputs unchanged. Short timings are unranked. The unchanged dynamic unit-storage workload requalifies on this compiler at
1.006429x native Go, with a descriptive paired 95% interval of
0.996328–1.016907. The other workloads do not inherit that qualification.
Current [handoff](../design/graalvm-equivalent-callable-carriers.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-equivalent-callable-carriers.md).
Earlier checkpoints below retain their original scopes.

Unannotated unit-initialized storage now retains later values, and inferred
mixed unions keep numeric primitives in native fields. Declared union ABI stays
compatible across the checked compiler versions. The runtime-defined unit-storage
workload qualifies at 0.997473x native Go (upper descriptive interval 1.006387).
Full v12 and universal warmed 1.02x Go remain unmet.

Full JVM short, strict Go reference suites, scoped vet and identical closed
rebuilds pass. Compatibility is 423/456, preserving all prior 455 sources/oracles/
statuses. All 82 checksum smokes pass with 197 inputs, including all preceding
195 unchanged. The separate existing union-payload control encounters background
build interference and remains unqualified. Current
[handoff](../design/graalvm-unit-storage-and-inferred-payloads.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-unit-storage-and-inferred-payloads.md).
Earlier checkpoints below retain their original scopes.

```sh
python3 -B v12/graal/bench_dynamic_unit_storage.py --compiler current=/path/to/ablegraal --warmups 10000 --samples 100 --cohorts 5 --cpu 0 --output /var/tmp/unit-storage.json
```

Omitted parameter types on inherent functions now specialize through the same
pipeline as ordinary functions. Explicit source type arguments remain separate
from synthesized argument types in direct, static, partial and unbound method
calls. Owner constraints, private declaration scope, Future handles, typed
results and argument effects remain preserved, including runtime-defined code.
Full v12 conformance and universal warmed execution within 1.02x Go remain unmet.

Full JVM short, both fresh strict Go suites, vet and closed rebuilds pass.
Compatibility is 422/455 with all prior sources/oracles/statuses unchanged.
All 81 checksum checks pass with 195 unchanged inputs. Existing entry payloads
match at identical paths, but runtime-generated bodies and current steady speed
are not newly qualified. Prior timing rows retain their compiler identities.
Current [handoff](../design/graalvm-method-parameter-inference.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-method-parameter-inference.md).
Earlier checkpoints below retain their original scopes.

Two existing native-speed misses now meet the warmed target: interface patterns
average 0.920728x Go and explicit interface adapters average 0.899741x Go.
A related foreign-interface control averages 0.624396x Go, with a selected/previous
interval of 0.982267–1.008233. These qualifications apply to the selected compiler
and these three unchanged workloads. Full v12 and universal warmed 1.02 remain unmet.

Full JVM short and scoped vet pass; the closed rebuild is byte-identical.
All 81 checksum smokes pass with 195 unchanged inputs. Compatibility remains
421/454 with all preceding sources/oracles/statuses unchanged. Prior strict Go
results are retained after checking exact unchanged inputs. Root historical
fingerprint failures and all remaining language/performance gaps stay open.
Current [handoff](../design/graalvm-interface-pattern-alias-checks.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-interface-pattern-alias-checks.md).
Earlier checkpoints below retain their original scopes.

Captured Future/interface/monomorphic-function bindings can change type while
preserving identity and typed observations. Common-input function alternatives
retain distinct return types and evaluate the callee/arguments in order. Full
JVM short, both strict Go interpreter suites, scoped vet and closed rebuilds pass.
Compatibility is 421/454 with all 453 earlier results unchanged. All 81 checksum
smokes pass with 195 pinned inputs. All 45 exact JVM programs pass; treewalker/bytecode agree
on 41/39 respectively, retaining pattern-shape and indirect-callee differences.

The new callable-storage primary averages 0.553878x native Go and meets 1.02 on the mean and upper interval.
Warmup is excluded; primary compilation phases and interference checks pass.
Other rows retain their original compiler scopes. Full v12, the root gate and
universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-shared-handle-storage.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-shared-handle-storage.md).
Earlier checkpoints below retain their original scopes.

Destructuring declarations/writes and initial optional/result/anonymous union
carriers now preserve shared binding identity, exact numeric widths, annotations,
atomicity and rest-array aliases. Full JVM short, both strict Go suites, scoped
vet and closed rebuilds pass. Compatibility is 420/453 with all 452 earlier
results unchanged. All 80 checksum smokes pass with 193 pinned inputs. All 52
exact JVM programs pass; Go agrees on 50, retaining two undefined-read differences.

The new pattern-storage workload averages 0.809236x native Go. Every cohort and
the upper interval meet 1.02 with clean primary compilation phases and no observed
build/test interference. Other rows retain their original compiler scopes. Full
v12, the root gate and universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-shared-pattern-storage.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-shared-pattern-storage.md).
Earlier checkpoints below retain their original scopes.

Computed writes now preserve shared mutable binding identity across closures,
branches, loops and expression contexts, with exact numeric widths and ordinary
assignment conversions. Full JVM short and both strict Go suites, scoped vet
and closed rebuilds pass. Compatibility is 419/452 with all 451 earlier results
unchanged; all 79 checksum smokes pass with 191 pinned inputs. Fifty-four exact
JVM programs pass; the Go modes retain two static checker differences.

The fresh captured-storage workload averages 0.814859x native Go. Every
cohort and upper interval meet 1.02 with clean primary compilation phases and
no observed build/test interference. Older rows retain their own compiler
scopes. Full v12, the root gate and universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-shared-computed-storage.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-shared-computed-storage.md).
Earlier checkpoints below retain their original scopes.

Large immutable string literals now use cached JVM holders with scalar-aligned
modified-UTF-8 chunks. The shared source loader reads complete lines. Full JVM
short and both strict Go suites, driver/frontend checks, scoped vet and closed
rebuilds pass. Compatibility is 418/451 with all 450 earlier results unchanged;
all 78 checksum smokes pass with 189 pinned inputs. Eleven exact programs agree
across runtimes; independent content digests and redefinition checks pass.

The fresh large-literal workload averages 0.045359x native Go and meets this workload’s target.
Its excluded warmups, primary phase review and dispersion retain their scope.
Every earlier row keeps its original compiler identity. Full v12, the root gate
and universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-large-literals.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-large-literals.md).
Earlier checkpoints below retain their original scopes.

Unary numeric unions preserve concrete widths, checked errors and floating
semantics. Declared callable arguments own placeholders independently of outer
parameters. General checked two-case switches preserve all invalid-index
fallbacks and use wide target jumps. Full JVM short, both full strict Go suites,
scoped vet and closed rebuilds pass. Compatibility is 417/450 with all prior
449 inputs/oracles/statuses unchanged; all 77 smokes pass with 187 inputs.

Fresh warmed union/callback and retained binary-union comparisons average
0.885893x and 0.890918x native Go. Every cohort and both upper intervals meet
1.02, with clean primary compilation phases. Other workloads retain their own
scope. Full v12, the root gate and universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-unary-callable-contexts.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-unary-callable-contexts.md).
Earlier checkpoints below retain their original scopes.

Anonymous numeric binary operators now use typed alternatives for varying
promotions, comparisons, shifts and DivMod. Compound reductions share bounded
proofs after ordered desugaring. JVM local loads/stores support wide indexes,
including static and runtime-defined large functions. Full v12 and universal
warmed 1.02 remain unmet. The union workload improves from 1.143748x to
1.043765x native Go and still misses; the factor-3/5 trial regresses and is
rejected. All primary runs retain their original compiler identities, excluded
warmups, cohort dispersion and compilation-phase review. Nine benchmark JARs
reproduce every entry on the final compiler. Current
[handoff](../design/graalvm-numeric-union-dispatch.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-numeric-union-dispatch.md).
Full JVM short passes (489.090s), both full strict Go suites and scoped vet
pass, and the closed rebuild matches. Compatibility is 416/449 with all prior
448 inputs/oracles/statuses unchanged; 52 exact programs agree across runtimes.
All 76 smokes pass, preserving 183 benchmark inputs and adding two.
Earlier checkpoints below retain their original scopes.

Branch and iteration-local declarations now use native typed versions. Block
results see preceding writes, and unconstrained numeric joins preserve widths.
Uniform anonymous numeric union operators use ordinary checked lowering;
named union protocols retain dispatch. Both full strict Go suites, full JVM
short, scoped vet and a closed-overlay rebuild pass. Compatibility is 415/448
with all preceding 447 inputs/oracles/statuses unchanged. All 58 exact programs
agree in three runtimes, and all 75 checksum smokes preserve 183 inputs.

The final compiler's fresh compound-local primary run averages 0.826049x native
Go with no measured-phase JVM compilation/invalidation or observed build/test
interference. All five cohort means meet 1.02; variability is retained. The
interface-pattern 1.064227 miss and root spec-fingerprint failure remain open.
Full v12 and universal warmed 1.02 remain unmet. Current
[handoff](../design/graalvm-region-local-versions.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-region-local-versions.md).
The earlier sequential checkpoint follows with its own measurement scope.

Sequential local writes now retain native slots through compound promotion,
explicit width changes, nested blocks/RHS writes and nominal rebindings. Full
JVM short, both full strict Go suites and scoped vet pass. Fresh compatibility
is 414/447 with all preceding 446 inventories/oracles/statuses unchanged. Exact
probes pass 56/56 JVM cases; six Go dynamic literal-context differences remain
visible. All 75 checksum smokes pass with 181 unchanged and two added inputs.

The new runtime-defined compound-local workload averages 0.802930x native Go
after phase-verified warmup in five alternating cohorts. Full v12 and universal
warmed 1.02 remain unmet; the preceding interface-pattern 1.064227 miss is
unchanged. Current [handoff](../design/graalvm-linear-local-versions.md) and
[dated evidence](../docs/perf-baselines/2026-10-31-graal-linear-local-versions.md).

```sh
python3 -B v12/graal/bench_local_compound_versions.py --compiler current=/path/to/ablegraal --warmups 10000 --samples 100 --cohorts 5 --cpu 0 --output /var/tmp/local-compound-versions.json
```

Timing qualification requires quiet admission, monitoring and compilation-phase
review. The earlier interface checkpoint follows with its original scope.

Checked interface patterns and required interface results now adapt erased
values through the same dictionary and foreign-bridge path as `dyn.as_interface`.
Private views, defaults, identity and consumer scope are covered. Full JVM short
and both strict Go suites pass; fresh compatibility is 413/446 with all preceding
445 inputs/oracles/statuses unchanged. All 74 checksum smokes pass, retaining
179 earlier inputs and adding two new workload/control inputs.

Full v12 and universal warmed 1.02 remain unmet. Three nullable-field speed
trials are rejected. The new pattern row averages 1.064227x native Go after
phase-verified warmup and misses 1.02; cohort uncertainty is retained.
Current [handoff](../design/graalvm-open-interface-patterns.md) and
[profiling record](../design/graalvm-nullable-field-profiling.md).

The preceding assignment checkpoint follows.

Assignment expressions now return the value after required conversions:
`x: i64 := 0; r := (x = 13_i32)` leaves both values as i64. Typed guards retain
the destination's declared type and possible Error result; fields, index setters
and interface views share the rule. Destructuring keeps its original aggregate.

Both full strict Go suites pass (209.952s/208.642s), full JVM short passes
(483.380s), complete frontend/runtime packages and scoped vet pass. Fresh
compatibility is 412/445 with all preceding 442 inputs/oracles/statuses unchanged.
Fourteen programs pass all three runtimes; all 73 checksum smokes pass with 179
unchanged inputs. Compiler/reference closed-overlay rebuilds match.

Full v12, the repository gate and the universal warmed 1.02 target remain unmet.
The root wrapper retains its historical spec-fingerprint failure. The preceding compiler's quiet 73-row run has 66 means within 1.02 and seven
misses. Warmup review remains unqualified and no score transfers through the
final checker correction. Current
[handoff](../design/graalvm-assignment-conversions.md) and
[dated evidence](../docs/perf-baselines/2026-10-30-graal-assignment-conversions.md).
The historical checkpoints below retain their own source and measurement scope.

Run the new nominal argument/result control with:

```sh
python3 -B v12/graal/bench_foreign_nominal_arguments.py --compiler current=/path/to/ablegraal --warmups 1000 --samples 100 --cohorts 5 --cpu 0 --output /var/tmp/foreign-nominal-arguments.json
```

Independent quiet admission and whole-window monitoring are required before
qualifying timings. The following material records preceding checkpoints.

Foreign nominal interface bridges preserve captured proof dictionaries, lexical
visibility, mutation, defaults, inheritance and `Self` for representable slots.
Bounded dictionary guards and typed plans keep stable calls optimizable without
retaining every consumer loader. Import visibility now links on first executed
use to an empty constant target. Both Go modes match typed local interface
assignments in their lexical scope. Final JVM/full strict Go suites and scoped
vet pass. Compatibility is 400/435; all preceding 434 inputs/oracles/statuses
remain unchanged. Original probes pass 18/18; additional probes pass 17/21,
retaining four JVM nominal/generic ABI gaps. All 71 checksum smokes pass with
169 inputs, including the unchanged preceding 164. The focused foreign-call
window measures 0.634667x native Go, with 10,000 warmup/1,000 timed checksums.
It adapts once per invocation, then makes one million typed mutable calls.
Final full-frontier attempts stop on unrelated Go builds at commands 65/3 and
remain unqualified. The earlier compiler's complete quiet window scored 58/71
with 13 misses before removing repeated import bookkeeping; it retains its own
source scope. Repeated adaptation/megamorphic/projection throughput remains
unqualified. Full v12 and universal warmed 1.02 remain unmet. Current handoff:
[foreign interface bridges](../design/graalvm-foreign-interface-bridges.md).

The preceding interface-adapter checkpoint passed 63/70 means, with seven misses
and 399/434 compatibility. Its Unicode checks and measurements retain their
original source scope in [its handoff](../design/graalvm-interface-adapters.md).

The preceding checkpoint:

Checked dynamic field reads preserve identity, logical widths, nullable/
Future/union receivers and runtime failures across erased kernel boundaries.
Typed-union patterns check erased alternatives. Fresh nil snapshots reduce
escaping-carrier cost; slower primitive-cache/truth/pattern trials remain
unselected. Both Go modes clean up terminal await protocol errors and publish
serial context once. Full JVM/strict Go suites, checker/vet, Unicode and targeted
race checks pass. Native Go results retain identical runtime/test/fixture inputs.
Compatibility is 397/432 with all 430 preceding sources/oracles/statuses intact.
All 69 checksum smokes pass with 161 inputs, retaining all preceding 155.
Exact-source Go probes pass 35/40 with five reference gaps preserved.
The final 69-workload window fails quiet admission without measurement. Field timings and qualification are in the dated evidence.
Full v12 and universal warmed 1.02 remain unmet. Current handoff:
[handoff](../design/graalvm-dynamic-open-fields-and-await-cleanup.md).

Continue heterogeneous callable/value/union/arity dispatch, dynamic nominal
interchange, namespace/protocol scope, remaining compatibility failures,
atomic multi-arm await review, static Array lookup and the 227-heading
normative review. Keep field-loop CPU cost and escaped-boundary allocation
review open. Earlier checkpoints retain their own source and measurement scope.

The preceding generic-callable checkpoint is retained below.

Wrapped generic function fields now retain priority over colliding methods,
including explicit arguments and constraint evidence absent from the JVM
signature. Partial captures preserve private specialization environments.
Result constructor inference and nested receiver planning share general fixes.
All 21 dynamic cases, three independent regressions and 42 Go CLI probes pass.
The Go reference also fixes await registration lifetime, poll/register wakeups,
task ownership and independent registration reuse. Targeted race checks and
thirty unchanged rendezvous fixture repetitions pass. Full strict Go/JVM
suites, checker/vet and Unicode pass. Compatibility is 395/430, preserving all
429 preceding sources/oracles/statuses. All 67 checksum smokes pass, retaining
152 inputs and adding three. Full v12 and universal warmed 1.02 remain unmet.
The full 67-workload window fails quiet admission without measurement; the
separate new-row five-cohort diagnostic remains unranked. Current
[handoff](../design/graalvm-generic-callable-fields.md).

The preceding wrapped-Apply checkpoint is retained below.

Wrapped Apply objects now precede colliding methods/UFCS, preserving selected
targets before arguments, partials, callable Errors, interface views and generic
owners. Both Go references match that priority. Match joins and early generic
interface field instantiation share general corrections. Fresh JVM short, both
full strict Go suites, checker/vet and Unicode pass. Compatibility is 394/429,
preserving all 428 preceding sources/oracles/statuses. All 32 new CLI probes and
66 checksum smokes pass, with 149 unchanged inputs and three appended inputs.
Two Future tests now identify their receivers with separate channels, retaining
the old race and unchanged output. General dynamic values/callables/nominal
interchange and full normative coverage remain open. Full v12 and universal
warmed 1.02 remain unmet. The full 66-row timing plan fails quiet admission;
the new workload's separate five-cohort diagnostic is unranked. Current
[handoff](../design/graalvm-wrapped-apply-fields.md).

The preceding ordinary wrapped-function checkpoint is retained below.

Runtime-defined wrapped function fields now precede colliding methods/UFCS,
retaining receiver/callee snapshots, partials and ordinary Error handling.
Matching bytecode corrections preserve fallback selection and lexical UFCS
without bypassing canonical fast paths. Fresh JVM short, both full strict Go
suites, checker/vet and Unicode pass. Compatibility is 393/428, preserving all
427 preceding sources/oracles/statuses. All 36 new Go CLI probes and 65 checksum
smokes pass; 146 preceding benchmark inputs are unchanged and three are added.
General callable-family/Apply/union/arity dispatch and dynamic nominal/value
interchange remain open. The annotated Array lookup probe returns Unknown and
does not prove method resolution. The full 65-workload warmed plan fails quiet
admission without measurement. Full v12 and universal warmed 1.02 remain unmet.
Current [handoff](../design/graalvm-wrapped-field-priority.md).

The preceding safe-member typechecking checkpoint is retained below.

The whole-program checker now distinguishes nullable captured callables from
immediate safe-call results, including residual partials and flattened returns.
Exact-source probes pass 54/56 static and 56/56 runtime-defined executions;
the remaining static pair rejects a direct array literal's size method. Fresh
full JVM/strict Go suites, checker/vet and Unicode pass. Compatibility is
392/427 with every preceding source/oracle/status preserved. All 64 fresh
checksum smokes pass with 146 unchanged inputs. The full warmed window checks
640,000 warmup / 113,000 timed results but loses qualification to unrelated
activity after admission; raw 57/64 is diagnostic only. Full v12 and universal
1.02 remain unmet. Start with the current
[handoff](../design/graalvm-safe-member-typechecking.md).

The preceding bound-member checkpoint is retained below.

Safe bound-member values now use ordinary capture after the nil check, covering
generic/interface methods, UFCS, partials and void callables. Contextual factory
receivers share ordinary inference, and void callable results use Unit through
hash/generator bridges. The corrected full JVM suite passes, with strict Go
suites/checker results retained against unchanged reference/fixture inputs and
fresh corrected vet/Unicode checks. Compatibility is 391/426 with all preceding
sources/oracles/statuses preserved. All 64 checksum smokes pass with 146 inputs;
qualified timing failed idle admission without measurement. All 28 new dynamic
Go probes agree; 12/28 static probes pass, retaining nullable callable checker gaps. Full v12
and universal 1.02 remain unmet. Start with the current
[handoff](../design/graalvm-safe-bound-members.md).

The preceding safe-call checkpoint is retained below.

Safe method calls now reuse ordinary resolution after the nil check, covering
void, Result, generic interfaces, UFCS, partials and contextual arguments. Full
JVM short, strict Go suites, checker/vet and Unicode pass. Fresh compatibility
is 390/425, retaining every preceding source/oracle/status; all 63 checksum
smokes pass with 143 unchanged inputs. A legacy test now handles the safe call's
nil alternative explicitly without changing its oracle. All 28 dynamic Go
probes agree; three whole-program checker gaps remain distinct. Qualified
timing failed idle admission without measurement. Full v12 and universal warmed
1.02 remain unmet. Current
[handoff](../design/graalvm-safe-member-calls.md).

Or handling now follows the maintainer's returned-values-only decision in both
Go runtimes and Go AOT lowering; raised exceptions propagate to rescue. The
spec explicitly states that rule. Full strict Go suites, checker/vet, Unicode
and no-fallback AOT regression checks pass. The JVM binary is unchanged, retaining
its full suite and safe callable-field support. Composite compatibility is
389/424, preserving every preceding exec source/oracle plus one new case.
All 143 benchmark inputs are unchanged, retaining the 63 checksum smokes.
Qualified timing still failed idle admission. Full v12 and the universal warmed
1.02 limit remain unmet. Start with the
[current handoff](../design/graalvm-or-returned-values.md).

The preceding indexed-outcome checkpoint is retained below.

Native indexed reads/writes now retain inspectable Result values, with RHS write
results and compound getter Error short-circuiting. Scalar/affine/packed storage,
handled Future receivers, dynamic method checks and false/nil truthiness have
coverage. The validated compiler/test changes are selected in the working tree.
The selected compiler's canonical audit passes 380/419; all 60 workload checksum
smokes pass. Proven local String lengths retain caching through outcomes and
terminating handlers. JVM short/vet and focused checks pass; the paired warmed
diagnostic improves both String-array workloads but remains unranked.
Fresh qualified performance remains pending. Full v12 and the universal 1.02 limit
remain unmet. See [current handoff](../design/graalvm-native-index-outcome-values.md).

Current declaration check and spec correction: [interface contract check](../docs/perf-baselines/2026-10-29-graal-interface-method-contract.md).

Current measurement supplement: [warmup comparison](../docs/perf-baselines/2026-10-29-graal-steady-warmup.md).

Preceding performance checkpoint: uniform converted-result guards for signed floating casts,
including inlined producers hidden behind identifiers. See
[handoff](../design/graalvm-float-result-guards.md) and
[evidence](../docs/perf-baselines/2026-10-29-graal-float-result-guards.md).
The [indexed propagation checkpoint](../design/graalvm-native-index-propagation.md)
remains frozen evidence of the preceding semantic change.
The indexed outcome changes supersede that checkpoint's remaining native array
inspection/write gap. General erased/dynamic operations, scheduler and other
language gaps remain open. Broader older-backend/ledger/stdlib failures and
package timeouts remain recorded.

The recursive-result, finite-callable and paired-reduction checkpoint is retained.

That preceding checkpoint's compatibility remains 376/416 with its frozen canonical library and
363/416 with the older library, preserving every preceding input, oracle and
pass. The fresh quiet 60-workload window passes 56/60 means at <=1.02 times
native Go. All 600,000 excluded warmup and 109,000 timed checksums match; all
134 preceding frontier inputs, native controls, windows and flags are unchanged.
The four misses are float arithmetic (1.073731x), spawn handoff (1.194770x),
recursive quicksort (1.213325x) and await (1.022657x). Mixed/source-backed scalar
context pass at 0.892982x/0.903825x Go. Preserve the earlier 54/60 combined-window
and 53/59 warmup records. Full v12 and the universal native Go limit remain unmet.

Full JVM and both full Go interpreter packages, checker/vet, eight checked and
verified source fixtures and all 1,093 Unicode cases pass. Preserve the root
ledger failure, repeated cancellation failures and all seven frozen candidates.
Start with the [handoff](../design/graalvm-local-recursive-results-and-finite-callables.md)
and [baseline](../docs/perf-baselines/2026-10-29-graal-recursive-results.md).
The [preceding lexical UFCS checkpoint](../design/graalvm-lexical-ufcs.md) remains
immutable evidence of the previous scope and unaccepted performance admission.
The [preceding unbound method checkpoint](../design/graalvm-unbound-method-values.md)
is retained.

The preceding text checkpoints are preserved below.

Native grapheme length, direct/held iteration, remaining size and empty split
share extended Unicode boundaries. All 1,093 official Unicode 16 cases pass;
byte snapshots and dynamic redefinition have coverage. Private literal/copy
String arrays now carry exact UTF-8 sizes without repeated byte scans,
preserving source callbacks, bounds, effects and escape rules. Canonical source
grapheme stubs and erased iterator size remain recorded failures. Final JVM
short/focused, both full strict Go packages and vet pass. Conformance remains
351/395 ported and 343/395 compiler-only, preserving all 395 inputs and passes.
The root wrapper retains its ledger failure. The quiet window passes 48/56
means with 8 misses, every 120,000 warmup / 105,000 timed checksum valid
and all previous comparison inputs unchanged. Text arrays take
0.775113x / 0.342155x Go; the paired trial
also improves all cohorts. Handoff:
[native grapheme/text-length handoff](../design/graalvm-native-graphemes-text-lengths.md).

The preceding metadata checkpoint is preserved below.

Warmed file metadata now preserves fresh filesystem observations while caching
only lexical path conversion and using the Linux native stat boundary. The
quiet window passes 32/52 means with 20 misses; metadata averages 0.979959x Go,
and all 112,000 warmup / 101,000 timed checksums match. Both conformance matrices
retain all inputs/passes at 348/394 (ported) and 340/394 (compiler-only). JVM
short/vet pass; Go/reference sources match the preceding strict-tested snapshot.
Full v12 and universal 1.02 remain unmet. Current evidence:
[metadata handoff](../design/graalvm-filesystem-metadata.md).

The preceding host checkpoint is preserved below.

Filesystem/temp/process/terminal Java adapters now use strict core host values
and explicit Able records. General outcome equality, namespace constructors,
closure declaration context and kernel method function exports have coverage.
Linux native capabilities preserve exact process status, cooperative pipe IO
and file-open flags. Conformance is 348/394; compiler-only conformance on the
preceding OS library is 340/394, preserving all 392 previous inputs / 340 passes.
JVM short/vet, both strict Go packages, focused fixtures and checked CLI modes
pass. Platform and semantic gaps remain. Current evidence:
[filesystem/process/terminal handoff](../design/graalvm-filesystem-process-terminal.md).
The quiet window passes 31/52 means with 21 misses; all 112,000 warmup /
101,000 timed checksums match. Filesystem metadata averages 1.139728x Go.
Full v12 and universal 1.02x native Go remain unmet.

The preceding OS checkpoint is preserved below.

OS arguments/exit and canonical Java OS/core stream adapters now use strict core
host values and explicit Able IOError constructors. Static and dynamic code
share process state; Go host/fallback selection is order-independent. Final
conformance is 340/392 with all 337 preceding passes preserved. The compiler-only
run remains 337/392; the extra passes require the separate canonical library
port. Full v12 and universal warmed 1.02x native Go remain open. Current evidence
and source selection: [OS/IO handoff](../design/graalvm-os-io-host-boundaries.md).

The preceding constructor checkpoint is preserved below.

Explicit constructor interfaces now bind Self applications through shared
nominal translation, with demand-driven methods, selected obligations and
checked override constraints. Generator sentinel identity follows the Iterator
declaration. Canonical conformance is 337/391, retaining every preceding input
and pass; JVM short/vet and both strict Go packages/CLIs pass. Full v12 and the
native speed requirement remain open. The final quiet window passes 31/50 with
nineteen misses; the new constructor pilot takes 0.867414x Go. All 108,000 warmup
and 99,000 timed checksums match. The preceding 49-row subset remains 30/49.
See [the constructor handoff](../design/graalvm-constructor-interfaces.md).

The preceding raw-kernel checkpoint is retained as historical evidence.

Raw channel/mutex kernel calls and await helpers now use the typed runtime with
shared semantic payload transport and checked contexts. Both full strict Go
packages, checked CLI modes and JVM short/focused/vet pass. Canonical conformance
is 334/390, preserving all 389 preceding inputs and 331 passes. Typed/raw handle
interchange, canonical concurrency error payloads, general erased interface calls
and host IO remain incomplete. The final quiet 49-workload window passes 30/49, with nineteen misses. Raw
channel transport is 1.005797x native Go; all 106,000 excluded warmup / 98,000
timed checksums match. All cohorts and whole trials remain visible. See [the raw-kernel handoff](../design/graalvm-raw-kernel-sync.md).

The preceding Error payload checkpoint is retained below as historical scope.

Error.value now preserves original nominal payloads, aliases and live fields
through rescue/rethrow. Host errors without payloads and safe access on an
absent Error return semantic nil. Canonical standard error declarations share
the runtime classes after provider/ABI proof, including across dynamic loaders.
Both strict Go reference packages, checked CLI modes and JVM short/focused/vet
checks pass. Canonical conformance is 331/389, preserving all preceding inputs
and passes; full v12 and native-Go parity remain incomplete. Raw Channel/Mutex
kernel calls, canonical stdlib Java IO/adapters and general erased calls remain
open. See [the payload handoff](../design/graalvm-error-payloads.md).
Fresh warmed timing passes 29/48; nineteen rows exceed 1.02x Go. All 104,000
excluded warmup and 97,000 timed checksums match. The later unsigned error-message
correction regenerates all 298 benchmark JARs with identical entry contents. No optimization
gain is attributed to the semantic work or timing variation.

Java host externs use direct JVM calls, strict core conversions, recursive
array copies and opaque IO/process primitives. Display/Clone/Eq/Hash preserve
host identity; blocking externs remain excluded from eager spawn proofs. See
[the host boundary](../design/graalvm-java-host-externs.md) for its scope.

Use `prelude java` for Java imports/package-level helper types and `extern java`
for concrete core signatures. A Java body overrides a matching Able fallback;
other target bodies are ignored. The backend requires `javac` (selected with
`ABLEGRAAL_JAVAC` when needed) and packages compiled adapters into the output JAR:

```able
extern java fn checked(value:i32)->!i32 {
  if (value < 0) throw host_error("negative value");
  return value + 1;
}
fn main() { print(checked(41)) }
```

Java mappings, including unsigned widths and nullable/unit values, are specified
in [section 16](../../spec/full_spec_v12.md#16-host-interop-target-language-inline-code).
Non-core nominal signatures need explicit adapters. Runtime-defined and
source-backed dynamic packages cannot declare extern bodies.

Expected future values now convert across unlike alternatives and Option/Result
carriers without forcing accepted handles or unselected tasks. Captured aliases,
original failures, resolved Error values, void and cancellation retain their
semantics. Both Go modes also preserve serial nested-call stacks across channel,
await and yield suspension. JVM short/vet and both full strict Go packages pass;
canonical conformance is 328/387 with every preceding input/pass preserved.
The root wrapper retains its historical ledger failure after 387 fixtures.
All 298 static/runtime JARs for the unchanged 48 workloads recompile to identical
entry contents. Keep the preceding 27/48 timing and twenty-one misses as
historical; this semantic change claims no new timing or speedup. Full v12 and
universal 1.02 remain unmet. See
[the future value handoff](../design/graalvm-future-value-views.md).


Conditional nominal tail consumption now keeps the resolved consumer in each
original conditional arm, retaining conversions, cleanup, aliases, private
interface choices and diagnostic locations. JVM short/vet, a frozen matching
rebuild and both full strict Go packages pass. Canonical conformance is 325/384,
with all preceding inputs/passes preserved. The reference bytecode nominal fast
paths now inspect interface payloads. The root wrapper retains its historical
ledger failure after 384 fixtures. The final warmed window passes 27/48,
with 21 misses and all 104,000 excluded warmup / 97,000 timed checksums
matching. Closed/open pattern pilots take 0.811909x / 0.801309x Go.
Paired prototype trials improve all five cohorts at 0.801529x / 0.796225x Go;
keep them separate from the final window and all prior misses. Diagnostic JFR
records no allocation events after the change; it cannot prove exact zero
allocation. Full v12 and universal 1.02 remain unmet. See
[the conditional nominal tail handoff](../design/graalvm-conditional-nominal-tails.md).


Open-interface field patterns now use generated nominal projections, runtime
semantic leaf guards and captured formatting dictionaries. Generic payloads,
nested tests, guard mutation, snapshots and separately compiled error types
pass. Both Go helpers now unwrap interface values for struct shapes. Final JVM
short/vet and both full strict Go packages pass; canonical conformance is
324/383 with every preceding input/pass preserved. Keep formatter candidate
42b679ca and its matching rebuild/counterexample. The root wrapper retains its
ledger failure after 383 seeded fixtures. Full dynamic values, nominal/proof
transport, Error payload provenance and general open operations remain partial.
The fresh warmed window passes 28/48, with twenty misses and all 104,000
excluded warmup / 97,000 timed checksums matching. Closed/open pattern pilots
take 1.843965x / 1.989011x native Go. The coalesced guard trial is rejected:
its paired mean is 0.5015% slower. Keep the complete window, rejected trial
and diagnostic nominal-allocation observations. Full v12 and universal 1.02
remain unmet; no optimization gain is claimed. See
[the open-interface field handoff](../design/graalvm-open-interface-fields.md).

Unnamed struct patterns now match multiple closed nominal union alternatives,
including generic/positional layouts, nested tests and captured whole fields.
JVM short/vet and both full strict Go packages pass. Canonical conformance is
321/382, preserving all preceding inputs/passes; the root wrapper retains its
ledger failure after 382 fixtures. The preceding 94 benchmark JAR entry
contents are identical: retain their historical 26/46 timing result. The new dynamic
structural-pattern pilot takes 1.847909x native Go, with all 2,000 excluded
warmup / 1,000 timed checksums matching. Accumulated evidence covers 47 programs
with 21 misses; this is not a fresh combined timing window. Full v12, open
interface shapes/payloads, remaining runtime/ABI work and universal 1.02 remain
open. See [the closed-union pattern handoff](../design/graalvm-closed-union-struct-patterns.md).

Forward factory fields/assignments, empty match arms and typed kernel arguments
now share concrete expected contexts, preserving resolved types and guard/
argument scope. The unchanged List/Vector and concurrency-library fixtures
pass; canonical conformance is 320/381 with every preceding input/pass preserved.
JVM short/vet, native Go parity table, a matching frozen-source rebuild and both
full strict Go packages pass. The root wrapper retains its ledger failure after
381 fixtures. Keep rejected context candidate 58d409a9, its before/after probes
and first whole timing window. The corrected compiler passes 26/46 unchanged
warmed workloads, with twenty misses. All 100,000 excluded warmup / 95,000 timed
checksums match. String is 0.837815x native Go; await's 1.029931x miss stays
counted. No speedup is attributed to this semantic fix or timing variation. Full v12, 35 compile errors, diagnostics/setup/output cases, normative
review and universal 1.02 remain open. See
[the factory-context handoff](../design/graalvm-forward-factory-contexts.md).

Refutable assignments now retain runtime mismatch results, atomic updates and
undefined fresh bindings, including loop captures. Two original compile
failures and two new shared fixtures pass; canonical conformance is 311/378,
preserving every preceding input/pass. JVM short/vet, a matching frozen-source
rebuild and both full strict Go interpreter packages pass. The root wrapper
retains its performance-ledger failure after 378 fixtures. General uninitialized
type inference, reference parity findings, 41 compile gaps and the normative
inventory remain open. See
[the assignment handoff](../design/graalvm-refutable-assignment-planning.md).
The final warmed window passes 27/46 unchanged programs with nineteen misses;
all 100,000 warmup and 95,000 timed checksums match. String takes 0.827802x Go.
Keep both rejected proof candidates and their timing windows. This semantic
fix carries no optimization-gain claim; full v12 and universal 1.02 are unmet.

Primitive UTF-8 snapshots now preserve ownership and strict behavior while
removing proven unnecessary decode/encode work. Final String timing is
0.816825x native Go; a separate paired test is 0.832116x Go and 0.437159x the
preceding JVM, improving every cohort. The unchanged 46-row corpus passes
27/46; nineteen still miss. Canonical conformance is 307/376 with every prior
input/pass preserved. JVM short/vet, a matching rebuild and both full strict Go
suites pass; the root wrapper retains its ledger failure after 376 fixtures.
Keep the rejected JDK slowdown and source-scope purity bug. Full v12 and
universal 1.02 remain unmet. See
[the UTF-8 handoff](../design/graalvm-utf8-snapshots.md).

Source-backed dynamic packages now load at use through the canonical resolver,
then publish direct typed targets. Repair/retry, concurrent first calls,
state/privacy, original entry context and redefinition pass JVM/Go checks.
Canonical conformance is 306/375 with every preceding input/pass preserved.
Fresh timing passes 25/44 unchanged frontier rows. The preceding scalar pilot
and new source-backed variant miss at 1.456945x / 1.430407x native Go: 25/46
overall, with all checksums valid. Await's primary 1.020034x miss stays counted;
its separate paired repeat does not replace it. Full v12, 43 compile gaps,
normative review and universal 1.02 remain open. The root wrapper retains its
ledger failure after 375 fixtures. See
[the source-backed package handoff](../design/graalvm-source-backed-dynamic-packages.md).

Primitive dynamic calls now accept String/bool/f32/f64 and signed integer
widening, with typed results and direct formatting/discard consumers that
relink on redefinition. JVM/Go checks pass; canonical conformance reaches
304/374 with every preceding pass preserved. General dynamic values,
source-backed loading, 43 compile failures and full normative review remain.
Fresh timing passes 26/44 unchanged rows; a separate mixed-scalar pilot misses
at 1.511008x native Go. Combined: 26/45, with every warmup/sample checksum valid.
The root wrapper retains its existing ledger failure after 374 seeded fixtures.
See [the dynamic scalar handoff](../design/graalvm-dynamic-scalar-boundaries.md).

Shared kernel discovery now keeps unrelated explicit module roots from hiding
`able.kernel`. Full JVM/Go checks and canonical 302/373 pass. All 88 generated
parent/dynamic JAR entry sets match the measured array compiler; no new timing
is claimed after this import-only correction. See
[the kernel-discovery handoff](../design/graalvm-kernel-discovery.md).

Active work: proven local integer-array progressions now pass 26/44 warmed
performance workloads, up from 24/44. All workloads compile and every checksum
matches; 18 still miss 1.02. Canonical conformance remains 302/373, with 46 compile
failures and full normative review open. Separate paired array ratios are
0.827176x and 0.499951x native Go. See
[the array handoff](../design/graalvm-affine-local-arrays.md).

Checked f32 conversion, canonical math boundaries and nominal
Error-union formatting pass JVM/shared checks. The corrected canonical stdlib
root passes 302/373, preserving all preceding inputs/passes; 46 compile failures
and full normative coverage remain. The accepted float pilot is 1.190569x native
Go, still above 1.02. The complete 44-workload comparison retains every
earlier setup failure and checksum. See
[the float/math handoff](../design/graalvm-float-casts-and-math.md).

The preceding guarded argument specialization gives a copied loop body its
observed primitive argument as a JVM constant. Effects, identity, checked
semantics, diagnostics and redefinition pass JVM checks. Conformance remains
265/373 selected and 301/373 canonical. Fresh timing improves all seven sampled
rows over the preceding JVM; arithmetic is 0.804976x native Go and array
1.077463x. Six rows still miss 1.02. Varying-input and broad comparisons remain
open; no aggregate 44-workload or full-v12 pass is claimed. See
[the argument-profile handoff](../design/graalvm-argument-profiles.md).

Contextual float literals and native Go AOT now pass the same 17-case fixture,
including IEEE rounding and negative zero. The new weighted float pilot still
misses 1.02. See [the float handoff](../design/graalvm-float-literal-contexts.md).

Run the complete current performance corpus with:

```sh
ABLE_HOME=/path/to/controlled/able-home python3 v12/graal/bench_frontier.py \
  --compiler /var/tmp/ablegraal --output /var/tmp/graal-frontier.json
```

Each of the 44 existing workloads runs separately against its native Go control.
The report retains failures and artifacts and checks excluded warmup checksums
as well as timed samples. The longer fixed await window is recorded explicitly.

The immutable [await readiness checkpoint](../design/graalvm-await-readiness.md)
retains canonical import routing, primitive channel storage and private arm
snapshots. Earlier prototype-import timings remain separate evidence.

The earlier compact primitive integer arrays and byte-backed
UTF-8 bridges pass JVM/shared correctness checks. Repeated corpora pass 251/365
selected and 287/365 frozen/corrected canonical. A fresh 39-row comparison with
200 excluded warmups, 100 timed samples and five alternating cohorts passes
14/39; 25 miss. String is 15.3% faster than the preceding JVM but remains
2.080073x native Go. The earlier 50/10 scorecard (17/39) and all misses remain
separate evidence. All regular GC costs and native controls are retained.
Full v12 and universal 1.02 remain unmet. Raw-slot nil semantics, dependent/runtime
proof contexts, dynamic ABI, native Go discrepancies and handle lifetime remain
open. See [the checkpoint](../design/graalvm-primitive-integer-array-storage.md).

The active goal is a complete Able v12 implementation whose static and
runtime-defined code reaches equivalent native Go performance. The current
backend is partial; the supported examples below do not establish full
conformance or native-level speed. See
[`../design/graalvm-implementation-plan.md`](../design/graalvm-implementation-plan.md)
for architecture, missing coverage, and measurement requirements.

The numeric tranche adds native JVM `f32`/`f64` carriers, width-aware fixed
integers through 128 bits, the `i32` literal default, checked arithmetic,
bit-pattern integer casts, checked float-to-integer casts, and floating
division/compound assignment. Coverage remains partial; the dynamic import
ABI's numeric width/nominal extensions remain incomplete. Detailed limits are in
[`graalvm-numeric-conformance.md`](../design/graalvm-numeric-conformance.md).

Run the shared exec corpus and numbered-spec inventory with:

```sh
python3 v12/graal/check_conformance.py --compiler /var/tmp/ablegraal \
  --runs 3 \
  --output /var/tmp/graal-conformance.json
```

The earlier repeated selected-cache result was 251/365 passes. Unsupported compilation, incorrect
output/errors, and unverified diagnostics/setup remain failures. Passing the
existing corpus would still require a full normative spec coverage review.

Lazy generators, callback suspension, cleanup, ordinary Iterator/Iterable
integration, linear continuations and private-loop fusion are documented in
[`../design/graalvm-generators-and-iteration.md`](../design/graalvm-generators-and-iteration.md).
The current fifty-warmup scorecard includes both linear and static callback
generators and retains all earlier rows. The static callback kernel meets the
native Go limit; linear generators still miss in the current repeated scorecard.
Efficient general suspension and full v12 coverage remain open.

Loop/breakpoint/while results, shared unit literals and patterns, and proven
static callback expansion with preserved diagnostic chains are documented in
[`../design/graalvm-control-flow-and-unit.md`](../design/graalvm-control-flow-and-unit.md).

Imported interface identities, alias implementation headers, default-body scope,
reference base-argument corrections, primitive arithmetic proofs and canonical
stdlib result construction are recorded in
[`../design/graalvm-interface-definition-contexts.md`](../design/graalvm-interface-definition-contexts.md).

Typed futures, explicit results, composite handle contexts, rendezvous channels,
mutexes, and await commit/cancellation corrections are documented in
[`../design/graalvm-future-protocol.md`](../design/graalvm-future-protocol.md).
The warmed runs still miss the 1.02 native Go gate on
array/float and real handoff workloads. Bounded task gains do not establish general
concurrency or application parity.

Captured primitive/nominal interfaces, recursive concrete Self, static factories,
generic constraint dictionaries, characters, constructor inference, source field
ordering, and checked casts are documented in
[`../design/graalvm-interface-values.md`](../design/graalvm-interface-values.md).
Native-limb i128/u128 arithmetic, numeric casts, typed DivMod, exception contexts,
Error exports, and compound ordering are documented in
[`../design/graalvm-wide-integers.md`](../design/graalvm-wide-integers.md).
New wide arithmetic/division controls are included alongside all earlier rows.
Inferred parameters, generic interface-target composition, and declaration-private
dictionaries are recorded in
[`../design/graalvm-interface-composition.md`](../design/graalvm-interface-composition.md).
Explicit composed interface casts and the latest measurements are in
[`../design/graalvm-interface-composition-casts.md`](../design/graalvm-interface-composition-casts.md).
Generic method/implementation targets, transparent aliases, method exports,
copied definition factories, and native scalar/Unicode/UTF-8/Ratio kernel
bridges are recorded in
[`../design/graalvm-method-targets.md`](../design/graalvm-method-targets.md).
The unified member callable pool, generic payload/alias patterns, residual
bindings, and shared reference fixes are recorded in
[`../design/graalvm-callable-patterns.md`](../design/graalvm-callable-patterns.md).
Nested/recursive union alternatives, numeric pattern guards,
and composite propagation/handler results are recorded in
[`../design/graalvm-union-outcomes.md`](../design/graalvm-union-outcomes.md).
Ensure cleanup on tested return/propagation/jump paths, conditional nil/Error
captures, direct calls of returned functions, and shared bytecode scope/frame
corrections are recorded in
[`../design/graalvm-ensure-or-scopes.md`](../design/graalvm-ensure-or-scopes.md).
Ordinary function groups, nullable final arguments, contextual function values,
import/privacy/spawn coverage, and the rejected scratch-initialization experiment
are recorded in
[`../design/graalvm-function-overloads.md`](../design/graalvm-function-overloads.md).
Checked callable return/binding contexts, module-value exports, private overload
filtering, and the current measurements are in
[`../design/graalvm-checked-function-exports.md`](../design/graalvm-checked-function-exports.md).
Typed partial/bound values, Apply invocation, reference corrections and current
measurements are in
[`../design/graalvm-partial-callables.md`](../design/graalvm-partial-callables.md).
Pipes, implicit first-parameter receivers, checker boundaries, stack repairs and
checked doubling are documented in
[`../design/graalvm-pipes-and-implicit-receivers.md`](../design/graalvm-pipes-and-implicit-receivers.md).
The preceding twenty-two-row scorecard includes pipe/partial callables, generic array folds, UFCS/pattern
code, and primitive union payloads with matched Go controls. Kernel/stdlib lowering and application
parity remain incomplete.

The module tranche adds native typed module fields, ordered initialization,
early import/type linking, defining-package template contexts, forward nominal
layouts, and corrected nil/numeric branch joins. See
[`graalvm-modules-conformance.md`](../design/graalvm-modules-conformance.md)
for that checkpoint's validation and performance limits. Source resolution
is now shared with the CLI, including lockfiles, overrides, canonical-root
collision checks, and pinned stdlib installation. Task helpers, virtual entry
execution, loop fairness checks, and pure bounded task evaluation are recorded in
[`graalvm-resolution-scheduler.md`](../design/graalvm-resolution-scheduler.md).
Future result/status/value, kernel, and stdlib coverage remain partial.
Unicode identifiers, source-encoding checks, JVM metadata encoding, and the
pending keyword-policy contradiction are recorded in
[`graalvm-identifiers-encoding.md`](../design/graalvm-identifiers-encoding.md).

The preceding tranche adds lexical binding resolution, void/nil values,
truthiness and operand-returning logic, assignment values and atomic
destructuring, return/local-lambda inference, for-pattern values/captures,
typed full-width range endpoints, package union identities, recursive nominal
layout reservation, and source-located JVM/dynamic errors. Scope, tests,
remaining gaps, and process lessons are recorded in
[`graalvm-lexical-values-conformance.md`](../design/graalvm-lexical-values-conformance.md).
The paired `2026-10-23-graal-lexical-values` reports retain every corpus failure
and warmed native Go performance miss.

This is the GraalVM backend for Able v12. It lowers Able to JVM bytecode. GraalVM runs the JAR and JIT-compiles the generated methods, including functions compiled from runtime source. `spawn` starts a virtual thread and waits when the handle is used as an `i64`.

Lowered so far:

- functions, calls, and `print` of primitive integers through 64 bits, `f32`, `f64`, `bool`, `String`, and a function value, which prints `<function>`
- `fn() -> T`, `fn(x: T, y: U) -> V`, a named function used as a value, a placeholder such as `add(@, n)`, `add(@1, @2)`, or `person.greet(@)`. The method placeholder is one closure; the receiver is the same mutable local the method would have read. `call1(add(add(@, ten()), three()))` keeps `@` in that function argument, so the nested call stays inside the lambda. The Go compiler passes the inner call as a function value, so that program is checked on Graal only, and a brace lambda whose parameter types come from the expected function type, as in `call1({ x => x + n })`. A lambda reads and writes the outer locals it names, and a later assignment to one of those locals is visible when the lambda runs
- backtick strings `` `text ${expr}` ``. Text is concatenated with the decimal form of an `i64`, `true` or `false`, the characters of a `String`, or `to_string()` from a `Display` implementation on a struct or interface value. `${...}` expressions run from left to right. `` \` ``, `\$`, and the usual string escapes are decoded in the text. The Go compiler's compiled stringify path fails for those `Display` values, so that part is checked on Graal only
- width-aware integer and primitive float arithmetic; truthiness, operand-returning `&&`/`||`, `!`, and `if` / `elsif` / `while`. Mixed expression results retain their semantic type through common union carriers. General control-transfer and cleanup behavior remains partial
- `for name in array`, `for name in start..end`, `for ch in text.chars()`, and `for b in text.bytes()`. `..` includes the end and `...` stops before it. A start above the end counts downward. The name is local to the loop, and assigning it does not change the next element. `_` visits each element without binding it. `chars` yields one Unicode code point per step as an `i64`. `bytes` yields one UTF-8 byte per step as an `i64`. Both walk the string directly, with no iterator object. `text.chars()` and `text.bytes()` also return those iterators. `for ch in chars` walks a stored `chars()`, `bytes()`, or `graphemes()` value with the same loads and advances that iterator's position before each body, so a later `next()` continues after the last value the loop produced. `next()` yields the next code point or byte as an `i64`, or `IteratorEnd` when the walk is finished, and it advances the iterator. `size()` is the number of steps remaining: one `codePointCount` for characters, and one walk of the remaining bytes. The Go compiler leaves a `_` element unread and reaches `chars` and `bytes` only through the string package, so those loops and iterators are checked on Graal only
- `len_graphemes()` is one `codePointCount`, the same count as `len_chars()`. `for g in text.graphemes()` and `text.graphemes()` yield one code point at a time, matching the standard library until full grapheme tables exist. Each value is a `Grapheme`. `as_string()` returns that code point's text and `len_bytes()` is its UTF-8 size. The loop copies each code point once and does not build an iterator object. A stored iterator's `next()` returns that `Grapheme` or `IteratorEnd`
- `break` and `continue` in `while` and `for`. `break` leaves the innermost loop. `continue` starts its next iteration, after a `for` loop has moved to the next element. A value on `break` is evaluated and then discarded. Labeled `continue` is rejected
- `breakpoint 'name { ... }` with `break 'name value`. The break leaves that breakpoint even from inside a loop or another breakpoint. A breakpoint used as a value is the break value, or its final expression when no break runs. An inner breakpoint of the same name hides the outer one. A statement breakpoint evaluates a break value and discards it
- `loop { ... }` runs until `break`. As a statement, a `break` value is evaluated and discarded. As a value, every `break` supplies an `i64`, `bool`, `String`, or other lowered value of the same type, and that value is the loop result
- named structs whose fields are `i64`, `bool`, `String`, arrays, or other lowered structs. `methods Name { ... }` adds methods on that struct. The first parameter is `self`. A method may take type arguments, as in `pick<i64>(n)` or `pair<i64, String>(n, word)`, and may take more arguments and return the struct or another lowered type. A positional struct such as `struct Pair { i64, i64 }` is built with `Pair { a, b }`, read and updated with `pair.0` and `pair.1`, and matched with `case Pair { a, b }`. `Point { x::left, y::right } := p`, `Point { x } := p`, and `{ a, b } := pair` bind those fields. `Person { name::who, address::addr: Address { street, zip::code: i64 } } := person` also binds `addr` to the whole address and binds the nested fields. An array pattern can do the same with `Point { x::x1, y::y1 }` in an element. `=` writes names that already exist. A matching struct pattern is true in `if`. `Paint { color::spot: Green }` narrows a union field with one tag compare. `Num { value::n: i64 }` narrows an optional or result field with one `ok` check. `Hold { item::who: Person }` narrows an interface field with one `instanceof`. The successful bindings match the Go compiler. The Go compiler still takes the arm when the option is missing or the interface value is a different struct, so those failures are checked on Graal only. `Point { ...p, x: n }` copies `p` and then applies the named fields. `struct Box T { value: T }` is a separate struct for each type argument, as in `Box i64` and `Box String`. `struct Box T where T: Greeter { value: T }` rejects a type argument that does not implement `Greeter`. `methods Box T where T: Greeter` lets that method call `Greeter` on `T`. `impl <T> Greeter for Box T where T: Greeter` makes `Box Person` a `Greeter` when `Person` implements `Greeter`. `impl <T> Echo T for Box T` does the same for `Echo String` and `Echo i64`. `methods Wrapper where Self: Display` requires the receiver to implement `Display` before `describe` can call `show`. `methods <T> Wrapper where T: Display` infers `T` from the call and checks that bound before `label` calls `show`. `impl Display for Person where Self: Named` requires `Person` to implement `Named` before that implementation is accepted. `Wrapper.make(text)` calls a method whose first parameter is not `Self`, and that call does not pass a receiver. `Box.make("Ada")` and `Box.make<String>("Bea")` do the same for a generic struct: the type argument is inferred from the value or written on the call, and the body is one direct call on that instantiation. `Hue.red()` does the same for a union, and `Box.of("Ada")` or `Box.empty<String>()` does it for a generic union. The returned variant is wrapped with one tag store. The Go compiler asks for the interpreter for the generic union call, so that call is checked on Graal only. `fn #read()` is the same method as `fn read(self: Self)`, and `#value` reads `self.value`. `#value = #value + amount` and `#value += amount` write that field. `#value += amount` uses the same checked addition as `n += m` and stores the result once. `#bump(amount)` calls that method on the receiver. The Go compiler's program for an implicit field write or an implicit call asks for the interpreter, so those are checked on Graal.
- `union Name = StructA | StructB` and inline `StructA | StructB` in a parameter or return type. Variants may be structs, `i64`, `bool`, `String`, `nil`, or a singleton such as `struct Green {}`. The name `Green` is that type's only value. `match` with `case v: StructA`, `case Green`, `case n: i64`, or `case nil` reads that variant. An `if` whose branches are different variants of one union has that union type
- `union Choice T = nil | T`. `Choice i64` and `Choice String` are separate types. `union Box T: Greeter = nil | T` rejects a type argument that does not implement `Greeter`. `methods Box T where T: Greeter` lets that method call `Greeter` on `T`. `nil` and a value of `T` are the two variants, and `match` tells them apart. `unwrap_or` returns the value or the fallback. `or_else` calls a zero-argument function when the choice is `nil`. `map<U>` calls a one-argument function and returns `Choice U`. `and_then<U>` calls a function that already returns `Choice U`. `filter` keeps the value only when a `T -> bool` function returns true. `unwrap` returns the value, and a missing choice raises `Missing`. `ok_or` returns `Result T`, which is `Error | T`. `ok_or_else` calls a zero-argument function for that `Error` only when the choice is missing. `Result.is_ok` is true for the success value and false for an `Error`. `is_err` is the opposite. `unwrap` returns the success value, and an `Error` raises `ResultUnwrapError` carrying that error. `unwrap_or` returns the success value, or the fallback when the result is an `Error`. `unwrap_or_else` calls a zero-argument function for that fallback only when the result is an `Error`. `map<U>` applies a function to the success value and keeps an `Error`. `map_err` replaces the `Error` and keeps the success value. `and_then<U>` calls a function that already returns `Result U`. `or_else` calls a zero-argument function for another `Result T` only on an `Error`. `ok` drops the `Error` and returns `Choice T`. `err` drops the success value and returns `Choice Error`
- `Array.new()` and `Array.with_capacity(n)` when the result is declared as an array type. `new` is empty. `with_capacity` allocates the primitive buffer once and leaves the length at `0`, so the following `push` calls fill that room. A negative capacity fails. `Array T` literals, `xs[i]`, `xs[i] = v`, `xs.set(i, v)`, `xs.size()`, `xs.len()`, `xs.capacity()`, `xs.push(v)`, `xs.push_all(other)`, `xs.pop()`, `xs.first()`, `xs.last()`, `xs.get(i)`, `xs.read_slot(i)`, `xs.write_slot(i, v)`, `xs.clear()`, `xs.refresh_metadata()`, `xs.is_empty()`, `xs.reserve(n)`, `xs.clone_shallow()`, and `xs.slice(start, end)` for lowered element types. `read_slot` returns the element, or the zero value when the index is outside the array. `write_slot` writes one slot and, when the index is past the end, extends the buffer once and fills the gap with zero values. A negative index leaves the array unchanged. A statement `set` writes one primitive slot and raises `IndexError` when the index is outside the array. `set` used as a value returns `!nil`: `nil` after the write, or an `IndexError` when the index is outside the array and the array is left unchanged. `slice` copies `[start, end)` into a new buffer whose length and capacity are the copied count, and raises `IndexError` unless `0 <= start <= end <= size()`. The Go compiler does not lower `slice`, so that call is checked on Graal only. `push` and `push_all` grow the primitive backing store by doubling, and one `push_all` copies the whole source. `reserve` widens that buffer in one copy when the request is larger than the current capacity. `clone_shallow` copies the elements into a new buffer and keeps the capacity. `clear` drops the length and keeps the buffer. `refresh_metadata` returns immediately: `len` and `capacity` are read from the live buffer, so there is no separate metadata to copy. The Go compiler's call needs the interpreter, so that program is checked on Graal only. `pop`, `first`, `last`, and `get` return `?T` (`nil` when the array is empty or the index is outside it). `len` reads the element count and `capacity` reads the primitive buffer length; both currently return `i64`; their specified API widths remain to be aligned. `size` currently returns `i64`; its specified `u64` API remains to be aligned. `match` accepts `[a, b]`, `[a, b, ...rest]`, `[a, ..._]`, and `[...]`. A rest name is a new array of the elements after the fixed prefix, and a shorter array tries the next arm. `[first, second, ...tail] := data` and `[first, second] = data` bind the same way. A literal element such as `["ada", second]`, or a positional field such as `Pair { "ada", second }`, must equal that slot. `[first: i64, second: i64]` binds those names when the annotation is already the element type. A `?T` or `!T` element is narrowed with one `ok` check, then the value is unboxed. The Go compiler leaves unused temporaries for that form, so it is checked on Graal only. A union element is narrowed with one tag compare. An interface element is narrowed with one `instanceof`. The Go compiler leaves an unused temporary for the interface form, so that program is checked on Graal only. A different concrete annotation fails the pattern with no runtime check. The Go compiler leaves an unused temporary for that failure, so it is checked on Graal only. A mismatch in `if` is false and leaves the existing bindings unchanged. A declaration or assignment outside a condition whose pattern does not match raises `MatchError`, whose message names the expected pattern or type and the actual type. A pattern that does not fit leaves the existing bindings unchanged and is false in `if`. `_ = expr` evaluates `expr` and drops the result. `:=` cannot discard. `[picked, ..._]` and `[only, ...]` ignore the tail. The Go compiler's generated code leaves that ignored tail unused, so those two forms are checked on Graal only
- `match` with literal, name, wildcard, typed, struct, and array patterns, plus `if` guards. A subject that matches nothing raises `MatchError`. A `match` used as a statement runs each arm for its effect, so an arm may be `print(...)` or a block of statements
- `raise`, `rescue`, `ensure`, and `rethrow`. `raise` accepts a struct, `String`, or array. Division or remainder by zero raises `DivisionByZeroError`. An array index outside `0 .. size()-1` raises `IndexError { index, length }`
- `!T` and `?T`, the postfix `!` propagator, and `or { }` / `or { err => }`. A struct or `String` returned from a result function is the error value. `or { err => }` binds an `Error`
- `interface Error` with `message()` and `cause()`. `impl Error for` a struct supplies both methods. `cause()` returns `?Error`. `DivisionByZeroError`, `MatchError`, and `IndexError` implement it; `IndexError.message()` is `index N out of bounds for length M`. `raise` accepts only an `Error`
- other `interface ... for Self` declarations and `impl` blocks. `interface Greeter for Self : Named` includes `Named`'s methods, and a `Greeter` value can be passed where `Named` is expected. A method body on the interface is the default, including `fn pass<T>(self: Self, value: T) -> T { value }`. An `impl` that omits that method uses the default, including `impl <U> Echo for Wrap U` and `impl <U> Echo U for Box U`, and an `impl` that defines it overrides the default. A call through the interface value uses that override. The Go compiler runs the interface default for that overridden generic method, so the interface call is checked on Graal only. The override may write `fn pass(self: Self, value: T)` and infer `T`. Interface values use the interface method set, including methods that return `Self`. A struct value can be passed where the interface is expected
- generic functions with interface constraints, including `T: Greeter` and `where T: Greeter`, specialized at each call for `i64`, `bool`, `String`, structs, and interfaces. A free name such as `fn identity(value: T) -> T` is the same generic parameter. `type Count = i64` is another name for that same `i64`, with no extra runtime type. `type Coord = Point` is that same struct, so `Coord { x, y }` builds a `Point` and a `Coord` parameter reads its fields. `type Show = Greeter` is that same interface, so a `Show` value and a `T: Show` bound use `Greeter`'s methods. `type Holder T = Box T` is that same `Box` for each argument, so `Holder String` and `Holder i64` build and read a `Box`. `type Holder T where T: Greeter = Box T` rejects an argument that does not implement `Greeter`. `type Hue = Color` and `type Maybe T = nil | T` are those same unions, so a `Hue` or `Maybe i64` value is matched like the original union. A method uses the same bound, as in `yell<T: Greeter>(value)`
- generic interfaces `interface Name <T> for Self`. `impl Name String for Cell` and `impl Name i64 for Cell` are different implementations. A value used as `Name String` calls the `String` implementation, including through a parameter, a return type, a typed binding, or a constraint `T: Name String`. `where T: Greeter` on the interface rejects a type argument that does not implement `Greeter`. `interface Named for Self : Echo String` and `interface Boxed <T> for Self : Echo T` keep the specialized `echo` method, so the derived value can be passed where `Echo String` or `Echo i64` is expected
- generic methods on interfaces, such as `fn pass<T>(self: Self, value: T) -> T`. Each call specializes `T`, including `pass("ok")`, `pass<i64>(n)`, and a constraint such as `T: Greeter` or `where T: Greeter`. A struct value and an interface value both call the implementation for the receiver's type. `interface Named for Self : Echo` keeps `Echo`'s generic methods, so a `Named` value and an `Echo` value call the same specialized implementation
- packages in one root (`package.yml` plus `package name;`). `import pkg;`, `import pkg.{Name, fn::alias}`, and `import pkg.*;` bring in public functions, structs, and interfaces. `pkg.fn(...)` calls an imported function. `private` definitions stay in their package
- `import able.kernel.{Channel, Mutex}`. `Channel.new(capacity)`, `send`, `receive`, `try_send`, `try_receive`, `close`, and `is_closed` follow the kernel channel rules. `receive` and `try_receive` return `?T` and yield `nil` when the channel is closed and empty. `await [ch.await_receive(...)]` and `await [ch.await_send(...)]` commit only when the channel can receive or send. `Mutex.new`, `lock`, and `unlock` follow the kernel mutex rules. `await [m.await_lock(...)]` commits only when the mutex is free, then locks it
- `dyn.def_package`, `pkg.def`, `dynimport`, and `dyn.eval`. Dynamic source uses the same lowerer at runtime. Source-backed imports and package lookup use the canonical resolver with the original entry context and runtime environment roots; repaired source retries, and explicit runtime namespaces take precedence. Imports support String/bool/f32/f64 arguments, signed integer widening and typed scalar results. Direct print/interpolation consumers format actual primitive returns; statement calls discard results after effects. Typed JVM sites link to generated methods without reflective invocation, argument arrays or integer boxing. Redefinition relinks sites; typed signatures reject incompatible changes, while format/discard sites adapt. Narrow/unsigned/char exports retain semantic guards. Uncontextualized calls and `dyn.eval` remain restricted to i64. Set `ABLEGRAAL` to the compiler binary. General dynamic values, nominal ABI, initializer/deployment contexts and namespace APIs remain incomplete. See [source-backed dynamic packages](../design/graalvm-source-backed-dynamic-packages.md).
- `spawn` supports typed named/generic functions, function values, and inferred
  blocks, including primitive, String, nominal, result, and void payloads.
  `handle.value()` returns `!T`; a required payload context joins and re-raises
  task failures. Aliases, fields, untyped returns, supported composite contexts,
  and printing retain the handle. Canonical `status()` does not wait. Uniform
  Future await arms preserve their payloads. Await callbacks still require i64
  results and have incomplete capture support; arbitrary Awaitable/iterable
  implementations and registration/waker cancellation remain unfinished.
  Default and timer arms retain the existing i64 examples. A positive sleep
  joined from main remains a Graal-only check because the Go compiler's serial
  executor parks on that case.

`s.len_bytes` is the UTF-8 byte length of a string, currently returned as `i64`; its specified `u64` API remains to be aligned. `len_bytes()`, `len_chars()`, `starts_with(prefix)`, `ends_with(suffix)`, `contains(part)`, and `is_empty()` use the same primitive operations. `len_chars` is one `codePointCount`. A prefix, suffix, or substring test is one `String` call. `is_empty` is one empty check. The byte length walks each UTF-16 unit once and adds its UTF-8 width, allocating nothing. `split(delimiter)` counts the parts with `indexOf`, allocates the array once, and copies each part once. An empty delimiter splits into code points. `replace(old, new)` is one literal `String.replace` when `old` is not empty, and one sized `StringBuilder` pass when it is. `substring(start)` and `substring(start, length)` count code points with `codePointCount` and `offsetByCodePoints`, then copy that span once. The result is `!String`. A negative start, a start past the end, a negative length, or a length past the end is a `RangeError` whose message is the same text the standard library uses. A missing length keeps the rest of the string. The Go compiler lowers the `len_bytes` field. Its `split`, `replace`, and `substring` need the string package, so those calls are checked on Graal against that compiler's native string results.

`user?.name` reads the field when `user` is present and is `nil` when it is missing. `user?.greet(title)`, `n?.wrapping_add(m)`, `text?.len_bytes`, and `data?.get(i)` evaluate their arguments only when the receiver is present, then make the normal call and wrap the result as `?T`. `get` and `checked_add` already return `?T`, and `substring` already returns `!String`, so those results are not wrapped again. A `?.` on a value that cannot be `nil` is the same call as `.`. The Go compiler needs the interpreter for an optional array, so those calls are checked on Graal only. The check is the option flag, then the same field load or call. The Go compiler dereferences a missing receiver, so that nil result is checked on Graal only. `x as T` is a no-op when `x` already has type `T`. A struct cast to an interface it implements is one `checkcast`. The Go compiler rejects that interface cast, so it is checked on Graal only. String `<`, `<=`, `>`, and `>=` use one `compareTo`. `+=`, `-=`, `*=`, `%=`, `.&=`, `.|=`, `.^=`, `.<<=`, and `.>>=` update a local, field, or array slot in place. The receiver and index are evaluated once, then the same operator as the expanded form runs. A string `+=` concatenates. `^` is exponentiation by squaring. A negative exponent raises `NegativeExponentError`, and a result that does not fit raises `OverflowError`. `wrapping_add`, `wrapping_sub`, and `wrapping_mul` are one wrapping `i64` instruction. `checked_add`, `checked_sub`, and `checked_mul` return `?i64`, with `nil` on overflow. `saturating_add`, `saturating_sub`, and `saturating_mul` clamp to the minimum or maximum `i64` on overflow. `//` is Euclidean integer division and `%` is its non-negative remainder. `/%` returns both from that one division, as `quotient` and `remainder`. Both raise `DivisionByZeroError` for a zero divisor and `OverflowError` for `min // -1` or `min % -1`. Addition, subtraction, multiplication, and negation use Java's exact operators and raise on overflow. `.&`, `.|`, `.^`, and `.~` are one primitive bitwise instruction. `.<<` and `.>>` shift an `i64` after checking that the count is in `0..64`; a count outside that range raises `ShiftOutOfRangeError`, and a left shift that does not fit raises `OverflowError`. `.>>` sign-extends. A file with no `package` or `import` still compiles by itself.

## Tooling

Go 1.22 or newer builds the compiler. The validated GraalVM JDK 25 baseline runs the JAR, and its `javac` builds the small runtime helper used by `dyn.def` and `dyn.eval`. SDKMAN's `java 25.0.4-graal` is enough. Maven, Native Image, and the Truffle SDK are not used by this prototype.

Java runtime helpers target Java 21 bytecode and are cached across compiler processes.
The virtual-task blocking and monitor behavior is validated on JDK 25.
The cache uses helper source, toolchain/build identity, compiler options, and
relevant environment settings. Corrupt entries rebuild; unavailable cache
directories leave compilation functional. `ABLEGRAAL_RUNTIME_CACHE` selects
an isolated cache directory, and `ABLEGRAAL_JAVAC` selects an explicit Java
compiler. New Able definitions still compile and publish fresh code.

Local non-escaping array literals may lower to typed JVM locals. Captured,
aliased, returned, resized, or otherwise escaping arrays retain ordinary
storage. See
[`../design/graalvm-local-array-scalar-replacement.md`](../design/graalvm-local-array-scalar-replacement.md)
for the proof and limits.

```sh
source "$HOME/.sdkman/bin/sdkman-init.sh"
cd v12/interpreters/go
go build -o /tmp/ablegraal ./cmd/ablegraal
/tmp/ablegraal -o /tmp/fib.jar ../../graal/examples/fib.able
java -jar /tmp/fib.jar
```

`java -jar` should print `55`. The spawn example prints `42`.

## Dynamic-call pilot

`bench_dynamic.py` compares bounded dynamic-call kernels with native Go
controls and optionally an earlier compiler. It checks independent expected
checksums and retains warmups, first-definition latency, steady timings,
allocations, toolchain/settings, and artifact/source hashes. Steady samples
exclude JVM startup and source compilation; this is boundary evidence rather
than an application scorecard. For example, from the repository root:

```sh
python3 v12/graal/bench_dynamic.py \
  --compiler current=/var/tmp/ablegraal \
  --warmups 50 --samples 10 --cohorts 5 \
  --output /var/tmp/graal-dynamic-pilot.json
```

Verify warmup with JIT traces and the retained sample sequence. Ten warmups
left compilation inside the first timed generator sample in the control-flow
checkpoint; its primary comparison reruns every row with fifty. A fixed count
alone does not prove steady execution for new workloads. Repeat
`--workload` to select `arithmetic`, `array`, `bool_array`, `text_array`,
`wide_array`, `wide_bool_array`, `wide_text_array`, `text`, or
`float_arithmetic`, `interface_values`, `interface_composition`, `wide_integer`,
`wide_integer_division`, `spawn_roundtrip`, `spawn_yield`, `spawn_handoff`, or
`array_method_fold`, `ufcs_pattern`, `union_payload`, `function_overloads`, or
`partial_callables`, `pipe_calls`, `generator_linear`, or `generator_callback`.
The harness records artifact compilation separately
and primes an isolated runtime-helper cache per compiler before measuring
runtime definition and steady execution.

The additional runtime-generated native indexed-result workload preserves both
successful reads and returned out-of-bounds Errors. Its native Go control returns
an equivalent value/error pair; the independent checksum uses complete five-input
cycles. Keep this row even if later changes miss the limit:

```sh
ABLE_HOME=/path/to/frozen/home ABLE_SOURCE_ROOT_ONLY=1 \
python3 v12/graal/bench_native_index_results.py \
  --compiler current=/absolute/path/to/ablegraal \
  --warmups 1000 --samples 100 --cohorts 5 --cpu 0 --output /var/tmp/index-results.json
```
