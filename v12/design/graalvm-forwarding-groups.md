# Callback inputs through overload groups

The compiler now derives unannotated callback inputs through ordinary overload
groups and simple package aliases. It considers each declaration using the known
other arguments, explicit source type arguments, final nullable defaults and
available generic constraints. Every remaining viable declaration must provide
an identical full semantic input vector, including dictionary identities. An
unknown vector or disagreement provides no inferred annotation. This input pass
does not choose a winner: the ordinary candidate matcher checks complete callback
bodies/results and specificity after those inputs are available.

This extends the prior independent-candidate body checks, partial callback input
resolution and stored monomorphic callback prepass. It does not introduce erased
function types, per-container lowering, or a special rule for an application.
Static and runtime-defined code use the same compiler path and native ABI.

The declaration home resolves constraint names; the caller supplies available
implementation evidence. Ordinary bounds are checked when their subject is
known. Dependent bounds wait until every referenced generic parameter is bound.
Only proven incompatibility removes a candidate. Imported private members remain
hidden, and private implementation choices in the caller/declaration retain
identity through the full input-vector comparison.

Sibling lambda arguments are cloned before inference. An incomplete formal
contract supplies its known inputs without starting an independent usage probe.
The sibling body can then infer a result that constrains another callback input.
An explicitly declared sibling result defines its signature; the full normal
matcher subsequently checks its body. Required Future value projection and
nullable completion use the existing generic argument path.

Usage inference now shares its active bounded probe across temporary inference
contexts and stored callback walks. A depth lease distinguishes an active search
from a retained, exhausted context; unrelated calls receive a fresh budget.
The exploratory compiler reproduced a fatal Go stack overflow on mutually
forwarded sibling callbacks. That compiler, exact source and full stderr remain
retained. The selected compiler terminates with an ordinary missing-type
diagnostic for the unanchored cycle. The regression test accepts future successful
compilation as well as an ordinary diagnostic, while rejecting a crash, signal,
parser failure or timeout. This is a resource guard, not a normative rule that
such a program must be rejected. The same cycle with an explicit result anchor
compiles and executes the nonrecursive control path.

Coverage includes numeric/text overloads, callback position, nullable arguments,
explicit type arguments, Future projection, stored and aliased closures, mutable
captures, generic/nominal results, forwarding chains, ordinary/dependent bounds,
sibling lambdas, imported aliases and private proofs. Negative cases preserve
monomorphic storage, conflicting full input vectors and private visibility.
The shared static fixture independently agrees across both Go interpreters and
the JVM. The original combined static/runtime-defined probe is retained: both
Go modes pass its static half and report String/i64 contract errors in its
dynamic half. JVM tests cover that dynamic behavior without modifying the Go
oracle or dropping the original failed probe.

The new native-Go comparison installs its Able source at runtime, then reduces
one million closure calls through an inferred forwarding helper. The closure
captures a small mutable record; generic result selection keeps i64 carriers.
Native Go uses ordinary generic helpers and a stored closure without inlining
barriers. Both implement the same loop and n*(n-1)/2+7*n checksum. Generated
step(long) and call(long) methods, independent count controls, raw excluded
warmups, all cohorts and JIT phase review are retained with compiler identity.
Short checksum comparisons establish correctness only. General concurrency still
uses Java virtual threads, with the scheduler/IO/await class images unchanged.

The initial full bytecode suite retained one failed cancellation test:
TestFutureCancelBeforeStart used future_yield() to try to delay a task returning
42, but the goroutine could legally resolve before the caller requested cancel.
Section 12.2 makes cancellation a request, not retroactive cancellation of a
completed task. A test-only native channel barrier now prevents the task from
proceeding until RequestCancel has been issued. Its Cancelled/status/value
assertions are unchanged; no runtime semantics or production code changed.
The corrected test passes 100 repetitions in each mode; both complete reference
suites are rerun. The original full failure and unchanged assertions remain
retained. The JVM compiler rebuild after this test-only edit is byte-identical.

The ordinary forwarding timing window retains ForkJoinPool.runWorker
compilation spans in all five measured phases. A separately declared follow-up
adds a 200ms nonblocking carrier hold after 40000 excluded workload warmups,
then runs the last 10000 excluded warmups before sampling. It repeats all five
paired cohorts and keeps the original unqualified window. The program's work,
inputs, ABI and 50000 warmup payload count are unchanged; the extra settling
period is part of excluded initial warmup, never timed execution. Raw records
retain the settling duration and the full JIT review determines qualification.
This protocol establishes no qualification for other application shapes.

An initial measurement launch copied only the top-level harness class and
failed before JVM samples because its nested exception class was missing. Its
Go-only observation supplies no paired timing result. The failure and artifacts
remain retained, and complete windows use fresh directories with all unchanged
companion classes and separate process stdout. Copy every companion class when
reusing a compiled harness, and validate class loading before launching cohorts.

Remaining work includes receiver/static method groups, nested qualified paths,
arbitrary local control flow, open callable constraints, runtime-dependent
selection, and the rest of the full v12/performance roadmap. Exact compiler
counts and timing disposition are in the adjacent dated performance record.
Full v12 and universal warmed execution within 1.02x native Go are not established.

Process: retain the original reproducer and independent expected output before
editing; clone inferred annotations for every candidate; distinguish a proven
incompatibility from unavailable context; carry inference budgets across nested
contexts; preserve each rejected candidate and every timing miss. Build negative
controls that remove individual mechanisms and require their positive source
checks to fail. Do not convert a compiler limitation into a language rule or
rewrite a failed runtime-specific probe into a smaller passing one.
