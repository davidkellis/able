# Opaque polymorphic values retain their producer

Validated increment, 2026-11-06. Full normative v12 coverage and representative
application execution within 1.02 times equivalent standalone native Go remain
unfinished. This record covers the measured and tested scope below.

The preceding compiler can store a generic function in a runtime-created
record, but cannot invoke it using a consumer signature that the producer did
not compile. The sealed predecessor reproduces both named-function and captured
anonymous-function failures. A dynamic result returning a generic function has
the same problem. An erased invocation must retain the universal signature and
its environment instead of choosing one monomorphic function type.

Each generated polymorphic closure now exposes its original lexical cells and
a lookup for its producing Program. A metadata row identifies the original
declaration, source origin and nested-function ordinal, outer type bindings,
captures and fixed dynamic-import names. Dynamic closures retain their original
declaration snapshot; static producers retain the scoped source image. Cold
specialization locates that declaration in its own scope and uses the ordinary
binder, conversions, obligations, return inference and native entry machinery.
The closure itself is an operand, so specializations share code without sharing
one instance's captured values. Primitive cells and the undefined-variable Error
are checked compiler-owned runtime identities across compatible loaders.
Nominal captures retain the existing declaration/image/dependency proof.

Open call and spawn sites guard the actual closure class. Argument-shape guards
and the bounded producer specialization cache retain semantic types and loader
owners. No interpreter runs in the specialized body and no named nominal type
or benchmark receives a lowering exception. Spawn prepares the callable and
arguments in the caller; body exceptions remain Future failures. Failed cold
binding becomes an Able CallError. Cancelled compilation is evicted so another
caller can retry; temporary specialization artifacts are removed on failure or
when their defining loader becomes unreachable.

Prototype controls exposed independent issues: the original source origin was
lost for stateful functions, outer type substitutions were not seeded during
binding, captured cell classes differed across loaders, and a new static test incorrectly used an erased raw-channel result without
projection. Source, inference and storage issues are corrected. The original
static boundary restriction is preserved; the retained-source regression now
sends a static closure through a channel to an actual dynamic consumer. Rejected source snapshots and
logs remain in the owned workspace. A full-suite run also caught an overly
broad change to the existing dynamic-call exception ABI. The new conversion is
now confined to the polymorphic consumer; ordinary dynamic failures retain their
previous ABI. The exact failing old test and candidate remain evidence.
Two test-source/oracle mistakes are retained
separately: malformed Go quoting for Able interpolation, and expecting an
unwrapped message from FutureError.

Focused tests cover named and anonymous fields, field priority over methods,
retained aliases, independent closure instances, all five cell representations,
nominal aliases, outer substitutions, returned generic values, retained static
source, private state, package generations, runtime argument profiles, nullable
tail omission, constraints, caller preparation, returned nil/false/void/Error,
Error payload identity, Future handles, task failures and cancellation retries.
A new shared fixture preserves the same source and expected output in all
runtimes. Full validation results are recorded below.

Stable polymorphic call sites now publish guarded native targets directly into
the containing callable site. A second mutable-site invoker had made alternating
runtime argument shapes cost about 5.19x Go even after 2,000 warmups. Direct
publication reduced that diagnostic to about 1.58x. A conservative producer proof
then shares a specialization when an inferred generic parameter occurs exactly
once as a bare formal, its value and type are unread, its result is annotated,
and the declaration has no constraints or where clause. Explicit type arguments
and contextual integer-literal requests keep ordinary checks. Repeated binders,
implicit receiver access and Future handles have focused regressions. This is
ordinary dead-parameter/type-representation elimination, with no nominal type
or workload-name branch. The harder diagnostic is now about 0.024x native Go;
its final five-cohort result is 0.022892402x with clean JIT windows.

The independent field benchmark accumulates each supplied index in a captured
cell and sums those returned accumulators. Its wrapping checksum is
n(n-1)(n+1)/6 modulo 2^64. The alternating-profile row increments the same cell
while alternating runtime i8/bool operands, with checksum n(n+1)/2. Both Go
references use equivalent standalone captured function fields, compiled directly
by native go build. Earlier 0.353x/0.368x field measurements belong to rejected
candidates. Full validation and 35 selected warmed rows use compiler5/source6.
All preceding rows retain their source/oracle bytes.

The source3 refresh qualified 34 of 35 rows under the strict timing rule.
The bound scoped-member row remained variable. The first hypothesis was a cold
loop-layout comparison: extending it to 1,024 actual warmup calls and 64 samples
per variant qualified an isolated copy. The final source4 still had a 1.083x
cohort (0.653x overall), so it remains unqualified. All data is retained.

Bytecode and JIT review then showed that this method has only one loop layout;
the paired-loop lowering is ineligible for its body. The profiler was cloning
and comparing two identical methods, adding redundant compilation and unstable
inlining profiles. The assembler now records whether it emitted a paired-loop
policy. The primitive call bootstrap receives that per-method capability.
Methods with one layout link one guarded constant-argument body after the stable
prefix. Methods with two layouts retain the adaptive comparison. This rule uses
compiler control flow, with no nominal or workload names. Every call still
executes the body once, in its caller; changing arguments invalidates the guard.
An isolated five-cohort test qualifies at 0.528567233x native Go, with cohort
ratios 0.490303–0.580581 and clean JIT windows. Those results belong to the
isolated compiler, not the final source5. The integrated source5 has strengthened
regressions for both bootstrap paths, actual paired reduction, effects, fresh
identities, caller thread locals, virtual callers and argument invalidation.
Full JVM/corpus validation and all 35 rows have been rerun on compiler5.

Remaining transport work includes captured implementation dictionaries,
polymorphic captures/recursive peer graphs and generic method-value descriptors.
The current descriptor refuses to erase dictionary selections: missing metadata
fails as an Able call error rather than silently selecting another implementation.
Runtime-only captured receiver specialization, foreign executable graphs,
normative acceptance, Go boundary alignment and representative concurrent/IO
application comparisons remain open. The general void-union coercion,
inferred/top-level propagation, nil/void Error, non-callable field collision and
qualified dynamic declaration questions are unchanged. General tasks continue
to use JVM virtual threads.

Workspace: /var/tmp/able-graal-poly-fields-ldd5expx. Source manifest: source6.json.
The frozen predecessor and archived workspaces remain read-only. All builds,
tests and timings use serial 3 GiB/2 GiB-high cgroups, zero swap, a 128-task cap
and an 8 GiB host reserve. No OOM occurred during the bounded work.

The maintained timestamped harness now uses arithmetic phase-label selection,
after the previous warmup/sample branch deoptimized at the first sample. The
retained replacement five-cohort run is JIT-clean and qualifies at 0.000783460x.
The rejected run remains unqualified. The source6 closure differs from source5
only in this standalone reporting helper: all 5,923 other inputs, including all
compiler and test inputs, are identical. The compiler5 binary is unchanged.
Each row retains its actual harness hash; future helpers were changed before
their first compilation, while active rows were left untouched.

The generic-member worker's initial source5 run is retained as unqualified:
ForkJoinPool.runWorker compilation overlapped one timed window after 400,000
warmups, despite a 0.180507x mean. The unchanged guest, harness and native Go
sources qualify after 1,600,000 excluded warmups at 0.177847743x across
five cohorts with clean JIT windows. No cohort or timed sample was discarded.

A retained next-gap control is `next-controls/captured-dictionary/main.able` in
the owned workspace, with `captured-dictionary-control5.json`. Both Go modes
print `7` twice. Compiler5 builds the program but execution fails with “generic
closure declaration is unavailable”. The producer archive is retained under the
control's `runtime` directory; the polymorphic metadata has its header but no
entry, while interface-proof metadata retains Item's selected Valued proof.
The declaration/implementation identity currently includes its temporary source
filename and declaration index. A proof-aware descriptor must retain the exact
implementation site, target specialization and dependencies across merged cold
compilations. Dropping the guard or selecting a consumer-visible implementation
would be incorrect. Cover public/private/named choices, inherited/composite
obligations, changed definitions and original method/global state before claiming
this boundary complete. This is a reproduced v12 implementation gap, separate
from the passing increment and performance results.

An isolated dictionary experiment remains outside the production checkpoint:
`/var/tmp/able-graal-dictionary-probe-26bxalvt/progress3.json`. The original
prototype's public, mutable-global and alias controls match both Go modes.
Its versioned successor admits metadata3/request2 only; older compiler/runtime
consumers reject the new evidence, mismatched envelopes fail, and changing a
proof's original owner is rejected. Static/private and dynamic/private controls
preserve the producer implementation despite a consumer free-function shadow.
Generic implementation materializations remain explicitly unadmitted.

Both production Go modes reject the private dynamic-package constraint controls,
including valid package names without consumer shadowing. A six-file isolated
Go overlay fixes the first constraint failure but still fails private method
lookup. Its seven-file successor supplies lexical context to both stages and
includes package scope in constraint and bound-method cache keys. Both modes now
pass the private/public shadow and spawned-closure controls. Priming the producer
cache still rejects a consumer's direct private concrete-method call. All 31
existing cache/plan unit roots pass on the overlay. Keep both the partial failure
and successful successor as evidence; neither changes the production Go sources.
Broader Go scope, cancellation and replacement regressions remain necessary.
Do not mutate shared currentPackage during concurrent calls. Review §14.6 and
the broader method-resolution paths before merging the visibility correction.
The dictionary experiment still needs recursive/generic/composite proof graphs,
return/capture carrier coverage, stronger admission and full regression/native-Go
qualification. It is mutable follow-up work, separate from compiler5/source6.

Seal and checkpoint staging must use the workspace/pointer filesystem so atomic
renames remain atomic. The external audit workspace verifies that device before
starting any seal or checkpoint update.

Validation on the final source covers 1,498 JVM roots, 3,945 passing events
and 3,674 leaf passes, with 2 existing skips and a maximum individual
time of 23.42s. Nineteen new roots exercise this increment. The
strict new shared fixture passes exec and parity in both Go modes. Unchanged
Go runtime, checker, parser and stdlib inputs retain preceding complete runs;
this increment repeats the affected fixture harnesses. Corpus compatibility is
508/527 across two runs each. Nine compile cases and ten default diagnostic
cases retain their prior statuses; all ten exact strict diagnostics pass.
Scoped vet and an empty-cache byte-identical rebuild pass. The required wrapper
retains three existing spec-fingerprint/admission failures, reported separately.

All 35 selected warmed native-Go comparisons qualify on the final compiler.
The field row is 0.339359048x, the mixed-argument row 0.022892402x and
the bound row 0.660429103x. Each row retains all five paired cohorts,
checksums, compiler/source hashes and JIT windows; every cohort and the upper
descriptive 95% interval meet 1.02. This establishes only these selected rows,
not an application or all-program guarantee. Launch, cold compilation and
warmup are separately recorded. The native baselines are standalone Go source
compiled directly by Go; Able-to-Go output is only a semantic oracle.

The source6 closure promotes the branch-free phase-label harness tested by the
retained dynamic spawn retry. The other 5,923 inputs, including all compiler,
runtime, checker, parser, fixture and Go/JVM test inputs, match source5 exactly.
The full runtime checks therefore cover the same inputs and compiler5 binary;
the empty-cache rebuild confirms its identity. Each timing row records its
actual harness hash. The original phase-transition deoptimization and every
cohort remain evidence, with no timed sample deleted or relabelled.

[Validation](../docs/graal-opaque-polymorphic-values-2026-11-06.json) and
[performance table](../docs/perf-baselines/2026-11-06-graal-opaque-polymorphic-values.md).

Process lessons: retain producer scope and cell identities across specialization;
keep error-ABI changes confined to the new boundary; exercise static erasure
restrictions with actual dynamic consumers. Advertise actual loop-layout capability; avoid duplicate
method profiles where no alternative layout exists. Retain rejected timing
results, including the misleading first hypothesis about selector warmup. Long coordinators run as bounded-memory user services;
their heavy children still use the serial 3 GiB cgroup. Never edit source while
a Go test batch can build its embedded compiler from that source. A coarse
source4 JVM batch reached its package deadline; its 119-second parent combined
27 individually passing cases. The resumed driver splits the original case
paths into fresh processes, preserving every root, case, oracle and failed log.

Owned cleanup reclaimed: 6.553 GiB logical/13.501 GiB allocated. Benchmark evidence and all frozen predecessors are preserved; identical owned raw streams/archives share storage.
