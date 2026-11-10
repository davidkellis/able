# Consumer requests for native generic interface slots

Status: implemented and qualified for known requests before producer compilation.
Parent checkpoint: `/var/tmp/able-graal-static-results1` (immutable).
Evidence: `/var/tmp/able-graal-generic-slots1`.

The contract is v12 §10.3.4: type arguments instantiate the method slot already
captured by an interface value. They never repeat implementation selection.
§13.5 permits consumers to call that slot without importing a private impl.

The retained failure was `a:Lens:=make(); a.copy().label(1_i64)` when only the
consumer requested `label<i64>`. The producer emitted only specializations used
by its own source, so the captured dictionary had no matching native method.

Artifacts now carry sorted compiler-owned method requests, identified by their
interface declaration family, bound interface arguments, method and concrete
method arguments. Cold source-package acquisition and runtime definition
compilation forward that metadata to the ordinary compiler. Its existing
specialization planner emits the producer's selected override or default, then
ordinary native interface slots and exact handles serve calls. Declaration
snapshots retain the producer's request inventory. Updates merge caller and
producer files, so an updater that never used a generic method cannot remove
its existing native slot. The emitted inventory remains sorted and deduplicated.
Native carriers, private state, aliases, Self-return dictionaries and
replacement keep their
existing implementation paths. There is no nominal-name exception or new
per-call interpreter.

Requests without an available declaration remain pending. A type identity is
not a constraint dictionary: requests carrying proof evidence, constrained
methods and dependent obligations remain outside this transport. The compiler
does not pick a different consumer proof in the producer's scope. Unavailable
consumer-only nominal arguments also remain unresolved rather than blocking
unrelated package acquisition. The existing checked link reports missing slots.

A later runtime consumer can still request a new specialization after the
producer is loaded. The exact reproducer is retained as `late-request2` in the
working evidence directory. Supporting it requires extending the original
captured slot while preserving its body and live storage; rebuilding a package
or selecting a consumer default is insufficient. This increment forwards known
requests before producer compilation and does not claim that extension.

Focused tests include two private producer scopes, generic defaults, private
mutating overrides, saved views across replacement, bound interface arguments,
i32/i64/bool/String results and protocol version rejection. A six-line source
fixture passes both Go interpreter harnesses. Two new benchmarks use native
scalar generic slots, with a factory once per loop or once per iteration.
Native Go uses ordinary optimizable interface methods with the corresponding
concrete scalar arguments. Both independently check n*(n-1)//2+7*n.

Keep the compiler and embedded runtime frozen throughout the JVM run, including
child compiler builds under the same overlay. Treat checksum diagnostics as
unranked. Qualification waits for validation, then requires quiet admission,
whole-host build/test monitoring and recursive JIT-phase checks for each cohort.
Full v12 coverage and universal warmed <=1.02 native Go remain open.

For a later slot extension, retain the original declaration graph and captured
implementation body, including private helper functions and declaration-owned
global locations. Re-reading repaired or replaced source files cannot recover
that snapshot. New native methods must still reference the original mutable
carrier; copying its fields into a new instance would lose aliasing. The current
nominal-sharing proof checks full class images and their dependency graphs, so a
new method table cannot be admitted merely because its fields look the same.
Any separate extension mode must prove its original field and method references
and publish the entire slot atomically. Preserve the late-request failure until
those properties have executable controls.

Source compatibility is not itself a complete normative audit. The retained
`exec/10_17_interface_overload_dispatch` fixture declares two `format` signatures
in one interface, while §7.7 explicitly leaves interfaces with one signature per
method. Both Go source harnesses execute that fixture; the JVM rejects the
interface. Keep its historical input/oracle and its raw compatibility status.
Do not add interface overloads merely to raise the passing-fixture count. The
exact sources, spec digest and both passing Go records are in
`source-oracle-review2.json`. The negative static method-bound and bare-return
fixtures also need a separate review of compile-time versus runtime diagnostics.

The §7.7 single-signature rule also makes a declaration family and method name
an unambiguous slot identity; ordered method type arguments specialize that slot.
Function and inherent-method overloads remain separate contracts.

Consumer requests now reach source-backed producer compilation and runtime
redefinition. The ordinary specialization planner emits the producer's native
generic interface slot, retaining its captured private override or default.
Parsed declaration snapshots retain known requests across different updater
artifacts; two consecutive replacements keep the producer's prior requests.
Tests preserve distinct producer dictionaries, mutable aliases, Self results,
saved views across replacement, bound interface arguments and primitive results.

The final JVM short suite passes (798.048s,
2242 pass events). Both strict Go interpreter suites pass
(273.141s treewalker, 262.295s bytecode;
3257 pass events each). All 105 checksum smokes pass with
262 benchmark inputs, retaining the preceding 256 unchanged. The shared six-line
fixture passes both Go modes. The five-line separate-updater regression, thirty-two count controls, the
earlier-compiler negative control, scoped vet and a byte-identical frozen rebuild pass.

Conservative source compatibility is 455/477. All 476 preceding source fixtures,
expectations and reviewed statuses are unchanged. Five repeats of each of two
scheduler-dependent fixtures preserve their existing mismatches. Nine compile failures, three output
mismatches and ten unverified diagnostics remain, and all 227 normative heading
reviews remain unverified. The root runner still fails three historical
spec-fingerprint checks; the specification and external runtime inputs are unchanged.

The two new generic interface workloads qualify at
0.575554x (one factory) and
0.079502x (repeated factory) native Go runtime after warmup.
All seven preceding controls are freshly qualified on this compiler. Every
selected cohort and upper descriptive interval meets 1.02. The other 96 checksum
workloads receive no performance qualification from these results.

Full v12 conformance and the universal warmed <=1.02 native Go target remain unmet.
New specializations requested only after a producer has loaded still fail in the
retained late-request probe. Consumer constraint dictionaries, dependent bounds
and unavailable consumer nominal arguments need transport and materialization.
General overload/generic dispatch, live references, broader dynamic typing and
remaining nominal/return contexts also remain open. Requests never replace a
producer override with a consumer default or silently reselect a private proof.

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-consumer-interface-demands.md).
