# Future handle and Boolean value contexts

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

This checkpoint implements §6.11 Boolean contexts, §11.2.2 propagation and
§12.3 Future views without changing the AST, canonical stdlib or spec. The spec
hash remains `ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

## Value flow

`!(Future T)` and `Future !T` require different operations. Propagating the
former unwraps the returned outcome and retains its successful handle. Its
receiver, destination or caller subsequently chooses a handle or value view.
Propagating the latter waits for the task and inspects its result. The native
index fast path now emits its successful payload in handle view; general
propagation observes only top-level tasks before dispatching outcomes. Inference
follows the same order. Expected Future destinations also plan `or` in handle
view, while ordinary `or` retains its returned-value failure handling.

Conditions, logical negation, short-circuit operands and match/rescue guards
observe tasks recursively before applying truthiness. Short-circuit operators
return the selected resolved operand. Bytecode performs that conversion before
duplicating its left operand, retaining the resolved value on either branch.
Task failures re-raise the original Error; cancellation raises FutureError;
a returned Error remains a falsy returned value. Repeated reads keep memoization.

A bytecode spawn previously closed over `vm.interp`. A nested guard VM can
return to the pool before its task starts, clearing that field. The closure now
captures the interpreter directly. The focused guard test covers both runtimes
and both schedulers. Temporary stack instrumentation and the original failing
run remain in the evidence, with the instrumentation removed from source.

## Dynamic results

Every compiled Future result supplies a typed observer in its declaring program.
The cold linker selects a Boolean observer or scalar value observer from the
complete declaration tag. Observations run in the owner loader, preserving
nested payload Class identity. Scalar widening uses the ordinary assignability
rules; typed Future destinations keep their handle. Existing argument proof,
payload invariance, evaluation order and loader checks remain in force.

No per-container lowering or benchmark-specific compiler rule is introduced.
The helpers are ordinary JVM methods that Graal can inline through stable
method handles. Redefinition relinks both Boolean and scalar consumers.

## Evidence and process

Indexed postfix propagation preserves Future handles through receiver, bound
method, return and typed outcome contexts. A task producing an outcome is still
observed before propagation. Boolean contexts now read memoized Future values,
including nested tasks, short-circuit operands, guards, failures and cancellation.
Dynamic result consumers use typed owner-loader observers for truth and ordinary
scalar widening. The Go runtimes mirror Boolean reads; spawned bytecode closures
capture the interpreter rather than a pooled VM.

Full JVM short passes (640.848s, 2065 pass events). Both full strict Go suites
pass (262.110s treewalker, 249.958s bytecode; 3225 events each). The common fixture
has 90 lines and 38 expected output lines. Scoped vet and byte-identical compiler
and reference rebuilds pass. Compatibility is 428/461, retaining every prior
460 source, oracle and status. All 86 checksum smokes pass; 205 inputs preserve
all preceding 203. Three exact programs agree on all three runtimes. Ten extra
JVM edge checks pass; retained Go and dynamic-publication differences remain.
Seven accepted mutations fail without build failures.

The dynamic Future Boolean/scalar workload is 0.499009x native Go, with a
paired descriptive 95% interval of 0.481625–0.516618. Native Future reads use
an atomic completion fast path. All five cohorts and the upper interval meet
1.02. JVM receives 10000 warmups per cohort, Go 100; all 50500 warmup and 1000
measured checks pass. Quiet admission and full monitoring pass, with no JVM
compilation/invalidation in the timed phase. The first run retains its slower
closed-channel Go observer and has no selected-reference qualification. The
preceding compiler fails the new checksum and has no speed score. No warmed
qualification transfers to the preceding 85 workloads.

All 227 normative heading reviews remain unverified. Dynamic definitions still
lose preceding nominal declarations in the retained reproducer; Go also rejects
valid Future !T propagation in its checker and differs in dynamic result-shape
validation order. Other mutable nominal conversions and proof/publication work
remain open. The root runner retains three historical spec-fingerprint failures.
Full v12 and universal warmed 1.02x native Go remain unmet.

The selected code is closed by revisions 1–4 in
`/var/tmp/able-graal-future-context1`. Revision 1 contains the production change,
tests and fixture. Later revisions add the benchmark, required opcode inventory
classification and stronger native reference. Compiler and Go reference binaries
remain byte-identical across those later revisions. The 31 unique selected
inputs and eight documents are archived with the published manifest. All 543
external runtime/stdlib inputs remain unchanged.

Seven controls remove handle preservation, expected handle planning, dynamic
truth observation, dynamic scalar observation, nested task observation, Go
Boolean observation or the VM lifetime fix. All build and fail their probes.
The first Go Boolean control used an infinite `while Future(false)` probe;
its timeout is retained and replaced by a bounded guard control.

Do not infer value behavior from an erased FutureTask descriptor. Plan expected
handle flow before caching an outcome result. Do not retain pooled execution
objects in spawned work. Use a native memoized observer with an efficient
completion fast path before accepting a performance comparison.

The dynamic nominal reproducer is separate from Future truth conversion:
a self-contained Error producer returns false, while a later definition using
the preceding nominal type is omitted and leaves the older target installed.
The original output is retained rather than reclassified as a passing truth test.
