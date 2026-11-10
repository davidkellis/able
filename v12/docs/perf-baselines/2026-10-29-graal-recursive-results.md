# Local recursive results and finite callable dispatch

Compatibility is 375/415 with the current frozen canonical library and 362/415
with the older library; all 414 immediate preceding fixture inputs, expected
outputs and passes are preserved. The fresh monitored window passes 49/59 warmed
means at <=1.02 times native Go; 10 miss. All 126,000 excluded warmup and
108,000 sample checksums are valid. Full v12 and universal warmed execution
within 1.02 times native Go remain unmet.

Selected compiler: `/var/tmp/ablegraal-v12-local-return-candidate7-selected`; SHA-256 `d0689b52f38741234fb274ca7a5c1bc519617a86ae0c549ad73c7b6994950e42`.
Checked Go reference: `/var/tmp/able-graal-local-return-candidate7-reference-selected`; SHA-256 `46f1214bb4e505e148c9ab7c2ec9e9ae1068c99a9b242360e6bcf3f275c9f784`.
Unique frozen-overlay builds reproduce both selections byte for byte.
Parent: `2026-10-28-graal-lexical-ufcs-source-manifest.json`, SHA-256 `17d99aa057a4ebbf6f59b5612ae2e567f84433973400bb8c6388e3e4ba900d68`; retain its reconstruction
correction `2026-10-28-graal-lexical-ufcs-reconstruction-source-manifest.json`, SHA-256 `915d6067eeff75eab843e65ef24fd0eec36c1bb3aa13c47e32b38cf069373dac`.

The JVM return solver now recognizes local self/mutual recursion, captured and
escaped functions, forward captures and nested callbacks. Integer arguments keep
their own context inside floating-result expressions. The Go checker publishes
anchored local body results. The new 09_15 fixture explicitly requires no checker
diagnostics. The exact inherited negative recursion source now prints 15 in both
checked Go modes and the verified JVM.

Small private integer reductions can pair iterations and expose each iteration's
proven counter low bits to the JIT. An existing stable-argument call profile
creates ordinary and paired executable variants after 32 stable calls. Each
receives 32 cold warmup calls and 16 timed cold samples; the lower median is
selected after 128 calls. Every invocation executes its body exactly once in
its caller's thread. Effects and exceptions are retained; arguments are never
result-cache keys. A changed argument restores the ordinary body. Large methods
retain ordinary lowering after a reproduced JVM short-branch regression.
Both scheduler polls, checked arithmetic and source evaluation order remain.
The unchanged benchmark warmup contains 200 calls. This is general runtime
selection with no knowledge of benchmark names, expected results or source.


Proven private finite generic callable selections use integer tags and direct
typed JVM calls. Capture, escape, identity, partial calls and observed assignment
results retain object lowering. Both method and free-function targets use their
ordinary specialization and nominal translation machinery. Generated-bytecode
tests verify the absence of indirect calls and callable allocation in eligible
examples. See the [design and limits](../../design/graalvm-local-recursive-results-and-finite-callables.md).

The fresh full JVM short suite, focused checks, both full strict Go interpreter
packages, checker and vet pass. Eight source fixtures pass both checked Go CLI
modes, compilation and verified JVM execution; all 1,093 Unicode cases pass.
The root wrapper retains its inherited performance-ledger assertion failure
(expected current, observed invalidated). No green wrapper result is claimed.

Retain all seven frozen candidates and six isolated experiments. Candidate 1's
checked CLI failure exposed the checker gap. Candidate 2 adds finite dispatch
and publishes only tail results; candidate 3 corrects lost explicit returns.
Candidate 4's unrestricted loop duplication fails a retained 2,000-element
source that candidate 3 compiles. Its interrupted timing window is disqualified;
partial data remain preserved. Candidate 5 adds the code budget but regresses
several timings: its valid monitored window passes 48/59. Candidate 6 adds the
adaptive selection; its full JVM run catches a test that still expects the
preceding shorter warmup. Candidate 7 extends that test's cold calls; compiler,
reference and all language fixtures are byte-identical to candidate 6. Its full
JVM suite is rerun; candidate 6's full conformance, checked CLI and Unicode
results are reused with an explicit source and binary equivalence audit.

Preserve initial numeric/callback and capture inference failures, invalid loop
probes and unanchored/growing return tests. Live default-home regex failures
reproduce with the preceding compiler; accepted checks use frozen library
roots. Fixture 12_04 remains a failure after twenty repetitions per library.
The initial typed-binding probe was misclassified: the annotation permits a
runtime pattern assertion. A follow-up agrees across all three runtimes: a
mismatch returns Error and leaves an existing binding unchanged. Preserve the
original observation and its explicit correction; compile acceptance alone is
not a runtime conformance failure.

All 59 preceding performance comparisons, 130 source/harness controls and 131
frontier inputs including the frozen kernel are unchanged. Warmup, cold compile,
steady samples, every cohort and every performance miss remain separate.

- named_generic_values: 1.143516427 times native Go (performance_miss).
- unbound_method_values: 1.073718616 times native Go (performance_miss).

Misses in this window:

- float_arithmetic: 1.190850081 times native Go (performance_miss).
- spawn_handoff: 1.212527977 times native Go (performance_miss).
- recursive_quicksort: 1.407847267 times native Go (performance_miss).
- await_protocol: 1.023993393 times native Go (performance_miss).
- dynamic_scalar_context: 1.334205892 times native Go (performance_miss).
- dynamic_scalar_context: 1.310124936 times native Go (performance_miss).
- filesystem_metadata: 1.021415072 times native Go (performance_miss).
- canonical_ratio: 1.295750177 times native Go (performance_miss).
- named_generic_values: 1.143516427 times native Go (performance_miss).
- unbound_method_values: 1.073718616 times native Go (performance_miss).

Continue local overloads and general overloaded values, mutable alias identity,
dynamic/nominal ABI, erased evidence and eval/host/async gaps. Checker inference
is not a complete recursive constraint solver. The typed-binding probe and
its corrected runtime-assertion interpretation are retained. The public String iterator API and the
227-heading normative review remain open. Unsupported and unverified cases never
count as mission completion.
