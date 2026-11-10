# Late native generic interface defaults

Late runtime consumers can now specialize closed generic interface defaults
without rebuilding or reinitializing their producer. Producer-owned evidence
proves that the captured slot selected that default. The specialized native
helper uses guarded adaptation and calls the original captured private slots.
It preserves receiver aliases, argument effects, Self-copy dictionaries and
saved views across producer replacement. Existing native specializations keep
precedence.
Explicit overrides and defaults needing declaration globals/helpers are never
replaced with a consumer default.

The JVM short suite passes (816.378s,
2252 pass events). Both strict Go interpreter suites pass
(263.244s treewalker, 251.302s bytecode;
3259 pass events each). All 107 checksum smokes pass,
with 268 benchmark inputs retaining the preceding 262 unchanged. The six-line
shared fixture, thirty-two boundary-count checks, captured-proof rejection,
six-class polymorphism and receiver-release checks,
previous-compiler negative control, scoped vet and byte-identical frozen rebuild
pass. Every passing leaf test takes less than one minute.

Conservative source compatibility is 456/478. All 477 preceding sources,
expectations and reviewed statuses are unchanged. Five repeats of each of two
scheduler-dependent fixtures preserve their existing mismatches. Nine compile
failures, three output mismatches and ten unverified diagnostics remain; all
227 normative heading reviews remain unverified. The root runner still fails
three historical spec-fingerprint checks. The specification and external
runtime inputs are unchanged.

The two new late-consumer workloads qualify at
0.083348x (one factory) and
0.080525x (repeated factory) native Go runtime after warmup.
All nine preceding controls are freshly qualified on this compiler. Every
selected cohort and upper descriptive interval meets 1.02. The other 96 checksum
workloads receive no performance qualification from these results.

Full v12 conformance and the universal warmed <=1.02 native Go target remain
unmet. Late arbitrary generic overrides and defaults requiring declaration
state still need their original executable graph and live storage. Constraint
dictionaries, dependent obligations, consumer-only nominal arguments and
remaining overload, live-reference, dynamic-typing and return contexts remain
open. Missing proof or unsupported materialization retains an inspectable
unavailable-slot failure.

| Workload | JVM / Go | Paired descriptive 95% interval |
|---|---:|---:|
| dynamic_local_bindings | 0.079731 | 0.078215–0.081264 |
| dynamic_index_updates | 0.480788 | 0.476615–0.484979 |
| dynamic_omitted_arguments | 0.632120 | 0.629671–0.634580 |
| dynamic_named_partials | 0.627749 | 0.623750–0.631777 |
| dynamic_named_arguments | 0.632098 | 0.626225–0.637893 |
| dynamic_interface_return_view | 0.584710 | 0.581708–0.587727 |
| dynamic_interface_return_calls | 0.079139 | 0.078702–0.079577 |
| dynamic_generic_interface_view | 0.582534 | 0.575851–0.589309 |
| dynamic_generic_interface_calls | 0.078213 | 0.076688–0.079769 |
| dynamic_late_interface_view | 0.083348 | 0.082771–0.083930 |
| dynamic_late_interface_calls | 0.080525 | 0.077872–0.083181 |

Each row uses five alternating paired cohorts on CPU 0, 20,000 excluded and
checksummed JVM warmups, 100 excluded native Go warmups and 100 measured calls
per process. Every call receives one million iterations. Native Go methods and
factories remain ordinarily optimizable. The two new independent oracles are
n*(n-1)//2+7*n, with eight boundary counts checked in both runtimes. The preceding
262 benchmark inputs are unchanged.

Pinned Go 1.26.5 and GraalVM 25.0.4, heap/processor/batch flags and recursive JIT
queue/nmethod/invalidation/task-span checks remain in use. Every selected window
passes 60 quiet seconds of admission and whole-host build/test monitoring, with
a two-millisecond margin around the timed JVM interval. Every harness performs
1,024 checked excluded Math.max calls before installation. Installation, JIT
warmup and steady execution are separate. Cold dynamic compilation reproducibility is not established.

The first compiler candidate remains unselected. Its repeated late-factory
workload exceeded the process warmup limit; profiling identified repeated
captured-interface metadata lookup. Native guarded adaptation and an immutable
captured-proof predicate remove those hot lookups while retaining receiver
identity and captured implementation choice. All validation and eleven timing
windows are rerun on the final frozen compiler. Go runtime and shared fixture
inputs are unchanged, so the strict Go runs remain applicable.

The first omitted-argument trial remains unqualified: Math.max compiled inside
its two-millisecond clock margin. All final windows include 1,024 checked
excluded library calls before installation and explicitly select one workload.
Able inputs, native Go references, counts, program warmup and the clock margin
are preserved. The compiler changes after the performance fix, so every final
window is measured afresh. Complete preceding trials remain retained and
unselected.

Producer artifact inventories confirm that the new producer loads without a
native generic read slot or a consumer read request. It records the selected
default proof and an ordinary private base slot. The later consumer emits the
native helper. The original six-line source fails with the previous compiler
and passes with the selected compiler. Tests also preserve an inherent-method
collision, replacement and saved views, scalar result types and argument effects.
Mismatched proofs, explicit overrides and declaration helper captures cannot
silently choose the consumer default.

The compiler and embedded runtime remain frozen across the complete JVM run,
including child compiler builds under the same overlay. The frozen rebuild is
identical. Raw sources, binaries, overlays, controls, sample/JIT records and logs
are retained under `/var/tmp/able-graal-late-defaults1`. Adjacent evidence and the
source manifest bind this publication. Older checkpoints remain sealed. All
nine preceding qualified controls are freshly measured; no unmeasured scores
transfer to this compiler.

Compatibility counts preserve historical source oracles. Some rejected fixtures
need normative review: the retained interface-overload fixture conflicts with
§7.7's single-signature interface rule, and static-bound/bare-return fixtures
mix compile-time and runtime diagnostic expectations. No lowering or historical
oracle is weakened to raise the passing count. The full 227-heading review and
all remaining implementation and performance gaps stay open.
