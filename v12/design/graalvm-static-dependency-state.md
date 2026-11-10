# Static dependency state across dynamic compilation

Date: 2026-11-09
Status: native storage/initialization increment; full project acceptance remains open.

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

Workspace: `/var/tmp/able-graal-imported-state-7lq7cfxu`.
Compiler: `9d008c1f0c9d924915e077d2503e284f6f1fe1cb7d9a8af5461beb187340035d`. Published source inventory: `publication-source.json`; measurements retain `source.json`.
Machine record: `../docs/graal-static-dependency-state-2026-11-09.json`.

## Failure and language contract

The previous control mixed a real dependency-state bug with a Go runtime failure
to resolve an old Item declaration inside a compiled-backed extension. The new
portable fixture declares Later inside the extension itself. Both Go modes then
complete, independently establishing one initialization and shared state.
Sections 6.10 and 13.4 retain the static underlying definition across imports;
creating a new dynamic executable does not create a new static package instance.
No spec ambiguity or wider coercion decision is resolved by this compiler fix.

## Implementation

`native_modules.go` identifies a static package by its canonical qualified name
inside the retained execution context. Raw source bytes and file lists do not
create another instance of an already loaded package. NativeModules
keeps its registry in a ClassValue-owned execution context, never a global
package-name or source-path map. Dynamic source loading, definition, generic
specialization, argument-profiled loop bodies and scoped helpers explicitly inherit the producing execution
capability before initialization. Independently loaded root classes receive
separate contexts, even with identical paths and bytecode. Captured source
bytes still support the existing owner-generation reparse contract, while
comment edits and empty source files do not fork static package state. Generated per-module initialization supplies its native
lookup, initializer and storage layout to NativeModules. A layout records each
owned binding's name, JVM field and semantic contract. Imported aliases retain
the original field owner. A later compilation can have different field indices;
linking resolves the first owner's fields by retained names and metadata.

`NativeModules.initialize` installs one owner before executing its initializer,
without holding the registry monitor around Able code or spawned callbacks.
Contending initializers validate the same contracts and wait for completion.
The wait is interruptible; exceptional completion rethrows the original cause.
Failure removes the pending registration for retry. The completing entry clears
its initializing Thread reference. ClassValue ownership lets retired executable
contexts be reclaimed; the 48-loader regression checks this separately. Native getters retain undefined-binding
checks; setters update both the field and its defined flag. Constant call sites
keep these operations directly optimizable. The original native fields hold
values, so imports share mutable aliases rather than snapshots or copied cells.

Only statically imported package storage uses this mechanism. Dynamic realm
bindings retain DynGlobals transactions/generations; scoped helpers do not replay
initializers. A reparsed helper can describe its original dynamic root as a static
scope; the retained program's dynamic-entry flag keeps that root on its actual
owner-backed field/cell path. The rejected phase1 run exposed this distinction
through the existing namespace-cell invalidation test. It was never published. This is a general compiler rule across primitive and nominal
bindings, with the existing semantic identity machinery and exact JVM carrier
checks. It is not a special case for a collection or benchmark. Unsupported
representation joins remain explicit errors. Full retained callable bodies,
relocated nominal graphs and partly initialized cross-loader dependency cycles
remain separate work; this does not claim an exhaustive initialization protocol.

## Evidence and limits

New roots cover profiled loop/scoped-body ownership, the shared fixture, Array aliases, plain nominal storage,
generic defaults, identical-root isolation, comment/empty-file edits, native
initialization concurrency/cancellation/retry and reclamation across 48 loaders.
The broader run retains exact per-root logs and one-minute test bounds. The
same fixture passes official exec and parity harnesses in both Go execution
modes. Every old corpus source/oracle/status triple is preserved.

The static_dependency benchmark verifies that a statically imported observer
sees updates both before and after producer replacement, before any timing.
Then each timed call resets counter/receiver state and executes the complete
1000-step prefix accumulation using a generic default. The standalone native Go
reference performs the equivalent loop through an ordinary interface, with
normal inlining/devirtualization permitted. There is no Able-to-Go baseline.
All warmups and timed results are checked against an independent closed form;
exact timed artifacts also receive changed-input and overflow checks. All cohorts
and ordinary background host activity are retained. Compilation, setup and JIT
warmup remain excluded, recorded phases.

Phase0 preserves the initial candidate and three complete timing runs. Its
NativeModules implementation used an uninterruptible join and retained the
initializing Thread. The selected implementation uses an interruptible wait,
clears that reference and passes an added cancellation check. The fixture index
was also compacted below 1000 lines without changing its JSON meaning. Phase0
copies preserve those original inputs. Phase1 preserves the rejected ownership
trial: 351 passing roots followed by the existing namespace-cell invalidation
failure. A second rejected trial merged coexisting root counters (11/12/13/14 instead
of 11/101/12/102). The final design uses explicit execution capabilities and a new identical-root
isolation test, plus a 48-loader reclamation control. A third trial used raw
source fingerprints and split state after a comment edit; its broader run was
explicitly interrupted, with all 103 completed rows passing. The independent
comment control records the actual regression and both passing Go oracles.
The selected registry uses canonical package identity within the actual
execution capability. A fourth candidate passed 466 roots and all three scalar
qualification rows, but corpus fixture 08_21_profiled_loop_effects exposed a
missing storage capability on ArgumentCode clones. The selected compiler binds
both ScopedGlobals and NativeModules to the original owner immediately after
creating a profiled class, before it executes. Two dedicated roots cover ordinary
and scoped cloned loop bodies. All 111 selected roots are freshly repeated after
this correction, followed by all 559 corpus cases and four new timing runs.
The earlier 466-root results and timings retain their prior compiler scope.

Next: retain imported callable bodies with the same producing generation as
static storage, then cover representation joins for relocated nominal graphs
and consumer-side generic obligations. The fresh selected pipe diagnostic has
Futures.poll and the profiled run body as its largest Java leaf groups. Inspect
actual poll placement, then isolate fill/transfer/drain/checksum phases before
choosing a compiler change. Preserve cancellation and concurrent progress;
sampled inlined leaves do not establish exact cost. Earlier sampling already
shows kernel push can be inlined.
Preserve virtual-thread execution, the native Go goroutine reference and all
cohorts. The three inherited repository admission/budget failures remain separate.
Keep this workspace immutable after sealing; use a fresh workspace for new work.
