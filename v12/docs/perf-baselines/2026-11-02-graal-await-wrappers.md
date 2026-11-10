# Await wrapper callback context

Ordinary wrappers of kernel await operations now infer missing callback input
types while retaining independent native result inference. Static and runtime
definitions preserve strings, integers, struct aliases and closed-channel nil.
Import aliases and declaration homes survive caller shadowing. Explicit callback
annotations remain intact. General forwarding and stored/method contracts remain open.
General tasks still use virtual threads; Java scheduler/synchronization classes are unchanged.

The new wrapped-await workload averages 0.810188x native Go runtime,
but misses the <=1.02 gate: one cohort is 1.262670x and the upper descriptive
interval is 1.206415x. The miss is retained despite the favorable average.
Four other fresh rows meet every cohort and interval gate: retained unions
0.417417x, structs 0.542180x, helpers
0.083004x and workers 0.626789x. All 25 JVM
measured phases are JIT-clean. Normal background activity remains permitted.
The other 107 checksum workloads have no current-compiler timing qualification.
Prior windows retain their compiler scope, including worker misses and parking JIT activity.

All 1150 JVM roots pass or skip across four complete batches: 2216 passing
leaves, 6 skips, maximum leaf 26.40s. Both full strict Go suites pass
(331.699s / 237.329s, 3269 pass events and
3155 passing leaves each). All 112 checksum workloads, 24 count controls,
four built mutation controls and the 14-line shared fixture pass. Both Go modes
agree on the minimal direct/wrapped programs and the common fixture. The original
parent compile failure is retained. Frozen rebuilds are byte-identical and scoped vet passes.

Conservative compatibility is 461/483, preserving all preceding 482 sources,
expectations and reviewed statuses. Six normative reviews are partial, 221
unverified, none fully certified. Some historical fixtures conflict with static
receiver, numeric or interface-name rules; they are not made valid by weakening
the compiler. Retired executable/proof and Error/interface graphs, general dynamic
typing, broad host/concurrency coverage and universal speed remain open. The root
runner retains three historical spec-fingerprint failures. The spec, Go runtime
and all 543 external runtime/stdlib inputs are unchanged. Full v12 and the
universal <=1.02 runtime goal remain unmet.

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | Qualification | Gates |
|---|---:|---:|---|---|
| wrapped_await | 0.810188 | 0.483725–1.206415 | normal_host | miss |
| dynamic_retired_unions | 0.417417 | 0.299284–0.578377 | normal_host | met |
| dynamic_retired_nominals | 0.542180 | 0.348055–0.777665 | normal_host | met |
| dynamic_helper_results | 0.083004 | 0.059025–0.105336 | normal_host | met |
| fiber_worker_batches | 0.626789 | 0.432787–0.944005 | normal_host | met |

Selected compiler SHA-256: `423f7726a3df9c9829003ecfcd09ed6beffeafb7856e2598c6bcd772ea4712ee`. This is a scoped inference extension. Corpus
counts do not measure a percentage of language completion.

Every window uses five alternating paired cohorts on CPU 0, 20000 excluded JVM
warmups, 100 excluded native Go warmups, and 100 measured calls per implementation
per cohort. JVM flags are `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.
All 507500 window payload calls are checksummed. Recursive JIT queue, nmethod,
trap, invalidation and compilation-span checks retain a 2ms clock margin; all
25 measured JVM phases are clean. The timestamp harness is byte-identical to
the parent. Timing starts after this checkpoint's own JVM correctness batches;
other activity remains permitted and monitored. These are normal-host observations,
with no quiet-host admission or certificate. No cohort or miss is discarded.
The worker's new result does not imply a scheduler optimization: its class bytes
are unchanged, and the preceding unqualified worker window remains intact.

The new runtime-defined workload sends integers into a buffered channel and
constructs receive arms through an ordinary callback wrapper. Callback results
retain native i64 carriers. The native Go control uses an ordinary callback
wrapper, channel and single-arm select. Both measured suites are spawned.
Each call reduces 1000 operations; the independent checksum is
`n*(n-1)/2+7*n`. Six counts include zero, 1000 and 1024 in both runtimes. The
worker control retains its separate six-count oracle. Installation, compilation
and warmup remain outside steady samples, with their own raw records.
The first diagnostic adapters compiled duplicate unused static definitions;
the selected benchmark has a separate install/run bootstrap. Those earlier
unranked records remain separate. The compiler is unchanged by that bootstrap
revision, and its frozen rebuild remains byte-identical.

All 112 short checksum smokes are unranked timing data. All 284 preceding
benchmark inputs remain unchanged; four inputs are added, including the copied
untouched AwaitBench harness. An initial count-control driver assumed the first
retained directory held the native executable. The frontier also retains its
source view; the corrected driver selects the unique directory with both the
reference executable and workload JAR. The failed driver and its partial rows
remain available. Twenty-four final count controls pass their independent oracles.

The original direct and wrapped programs run inside spawn. Both Go modes
produce the independent expected string for both forms; the previous JVM
compiler rejects the wrapped form. The selected compiler produces the expected
result. Earlier probes awaited in main, which both Go runtimes reject, and are
retained separately. The underlying compiler error was an untyped callback
parameter, masked later by an Add diagnostic and an unsuccessful Unit placeholder.
The selected fix supplies inputs from direct kernel callback uses and retains
ordinary result inference. It does not change operator diagnostics to manufacture
a result or erase native callback output types.

The 14-line common fixture and static/runtime-defined JVM cases cover alias
imports, integers, strings, native struct returns and shared identity, closed
channel nil and explicit annotations. A cross-package wrapper uses its own
kernel alias despite a caller function with the same name. Source-defined shadow
functions retain ordinary lookup; an unannotated forwarded callback there still
needs broader usage inference, while its explicitly typed counterpart executes
19. That current unsupported case is not a normative rejection requirement for
future compilers. Incompatible callback arities and conflicting uses reject.
Four mutant compilers build and are detected: dropping callback input inference,
omitting declaration-home restoration, losing intrinsic aliases, or ignoring
source-function shadowing.

Five real dynamic JARs have native step bodies and native i64 await commit slots.
Disassembly preserves the typed result instead of an interpreter value protocol.
Futures, its polling budget, BlockingIO, RawSync, DynDeclarations and AwaitProtocol
class images match the preceding selected compiler. No production Java scheduler
or synchronization source changes. General tasks remain virtual threads.

The concurrency investigation also retains fixture/spec conflicts. V12 §9.2
requires an instance receiver typed as Self or introduced by `fn #`; the typed
ping-pong copy passes all three runtimes. The fairness fixture stores an i64
ChannelHandle in an i32 field, with strict Go CLI typechecker differences retained.
V12 §7.7 forbids overloaded interface method names. No interface-overload compiler
change is made. An initial exploratory comparison put multiple Able versions in
one package and caused duplicate declarations; the isolated follow-up is retained.
No preceding fixture source or oracle is rewritten to improve compatibility.

The fresh full census uses a 50-second compilation/execution bound, below the
project's individual-test budget. All passing Go/JVM leaves finish within one
minute. JVM roots are independently inventoried across four batches. The root
runner retains three historical fingerprint failures; the independent full Go
suites and scoped vet pass. Nine compile errors, three scheduler-order mismatches
and ten unverified diagnostic fixtures remain. No normative section is certified
complete; neither full v12 nor universal native Go parity is established.

Design: `v12/design/graalvm-await-wrapper-context.md`. Raw checkpoint:
`/var/tmp/able-graal-await-result-context1`. Adjacent evidence and source manifest
bind the selected compiler, sources, tests, samples, controls and remaining gates.
