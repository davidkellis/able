# Unit storage and primitive payloads in inferred unions

An unannotated mutable binding initialized with `void` now retains later values,
including writes observed by closures and writes across control-flow joins.
Previously `x := void; x = 7_i32` silently discarded `7_i32`, because the shared
storage planner reused the conversion that deliberately discards a value in an
explicit `void` context. Linear local versioning had the same problem.

The correction admits unit as an initial storage alternative and distinguishes
retaining an inferred value from converting to an annotated discard context.
The comparison expands optional/result alternatives, so initial `?void` and
`!void` carriers also retain new alternatives. Explicit annotations keep their
existing conversion rules. Assignment results still reflect the converted
stored value; destructuring keeps its original aggregate. No language decision,
AST, parser, Go interpreter, Java runtime or canonical stdlib change is needed.

## Selected implementation

`inferred_unit_storage.go` supplies the common retention check used by shared
planning and linear versions. The focused tests cover effects, failed and raised
RHS expressions, aliases, arrays, captures, escaped typed closures, loop writes,
patterns, numeric widths, operand prefixes and explicit discard contexts, both
statically and through runtime package definitions.

The correct initial implementation still boxed numeric payloads in mixed
storage unions. Profiling identified the actual sampled specialized `step`
body, rather than selecting the last emitted method. Its 1,968 bytes of machine
code contained 21 calls and allocation/cache paths. The recording contained
1,056 sampled `Long` allocations attributed to that body.

`union_payload.go` now gives **compiler-inferred mixed unions** native long,
float and double payload fields. Numeric factories populate those fields without
eager boxing. Reference alternatives retain the reference field. The common
payload reader serves typed operations and semantic boundary encoding, so
carriers can still cross runtime package boundaries. This is a primitive
representation rule, independent of nominal type names and workload names.

Declared named and anonymous unions retain their existing reference payload ABI.
An earlier candidate changed every mixed union and passed same-version tests,
but failed old/new transport of a nested nominal field. The control using two
reference-layout compilers passed all four compiler pairings. Restricting the
change to inferred carriers restores all four pairings. The selected transport
test also sends inferred unit/integer/float results through declared unions and
nested nominal values, checking thirteen observations.

The selected profile of the same sampled body is 496 machine bytes with three
calls. It has no attributed `Long` allocation samples. Sample absence does not
establish a zero allocation rate; the disassembly and matched primary timing
support the narrower conclusion that hot primitive transport improved.

## Validation and performance

- Final full JVM short suite: 511.290s, 1,923 pass events. The preceding unit
  correctness baseline also passed in 829.817s with 1,922 pass events.
- Both fresh strict Go interpreter suites pass: 364.412s treewalker and 347.578s
  bytecode, 3,210 pass events each. They ran on the unit correctness baseline;
  4,179 exact reference/parser/fixture inputs remain unchanged for the selected
  primitive-payload compiler.
- The common fixture checks 106 lines across all three runtimes. Compatibility
  is 423/456; every preceding 455 fixture source, oracle and status is unchanged.
  Nine compile errors, three output mismatches, ten diagnostic-unverified and
  eleven setup-unverified cases remain. All 227 normative heading reviews remain
  unverified; compatibility is not a normative completeness score.
- All 48 exact JVM programs pass. In each Go mode, sixteen match exactly,
  twenty-nine differ only in the debug spelling `<void>` versus `void`, and
  three retain checker/explicit-optional-unit differences. The common fixture
  observes unit through explicit patterns instead of debug formatting.
- Four targeted unit-planner mutations fail semantically without build failures.
  Scoped vet passes. Selected and closed compiler rebuilds are byte-identical.
- All 82 checksum smokes pass: 164 warmup and 820 sample checksums. All preceding
  195 benchmark inputs are unchanged; the new Able/native pair brings the total
  to 197. These short smokes are unranked.

The new runtime-defined `dynamic_unit_storage` workload alternates unit and i64
values in captured mutable storage. The native Go program uses a small tagged
struct and the same closure/read/loop rather than interface boxing. At one
million iterations the independent expected result is `1250001500000`:
`3*ceil(n/2) + 5*floor(n/2)^2`. The compiler before the unit fix returns `3000000`;
that failed checksum is retained and has no performance credit.

Five alternating cohorts compare native Go, the unit-correctness baseline and
the selected payload compiler. Each process excludes 10,000 warmups and records
100 timed samples. Mean times are 506,604ns Go, 1,210,024ns baseline and 505,323ns
selected. Selected/Go is **0.997473**, with paired cohort ratios from 0.986184 to
1.004018 and a descriptive 95% t interval of **0.988643–1.006387**. Baseline/Go
is 2.388502 by ratio of means. All 150,000 warmup and 1,500 sample checksums
match. Quiet admission passes, no build/test interference is observed, and JVM
compilation/invalidation logs show no events or spanning compilations in timed
phases, including a two millisecond clock margin. This workload qualifies.

The separate existing `union_payload` control retains its exact rendered source
hash. Background builds began after admission, invalidating the run. Its raw
cohorts remain **unqualified**; neither its attractive mean nor its apparent
baseline improvement is selected as a speed result. Earlier qualifications and
misses retain their own compiler/workload identities.

## Retained failures and next work

The eager-boxing/native-field trial regressed in a short diagnostic and remains
unselected. The next trial failed assembler null-stack metadata, with an initial
launch also preceding binary availability. The all-union trial was fast in a
diagnostic but broke declared ABI compatibility and remains unselected. The
selected inferred-only trial preserves declared layouts. An interrupted full
run and a newly added test's missing `produce` import are retained; the corrected
test and final full suite pass. Initial fixture/probe drafts retain their errors.

An uncontextualized escaping closure can still infer a union result whose
physical function signature conflicts with an equivalent declared union result.
The explicit result-context case passes; it does not establish general function
ABI conversion. Direct union dynimport parameter signatures remain unsupported.
The Go checker rejects one static destructuring/callable combination and both
Go runtimes reject the explicit optional-unit discard probe accepted by the JVM.
Do not normalize these semantic/checker differences away as debug formatting.

Next address the inferred/declared callable result boundary and remaining
storage/callable inference families, review the unresolved normative headings,
and obtain clean final-compiler measurements for remaining speed misses. The
root runner still fails its three historical native-hot-tier spec-fingerprint
tests; historical evidence has not been refreshed. Full v12 conformance and
universal warmed execution within 1.02x native Go remain unmet.

Evidence and restore information:
[`2026-10-31-graal-unit-storage-and-inferred-payloads.md`](../docs/perf-baselines/2026-10-31-graal-unit-storage-and-inferred-payloads.md).
The source manifest extends the method-parameter checkpoint without rewriting
that checkpoint. Preserve rejected experiments, checksum failures and interrupted
runs when evaluating future changes. Cross-version nested transport is necessary
before changing a carrier ABI; same-version tests alone missed this regression.
