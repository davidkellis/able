# Callback input inference and native Go comparisons

Callback inputs now infer from partial generic callable contracts, direct uses,
ordinary forwarding, stable aliases, stored bindings and native method receivers.
Native result inference and captured mutable storage remain independent. Explicit
annotations, complete monomorphic signatures and method constraints stay enforced.
Imported aliases retain declaration scopes; source-defined kernel-shadow functions
use ordinary calls. The common static/runtime fixture agrees in all three runtimes.
General tasks remain virtual threads; scheduler, IO and await classes are unchanged.

The new callback-forwarding workload averages 0.094189x equivalent
native Go runtime. 3 of six fresh windows meet every cohort and upper interval
gate. Retained misses or unqualified rows: wrapped_await, dynamic_retired_unions, fiber_worker_batches.
30 of 30 JVM measured phases are JIT-clean. Normal background activity remains
permitted. All 113 checksum workloads pass; 107 lack current-compiler timing
qualification. Historical misses retain their original compiler scope.

All 1157 JVM roots pass or skip across four complete batches:
2258 passing leaves, 6 skips, maximum leaf 31.81s.
Both full strict Go fixture suites pass (443.480s / 422.282s;
3271 / 3271 pass events). All 36 count controls, four built
mutation controls and three independent JVM executions of the 16-line fixture pass.
All 288 preceding benchmark inputs remain unchanged; three are added. Five original
parent failures now pass; the generic control remains successful. Original sources,
oracles and diagnostics are retained. Closed rebuilds are identical; scoped vet passes.

Conservative compatibility is 462/484, retaining all preceding 483 sources,
expectations and reviewed statuses. Seven normative reviews are partial, 220
unverified, none fully certified. Two overload probes still fail in both Go modes
and both JVM compilers. Overloaded/qualified/local-flow inference, retired
executable/proof and Error/interface graphs, broader host/concurrency coverage
and complete language/performance qualification remain open. The root runner
retains three historical spec-fingerprint failures. The spec, Go interpreters and
543 external runtime/stdlib inputs are unchanged. Full v12 and the universal
<=1.02 runtime goal remain unmet.

| Workload | JVM / native Go runtime | Paired descriptive 95% interval | Qualification | Gates |
|---|---:|---:|---|---|
| callback_forwarding | 0.094189 | 0.091226–0.097259 | normal_host | met |
| wrapped_await | 0.969408 | 0.906594–1.034050 | normal_host | miss |
| dynamic_retired_unions | 0.726760 | 0.345491–1.093910 | normal_host | miss |
| dynamic_retired_nominals | 0.457444 | 0.378382–0.547585 | normal_host | met |
| dynamic_helper_results | 0.107349 | 0.078431–0.134616 | normal_host | met |
| fiber_worker_batches | 1.153547 | 0.884337–1.400461 | normal_host | miss |

Selected compiler SHA-256: d31be19ebad9a4f2999613061b7cc3169913a9c2179818ffff6f61b04fc35e90. This is scoped inference and performance evidence;
compatibility counts do not measure a language-completion percentage.

Every window uses five alternating paired cohorts on CPU 0, 20000 excluded JVM
warmups, 100 excluded native Go warmups and 100 samples per implementation per
cohort. JVM flags are -Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m.
All 609000 window payload calls are checksummed. Recursive JIT queue, nmethod,
trap, invalidation and task-span checks use a 2ms clock margin; 30 of 30 measured
phases are clean. Each cohort contains Graal/JVMCI-compiled Program methods.
The timestamp harness is unchanged from the parent. Timing follows this checkpoint's
own broad checks and checksum smokes; normal background activity is permitted and
informational. There is no quiet-host admission. Every cohort and miss is retained.

The new program is installed only at runtime. Each side creates a captured record
and callback, forwards it through two ordinary functions, and reduces its i64
result in the same 10000-iteration loop. Native Go uses ordinary closures/functions
without noinline barriers. The independent oracle is n*(n-1)/2+7*n. Extra controls
include 0, 1, 2, 17, 1024 and 10000; separate worker and wrapped-await controls also
pass. Launch, installation, compilation and warmup are retained separately from
steady samples. All 113 short smokes are correctness checks with unranked timings.

Four built mutant compilers are detected: removing partial callable contracts,
ordinary usage inference, stored usage or native receiver context. Five runtime
JARs retain native step(long)->long and callback call(long)->long methods.
Futures, PollBudget, BlockingIO, RawSync, DynDeclarations and AwaitProtocol match
the parent class bytes. No Java scheduler or synchronization source changed.

The shared fixture and focused static/runtime cases cover direct/forwarded calls,
aliases, mutable captured locations, native records/methods, typed stores, partial
generic aliases and optional callables. Complete input/result signature conflicts,
invalid explicit widths and missing owner constraints reject. All six original
probes agree in both Go modes; five fail in the parent and all pass in the selected
compiler. The old source-shadow limitation now executes 19 through ordinary lookup.

Earlier failed sources and commands remain retained. One alias lacked parser
spacing; one nonnullable function incorrectly used nil propagation; a manual JVM
command omitted ABLEGRAAL. An exploratory driver reused unsealed exact/*.jar paths,
then all parent/selected comparisons were repeated into separate retained paths.
No original source/oracle, baseline log or earlier sealed checkpoint was changed.

Two broader overload probes remain outside the passing corpus. The explicitly
generic version offers fn(i64)->bool and fn(i64)->R parameters to a lambda returning
i64. Both Go modes reject it; both JVM compilers report function lam_0 returns Z.
The initially untyped second declaration also gets a Go duplicate-declaration
diagnostic. These remain candidate-inference gaps rather than normative rejections.

The exec census uses 50-second individual limits. Its conservative review preserves
historical scheduler-order mismatches even when a fresh observation passes. Nine
compile errors, three output mismatches and ten unverified diagnostics remain.
Some historical sources conflict with static receiver, numeric or interface-name
rules; their oracles remain unchanged. The root runner retains its three historical
fingerprint failures. All passing test leaves finish within one minute.
Full v12 and universal warmed native Go parity remain unproven.

Design: v12/design/graalvm-callback-inputs.md. Raw checkpoint:
/var/tmp/able-graal-callback-usage1. Adjacent evidence and source manifest bind
the selected sources, compiler, independent checks and remaining gates.
