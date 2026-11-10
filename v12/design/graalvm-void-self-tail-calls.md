# Void self calls in tail position

Status: isolated experiment; the working compiler is unchanged.

Recursive quicksort remains above the native Go limit at the verified floating
result-guard checkpoint. An isolated candidate turns eligible self calls in
void functions into ordinary backedges. It uses function identity and tail
position, without naming a program or nominal type.

Every argument evaluates in source order before any parameter is replaced.
Parameters are then stored in reverse stack order, preserving mixed-width JVM
carriers and parallel updates. Each iteration repeats local initialization.
Only the last statement of a block/conditional, or an explicit return, supplies
a tail position. Ordinary recursive calls retain their original behavior.

The current proof excludes generic functions, overload groups, closure cells,
captured parameters, and enclosing rescue/ensure handlers. The backedge retains
the scheduler poll and an iteration budget; functions without source loops
receive a budget too. JVM physical tail frames are eliminated. This is not a
claim about complete diagnostics or full v12 conformance.

Frozen source, overlays, both builds and initial test drafts live under
`/var/tmp/able-graal-void-tail-candidate1-*` and `candidate2-*`. The first
production builds reproduce SHA-256
`ca0b09ece61fd06576a3a9962850a9093575014f8d6ea6e1c5fd9cec04536690`.
That candidate passes the full JVM short suite, Unicode, both 416-case matrices
and focused checks. All 390 recorded JAR payloads are unchanged: quicksort has
an inferred `nil | void` return, so its statement consumer uses the existing
discarded-result entry, which the first identity matcher did not recognize.

The second candidate recognizes that entry through the existing published
discarded-result cache and exact source-function identity. It reuses the
existing proof that discarding the result cannot change type selection,
propagation or effects. The original value entry and callable behavior remain
intact. Both second-candidate builds reproduce SHA-256
`a33b8e51c826b35e0def94eed55d2cf008e204519f4b94b8388e18e402c7f654`.
All 390 JAR payloads were compared again; exactly quicksort's main JAR and its
five runtime-generated JARs change, solely in `Program.class`. Disassembly
confirms that the void entry retains one recursive call and replaces the other
with a backedge. The other 59 workloads' payloads are byte-identical.

The focused checks pass for 100,000 recursive steps, nominal/reference and
mixed-width arguments, evaluation effects, handler/capture exclusions and
one-carrier progress, runtime definitions/redefinition and preservation of the
original `nil | void` value/callable entry. The first fairness test incorrectly called
`future_yield()` from the entrypoint; its failure and source are retained. The
corrected test uses a channel rendezvous to start the worker.

The second candidate passes the full JVM short suite (474.839 seconds), vet,
Unicode and both canonical-library matrices, retaining 376/416 and 363/416 with
every old input/oracle/pass preserved. The matrix controller exited 143 after
writing its raw reports; its termination cause is unestablished. A separate
continuation completed postprocessing and retried one compile timeout with the
same 20-second budget. Every raw report is retained. The test helper's child builds must inherit the candidate overlay
or explicitly use its binary; a top-level `go test -overlay` alone does not
propagate to child `go build` commands.

Both qualifying timing attempts found no idle admission. An explicitly
unranked shared-machine comparison checked all 15,000 quicksort warmup and
1,500 sample results, but measured 1.104027 times the preceding runtime, with
four cohort regressions. A further variant moves the backedge past compiler
scratch initialization and excludes guarded bindings, pattern state, functional
updates and scalar-array plans. Its source declarations still execute on each
iteration. Candidate3's overly broad exclusion used `patternSlots`, which is
also the ordinary scratch-slot allocator; the retained deep-recursion test and
quicksort preflight exposed that it skipped the intended optimization.

Candidate4 uses the actual pattern subject maps instead. Both builds reproduce
`132628d3cddf215da4d303defa23478dc25c5eda054f7bd05c9f7e8236e53f5b`.
Its focused checks pass, including deep static/dynamic recursion, callable
results, operand effects, escaped cells, handlers and one-carrier progress.
Broader candidate4 validation has not run. A second unranked quicksort window
checked all 20,000 warmup and 2,000 sample results: candidate2/candidate4 averaged
0.982061/0.983535 times the preceding runtime, with large cohort swings and
virtually no difference between the variants. Scratch initialization has no
demonstrated benefit in these data.

Evidence is under `/var/tmp/able-graal-await-and-tail-contended-diagnostic1-*`
and `/var/tmp/able-graal-tail-scratch-contended-diagnostic1-*`. All variants remain
unselected. Neither contended window changes the verified 56/60 result or its
four misses. Preserve their complete records and candidate1–4 source/builds.
