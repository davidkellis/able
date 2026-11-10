# Callback inputs through interface statics and explicit namespaces

The compiler now derives callback inputs from checked concrete and constrained
interface statics, named implementation functions and fully qualified interface
calls. Explicit instance calls retain their receiver argument; statics retain
every source argument. Generic interface methods contribute their declaration
prototype, not cached specializations as additional overloads. Final planning
still checks full callback bodies/results, invariance, bounds and specificity.

Concrete qualifiers retain declared-static priority even when their arguments
cannot match; an interface static cannot rescue a mismatching declared group.
Constrained qualifiers retain their captured dictionary. Qualified calls reuse
ordinary implementation selection, including package privacy and interface
views, rather than contributing unrelated same-name methods. Function/binding
and field shadows remain authoritative. No nominal type or benchmark receives
a special lowering path.

A private-proof probe exposed a second gap before the full run: body input
inference entered the generic function's declaration scope before selecting the
caller's available obligations. It now copies bindings and captures known
constraint dictionaries before entering that scope or constructing its visit
key. The existing available-bound resolver skips obligations whose dependent
arguments are not known. Caller bindings are not modified. Private choices,
semantic input identity and bounded recursive inference remain explicit.

The shared Go checker also dropped the first real argument of a constrained
static. Constraint lookup now binds a receiver only when the raw signature's
first parameter is Self, before substituting the subject. An ordinary static
parameter does not become a receiver merely because its substituted type equals
the subject. The new shared fixture runs concrete, constrained and named statics
with checking enabled in both Go modes. Parser, grammar and AST are unchanged.

Both Go runtimes execute all five original probes when checking is disabled.
The original checker rejects three; the selected correction resolves constrained
statics. It still drops the explicit receiver in the two fully qualified
interface probes. These remaining checker failures are retained separately;
they are not classified as invalid v12 syntax or hidden in the shared oracle.
The JVM tests cover those spec-defined forms directly, in static and runtime
packages, including generic/native results and interface views.

Tests preserve declared priority, namespace shadowing, exact stored signatures,
private namespaces, two private caller implementations with colliding aliases,
package qualification and separate method results. Seven built controls remove
the static, explicit, generic, closed-slot, priority, proof-capture and checker
fixes independently. Test-authoring drafts that misclassified a Self receiver
or expected an arity error instead of a partial-function result remain recorded.
A private named-impl draft used the wrong modifier position; selected syntax is
Name = private impl. An early count-control reader ran before the smoke report
contained its row; that failed attempt is retained and the complete controls
wait for the finished report.

The benchmark defines its trait, static implementation and relay at runtime.
A constrained relay infers a stored callback input from the captured Build
implementation. A mutable nominal offset capture contributes to a bounded i64
reduction. Go uses ordinary build/relay functions and the same closure: the
selected static target needs no runtime dictionary or artificial interface
argument in the reference. Neither implementation uses noinline. Old benchmark
inputs stay unchanged. Boundary counts and an independent closed form check
both executables. Full warmup/cohort/JIT phase checks qualify timings separately
from checksum-only smoke runs; normal host background activity remains allowed.

General tasks continue to use JVM virtual threads. Scheduler and runtime class
controls remain byte-identical. Broader concurrency and host behavior are open.
Remaining call work includes generic statics, dependent/open/partial contexts,
complete nested qualification, namespace coherence, nested Self contracts and
the Go explicit-interface checker correction. Full v12 and universal warmed
<=1.02 native Go runtime remain unestablished.

The initial wrapped-await window is JIT-clean and averages 0.990787x Go, but one
1.121993x cohort and a 1.089539x interval upper bound fail the strict gate. Its
entire window stays retained. A predeclared complete five-cohort follow-up with
1000 samples per cohort averages 0.953523x; every cohort and its interval qualify.
The method/constant disassembly matches the previous compiler. No code change
is claimed as an await speedup, and no original cohort is removed.

A separate JFR recording starts after every performance process has ended. It
checks 50000 warmup and 50000 sample calls and retains raw phase timestamps.
Of 171 sampled CPU observations in the sample window, 96 include
Chan.commitAwaitReceive, 61 include AQS.release and 50 include the nonfair lock's
initialTryLock. These inclusive counts overlap. Sampled allocations observe
byte arrays associated with recording/output; absence of an allocation sample
is not proof of zero allocation. Investigate channel commit/locking before
changing await snapshot storage. Preserve linearization, readiness/register/
commit order, cancellation, retry, default predicates and losing-arm cleanup.
JFR changes runtime costs and is not a qualifying timing window.

Callback inputs now infer through checked concrete/constrained interface statics,
named implementation functions and explicit closed/generic interface calls.
Receiver conventions, declared-static priority, private caller proofs, native
results, namespace privacy and stored callback contracts retain checked behavior.
Available obligations are captured before body probing enters the declaration
scope. The shared Go checker retains every real constrained-static argument.
Parser, AST and scheduler/runtime classes are unchanged; tasks use virtual threads.

The new runtime-defined static-forwarding workload averages 0.077690x native
Go after 50000 excluded JVM warmups. 11 of eleven measured workloads have a qualifying window
meeting every cohort and upper interval gate. The worker uses 100000 excluded JVM warmups;
other rows use 50000, native Go 100. All five paired cohorts remain recorded.
60 of 60 selected JVM measured phases are JIT-clean. Normal background
activity remains permitted. All 118 checksum workloads pass; 107 have no
current-compiler timing window. Earlier results keep their original scope.

All 1194 selected JVM roots pass or skip across four complete batches:
2433 passing leaves, 6 skips, maximum leaf 30.69s. Both full strict Go fixture
suites pass (463.881s / 442.132s; 3279 / 3279 pass events).
Parser/typechecker and scoped vet pass. Seven built regression controls, 72
independent count controls and fifteen repeated original JVM executions pass.
All 303 preceding benchmark inputs remain unchanged; three are added. Closed
compiler and reference CLI rebuilds are identical.

Compatibility is 466/488, preserving all 487 preceding fixture sources, oracles
and reviewed statuses. Twelve normative reviews are partial, 215 unverified,
none certified complete. Both Go runtimes execute all five original forms with
checking disabled. The selected checker fixes constrained statics; it still
rejects the two explicit-interface probes. The shared fixture uses checking in
both Go modes. Test-authoring errors, the pre-correction private-proof failure
and the early count-control reader failure remain retained. Three historical
root spec-fingerprint failures remain. The spec and 543 external runtime/stdlib
inputs are unchanged. Full v12 and universal warmed <=1.02 native Go remain unmet.

The initial wrapped-await window averages 0.990787x but misses a cohort and
interval gate (1.121993x cohort; upper interval 1.089539x). Every initial cohort
remains retained. A predeclared five-cohort precision follow-up uses 1000
samples per cohort and averages 0.953523x; qualifying: True.
This is a precision check, not a claimed code optimization. Its full raw
records are retained alongside the initial miss.

A separate diagnostic await profile checks 100000 calls after all timing ends.
Its 171 sample-phase CPU observations concentrate in channel commit and locking;
inclusive counts overlap and profiling timings are not qualified. Preserve
linearization and await protocol effects when investigating this cost.

Selected compiler: e6348bdf6fdc1b67b5c7425e9be2efc97daf18983db399efc7ef1aa436e23019. Raw frame:
/var/tmp/able-graal-static-forwarding1. The adjacent dated source manifest binds
selected inputs, immutable closure, raw observations and independent audit.
