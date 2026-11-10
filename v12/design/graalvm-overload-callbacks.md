# Independent callback checks for overload candidates

V12 §7.7 requires each candidate to be type-checked against the call arguments
before specificity selects a winner. A callable return annotation supplies a
contract; it does not prove that the supplied callback body satisfies it.

The retained failure has two parameter shapes:

    fn choose(value:i64,cb:fn(i64)->bool)->bool{cb(value)}
    fn choose<R>(value:i64,cb:fn(i64)->R)->R{cb(value)}

The call choose(95_i64,fn(v){v+2_i64}) must discard the bool-callback candidate
and select R=i64, producing 97. The old compiler accepted the expected bool
signature without checking its body, chose the concrete overload, and failed
during emission. Both strict Go modes reject the original probes. Their trusted
execution also selects the bool contract and reports a return-type mismatch.
Those reference differences remain retained, rather than defining v12 behavior.

Candidate applicability now checks a lambda body in a temporary inference
context with the candidate's inputs and its own declared/contextual result.
Prescanning retains lexical bindings, mutable captures, defining package,
generic substitutions, Self, default-interface context and dynamic imports.
The ordinary flow return analysis collects explicit returns and the tail.
Expected result context remains active for nested generic calls such as
none<T>() -> ?T; independently stripping the context would reject valid code.
Void results discard the body value. Top-level Future value views and checked
semantic-return boundaries retain their existing rules; Future arguments do
not become covariant. Open runtime-dependent callback inference remains partial.

Generic candidate inference also receives private copies of lambda arguments.
Derived annotations belong to that candidate and do not constrain a later one.
An independent positive control uses an explicitly typed input but an inferred
result: a rejected generic bool candidate must not leave a bool result on the
source lambda and make the next generic candidate fail. The selected source
executes 151. A compiler without candidate isolation rejects it. The canonical
AST and complete invariant callable signatures remain unchanged.

The broader tests exposed an emission ownership defect. The early type walk can
demand a generic specialization while discovering a stored result's type.
collectFunctions can then include that exact declaration in the initial function
list while its pointer also remains in the pending queue. Once the body check
selected the correct native record result, the two owners emitted an identical
method twice and the JVM rejected the class. The initial function list now
owns those declarations. Pointer identity selects only the same declaration;
there is no deduplication by JVM spelling that could merge distinct private
proofs or nominal generations. This general queue rule applies to every type.

Tests cover both declaration orders, concise lambdas, explicit inputs, scalar
and native nominal stored results, mutable captures and argument/callback
effects, void results, nested generic result contexts, inherent methods, UFCS,
renamed imports, private aliases and different private implementations.
Negative cases preserve explicit return annotations, ambiguous parameter
signatures and ordinary specificity despite an incompatible outer return
context. Static and runtime-defined source use the same compiler.

One early negative test incorrectly expected a typed-pattern mismatch to fail
compilation. V12 §5.2.7 allows that pattern and requires an Error result without
introducing its binding; the later undefined-local read is expected. A separate
control captures the result and both parent and selected print mismatch.
The final negative instead uses an explicit function return contract, where
rejection is required. Original probes and the failed assertion are retained.

The new performance source is defined only at runtime. Its bounded loop calls
the overloaded helper with a callback that captures a small record and returns
i64. The native Go reference uses an ordinary generic function and closure with
the same arithmetic, captures and loop. There are no noinline barriers or named
container/compiler rules. The independent checksum is n*(n-1)/2+7*n.
Launch, source compilation, installation and warmup have separate records.
Selected calls retain native JVM parameter/results; this change adds no runtime
selection protocol or interpreter. Scheduler and IO sources are unchanged, and
general tasks continue to use virtual threads.

Every preceding fixture source/oracle/status and benchmark input is retained.
The full JVM inventory is partitioned into four complete batches; individual
passing leaves remain below one minute. The conformance driver runs the existing
unchanged fixture checker with two independent workers, and the smoke driver
runs two independent benchmark processes. Timing waits for this checkpoint's
own correctness runs and smokes. Normal background activity remains permitted
and informational, as directed by the maintainer. All cohorts, misses and JIT
events remain visible. Mutation controls build separate compilers and exercise
body checking, candidate isolation, result context and initial emission ownership.

This work does not complete arbitrary forwarding through overloaded groups,
stored-lambda overloaded constraints, qualified/local-flow inference or general
runtime-dependent overload selection. The Go reference differences, retired executable/proof and Error/interface graphs, broader
host/concurrency coverage and universal native-Go performance remain open.
No full v12 section or universal performance qualification follows from these
closed callback examples.

Checkpoint: /var/tmp/able-graal-overload-context1.
Measurements and final audit: ../docs/perf-baselines/2026-11-02-graal-overload-callbacks.md.

