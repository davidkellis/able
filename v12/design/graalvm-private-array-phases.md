# Private Array construction phases — withdrawn

The actual compiler remains the audited native-bound profile implementation.
No prototype compiler/runtime or canonical stdlib change is applied. Full
normative v12 and application-wide <=1.02x handwritten native Go remain open.

A fresh JFR diagnostic runs the unchanged current pipe JAR through 80000 warmups
and 20000 later calls, checking all 100000 results. All 561 baseline application
classes exactly match the preceding current control. Of 576 selected execution
samples, 277 have kernel push as the leaf: all are inlined, 101 have read_all in
the stack and 176 have other callers. Their reported bytecode index is near the
size update, which does not establish the cost of that individual operation.
Allocation sample weights favor byte/short arrays. These observations do not
support a failed-inlining or optional-boxing diagnosis. JFR remains unranked,
uses sampled weights rather than exact allocation accounting, and can perturb
execution. Native waiting samples are counted separately.

## Experiment and semantic proof

The candidate keeps backing storage and length in locals during a private
primitive Array construction loop. A full backing array flushes length, invokes
the actual selected kernel push, then reloads fields. Loop exit publishes length
before subsequent capture, aliasing, calls, return or spawn. Growth policy,
argument coercion, typed storage and source backedges retain their behavior.
There is no preallocation, borrowed host buffer, new public ABI or nominal
container rule. This is a language Array/kernel experiment.

Eligibility requires a fresh empty local Array, a closed prefix of declarations,
initialized scalar inputs, a single write to its binding and a two-statement
append/unit-update loop. Earlier calls, aliases, captures, dynamic evaluation,
reference elements, active cleanup/handlers, versioned storage and large local
budgets retain ordinary code. Actual scoped method selection must prove the
kernel delegate and exact types; source overrides and ambiguity keep calls.
Later capture is allowed after publication. Exceptions can abandon the private
partial value; no prior observer has a reference to it. The full local proof is
retained in phase-proof3.md in the evidence workspace.

The first variant reaches direct compiler controls but excludes imported kernel
methods: their completion is an actual Able void object, whereas the direct
fallback uses JVM void. A class comparison catches an unchanged real application
before any performance conclusion. That partial run is stopped and unqualified.
The corrected variant recognizes both carriers and discards the growth call's
actual completion. It changes no void/nil, Error, propagation or assignment rule.
A new canonical full-pipe bytecode control verifies the native storage path, and
the collector refuses to time an unchanged Program.class. A separate test setup
failure from compiling three benchmark main functions together is corrected by
isolating the unchanged source. All failed/provisional scopes are identified;
the first provisional focused run's per-root files were overwritten by its
pinned rerun and are explicitly not claimed as retained.

## Complete application result

The unchanged 65536-byte application includes allocation/fill, OS-pipe creation,
spawned writer, complete EOF drain, close/join and checksum. The native baseline
is standalone handwritten Go using goroutines, os.Pipe and io.ReadAll, built by
ordinary go build. It is not Able compiled to Go. Five alternating cohorts have
1000 samples per implementation; JVMs receive 80000 excluded warmups and Go 100.
All 800500 warmup and 15000 measured checksums pass. All cohorts and normal host
activity are retained. SDK Java uses -Xbatch, one logical processor and a 512 MiB
heap on CPU 0 within the original bounded runner.

Mean elapsed times are Go 107568.5 ns, actual compiler
362709.9 ns and trial 345169.5 ns.
The trial is 3.208835x Go, far above
1.02x in every cohort, despite five clean timed JIT windows. The baseline has
late VirtualThread.runContinuation compilation in one window. Its mean ratio is
3.371898x; this does not replace the
preceding same-code 3.330562x result with five clean windows.

The trial/current mean is 0.951641, a
4.84% lower point estimate. Four cohorts
are faster and one regresses. The paired descriptive interval is
0.880067–1.029553,
including 1.0. This does not establish a reliable gain. The prototype remains unapplied.
Program.class changes; the spawn helper's only constant-pool symbol change is
the corresponding generated target label. Every other class matches after only
literal compiler-path normalization.

## Validation and next work

The prototype passes 85 fresh JVM roots (78 existing plus seven new), 94 subtests,
no skips, maximum 22.42s, scoped vet and an identical rebuild.
Controls cover growth boundaries/capacity, warmed argument-method cloning,
primitive carriers, later capture/alias mutation, earlier escape and rescue
fallback, source push selection, canonical dispatch/ambiguity, host IO and
single-carrier progress. All 540 corpus source/oracle/status triples are
preserved: 521 pass, nine existing compile_error outcomes and ten default
unverified diagnostic cases. All ten exact strict diagnostics pass. This is
compatibility evidence, not exhaustive normative v12 acceptance. Raw compile_error
outcomes also include legacy expectations, such as overloaded interface methods,
which v12 sections 7.7 and 10.2.5 explicitly prohibit. Do not implement that
extension merely to pass the legacy fixture.

The actual checkout's 6016 implementation inputs remain unchanged. All 4053
reference runtime/checker/parser/fixture/stdlib inputs retain their preceding
full checker, selected Go roots and 540 strict fixtures in both modes/both
harnesses; those Go scopes are not rerun. The three inherited wrapper failures
remain separate. The older million-counter qualification and small-row miss
retain their original compiler/workload scopes; no result transfers here.

Next: prove general source append/copy and host marshalling costs, including
actual method selection, source/destination aliasing, growth/capacity, partial
failure and scheduling. Artifact reach must be checked before long measurements;
direct compileSource controls alone do not prove imported kernel lowering.
Continue producer graphs, Future diagnostics and full normative acceptance.
General void-union coercion, inferred/top-level propagation and user nil/void
Error implementations remain explicit questions. No broader policy is chosen.

All jobs use the original serial 3 GiB/zero-swap scope and 8 GiB host reserve.
Peak observed memory is 1.219 GiB; no OOM is observed.
Owned cache cleanup removes 574083072 allocated bytes;
immediate filesystem-free change is 0 bytes.
All 18255 sealed parent files verify unchanged. Frozen/archived and canonical
stdlib implementations remain untouched.

Evidence: /var/tmp/able-graal-private-array-phase-yjr_2ofi.
Machine record: ../docs/graal-private-array-phases-2026-11-08.json.
