# Logical patterns over nested outcome carriers

Date: 2026-10-27
Status: correctness checks pass; full v12 and performance gates open.

Sections 4.6.2, 5.2 and 8.1.2 define matching over logical values. The JVM's
Outcome objects are an encoding of nil/Error/payload alternatives. Receiving
nil through Channel (?i64) can produce a present outer transport whose payload
is an absent inner optional. Testing only the outer tag misses that nil. The
original probe produced false/false/9 on the JVM and true/true/9 in both Go modes.
The failing probe and immutable await readiness checkpoint remain preserved.

The shared matcher now branches through shorthand outcome tags before literal,
concrete typed, singleton and container tests. It preserves nominal unions as
values, so a typed pattern selecting the whole union retains its carrier and
ordinary methods. A typed optional/result/union annotation uses the existing
semantic conversion machinery when it contains the current alternative. Those
conversions have planned local slots initialized before protected regions;
conversion errors propagate directly. No new emitter-time locals are needed.
Array patterns infer a unique array alternative and reject ambiguous element
types. Generic struct patterns use all logical subject alternatives. Repeated
alternatives join their type evidence rather than selecting one captured proof.

Residual binding facts flatten shorthand alternatives and exclude only domains
covered by unguarded, irrefutable clauses. Decoding a remaining value checks the
encoding and raises MatchError for an excluded alternative instead of pretending
it is assignable. The shared Go checker now applies the same conservative
single-alternative narrowing to final catchall bindings. A guarded nil clause
cannot justify a numeric catchall; a positive and a negative checker test cover
that distinction. No AST, grammar, normative spec or canonical stdlib changes
are part of this work.

New shared fixture 05_10_nested_outcome_patterns covers channel-delivered nested
nil/payload values, whole optional bindings, residual arithmetic, close/drain,
and optional Future results. It has three successful JVM executions, a strict tree-walker CLI probe,
and fresh full strict Go package checks in both modes (92.122/87.721 seconds).
Full JVM short (75.838 seconds), checker tests and vet pass. The matching rebuild
is compiler `bd03b4b2c17dbf3132e23c7e9b67103578df4bb94972ea3dbbc9a66c2b459517`.
Fresh selected conformance is 263/372; both canonical roots pass 299/372.
All 371 preceding fixture inputs are unchanged. Selected/canonical pass sets
are preserved; the corrected root retains the known future-ordering mismatch
against its previous single-run match. The comparison driver's assertion for
that raw pass difference is retained. It is not a new language regression.
Native Go AOT explicitly rejects the new fixture's nested optional parameter
shape. The root wrapper validates 372 seeded entries, then fails its historical
performance-ledger check before Go suites. The corpus now has 372 seeded entries. Existing fixture inputs are
preserved. Additional JVM tests cover nested Error results, partial optional
annotations, whole nominal unions, guarded clauses, one subject evaluation,
wide stack prefixes, nested arrays and generic structs.

Broader exploratory sources are retained under
/var/tmp/able-graal-nested-pattern-probe. Their ordinary Go CLI runs expose
pre-existing checker diagnostics for a struct pattern through a nested Result
and nested Result argument membership. With preflight disabled, both Go runtimes
produce the first nine expected logical-pattern results, then fail union-method
member access on an integer payload. The JVM completes that exploratory source.
These runs do not establish strict cross-runtime conformance for those additional
cases; neither their diagnostics nor their runtime failures are discarded.

The source checkpoint in graalvm-await-readiness.md remains the last verified
performance checkpoint. Its await pilot passes two long windows; channel
handoff remains 1.753368x Go. Fresh affected-workload timing uses 200 excluded warmups, 100 samples and five
cohorts. Outcome conversion takes 1.710580x Go, String 1.910342x and handoff
1.850469x; roundtrip/yield pass. Await has two separate longer windows
(1,000 excluded warmups/5,000 samples/five cohorts): 0.995325x passes and
1.033310x misses. Preserve that miss rather than combining it away. All 45,000
warmup and 157,500 timed checksums match, with GC costs included. No universal
or aggregate 43-workload score is established.

All three spawn parent JARs and their separately compiled raw source JARs are
byte-identical between the preceding and current compilers. Thus the paired
handoff timing difference is not a source-change speed claim. Profile remaining
costs and seek sufficient headroom rather than accepting a lucky point near 1.02.
Virtual-thread allocation counters remain unavailable.

The immutable source checkpoint is
`v12/docs/perf-baselines/2026-10-27-graal-nested-outcome-patterns-source-manifest.json`,
SHA `2f8d854a67503574f46e8f1aa83dc952bff45fc1abd960dca7f37fad1f002a5c`.
The layered snapshot `/var/tmp/able-graal-nested-outcome-source` reproduces the
compiler exactly. Post-audit covers 3,415 current sources, 9,720 dependency
entries, three new artifacts and 38 evidence files; every preceding evidence
file remains unchanged. Subsequent numeric-context work found that typed
assertions also used the parent-pattern map for their destination. Conversion
scratch storage now has a separate namespace so staged conversion cannot write
the destination before commit. A planning invariant test covers that isolation.
