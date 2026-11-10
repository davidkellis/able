# Live native helper results

Status: implemented and validated; speed qualification is scoped to the recorded workloads.
Parent: `/var/tmp/able-graal-loop-chunks1` (sealed).
Working evidence: `/var/tmp/able-graal-helper-results1`.

Sections 6.10 and 7.2.3 require a saved closure to retain its selected body while
ordinary package references inside that body observe current definitions. Three
exact programs expose the previous boundary: inferred scalar, nominal and Future
helpers print `11, 11, 102` after replacement instead of `11, 101, 102`.
Both Go modes agree on the intended result. No argument redefines a symbol in
these probes, so they do not resolve the separate call-selection-order question.

Ordinary nongeneric package declarations now use the existing native local call
sites for these result types. Inferred declarations become eligible only after
return inference completes; recursive inference keeps its existing fixed-point
path. Lexical functions, generated methods, specializations, overloaded groups,
extern declarations and compile-time-only result families retain their owners.
A nominal result crosses the producer-owned semantic codec and projects into
its required native carrier. An inferred binding retains native aggregate or
Future storage so existing field, method, callable and await consumers continue
to work. Complete Future payload identities and shared class graphs are checked
by the existing ABI. No nominal type or application name selects lowering.

Known declaration signatures provide construction contexts for callable, struct
and array arguments. Conversion filters still run after supplied argument
expressions; arbitrary dynamic calls are not forced into an argument's expected
result lane. Returned nominal receivers retain stored-callable priority over
method resolution. These details are necessary: the first frozen implementation
breaks the existing canonical callable partial and returned optional-field tests.
Both failures remain retained. The second full run retains numeric, safe-member and shared-storage faults.
The final revision separates native consumer planning from live namespace
linking, ignores outer result hints when deriving known native result types,
and removes the temporary field-priority branch. Its complete suite uses a
third closure.

Stateful definitions intentionally retain their original executable bodies and
live global locations rather than replaying initializers. Local publication used
to invalidate an older binding merely because its declaration was absent from
a later compilation unit. It now preserves that binding unless the parser-owned
replacement inventory names it. An explicit replacement with an ineligible
function still invalidates the previous local target; a later compatible
replacement repairs the same site. Missing declaration snapshots keep the old
conservative invalidation policy. Targets are prepared before publication, and
failed initialization leaves preceding publication usable. No initializer is
replayed and no chain of all preceding program generations is introduced.

Tests cover inferred scalar/nominal/Future results, ordinary methods, arrays,
interfaces, returned callables, aliases, pending and memoized tasks, retained
stateful functions, private visibility, incompatible/generic replacements,
repair, staged initialization and failure rollback. The shared fixture adds nine
output lines without changing any preceding fixture source or oracle. Five
built mutations independently disable live binding, native storage, retained
publication, argument construction context or native consumer planning. Each fails
its bounded source probe after the Go compiler build succeeds.

The Go and Java sources are frozen together. Child compiler builds inherit the
same complete overlay. The rejected first JVM run completed on its immutable
first closure, with the unchanged package file inventory. Revisions 2 and 3 change existing Go files without adding a package file
during the preceding runs. The complete selected JVM suite runs separately on
revision 3. Both strict Go interpreter
suites use identical interpreter, parser, AST and fixture inputs across those
revisions. No normative spec, Go runtime, AST/parser or canonical stdlib change
is made. The spec digest remains
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

The new steady-state benchmark captures a reader and closure before redefining
an inferred nominal helper. A runtime-defined loop invokes that saved body.
Native Go uses ordinary inlinable functions, a nonescaping closure and an
ordinary struct pointer; it does not emulate JVM registries or codecs. The
independent checksum is `n*(n-1)/2+7*n`. Definition, installation and warmup are
separate from timed execution. An early one-cohort diagnostic is unqualified.
All preceding benchmark inputs are preserved. Fresh qualification must retain
quiet admission, whole-host monitoring, alternating independent cohorts and
recursive JIT reviews with the unchanged two-millisecond clock margin.

This completes a checked nongeneric native-result boundary. It does not complete
runtime-dependent generic/overloaded dispatch, live naked function references,
fully open type changes, retired nominal generations, arbitrary unknown-receiver
calls, all contextual factories or the normative v12 audit. Full v12 and the
universal warmed 1.02-times-native-Go limit remain open.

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

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-live-helper-results.md).
