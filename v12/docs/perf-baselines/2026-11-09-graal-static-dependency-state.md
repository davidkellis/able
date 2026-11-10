# Shared dependency state versus native Go

Date: 2026-11-09. Compiler `9d008c1f0c9d924915e077d2503e284f6f1fe1cb7d9a8af5461beb187340035d`.

| Workload | Native Go ns | Graal ns | Graal / Go | Qualified |
|---|---:|---:|---:|---|
| captured_override | 1646.488 | 499.160 | 0.303167 | yes, this workload/artifact |
| merged_override | 1650.070 | 494.845 | 0.299894 | yes, this workload/artifact |
| static_dependency | 1760.769 | 537.837 | 0.305456 | yes, this workload/artifact |
| pipe_stream | 102114.077 | 172943.912 | 1.693634 | False |

Static imports now retain their original native storage when an independently
compiled dynamic package loads or extends a package. Initializers run once per
static package within its producing execution context. Separate
executable roots retain independent storage, including byte-identical roots. The portable regression previously initialized
the dependency three times and printed split counters; it now agrees with both
Go runtimes: setup, 8, 1, 52, 10, 3. Existing views, new views and the original
imported observer share the same state. Dynamic declaration generations continue
to use their existing namespace cells and replacement rules.

Fresh validation on the selected compiler: 111 JVM roots / 69 subtests pass without skips
(maximum 13.66s per root). A preceding candidate passed 466 roots; those
results retain their earlier compiler scope. The new fixture passes both official Go
harnesses in both modes. JVM corpus: 540/559 pass, preserving all 558 preceding
sources, oracles and outcomes. Nine raw compile failures and ten default
unverified diagnostics remain nonpasses; all ten exact strict diagnostics pass
separately. Nineteen actual-checkout roots, scoped vet and an identical compiler
rebuild pass. The original wrapper retains its three inherited admission/budget
failures; its early exit does not establish a full repository-suite pass.

All three fresh warmed workloads meet <=1.02x standalone handwritten native Go:
original producer 0.303167x, merged producer 0.299894x,
and shared static dependency 0.305456x. Every paired cohort and upper
descriptive interval meets the target. All fifteen timed windows are JIT-clean
and retain active regular-entry level-4 JVMCI guest code. Each cohort has 320000
excluded JVM warmups and 100 Go warmups; 4801500 warmup payloads and 120000 timed
payloads are checked. Each exact timed JAR additionally passes 320000 warm calls
and 18 changed inputs, including zero, negative and wrapping-overflow inputs.
No older qualification or untimed actual binary inherits these timings.
The repository wrapper first caught a missing seeded status on the new coverage
entry. Only that metadata row was corrected; fixture source/oracles and every
compiler/runtime input remain unchanged. The original timing manifest stays
source.json, with the exact former index archived in measurement-inputs. The
published 6152-input inventory is publication-source.json; the metadata delta is
recorded separately. Compiler and timed artifacts remain byte-identical.
The complete pipe application is refreshed separately on this same compiler:
1.693634x native Go
(172943.912 versus 102114.077 ns).
Its target qualification is False; all five
cohorts are retained, with JIT-clean status True.
This extra comparison checks 1600500 warmup and 40000 timed payload rows.
It includes allocation/fill, OS-pipe creation, a virtual-thread writer, complete
EOF drain, close/join and checksum; the Go reference uses goroutines/os.Pipe/io.ReadAll.
A separate JFR diagnostic uses the exact timed pipe JAR: 80000 warm calls and
20000 recorded calls, with every checksum verified. It is unranked and does not
transfer timing qualification. It records 267 execution samples and
173 native samples separately; leaves include inlined work and do not
establish exact operation cost or allocation rates. Raw recording and leaf counts
remain in pipe-published.jfr and pipe-profile.json in the evidence workspace.
The largest Java leaf groups are inlined Futures.poll and the profiled run body;
this directs follow-up investigation of actual poll placement and body phases,
without establishing their elapsed-time share or removing progress checks.

Native getter/setter handles link once to the selected package owner, including
defined checks and native typed carriers. Registry parsing and reflection are
cold; no per-access registry lookup, interpreter dispatch or value boxing is
introduced. Compiler-created argument-profile classes inherit the original native
and package owners before their first execution. Concurrent initializers share one owner. Waiting is interruptible;
a failed initializer retains its cause and permits a later retry. Completed
entries release their initializing Thread reference. Dynamic cells, captured
source ownership, assignment results, void/nil, Error and Future behavior keep
their existing contracts. No named-container compiler special cases are added.

Full normative v12 and application-wide <=1.02x remain unmet. Consumer generic
constraint/dependent dictionaries, nominal/ownership graphs and other application
performance misses remain. Static dependency source/body-generation ownership
and incompatible relocated nominal representations need further work; exact
carrier checks report unsupported sharing instead of copying state. The original
Item-based compiled-backed extension still exposes a separate Go visibility
failure; the portable Later declaration removes that failure from this oracle.
The wider void-union coercion, inferred/top-level propagation and nil/void Error
questions remain explicit. Virtual threads and caller-side spawn preparation
remain in use. Frozen workspaces, archived stdlib and canonical external stdlib
are unchanged.

Heavy jobs remain serial through the original 3 GiB cap, 2 GiB high, zero swap,
128 pids and 8 GiB host reserve. Peak observed: 1.483 GiB; no OOM observed.

Raw rows, XML, executable inventory and source hashes:
/var/tmp/able-graal-imported-state-7lq7cfxu/qualification-published-{captured_override,merged_override,static_dependency}.

See `../../design/graalvm-static-dependency-state.md` and `../graal-static-dependency-state-2026-11-09.json`.
