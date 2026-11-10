# Guarded native indexed loops

Guarded signed-i64 indexed loops now prove overflow and key bounds at entry,
then use native array stores. Aligned low-bit cycles expose constant offsets;
every lane preserves its source counter update and scheduler polling opportunity.
Other types, key shapes, captures, unsafe initial values and rejected guards keep
ordinary lowering. The primitive indexing boundary uses shared producer-owned
semantic capabilities and does not recognize nominal type names.

The frozen JVM short suite passes (887.027s,
2232 pass events). Both strict Go interpreter suites pass
(255.479s treewalker, 229.609s bytecode;
3253 pass events each). Compatibility is 442/475,
preserving all 474 earlier sources, expectations and statuses. All 101 checksum
smokes pass with all 250 benchmark inputs unchanged; their timings are unranked.
Eight boundary programs agree across all three runtimes and forced JVM fallback.
Ten independent eligibility fences, 448 cycle/counter cases in both modes,
54 benchmark count controls, the 13-line shared fixture, scoped vet and a
byte-identical frozen rebuild pass.

The indexed-update workload qualifies at 0.488100x native Go after warmup,
replacing the preceding compiler's 1.079973x miss. The live-helper, omitted-argument,
named-partial and named-argument controls qualify at
0.079811x, 0.632531x,
0.615105x and 0.643942x.
Every selected cohort and upper descriptive interval meets 1.02. Other workloads
inherit no performance qualification.

Full v12 conformance and universal warmed <=1.02 native Go remain unmet. The same
33 corpus cases are failing or unverified, all 227 normative heading reviews
remain unverified, and the root runner retains three historical spec-fingerprint
failures. Dynamic overload/generic dispatch, live references, broad typing,
retired nominal generations and remaining call/method/write contexts stay open.
The specification is unchanged.

| Workload | JVM / Go | Paired descriptive 95% interval |
|---|---:|---:|
| dynamic_local_bindings | 0.079811 | 0.079526–0.080095 |
| dynamic_index_updates | 0.488100 | 0.467763–0.508439 |
| dynamic_omitted_arguments | 0.632531 | 0.626819–0.638255 |
| dynamic_named_partials | 0.615105 | 0.594037–0.636976 |
| dynamic_named_arguments | 0.643942 | 0.598921–0.689252 |

Five alternating paired cohorts per row use CPU 0, 20,000 excluded/checksummed
JVM warmups, 100 excluded Go warmups and 100 measured calls per process. The
million-iteration inputs, native Go sources and independent oracles are unchanged.
The pinned GraalVM 25.0.4 and Go 1.26.5 toolchains are unchanged. Existing heap,
processor and batch-compilation flags are retained. The index harness retains its
1,024 checked, excluded Math.max calls before installation. Installation, payload
warmup and measured execution have separate records; cold dynamic compilation
reproducibility is not established.

Every selected window passes 60 seconds of quiet build/test admission, whole-host
build/test monitoring and recursive JIT queue, nmethod, invalidation and task-span
inspection with a two-millisecond clock margin. The first admission attempt
failed due to unrelated Go activity and collected no timed samples. Later attempts
allow up to ten minutes to obtain the same 60-second quiet period. Admission and
measurement criteria are unchanged.

Raw records, all rejected trials, binaries, source overlays and transitive input
closure remain in `/var/tmp/able-graal-index-ranges1`; the parent checkpoint remains
sealed in `/var/tmp/able-graal-live-symbols1`. See the adjacent source manifest and
evidence directory for hashes, test summaries, individual reviews and independent
verification. Short diagnostic trials are unranked. No other workload or compiler
inherits the five selected qualifications.
