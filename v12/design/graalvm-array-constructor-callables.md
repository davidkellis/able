# Array constructor callables and static factory values

Date: 2026-11-08 (local session date)

Kernel Array new/with_capacity now retain ordinary static declarations and
callable identities. Saved, copied, partial, generic-return and dynamic producer
factories use the shared static target matcher and callable ABI. Fixed aliases
can infer their complete callable signature. Ordinary nominal factory methods
reuse the same machinery; complete calls returning functions retain precedence.

Direct spawned construction stages arguments/conversions in the caller and runs
the constructor in the task. Negative counts remain catchable failures; nonlocal
return/break/continue in capacity arguments prevent construction/task submission
and preserve ensure cleanup. Only the generated kernel delegate's Self qualifier
can use the new native substitution shortcut; captured interface statics retain
their dictionaries. The three previous constructor controls now pass and still
fail on the previous compiler. No broader coercion or namespace rule was chosen.

Fresh selected scope: 588 JVM roots/852 subtests and 250
Go roots/74 subtests, no skips. All 553 strict exec IDs pass per
Go mode/harness (2212 explicit passes). Both AST modes pass 183 IDs plus 54
scheduler children under the existing warn policy. JVM corpus: 534/553 pass,
nine compile failures and ten default diagnostic-unverified cases. All previous
552 source/oracle/status records remain unchanged. All ten strict diagnostics
pass separately. Vet, ten actual-checkout roots and four fixture passes pass.
The original wrapper keeps the same three inherited budget/admission failures.

Complete pipe: 167990.304 ns versus 101047.090 ns for standalone
handwritten native Go, 1.662495x after excluded warmup. All five cohorts remain;
JIT-clean windows: True. Every timed window has
regular level4 JVMCI guest entries. Qualified: False.
No older row qualification or speed attribution transfers. Full v12 and
universal warmed <=1.02x remain unmet. General tasks still use virtual threads.

All heavy work uses the original serialized 3 GiB/2 GiB high/zero-swap runner,
128 pids and an 8 GiB host reserve. Pre-publication observed peak: 1.484 GiB;
no OOM observed. Owned rebuildable cache allocation removed: 1.843 GiB.
All 6102 selected actual sources match; 13 code/fixture paths changed. Frozen
predecessors, archived sources and canonical external stdlib remain untouched.
The initial nonlocal-operand failure, missing fixture string import, interrupted
overbroad-guard validation and archived-executable permission failure remain
separate. Complete source preimages for all five recorded attempts are retained.

Next: remaining unconstrained/foreign constructor and polymorphic callable
graphs, kernel storage handles and metadata compounds/conversions. Reconcile
uninitialized nonnullable slots and Go nullable omission. Complete iterator-close
failure propagation, normative/foreign coverage and native-Go application costs.
Preserve cancellation and scheduling progress while optimizing measured costs.
General void-union coercion, inferred/top-level propagation, nil/void Error
implementations and non-callable field collisions remain unchosen.

Workspace: `/var/tmp/able-graal-array-constructors-kpltzpeb`. Selected compiler: `005ca1af5b75115e58f34944575af7135c0ebaa9d77b90e13c9a32737775be40`.
Design: `v12/design/graalvm-array-constructor-callables.md`.
Validation: `v12/docs/graal-array-constructor-callables-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-array-constructor-callables.md`.


## Implementation rationale

Canonical Array constructors were omitted from the kernel method export pool.
The compiler only recognized direct factory expressions, leaving saved methods
and spawned calls without ordinary targets. Their exported bodies now delegate
through Self to the existing native Array factory emitter. This is the §6.12.0
language/kernel buffer boundary. Ordinary nominal containers receive no native
representation or special lowering branch.

Static callable planning supplies missing argument types and the expected result
to the existing static declaration/interface target resolver. Concrete qualifiers
can recover a unique full parameter list without a callable annotation. Static
parameter planning uses offset zero; instance methods retain their receiver
offset. Caller arguments are captured by the existing partial and spawn plans.
A complete applicable call takes precedence over partial construction, including
when it returns another function. Scoped visibility, aliases, owner/method
inference and ordinary conversions remain in the shared target machinery.

Complete kernel constructor calls bypass instance partial-member planning.
Statement emission now reaches the same factory emitter as value emission.
If the count unconditionally transfers control, the factory is Never: it emits
the checked count and no uninitialized object, allocation or constructor call.
Explicit argument/type-argument arity is still checked. Return, break, continue,
ensure cleanup and caller-side spawned transfers have focused regressions.

The first substitution guard accepted every Array-valued type parameter. Review
found that this could bypass a captured interface static. Candidate validation
was stopped and the guard restricted to the generated kernel delegate's Self.
The retained unguarded compiler fails the new dictionary control; the selected
compiler prints 0/41/43, preserving concrete inherent and constrained interface
selection. Separate saved constrained-static controls also preserve 41/45. Earlier completed roots do not count as final validation.

Dynamic producer tests return constructor callables across namespace boundaries
and exercise nonlocal capacity returns in generated code. The shared fixture
requires able.text.string for its failure-message helper; the missing-import
attempt is retained and both official Go harnesses pass after the correction.
Failed compiler source inventories are fully recoverable using the verified
override maps in attempt-source-recovery.json and the sealed parent sources.

Array capacity/storage growth and completion contracts from the previous
checkpoint are unchanged. Direct set returns !void, indexed assignment returns
the assigned value on success, and nil/Error/false/void keep their selected
propagation and truthiness behavior. No parser, canonical AST, normative spec
or canonical external stdlib declaration changes are needed for this increment.

All test roots use fresh processes with 59-second deadlines; corpus children
use 50 seconds. The selected JVM run covers affected mechanisms, not the entire
1687-root JVM inventory. Raw corpus compile failures and default unverified
diagnostics remain nonpasses; the ten exact strict diagnostics are separate.
All changed/new source and new design files stay below 1000 lines.

The predecessor JFR is historical context only. No current profiling attribution
or universal performance claim is inferred from it. Normal host activity and
every timing cohort remain; no quiet-host gate is used. Use a fresh workspace
after sealing this evidence.

A fresh exact-artifact JFR diagnostic uses 80000 excluded warmups and 40000
checksum-checked profile calls. It is separate from timing qualification.
Profile record: `/var/tmp/able-graal-array-constructors-kpltzpeb/profile.json`.
