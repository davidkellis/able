# Live native helper results

Saved runtime-defined bodies now observe replacements of checked nongeneric
helpers with inferred, nominal and Future results. Native result carriers retain
ordinary field, callable, numeric, safe-member and await consumers. Package
extension preserves original stateful function targets unless their bindings
are explicitly replaced. Checked conversions, aliases, private visibility and
failed-initializer publication remain intact. General tasks use virtual threads.
No nominal-name or benchmark-specific lowering is introduced.

The new inferred nominal-helper workload measures 0.084427x native
Go (normal_host). Of thirteen refreshed windows, 13 have JIT-clean measured phases and
13 meet both every cohort and the upper descriptive interval limit of 1.02.
Normal background activity is permitted by the maintainer; host interference is
recorded, and the two original strict unqualified reviews remain unchanged.
All 270 preceding benchmark inputs remain unchanged; four new inputs are added.
The other 96 checksum workloads have no fresh speed qualification.

The complete selected JVM short suite passes (1042.665s,
2286 pass events). Both full strict Go interpreter suites
pass (284.693s / 271.301s;
3263 pass events each). All 109 checksum workloads,
24 count controls, five built semantic mutations and twelve exact Go-reference
runs pass. The new shared fixture has nine output lines. Frozen rebuilds are
byte-identical, scoped vet passes and every passing leaf takes less than a minute.

Two earlier complete frozen JVM runs failed. Their native/open consumer,
callable-literal, numeric-width, safe-member and shared-storage regressions are
retained alongside all intermediate overlays and failed harness attempts.
Revision 3 separates native consumer planning from live namespace linking; the
complete accepted suite uses that closure. The Go suites use identical
interpreter/parser/AST/fixture inputs across all three revisions.

Conservative compatibility is 458/480, preserving every preceding 479 source,
oracle and reviewed status. Nine compile failures, three output mismatches and
ten diagnostic checks remain unresolved. Three normative sections have explicit
partial reviews; 224 remain unverified and none is certified complete. The root
runner retains three historical spec-fingerprint failures. The specification,
Go runtime and 543 external runtime/stdlib inputs are unchanged. Full v12 and
the universal warmed 1.02-times-native-Go goal remain unmet.

| Workload | JVM / Go runtime | Paired descriptive 95% interval | Phase / target |
|---|---:|---:|---|
| dynamic_helper_results | 0.084427 | 0.063273–0.106000 | normal_host / met |
| fiber_worker_batches | 0.905908 | 0.873971–0.938709 | normal_host / met |
| dynamic_local_bindings | 0.083513 | 0.051362–0.115675 | normal_host / met |
| dynamic_index_updates | 0.517978 | 0.433488–0.602231 | normal_host / met |
| dynamic_omitted_arguments | 0.802590 | 0.567831–0.995273 | normal_host / met |
| dynamic_named_partials | 0.629401 | 0.567291–0.692949 | normal_host / met |
| dynamic_named_arguments | 0.636141 | 0.604365–0.668587 | normal_host / met |
| dynamic_interface_return_view | 0.570720 | 0.548470–0.593604 | normal_host / met |
| dynamic_interface_return_calls | 0.078116 | 0.076831–0.079411 | normal_host / met |
| dynamic_generic_interface_view | 0.583865 | 0.568621–0.599136 | normal_host / met |
| dynamic_generic_interface_calls | 0.079294 | 0.075957–0.082613 | normal_host / met |
| dynamic_late_interface_view | 0.077638 | 0.073431–0.081941 | normal_host / met |
| dynamic_late_interface_calls | 0.079609 | 0.076168–0.083050 | normal_host / met |

The preceding compiler prints 11, 11, 102 in each of three exact inferred,
nominal and Future programs; the selected compiler and both Go modes print
11, 101, 102. A fourth exact program exposes the previously lost stateful
helper after an unrelated extension: the parent prints 7 then raises; the
selected compiler and both Go modes print 7 twice. Separate numeric-width and
nested-callable controls also agree with both Go modes. Original sources,
commands and hashes remain available.

Each selected timing window uses five alternating paired JVM/Go cohorts on
CPU 0, 20,000 excluded checksummed JVM warmups, 100 excluded Go warmups and 100
measured calls per process. JVM flags are -Xbatch, -XX:ActiveProcessorCount=1,
-Xms128m and -Xmx512m. The preceding timestamp harness is reused byte for byte: it prewarms
nonblocking carrier holds and holds its carrier untimed for 20ms after the last
sample before sleeping. The maintainer explicitly requested continuing with
normal background work. Host monitoring is informational under that policy;
checksums, excluded warmup, paired cohorts and recursive JIT phase reviews retain
the unchanged 2ms clock margin. A normal-host result is not a quiet-host
certificate. The first two strict windows were interrupted by other builds;
their original unqualified reviews and all raw data remain unchanged, with
separate derived normal-host reviews. The third strict admission wait was stopped
when the maintainer changed the policy; remaining rows use fresh normal-host
windows. No source, workload, oracle or measured method changes. Compilation,
installation, linking and warmup remain outside execution samples.

The new workload saves a stateful reader/closure before replacing an inferred
nominal helper. Its runtime-defined loop observes the new helper. Native Go
uses ordinary inlinable functions, a nonescaping closure and a struct pointer;
no JVM registry, codec, forced no-inline or artificial boxing is simulated.
The independent checksum is n*(n-1)/2+7*n. Six counts from empty through one
million are checked in both runtimes. The worker control retains six counts
and its separate arithmetic-series oracle. A one-cohort early diagnostic is
unqualified and belongs to a rejected compiler.

Native helper linking reuses producer-owned result codecs and the shared nominal
conversion machinery. Known native results keep their native operator/member/
callable/await plans, regardless of the caller's result hint. Open scalar lanes
keep their existing behavior. No source evaluator, reflection or symbol lookup
is introduced on a stable hot target. Inferred declarations wait for return
inference to finish. Literal construction retains its declared shape; boundary
filters retain their ordinary argument-effect order. General dynamic typing and
contextual factories remain open beyond this checked boundary.

The local publication fix preserves original stateful executable targets and
live locations without replaying initializers. A parser-owned replacement set
still invalidates explicitly replaced, ineligible targets. Compatible repairs
relink the same site. Preparation and initialization must succeed before
publication. Alias, pending/memoized Future, private access, generic/incompatible
replacement, rollback and constructor-context tests preserve those contracts.

Five selected-compiler mutations disable live binding, native result storage,
stateful target retention, argument literal context or native consumer planning.
Every mutant Go build and outer source compilation succeeds; the valid source
then returns a wrong value/type or fails its required behavior. An earlier
mutation harness left an unused variable and is unaccepted. Initial diagnostics
also retain the separate unannotated static callback limitation and CLI/env setup
failures; they carry no accepted conformance or speed claim.

The first complete frozen JVM run reveals callable, numeric, safe-member and
shared-storage regressions. A second complete frozen run fixes literal context
and field priority but retains the native/open planning faults. Both full logs
remain unselected. The final revision separates linking from consumer planning
and removes the temporary stored-field priority branch. Focused comparisons
cover every discovered family; the complete selected JVM suite uses revision 3.
Both Go suites use revision 1 with exactly the same interpreter, parser, AST,
fixture and runtime inputs as revision 3. The package file inventory remains
unchanged across revisions; every embedded Java source is frozen for each
complete run and child compiler builds inherit that overlay.

The 479 preceding compatibility sources, expected results and reviewed statuses
are unchanged. Three repeated scheduler-dependent output mismatches remain
conservative failures. The nine compile failures include invalid v12 forms and
missing target-specific bodies; this compatibility census is not a normative
completion percentage. Scoped reviews of sections 6.10, 7.2.3 and 12.3.2 are
partial, naming their checked behavior and remaining gaps. No section is marked
fully verified. The root runner still fails three historical spec fingerprints;
no specification text or old snapshot is rewritten.

Raw sources, binaries, overlays, generated JARs, mutation programs, suite logs,
samples and JIT logs live in `/var/tmp/able-graal-helper-results1`. Adjacent
evidence and the source manifest bind this publication. Earlier checkpoints
remain sealed. Full v12 and the speed of the 96 unmeasured checksum workloads,
fully dynamic programs and representative concurrent/IO applications remain
unestablished.
