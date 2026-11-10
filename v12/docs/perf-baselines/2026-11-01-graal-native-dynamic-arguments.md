# Native named dynamic arguments — 2026-11-01

Named late-bound functions now use checked producer-owned native argument
decoders. Tested nominal/Array aliases, callbacks, literal contexts and optional/
result inputs preserve their semantic types. Required-type projection tries a
raw Future handle first, then observes one layer on a miss. Nullable handles,
required optional values and nested Future handles now pass. Scalar and semantic
argument filters share left-to-right conversion order after argument evaluation;
incompatible symbol replacements cannot retain an earlier valid target.

The full JVM short suite passes (745.247s, 2169 pass
events); the added source-backed regression passes separately. Both strict Go
suites pass (211.951s treewalker,
201.286s bytecode; 3245 pass events each).
Compatibility is 438/471, preserving all preceding 470 sources, expectations and
statuses. All 98 checksum smokes pass with 241 inputs, retaining all preceding
238; short timings remain unranked. Fourteen exact programs pass; eight agree
across all three runtimes. The shared fixture combines six programs and checks
twelve lines. Nine built mutations and ten argument-metadata artifact checks
pass their controls. Scoped vet, closed rebuilds and 2577 cold root class
comparisons pass. No cold dynamic-compilation reproducibility claim is made.

The named nominal-argument workload measures 0.625793x native Go, with
a paired descriptive 95% interval of 0.621553–0.630058; its
1.02 all-cohort and upper-interval gate is met.
The unchanged indexed-update control measures 1.101895x native Go,
with an interval of 1.074197–1.129787; its gate remains
unmet. Both windows exclude warmup, monitor whole-host build/test
work and audit nested JIT events and completed task spans. Each checks 100500
warmup and 1000 measured calls. Other rows inherit no qualification.

Named-call partial/nullable-omission/overload contexts, generic exports, retired
nominal generations, relative namespaces, general unknown-receiver method calls
and simple indexed writes remain open. Keep the Go conversion, callback-signature,
Future-view and diagnostic differences visible. All 227 normative heading
reviews remain unverified. The root runner retains three historical spec-source
fingerprint failures. Full v12 and universal warmed <=1.02 native Go remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | 1.02 gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_named_arguments | 444783.694 | 278342.324 | 0.625793 | met |
| dynamic_index_updates | 442504.482 | 487593.408 | 1.101895 | unmet |

Each window uses five paired alternating process cohorts on CPU 0, excluding
20000 JVM and 100 Go warmups per cohort before 100 samples each. Every call
checks its checksum. Quiet admission lasts 60 seconds; the monitor includes
the selected compiler binary names. Recursive JIT audits require task_done
records. Clock mapping uses a 2ms margin and 20ms excluded teardown pauses.
Intervals describe the five observed cohorts rather than a universal bound.

The native nominal argument reference uses an ordinary inlinable factory and
function, with the same count guard and checksum. It adds no reflection, boxing
or noinline directive. Eight count controls check n*(n-1)/2+7*n independently.
The preceding compiler fails this program contract and earns no speed score.

The sibling source manifest and ordinary source/evidence archives extend the
immutable dynamic-callable-members checkpoint. Restore parent layers first.
Logical file hashes, modes, hard links and JAR CRCs are verified. Runtime caches
are excluded; source closures and the selected compiler remain bound.

Key records: source-closure4.json, source-guard4.json, runs1.json, exact2.json,
cold-classes2.json, source-backed-probe1.jsonl, counters2.json, argument-metadata2.json,
conformance2.json, smokes98-final2.json and timing-named1/timing-updates1.
Superseded package-timeout and mixed-runtime diagnostic attempts remain retained
without qualification. The separate profiling attempt initially selected a thin
public wrapper; actual argument-specialized body evidence is retained separately.
The steady native loop has no interpreter dispatch, but retains checked additions
and strip-mined induction/address arithmetic. An isolated general indexed-loop
unrolling trial passes 78 forced checksum and 328 forced semantic checks; its
qualified result is 1.081230x Go, with every cohort above 1.02. It is rejected,
not selected. The first matcher attempt did not apply, and the second failed
JVM verification; those attempts earn no optimization score. See
indexed-unroll3/disposition.json for the final trial and diagnostic limits.

Selected compiler SHA-256: a6593dfa018bfe9e7957de8e005a90fbbcc9381d5358529403993b31f7edb7ed.
Reference compiler SHA-256: aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.
