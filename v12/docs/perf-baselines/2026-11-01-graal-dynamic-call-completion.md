# Dynamic call completion — 2026-11-01

Named dynamic calls now support final-nullable argument omission and native
partial application for the tested non-generic declarations. Partials capture
the converted supplied arguments and selected function body, preserving native
aliases, callback signatures and required Future handles. Typed scalar inputs
can cross into semantic optional/result parameters. Direct dynamic `or` handles
returned Error/nil values while raised exceptions continue to `rescue`.
Generated callable adapters have independent capture bookkeeping. Decoder and
completion helpers must belong to the producer's class loader.

The final JVM short suite passes (797.321s,
2190 pass events). Both strict Go suites pass
(251.579s treewalker, 236.400s
bytecode; 3249 pass events each). Compatibility is 440/473, preserving all
preceding 471 sources, expectations and statuses. All 100 checksum smokes pass
with 247 inputs, preserving the preceding 241; their short timings remain
unranked. Eighteen exact JVM programs pass; eleven agree across all three
runtimes. The two shared fixtures check 19 and 22 lines. Eighteen artifact
controls, five built mutations and forty benchmark count/boundary checks pass.
Scoped vet, identical closed rebuilds and 3315 cold root class comparisons pass.
No cold dynamic-compilation reproducibility claim is made.

The omitted-argument and named-partial workloads measure
0.634654x and 0.618814x native Go. Both meet the all-cohort and upper-interval
gates. The existing named-argument control also qualifies at 0.632653x.
Indexed updates measure 1.101212x and still miss every cohort.
Each window checks 100500 excluded warmup and 1000 measured calls, with
whole-host build/test monitoring and recursive JIT event/task-span auditing.
Other rows inherit no qualification.

Runtime overload/generic selection, live dynamic function references, fully
dynamic typing, retired nominal generations, relative namespaces, general
unknown-receiver method calls and simple indexed writes remain open. A selected
partial keeps its body, but unqualified helper references in that old body still
freeze an earlier helper generation. Keep the Go conversion/check/recovery
and Future-view differences visible. All 227 normative heading reviews remain
unverified; the root runner retains three historical spec fingerprint failures.
Full v12 and universal warmed <=1.02 native Go remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go | Gate |
| --- | ---: | ---: | ---: | --- |
| dynamic_omitted_arguments | 440202.908 | 279376.384 | 0.634654 | met |
| dynamic_named_partials | 448162.562 | 277329.458 | 0.618814 | met |
| dynamic_named_arguments | 438964.018 | 277711.802 | 0.632653 | met |
| dynamic_index_updates | 437000.788 | 481230.308 | 1.101212 | unmet |

Each row uses five alternating paired process cohorts on CPU 0, with 20000
JVM and 100 Go warmups per cohort excluded before 100 samples per process.
Each call checks an independent checksum. Admission requires 60 seconds without
observed build/test work; monitoring covers the whole window. The phase audit
visits nested JIT events and complete compilation-task spans, requires task_done
records, and uses a 2ms clock margin plus excluded 20ms boundary pauses.
The descriptive intervals concern these five cohorts and compiler only.

dynamic_omitted_arguments: phase_clean; paired descriptive 95% interval 0.629501–0.639822. All-cohort gate: True; upper-interval gate: True.

dynamic_named_partials: phase_clean; paired descriptive 95% interval 0.599809–0.638472. All-cohort gate: True; upper-interval gate: True.

dynamic_named_arguments: phase_clean; paired descriptive 95% interval 0.631559–0.633748. All-cohort gate: True; upper-interval gate: True.

dynamic_index_updates: phase_clean; paired descriptive 95% interval 1.081233–1.121099. All-cohort gate: False; upper-interval gate: False.

The new native references use ordinary inlinable calls and non-escaping Go
closures, matching the Able inputs and count guard. They add no reflection,
boxing, noinline directive or artificial error check. Eight independent counts
and both invalid count boundaries are checked for each new workload. The
arithmetic oracle is n*(n-1)/2+7*n. Earlier compilers lack the new program
contracts and earn no score for them.

Records: source-closure2.json, source-guard1.json, runs1.json, corpus-audit1.json,
exact3.json, cold-classes5.json, metadata-controls3/results.json, mutations1.json,
count-checks2.json, conformance4.json, smokes100-final4.json and timing-*1.
The adjacent source manifest and ordinary archives bind these records to the
selected sources and compiler and extend the immutable native-argument checkpoint.

Retained failures include the rejected broad-or inference change, the adapter
capture-slot failure, the original parent-helper collision, source syntax probes,
the existing extern-related Go suite flake, the incomplete Go reference executor
probe and the unselected community/paired-loop trials. Cold Go executable action
identifiers differ while emitted root class payloads match; no byte-identical
cold executable claim is made. The rebuilt Go reference has unchanged audited
sources and matching exact behavior with the goroutine executor, and reproduces
its own closed build; its executable hash differs from the parent reference.

Selected compiler SHA-256: dd2a836e401b95e231a1dfcfbe2e0446203f686d44eade90d224679e564f165f.
Rebuilt Go reference SHA-256: 10b6c4b91b280fd6369b399f30022f13f571d89d981fc076aa45ea1a2fa507f0.
Specification SHA-256: ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c.
