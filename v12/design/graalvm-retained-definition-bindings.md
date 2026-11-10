# Retained definitions and original Error capabilities

Follow-up correction: the suffixed-literal declaration discussed below returns
an Error without storing a narrowed value. §5.2 permits that runtime behavior;
its interaction with §6.1.1 and checked diagnostics needs reconciliation.
See [checking modes](graalvm-source-checking-modes.md). The sealed measurements
and historical sources/oracles below remain unchanged.

Full v12 and representative application performance remain unfinished. This
increment restores definition bindings across producer-owned generic compilation
and allows the canonical dynamic Array helpers to preserve original Error values.
Ordinary static-import method families on open receivers are still unsupported.

A source binding such as `Factory := Box` retains its declaration identity,
kernel kind and any concrete target. Restoration selects that same declaration
and uses the existing constructor machinery for generic arity and type arguments.
It covers struct, union, interface and kernel-backed definitions. It neither
re-evaluates the initializer nor substitutes a same-spelled local declaration.
A retained polymorphic function scheme remains a different, unsupported boundary.

The builtin Error interface can exist without a source interface declaration.
Its reification keeps the shared runtime Error capability; other interfaces still
require their original declaration provenance. A foreign Error subtype also needs
its original executable implementation, rather than only its field layout.

The compiler binds the original class digest after class emission and transports
that digest with the nominal graph. An explicit E record identifies the required
original class; the helper does not emit a replacement class. The loader verifies
its semantic identity, class image and ABI dependencies against an actual defining
artifact. Its method bodies retain their defining loader, private functions and
global state. Ordinary C records keep their existing complete graph checks.
Unverified original references fail without falling back to a same-named class.
Construction without the original constructor capabilities remains rejected.

These are shared definition and nominal mechanisms. There are no Array helper
bodies, benchmark names, per-container branches or new task proofs in this change.
The existing typed call sites and compiler handle stable specialized calls, and
Graal optimizes their JVM methods. General tasks continue to use virtual threads.

The canonical Array source is unchanged. Its set method returns actual void
for successful nil, false and Error-valued writes, and preserves returned failure
payloads. Postfix propagation continues after successful completion. Indexed
assignment retains its assigned-value result. The change preserves returned
Errors versus raised exceptions, transparent union behavior and Future handles.

Focused coverage includes copied generic/concrete/union/interface/kernel
bindings, once-only initialization across namespace updates, every affected
canonical Array helper, mutable Error identity and private state, simultaneous
Error generations, nested payloads and interface capabilities, rejection of a
changed class digest, inspectable IndexError fields and a pending Future stored
without blocking. Shared exec/13_42 runs in the JVM and both strict Go harnesses.
The fixture coverage index preserves all 520 preceding entries.

The native Go comparison includes a producer-owned generic factory and a mutable
Error payload written/read through canonical Array methods. Both use independent
wrapping triangular-sum oracles. Native Go uses pointer constructors, error
interfaces and checked slice accessors. Every selected row retains five cohorts
and at least 1000 measured samples per implementation/cohort, with excluded warmup and
complete checksum/JIT review. The factory uses 20000 JVM warmups; completion uses
400000, while native Go uses 100 excluded warmups. Installation, first execution,
source compilation and raw warmup records remain separately inspectable.

All earlier completion runs remain unqualified: 2000 warmups overlapped I/O and
allocation-counter JIT work; 20000 overlapped ForkJoinPool.runWorker; a private
scheduler-yield warmup experiment overlapped Thread.getAndClearInterrupt and
ForkJoinPool.tryTrim. That harness experiment was not adopted. A report annotation
corrects the first run's English hold description without changing any raw data.
The final completion window uses the unchanged canonical harness and longer
actual-workload warmup. No timed cohort is dropped or filtered.

The preceding open imported-spawn row's first refresh at 400000 JVM warmups
measured 0.166009129x Go, but cohort 4 overlapped ForkJoinPool.runWorker OSR
compilation. Its entire five-cohort attempt remains unqualified in
`qualification5/imported_spawn_open`. The unchanged-harness retry at 800000
warmups measured 0.204507454x but overlapped ForkJoinPool.runWorker and
ConcurrentHashMap.replaceNode compilation in three cohorts; that complete run
also remains unqualified in `qualification6/imported_spawn_open`.

The selected imported-spawn run uses 400000 actual-workload warmups and a private
harness whose last untimed carrier hold is two seconds rather than 20 ms.
Compiler, guest, native reference, timed calls and sample count are unchanged;
the canonical harness is unchanged. Raw last-warmup and first-sample timestamps
verify the excluded interval in all five cohorts. The selected run in
`qualification7/imported_spawn_open` qualifies at 0.150555334x Go with every
ordinary JIT-window, checksum and paired-ratio check passing. The full two-second interval is separately
recorded in `settling-proof1.json`; no sample or cohort is filtered.

The first bound-Array refresh had clean JIT windows but failed the ratio gate:
0.810084006x overall, cohort 0 at 1.202155938x and paired 95% upper 1.209423181x.
Its complete 1000-sample attempt remains unqualified. JVM half-window means
shifted sharply and native Go cohort means ranged from 78 to 127 microseconds.
A separately retained JFR diagnostic for the same 100000-iteration input used
10000 samples, measured 0.725669894x including a GC pause and sampled Array.push
and retained-call wrappers. That instrumented diagnostic is unranked.

The selected bound-Array window in `qualification8/dynamic_array_bound` uses
10000 samples per implementation/cohort, unchanged source/input, 20000 excluded
JVM warmups and the original canonical harness. It qualifies at 0.796921296x
Go, with paired 95% upper 0.896966167x and all five ordinary ratio/CI/JIT checks
passing. The original miss remains visible. All other selected rows
use 1000 samples per implementation/cohort. Source, reference and input digests
agree between the short and longer windows, as verified in
`array-window-continuity1.json`; changing the sample count does not count as a
compiler optimization.

Remaining work includes ordinary static-import generic owner dispatch on open
receivers, polymorphic schemes in opaque fields, additional foreign capability
and construction graphs, generic/UFCS scope alignment, normative acceptance and
broader application/concurrency performance. The broader union-with-void,
inferred/top-level propagation, nil/void Error, non-callable-field, qualified
package-header and IndexError-width questions remain explicit. This increment
changes no wider language rule and does not establish complete v12 conformance.

The retained diagnostic fixture
`exec/06_01_literals_explicit_suffix_mismatch_diag` still compiles
`value: i32 := 1_u64`; its expected static rejection remains unverified rather
than passing. Sections 4.1 and 6.1.1 require rejection of that implicit narrowing.
Preserve its source and diagnostic oracle, and add focused declaration checks
alongside the existing reassignment rejection tests. This is a pre-existing
static-checking gap, separate from the definition and Error capability changes.

## Selected verification

Full JVM: 1407 roots/3546 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3380 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All preceding test IDs and statuses remain; every individual case stays below
one minute. Both scoped vet checks and a byte-identical cold compiler pass.
Compatibility is 502/521, with nine compile and ten diagnostic cases remaining.
All 520 previous corpus sources, oracles and statuses remain. This corpus does
not establish full normative acceptance.

All 27 fresh warmed workloads qualify at <=1.02x native Go: five cohorts and
at least 1000 samples per implementation/cohort, complete checksums and clean JIT windows.
The retained-bound-Array row uses 10000 samples per implementation/cohort for
the same 100000-iteration input; its earlier 1000-sample ratio/CI miss remains
unqualified. The instrumented JFR diagnostic remains unranked.
The factory uses 20000 excluded JVM warmups; completion uses 400000; native Go
uses 100. The open imported-spawn worker uses 400000 JVM warmups and a recorded
two-second pre-measurement carrier hold after retaining its unqualified 400000-
and 800000-warmup attempts. Its private harness changes only that untimed hold;
the canonical harness stays unchanged. Earlier contaminated windows and the unadopted scheduler experiment
remain separate. Compilation, installation, first execution and excluded warmup
costs are retained separately. Other applications remain unqualified.

Memory limits stayed at 3 GiB/zero swap with an 8 GiB host reserve; no OOM was
observed. Verified cleanup reclaimed 8.089 GiB logical data
and 8.179 GiB allocated file data. Fourteen prior
frozen workspaces remain unchanged. Three existing wrapper fingerprint failures
and native Go AOT evidence remain separate.

[Evidence](../docs/graal-retained-definition-bindings-2026-11-06.json) and [measurements](../docs/perf-baselines/2026-11-06-graal-retained-definition-bindings.md).
Compiler SHA256: `64006e896f7e9f095a44ef561a663f47e8b5ba6dd3690ead656d1702dad94ade`.
Source: `/var/tmp/able-graal-open-methods-uvh1vwti/source1.json`; original class images: `/var/tmp/able-graal-open-methods-uvh1vwti/original-images1.json`; raw archive mappings: `/var/tmp/able-graal-open-methods-uvh1vwti/cleanup1.json`.
