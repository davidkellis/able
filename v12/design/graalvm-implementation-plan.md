# Able v12 on GraalVM

Date: 2026-10-23
Status: active implementation direction, selected by the maintainer

Earlier checkpoint (2026-11-09): [captured generic source slots](graalvm-late-captured-generic-source.md).
90 JVM roots and the new shared fixture pass; the new native-Go loop qualifies at
0.276978x. Full v12/native-Go application acceptance remains open.

Earlier checkpoint (2026-11-09): [merged compiler contexts](graalvm-merged-compiler-context.md).
95 roots pass; two native-Go rows qualify. Full normative/application acceptance remains open.

Earlier checkpoint (2026-11-09): [shared static dependency state](graalvm-static-dependency-state.md).
111 roots pass; three fresh native-Go rows qualify. Full normative/application acceptance remains open.

## Objective

Implement the v12 language so that Able applications, including code defined
at runtime, reach the performance of semantically equivalent native Go
programs. GraalVM supplies optimizing compilation and JVM services; Able
still needs correct lowering, representations, dispatch, runtime services,
and evidence that the resulting programs are fast.

This direction supersedes the older prohibition on a separate foreign/JIT
backend. The old measurements concern the Go compiler and interpreters, not
the performance potential or admission of this JVM implementation.

## Latest bounded checkpoint

The Graal compiler now provides `ablegraal test [OPTIONS] [TARGETS...]`.
It shares argument parsing and file discovery with the Go CLI, checks production
and test sources together, and compiles an ordinary Able runner that invokes the
canonical testing harness. List mode, all six filter arrays, doc/progress/TAP/JSON
reporters, private package scope, independent roots and 0/1/2 exit codes are
covered. Test sources initialize once; production main functions are not selected.
Runtime/compiler failures are distinguished from failed test cases.

Fresh validation: 230 JVM roots/108 subtests pass without skips; maximum
21.45s per root. Shared Go driver/parser/CLI checks pass 41 roots/10 subtests.
All 559 corpus source/oracle/outcome records are preserved: 540 pass, nine
compile_error and ten default diagnostic_unverified cases. All ten exact strict
diagnostics pass separately. Seven shared Go adapter roots, scoped vet and an identical
staged compiler rebuild pass. Correction (2026-11-09, next session): the Codex
session ended after only 12 of the 28 actual-checkout JVM roots had run; the
remaining claim was never verified. The full suite was rerun afterwards (see
graalvm-test-command.md, "Canonical run options"). The original full wrapper retains
three inherited admission/budget failures and stops before Go suites. No AST,
parser grammar, shared fixture, Go interpreter/checker or canonical stdlib source
changed; their earlier evidence retains that unchanged scope.

The fresh complete 65536-byte pipe run measures 159915.495 ns for Able on Graal
versus 102234.772 ns for standalone handwritten native Go: 1.564199x.
The <=1.02x goal remains unmet. All five JVM windows retain regular-entry level-4
JVMCI guest code; all measured windows JIT-clean: true. Five cohorts
use 320000 excluded JVM warmups and 100 Go warmups, then 4000 measured calls per
implementation. All 1600500 warmup and 40000 measured payloads are checked.
Normal host activity and every cohort are retained. This tooling change makes no
speedup claim; older qualifications retain their compiler/artifact scopes. No
timing transfers to the separately built actual-checkout binary are claimed.

Full v12 and full testing-tool acceptance remain open. The existing canonical
SpecFramework.run ignores repeat, shuffle_seed and parallelism; its retained
--repeat 2 probe emits only one pass. The adapter forwards all fields correctly,
as verified by a custom framework. A selective import of describe/expect/eq still
fails checking at Expectation.to; the documented able.spec.* form works. These
failures are retained, not counted as passing behavior. Consumer dictionaries,
nominal/callable ownership graphs and concurrent/IO performance misses remain.
Wider void-union coercion, inferred/top-level propagation and nil/void Error
questions remain explicit. Tasks continue to use virtual threads.

Heavy jobs remain serial under the original 3 GiB cap, 2 GiB high, zero swap,
128 pids and 8 GiB host reserve. Peak observed before sealing/audit: 1.131
GiB; no OOM observed. Short scopes can exit before a final cgroup sample; those
sampling gaps are listed in the machine record. Frozen workspaces and archived
and canonical external stdlib are untouched.

See [test-command adapter](graalvm-test-command.md).

## Earlier bounded checkpoint: exception scratch allocation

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

See [design](graalvm-ensure-scratch-initialization.md).

## Execution architecture

Keep the existing parser/AST contract. Lower supported Able source to JVM
methods in class files, assembled into JARs. Graal compiles hot JVM methods
to machine code. Use the same lowerer for dynamic source and load its classes
into the running JVM. No second interpreter or Truffle execution engine is
required for this architecture.

Source acquisition, parsing, checking where appropriate, class generation,
linking, first execution, and optimized execution are distinct costs. Runtime
source must remain dynamically typed as required by spec section 6.10; the
prototype's restricted typed dynamic ABI is a subset, not the final design.

Primitive values use primitive JVM parameters, locals, return values, and
typed array storage. Structs, unions, generic nominal types, and interface
implementations use shared nominal translation rules. Specialization follows
types and semantic operations, never the spelling of a container or program.
Do not put ordinary execution behind `runtime.Value`, semantic-cell transport,
Go callbacks, reflective invocation, or a generic opcode dispatcher.

Dynamic namespaces own symbols, definitions, and their publication lifetimes.
A call site may specialize to a stable runtime shape and target. When a symbol
is replaced, sites must relink/invalidate before subsequent calls can assume
the old target. A racing call may execute either complete definition, as the
spec permits. Argument/result shape mismatches must fail at the boundary.
Never retain a stale valid target when the replacement has an unsupported
shape.

Use exact JVM method types and `invokedynamic` sites for currently supported
dynamic calls. `MutableCallSite.setTarget` plus `syncAll` publishes changes;
the valid steady path invokes the target without a symbol-map lookup,
reflection, argument array, or scalar boxing. Missing/invalid targets must
be ordinary throwing targets rather than failing bootstrap permanently, so
a later definition can repair the call site.

Future polymorphic boundaries need guards/caches whose assumptions are
explicit and invalidated on changes to types, methods, interfaces, overloads,
or definitions. Choose their shape from semantic coverage and profiles; the
current all-`i64` import lane does not authorize pretending every dynamic
value is an integer.

The dynamic registry and runtime capability classes must be shared across
generated class loaders. Nominal identity and layout compatibility across
dynamic compilations require an explicit policy before exchanging nominal
objects; independently generated same-named JVM classes are not automatically
the same Able type. Old active calls and their classes must stay valid while
new definitions publish. Reclamation, source/artifact caches, and loader
lifetimes need bounded ownership, not permanent unbounded registries.

Use JVM memory management and virtual threads to implement the v12 shared
memory/concurrency contract. Complete futures, channels, mutexes, cancellation,
flush, ordering, and host-call suspension against spec section 12. Virtual
threads alone do not establish full semantic parity. Do not reproduce the
Go bridge's goroutine-identity probes or per-operation scheduling overhead.

## Retained foundations

The dynamic call boundary uses typed JVM call sites with synchronized
redefinition rather than hot reflection. Non-escaping local array literals
can use typed JVM locals after a complete use/escape audit. Immutable Java
runtime helpers are reused across compiler processes with source/toolchain
invalidation and atomic cache publication.

The mechanisms and their limits are recorded in
`graalvm-local-array-scalar-replacement.md` and the dated JVM performance
records. They do not complete general dynamic values, nominal interchange,
numeric types, error conversion, or concurrency conformance.

Native floating carriers, width-aware integers through 64 bits, and an
executable exec-corpus/spec-heading inventory are now available. Their scope
and remaining gaps are recorded in `graalvm-numeric-conformance.md`.

Lexical identities, void/nil and operand-returning logic, assignment and
for-pattern values, function/lambda inference, package union identities,
recursive nominal reservation, and source diagnostics are recorded in
`graalvm-lexical-values-conformance.md`. That lexical checkpoint passes
177/317 fixtures with repeated execution; the normative coverage and performance
gates remain open.
Module fields/initialization, early declaration imports, defining-package
template contexts, forward nominal layouts, and corrected branch semantics
are recorded in `graalvm-modules-conformance.md`.
Shared CLI/JVM source resolution, future helpers, virtual-thread execution,
loop fairness, and bounded pure task evaluation are recorded in
`graalvm-resolution-scheduler.md`. The complete Future protocol and
kernel/stdlib lowering remain open.
Shared Unicode/source-encoding and JVM metadata corrections, plus the
unresolved keyword-policy contradiction, are in
`graalvm-identifiers-encoding.md`.
Typed task/result/handle contexts, canonical status, rendezvous synchronization,
await commit/cancellation fixes, and bounded contextual execution are recorded
in `graalvm-future-protocol.md`. Captured interface views, concrete Self,
caller-selected generic dictionaries, characters, construction, and checked
casts are recorded in `graalvm-interface-values.md`. Wide primitive arithmetic,
typed DivMod, numeric/exception boundaries, Error exports, and compound ordering
are recorded in `graalvm-wide-integers.md`. Generic interface composition and
reference dictionary corrections are in `graalvm-interface-composition.md`.
General method/implementation targets, alias/definition identities, native
scalar/Unicode/UTF-8/Ratio exports, and the pinned-source provenance correction
are in `graalvm-method-targets.md`. Unified callable candidates, generic payload
patterns, alias inference, residual bindings, and reference fixes are in
`graalvm-callable-patterns.md`. Shared union resolution, nested/recursive
alternatives, numeric guards, and composite outcome flows are recorded in
`graalvm-union-outcomes.md`. Tested cleanup transfers, conditional handler
captures, and shared bytecode scope/frame corrections are recorded in
`graalvm-ensure-or-scopes.md`. Ordinary function groups, nullable calls,
contextual function values, and reference/runtime gaps are in
`graalvm-function-overloads.md`. Checked callable values and module exports,
the isolated inventory comparison, and current measurements are in
`graalvm-checked-function-exports.md`. Partial/bound callable values, Apply
invocation and current evidence are in `graalvm-partial-callables.md`. The
pipe, implicit receiver, power stack and checked integer doubling work is in
`graalvm-pipes-and-implicit-receivers.md`. Lazy generators, callback suspension,
ordinary iteration, linear continuations and private-loop fusion are in
`graalvm-generators-and-iteration.md`. Loop/breakpoint/while results, shared unit
syntax, proven static callback expansion and preserved logical diagnostic chains
are recorded in `graalvm-control-flow-and-unit.md`. The generator scorecard adds two rows
to the preceding twenty-two, preserving earlier array/float and real handoff
misses. Static callback expansion meets the kernel gate after verified warmup;
linear generators and general suspension still need work. Earlier ten-warmup
generator scores included compilation in timed samples; retain the raw reports
and use the corrected fifty-warmup comparison. Applications
and the full Awaitable/kernel contracts remain unverified.

Imported interface identities, alias implementation headers, declaration-owned
defaults, reference base-argument fixes and canonical numeric result construction
are in `graalvm-interface-definition-contexts.md`. The counter-check experiment
was withdrawn after per-row regressions; its exact source and measured results
remain archived. Current primary timing retains all 24 rows and misses ten.

## Conformance work

Create a spec-to-test inventory that distinguishes implemented behavior,
partial behavior, known failures, and unsupported surfaces. Start with:

1. Primitive types, literals, numeric promotion/overflow, casts, and truthiness.
2. Nominal types, aliases, generics/HKTs, interface/overload selection,
   closures/capture, patterns, control flow, errors, and cleanup.
3. Packages, canonical stdlib/kernel, strings/Unicode, IO, host interop,
   testing tooling, and diagnostic source locations.
4. Dynamic namespace operations, definitions/eval, values and callable
   interchange, compiled callbacks, invalidation, and concurrent replacement.
5. Complete future/channel/mutex/await behavior and host blocking.

Use shared fixtures and the Go implementations where they match the spec.
When the Go compiler rejects or misimplements a feature, retain a focused
spec-based expected-output/error test and track the discrepancy. Matching
two implementations' bug is not conformance. Reuse existing grammar/AST
coverage; introduce parser work only when a reproduced frontend gap requires
it.

Keep source below 1,000 lines and individual tests below a minute. Preserve
existing cases when splitting modules and separate heavy parity groups as
coverage grows.

## Performance acceptance

Use unlike verified applications whose equivalent native Go programs perform
the same work and preserve numeric, allocation, data, and concurrency
semantics. Include arithmetic, arrays/collections, text, nominal and generic
dispatch, closures, dynamic compilation/redefinition, and concurrent tasks.
Unsupported applications remain visible as blockers.

Report separately:

- Compiler time and artifact size.
- JVM launch and one-shot application latency.
- Source-to-first-result dynamic compilation/link time.
- Warmup trajectory, including JIT compilation and invalidation.
- Sustained execution throughput and tail latency after warmup.
- Allocation rate, retained memory, and GC costs.

Do not compare a warmed JVM loop with a Go process launch or exclude source
compilation from a purported cold dynamic result. A boundary microbenchmark
proves only that boundary; it cannot establish application-level parity.
Do not remove checks from Able or add overhead to Go to improve a ratio.

Record source/artifact hashes, JDK/Go versions, JVM flags, logical CPU budget,
affinity, input, expected output, raw samples, and timing scopes. Use repeated
alternating cohorts and at least five samples for performance decisions.
Keep individual samples bounded and heavy artifacts under `/var/tmp`.

The completion limit selected on 2026-10-23 is warmed Able execution time /
equivalent native Go execution time <= 1.02 on every measured representative
application. Initial JVM/JIT warmup is excluded from that ratio and reported
separately; source compilation, relinking, and cold execution retain their own
measurements. Full v12 semantics remain mandatory, including required stdlib
and tooling. Unsupported/untested applications cannot count as passes. Report
each row and its uncertainty; an overall average cannot
hide a badly regressing application. Investigate missed targets using JIT
compilation/inlining evidence, profiles, allocation data, and generated JVM
code. Keep changes general and rerun relevant semantic/regression controls.

## Completion and next selection

Completion requires v12 conformance coverage and measured performance at the
declared Go target, including stable dynamic code and correct redefinition.
Choosing Graal, passing prototype tests, or emitting `invokedynamic` does not
by itself meet that bar.

Complete the coverage inventory and primitive/boundary support needed by
representative applications, then use
measured misses to choose the next shared lowering/runtime change. Preserve
the other runtimes as oracles without resuming their unrelated performance
experiments.

## JVM references

- [MutableCallSite publication and synchronization](https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/invoke/MutableCallSite.html)
- [MethodHandles.Lookup and access checking](https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/invoke/MethodHandles.Lookup.html)
- [JVM constant pool and BootstrapMethods format](https://docs.oracle.com/javase/specs/jvms/se25/html/jvms-4.html)

Explicit named implementation namespaces, captured defaults, generic target and
method selection, typed adapters, statics, partial values, imports and pipes are
recorded in `graalvm-named-implementations.md`. That named checkpoint is
183/320 and the warmed native gate 14/26. Full spec coverage and representative
application/native parity remain open; a concrete-default speed experiment was
withdrawn after providing no meaningful gain.

Qualified calls, concrete defaults, concrete Self callable values, common-carrier
composites, inherited Self view preservation and reference namespace corrections
are recorded in `graalvm-interface-calls.md`. The current repeated corpus is
186/321 and the warmed gate 15/27; the new qualified composite kernel meets 1.02.
Full v12, mixed-carrier/interface-valued intersections, inheritance/coherence and
representative application/native parity remain open.


Generic signature/default declaration scope, deferred nominal method
specialization and typed Index reads/statement writes are recorded in
`graalvm-index-protocols-and-signature-contexts.md`. This checkpoint passes
194/324 repeated exec fixtures and 15/30 warmed native gates. Indexed assignment
results remain an explicit conflict between 5.3 and 14.1.1; no normative result
change has landed. Full v12, generic/callable proof contexts, native-array outcome
interoperability and representative application/native parity remain open.


Declaration-preserving repeated/diamond imports, source wildcard exports,
separate public namespaces and shared reference import/function-identity fixes
are recorded in `graalvm-module-reexports.md`. This checkpoint passes 195/325
repeated exec fixtures and 15/31 warmed native gates. The new dynamically compiled
module re-export row is 1.036515x Go and misses 1.02. Full language/module coverage,
canonical kernel/stdlib support and representative application/native parity
remain open.


Tested generic result contexts, contextual argument retries, callable result
projection and early specialization deferral are recorded in
`graalvm-generic-result-contexts.md`. This checkpoint passes 197/326 repeated
fixtures and 15/32 warmed native gates. The new callback/nominal row is 1.612088x
Go and misses 1.02. Full method/flow/context inference, canonical kernel/stdlib,
dynamic ABI, complete v12 and representative application parity remain open.


General outcome/explicit-union conversion, checked return alternatives, recovered
Error identity and isolated canonical bootstrap are recorded in
`graalvm-outcome-union-bootstrap.md`. The selected-cache corpus passes 198/327;
the separate canonical-source matrix passes 199/327. Warmed native gates pass
15/33, with outcome conversion at 1.603881x. Complete canonical callable
specificity, full outcome/truthiness/context rules, stable local initialization,
remaining v12 surfaces and representative application performance. Both the
language-completion and universal 1.02 requirements remain open.


Generic method result contexts, an approved inherent/interface exact-signature
tie-break after ordinary specificity, unresolved returned-local contexts and stable
local initialization are recorded in `graalvm-method-contexts-and-ties.md`.
The selected-cache matrix passes 205/330; unchanged canonical sources pass 208/330.
Warmed native gates pass 15/34; the method/callback row is 1.539177x. Complete
String/kernel identity, remaining contexts, reference constraint specificity and
all broader v12/native gates. Indexed assignment results remain pending.


Explicit map types, retained dynamic static imports and primitive dictionary
optimization are recorded in `graalvm-explicit-map-types.md`.
Selected passes 242/357; frozen/corrected canonical pass 278/357. Warmed gate:
18/39. Full normative coverage, capability capture, dynamic ABI and universal
native parity remain open.


Trailing struct bounds and declaration/caller scope validation are recorded in
`graalvm-nominal-bound-scopes.md`. Selected passes 243/358; frozen/corrected
canonical pass 279/358, preserving all 357 earlier inputs/passes. Warmed
gates pass 17/39 with identical earlier benchmark class images. Generic
field dictionaries, full normative coverage and universal native parity remain open.


Generic nominal field and callable evidence now follows per-value type arguments;
canonical storage caches keep ABI-only metadata, and contextual lambda annotations
are cloned per specialization. See `graalvm-field-evidence.md`. Selected passes
245/360; frozen/corrected canonical pass 281/360, retaining all 358
prior inputs/passes. Warmed gates pass 17/39 with identical preceding benchmark
class images. Go private Score probes and runtime heterogeneous proof selection
remain gaps. Full normative coverage and universal native parity remain open.


Generic union evidence, implementation Self, fixed-alternative inference and empty
array contexts now execute the existing persistent map/set fixture. See
`graalvm-union-evidence.md`. Repeated selected passes 247/361; frozen/corrected
canonical pass 283/361; all 360 earlier inputs/passes remain. Current
benchmark classes are identical to field-evidence; retain its last measured 17/39
without a new timing claim. Two-private-package constrained implementation
specialization, full normative coverage and universal native parity remain open.


Constrained implementation eligibility, materialization and per-request selection now
retain captured private proofs on shared carriers, including extra unrelated evidence.
Strict UTF-8 and constant-charset encoding improve the measured String row by 38.6%
to 2.266767x Go. See `graalvm-implementation-evidence.md`. Repeated selected passes
248/362; frozen/corrected canonical pass 284/362, preserving all 361 earlier inputs
and passes. Warmed gates pass 17/39; all 50,000 warmup/10,000 timed checksums match.
The final proof-selection corrections emit identical complete benchmark classes to
the measured candidate. Parameterized-interface default argument evidence, broader
v12 coverage, reference discrepancies and universal native parity remain open.


Per-use parameterized-interface evidence now supports tested defaults, generic slots,
aliases, inferred generic functions, fields and captured views on shared JVM classes.
Inherited lookup has a target-construction guard across caller-scope changes.
See `graalvm-interface-argument-evidence.md`. Repeated selected passes 249/363;
frozen/corrected canonical pass 285/363, preserving all 362 earlier inputs/passes.
All 39 static/dynamic benchmark class images match the preceding checkpoint,
including exact archived input paths. No fresh timing; retain last measured 17/39.
Common argument evidence after joins, broader v12/reference gaps and universal
native parity remain open.
