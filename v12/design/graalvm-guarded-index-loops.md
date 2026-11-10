# Guarded primitive indexed loops

Status: implemented and qualified for the measured indexed-update workload.

Before this change, the checked indexed-update workload took 1.079973 times
native Go. It now qualifies at 0.488100 times native Go after warmup.
The preceding native loop checked each signed addition for overflow.
Entry guards move that proof to loop entry while retaining every element store.

The boundary is the language's primitive Array storage and bracket kernel,
already represented by `kindArray`. It does not recognize nominal type names
or replace user-defined Index/IndexMut methods. A producer-owned semantic view
can expose native signed-i64 storage only when it already implements those
intrinsic bracket operations. Other values retain ordinary lowering.

An eligible body contains one discarded indexed `+=` and one unit increment.
The counter, bound, receiver and key operands are defined, unboxed locals;
the body has no callbacks, nested loops, transfers or receiver writes. Captured
bindings are excluded. The underlying array can still have other aliases and
needs no freshness assumption.
Keys must be nonnegative constants or have a nonnegative constant bit mask.
The entry checks require the complete key range to fit both logical and physical
array bounds. Other keys keep ordinary lowering. Key arithmetic remains checked
and evaluates at its original position. The RHS
is the counter or a signed constant. Runtime guards require a positive trip
count bounded by 2^30, counter >= 0, at most sixteen logical elements, and each
initial element in [-2^62,2^62-1]. Every term has magnitude <= 2^32. Thus every
prefix stays within signed i64, even if every update addresses one element. The most negative possible prefix
is exactly -2^63; the largest is below 2^63. Zero-trip loops never probe.

The guard never observes a Future or invokes user code. Zero-trip loops do not
touch their receiver. A rejected guard executes the original loop. An insufficient logical length selects the original loop, where invalid
indices still discard the intrinsic getter Error without arithmetic or a store.
Every successful update stores immediately; aliases, cleanup handlers and
cancellation retain the writes completed before an error or poll. No freshness
claim or delayed commit is required. The ordinary data-race-free memory rule
applies; the optimization does not add synchronization.

Aligned counters with an exact low-bit mask of one, three or seven can execute
a complete cycle with constant native offsets. This is a general bit-range
proof on primitive indexing, independent of package or nominal type names.
Each lane retains its store, source counter update and scheduler polling
opportunity. Incomplete tails and unaligned starts use the ordinary guarded
iteration. Checked key expressions never use this cycle substitution.

Initial generic-key versions regressed. Entry key bounds remove redundant hot
checks; a narrower JVM counter experiment was also rejected. The selected
candidate retains the original i64 source counter throughout. Short timing
trials are diagnostic only.

Validation exercises range boundaries, signedness, empty/short arrays,
aliases, checked key failures, cancellation, custom indexers, Future receivers,
and the fallback path. All compiler sources and the package file set stayed
frozen throughout full JVM validation.
Qualified timings must use the selected compiler and preserve native Go input
and oracle sources. Full v12 conformance and the universal 1.02 limit remain
unmet until their separate acceptance gates pass.

Negative eligibility controls keep the same bounded key while testing captures,
callbacks, signedness and term limits independently. A constant-pool class name
alone does not prove that the guard is emitted: controls inspect the `probe`
method reference in Program.class. Profiles must target the actual argument-
specialized body and its first machine-code block. Generic-key and narrower-
counter trials remain unselected. Preserve their binaries and raw records.

The 11 setup-marked corpus cases were additionally executed without changing
harness admission: ten outputs match, but this does not prove their setup recipe
was honored. The dynamic interface-return case fails its old scalar call shape;
both `=` and `:=` declarations reproduce it. These probes do not advance corpus
status. Complete source-backed dynamic return contexts and explicit setup support
before claiming those cases pass.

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

Evidence: [dated record](../docs/perf-baselines/2026-11-01-graal-guarded-index-loops.md).
