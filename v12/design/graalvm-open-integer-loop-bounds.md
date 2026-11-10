# Private open integer bounds in native loops

## Reproduced cost

The new producer-private Future workload keeps an unannotated loop bound after
joining its task. That bound uses an open value carrier even when its actual
value is i64. The preceding compiler checks the general comparison and integer
increment on every iteration. The same counter/default/private-helper work
with a closed bound has a faster native loop. The benchmark sources are kept
byte-identical; source annotations are not substituted to obtain a score.

Three isolated prototypes did not demonstrate a speedup: a small runtime
comparison leaf, a primitive left comparison carrier, and a per-step signed
bound guard. Their paired native-Go and predecessor-compiler streams, all
cohorts and JIT reviews are retained in the workspace. They are withdrawn from
the selected loop implementation. The third prototype's full regression driver
was deliberately stopped after 72 completed roots; partial work is not counted
as complete validation. Earlier Java-test factory/flag mistakes, missing runtime
class registration and draft fixture syntax/exception-scope errors are retained
separately from accepted controls.

## Guard and proof

For a small loop with a private i64 counter and a private, invariant open bound,
check the bound once. Only an ordinary signed integer with no value observer
enters the native version. The primitive bound is copied into a reserved local;
the body continues reading its original open binding. Thus an i32 bound keeps
its identity inside the body. Wider integers, unsigned integers, floating values,
nominal values and Futures retain the original comparison and checked arithmetic.

The existing unit-step proof supplies the integer overflow argument: after
counter < bound, adding one cannot exceed the maximum signed bound; after
counter > bound, subtracting one cannot pass the minimum. Exactly one unit step
must write the counter. Captured counters, deferred writes, captured or changed
bounds, destructuring writes and other steps do not acquire this proof.
No dynamic value is coerced merely to make it fit the optimization.

Both versions emit the real body and stores. The native version uses the same
loop target, value result, cleanup depth and scheduler backedge machinery.
Break, continue and ensure keep their original transfers. The general version
keeps the original condition and exceptions. Size limits bound duplication;
other loops retain normal lowering. The guard uses primitive type properties,
not any nominal, container, function or benchmark name.

The ordinary comparison runtime and integer arithmetic emitter are unchanged
from the preceding Future checkpoint. A shared helper only recognizes the
non-observing signed shape. No per-operation reflection or interpreter bridge
is introduced. The benchmark adapter also remembers an isolated source path so
two compiler versions can compile the identical input in one paired run.

## Source resolution and rejected validation

A fresh owned home must include an overrides.yml pointing ordinary stdlib
imports at the frozen canonical source tree. ABLE_STDLIB_ROOT alone does not
establish that pin for every package import. The first stage4 home omitted the
override, auto-resolved an older cached able/0.1.0 release and produced 65 changed
fixture statuses. That lane, its partial selected-root validation and provisional
timings are retained as rejected environment evidence. No compiler or fixture is
changed to accommodate the older library. Selected source4/compiler4 are unchanged;
env5 and home-stage4-pinned restart all accepted validation and timing.

The original million-iteration workload exceeded the 60s benchmark-child limit
in initial warmup. A diagnostic-only record verifies every completed warmup
checksum; its late warmup durations are not a qualified runtime ratio. The
separate replay allows only benchmark JVM processes 120s for initial warmup.
Unit roots retain 59s, fixture children 50s and all processes the same memory
limits. Work counts, source bytes, excluded warmup counts, samples and JIT gates
are unchanged. A collector timeout-argument setup mistake and deliberately
stopped unpinned replay remain separate from accepted results.

## Regression controls

An independent BigInteger oracle checks signed/unsigned widths through 128 bits,
integer literal adoption and all six comparisons. View controls retain operand
observation and nominal comparison protocol order. Runtime controls cover signed
extrema, wide/float overflow, changed and captured bound rejection, task failure
messages, cleanup on valued break/continue, and the original bound's i32 identity
inside the native body. The small native-loop control checks that it actually
executes generated loop versions rather than merely passing through fallback.

The final validation and paired timing results are recorded in the dated
implementation/performance records. No partial or unranked result qualifies the
performance target. Full normative v12, general producer graphs, Go Future UFCS/
alias lookup, canonical test-root discovery, inherited wrapper failures and
complete rendezvous/pipe performance remain open. Wider void-union coercion,
inferred/top-level propagation and user nil/void Error implementations are
unchanged design questions.

Workspace: `/var/tmp/able-graal-primitive-comparison-id998rp3`.
Selected candidate: `stage4`, `source4.json`, `compiler4` (6012 frozen inputs).
All build, test and timing scopes use the original bounded runner with the
shared serial lock, 3 GiB/zero swap and 8 GiB host reserve. Previous sealed
workspaces remain read-only. The selected code is applied to the actual checkout after complete pinned
regression/compatibility validation and checked there again.

## Accepted validation and remaining performance

296 fresh JVM roots pass (339 subtests, no skips; longest
root 28.24s), followed by actual-checkout smokes. All 539 JVM
compatibility sources, oracles and statuses match the preceding checkpoint:
520 pass, nine compile errors and ten default diagnostics. All ten exact strict
diagnostics pass. Go runtime/checker/parser/stdlib and fixture inputs are unchanged;
the preceding 539 strict fixture passes in both Go modes retain that source scope.
The required wrapper retains the same three inherited failures.

The paired 100000-iteration row improves 35.5173% over the predecessor's
mean, but its 1.176866x native-Go ratio is unqualified. The complete
million-iteration replay is 1.692013x and also unqualified. Both trial rows
have five clean timed JIT windows and retain every cohort/checksum. Static bytecode
inspection confirms one native bound guard and only the general path's checked
step; merely changing comparison helpers did not resolve the remaining JIT cost.
Next: investigate the varying optimized loop cost and guarded native-bound value
profiles, then continue general rendezvous/IO work and the Go Future UFCS gap.

All recorded scopes retain 3 GiB/zero swap and an 8 GiB host reserve; no OOM is
observed. Resource/cleanup amounts and sealed-parent verification are in
`../docs/graal-open-integer-loop-bounds-2026-11-07.json`. Older performance records
retain their original compiler/workload scopes.
