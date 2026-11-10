# Exception scratch initialization

Date: 2026-11-09

Compiler-owned exception scratch slots now initialize to typed null instead of
constructing dummy Throwable objects and capturing unused stack traces.
Actual caught exceptions, cleanup handlers, evaluation and scheduler behavior
retain their existing paths. The same compiler change serves static and dynamic code.

The 1000-cleanup workload qualifies at 0.120096x
equivalent standalone handwritten native Go: 193.925 ns
versus 1614.756 ns. Go's successful helper directly increments
the cleanup counter and may inline; no defer overhead is required by this baseline.
All five cohorts, the upper descriptive interval and JIT checks meet 1.02.

The complete pipe remains 1.683318x native Go:
169261.472 versus 100552.283 ns. Its paired
trial/baseline mean ratio is 1.040892; the interval
includes 1.0, so no pipe gain is established. All ten pipe JIT windows are clean.
Full normative v12 and application-wide <=1.02x remain unmet. Tasks use virtual threads.

Fresh validation: 140 JVM roots/93 subtests pass without skips (maximum 16.72s).
JVM corpus: 537/556 pass, nine raw compile failures and ten default unverified
diagnostics; all 556 preceding sources, oracles and outcomes are preserved.
All ten exact strict diagnostics pass separately. A 320000-call warm check and
22 input changes verify counter reset and profile fallback; the default adapter
selects the faster Go reference. Nine actual-checkout roots, scoped vet and an
identical compiler rebuild pass. The original wrapper retains its three inherited
admission/budget failures. Unchanged Go/checker/AST/fixture inputs retain the
preceding 424 Go roots, 345 checker roots and 556 strict exec IDs per mode/harness;
these are retained results, not fresh Go runs.

An earlier comparison with Go defer is unqualified: two candidate windows compile
ForkJoinPool.runWorker during measurement. Its data remain separate. The unsigned
host-array width experiment is withheld: 5.1% observed mean gain, two cohort
regressions and an inconclusive interval. Its backend change is not selected.

All heavy jobs use the original serial 3 GiB cap, 2 GiB high, zero swap, 128 pids
and 8 GiB host reserve. Observed peak across both workspaces: 1.208 GiB;
no OOM observed. Removed 1.029 GiB of owned cache files by allocated size;
this is not a measurement of immediate filesystem free-space change.
All 6120 selected actual inputs match. Five code/benchmark paths changed.

Next: remaining foreign nominal conversions, source-backed declaration/default
dependency graphs and normative acceptance; measured pipe/rendezvous/host costs.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementations remain explicit questions. Frozen workspaces and archives remain
read-only; the canonical external stdlib is unchanged.

## Implementation and evidence


The backend initialized every ensure Throwable scratch slot by invoking the
Throwable constructor. That constructor captured a stack trace even on successful
completion. The slot is internal; a handler stores the actual caught Throwable
before any load. Typed-null initialization already served the internal Raised
slot and now serves Throwable too. It retains the verifier type and exception
table. The actual cleanup guest has one dummy construction before and zero after,
with its one Throwable handler preserved. No source value, API result, exception
identity or discard-to-void behavior changes.

The native comparison performs 1000 function-result accumulations and cleanup
counter updates, checking sum(i)+count = 500500. The stronger Go helper directly
increments the counter because its value body cannot panic; Go can inline it.
The default adapter now selects that reference. An unranked default-CLI smoke
verifies its exact selected source. A virtual-thread oracle warms 320000 calls,
then checks 22 varying counts, including zero, negative, 1024/1025, 100000 and
returns to the original input. This checks state reset and specialization guards.

Source1 (6119 files) serves the 140-root regression run and paired cleanup/pipe
comparisons. Final source2 (6120 files) adds the stronger native reference and
changes only the benchmark adapter default/descriptive text. Compiler/runtime
and regression inputs are byte-identical; the compiler binary is unchanged.
The source1 adapter and build-time descriptive adapter bytes remain under phase1
with their original hashes. Direct cleanup timing and the full corpus use the
final source2. Actual checkout binaries receive correctness checks, not transferred
timing qualification. No prior benchmark row is silently requalified.

The first cleanup launch had a Python driver syntax error before any measurement;
the original scripts and failed scope remain. The corrected comparison retains
every cohort, including the two dirty candidate windows. Their late compilation
is ForkJoinPool.runWorker. The final direct comparison uses 320000 excluded JVM
warmups, 100 Go warmups and 4000 samples/lane/cohort; all five cohorts and JIT
windows qualify. The complete pipe uses the same warmup/sample counts with two
JVM lanes and five alternating cohorts. Its observed 4.1% trial/baseline increase
has a descriptive interval including 1.0, establishing no reliable pipe gain.

The separate unsigned host-array width trial changes only one generated Host
class and passes 79 JVM roots/55 subtests, maximum 19.06s. Its 0.949011 trial/base
point ratio has two regressions and a 0.745272–1.156414 descriptive interval;
it remains unselected. Nine unchanged legacy raw failures were also checked
strictly with no JAR emitted. Several are specified static rejections, while
legacy untyped kernel wrappers and unresolved generic construction need further
normative review. Their raw corpus statuses and original oracles are unchanged.

Spec, AST, fixtures, Go runtime/checker and canonical stdlib receive no changes.
The broader v12 and native-Go performance goals remain open. No wider void-union,
inferred propagation, or nil/void Error rule is chosen by this compiler change.

Selected evidence: /var/tmp/able-graal-ensure-scratch-h0f5k3ts.
Withheld host experiment: /var/tmp/able-graal-host-array-checks-zmex431o.
