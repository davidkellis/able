# Dynamic field projections and await cleanup — 2026-10-30

Checked dynamic reads now preserve logical widths, identity, live fields,
snapshots, nil, Errors, generic fields and projected callables across erased
kernel boundaries. Nullable/Future/union receivers use shared semantic packing;
known struct reads keep their direct lowering. Missing and invalid dynamic
receivers raise catchable Errors. Erased alternatives reach ordinary checked
union patterns. Static erased members retain their checking boundary.

Both Go evaluators now clean up terminal await readiness/registration/commit
errors while preserving cooperative suspension state. Serial context and
resume channels are published once; a separate 32-yield regression reproduces
the original race. Parser C-cache relinking precedes that runtime investigation.
No parser, AST, spec or canonical stdlib source changes in this checkpoint.

Compiler: `f61f612433b1171e0639c05786250859934acc74b7633c540d9fd9691c84d356`.
Reference: `75550fe1d7871792dd13ab7ca2659052e47b39bffdbd5cdd345595f7983cf0b7`.
Closed-overlay and ordinary workspace builds reproduce both. The final overlay
maps 6,384 paths, retaining two preceding deletions. Ten selected Go files and
one Java file are formatted as applicable and shorter than 1,000 lines.
Compilation inputs match the workspace; archival non-build overlay mappings
and separately hashed runtime fixture/spec inputs remain explicitly qualified.

All nineteen dynamic field programs pass. Independent regressions cover
cross-realm values/redefinition, static checking, typed assignment and semantic
union patterns. The new nil-snapshot regression covers display, matching,
equality, truthiness and a second erased channel crossing. Shared fixtures have
30 dynamic-field and 21 await-cleanup output lines. Go unit tests exercise both
execution modes with serial and goroutine executors. Targeted race checks pass
three repetitions (3.298s package). Exact-source Go CLI probes pass 35/40;
both modes' missing/invalid-member fatal diagnostics and bytecode's incorrect
narrowing success remain visible. The separate canonical Display interpolation
probe retains its original reference/compiler identities.

Final validation:

- Fresh full JVM short: 451.865s package (453.269s wall).
- Both full strict Go suites pass: 204.754s tree-walker and 205.095s bytecode
  package times. These results are retained from the last native-runtime run:
  runtime/test inputs, spec, shared fixtures and reference binary are unchanged.
- Fresh checker/vet and all 1,093 Unicode cases pass.
- Fresh repeated compatibility is 397/432, with two executions per positive case.
- All 69 final checksum smokes pass: 205 warmup and 1,025 timed checksums.
- Exec index: 432 seeded cases across 433 fixture directories.

All 430 preceding fixture sources, expected outputs and statuses remain
unchanged. The two new fixtures account for the two additional passes. Eleven
compile errors, ten unverified diagnostics, three output mismatches and eleven
unverified setup cases remain. The 227-heading normative review is incomplete;
compatibility counts do not measure percentage of language implementation.
The root wrapper still stops at its pre-existing performance-ledger mismatch
before its interpreter tests; direct required packages pass.

The first audit on compiler 5704d689 retains two 20-second stdlib compilation
timeouts. Same-input sequential previous/current controls compile both within
that deadline. Complete 432-case reruns restore all preceding statuses. The
final repeated audit uses the final compiler and all fixtures after checksum
compilation; it is not a cherry-picked composite of selected retries.

Profiling the original nullable projection reveals JIT-compiled FieldValue and
Long allocations after warmup. After a fresh nil snapshot with a known null
payload, delayed candidate profiles record no hot-loop samples of either class.
The change preserves metadata.
Paired controls keep all checksums. Primitive-cache, primitive-truth and nil-tag
pattern trials regress and remain unselected. The selected correction adds no
primitive cache, named-type rule, reflection or interpreter bridge. Candidate
recordings/timings retain their own compiler identities. The final comment and
source are validated and measured separately. See [the design record](../../design/graalvm-dynamic-open-fields-and-await-cleanup.md)
for exact trials, allocation qualifications and rejected drafts.

The final 69-workload plan preserves all preceding 67 controls, inputs, flags,
oracles and windows. Six files add direct and nullable erased field workloads
with matched native Go controls, bringing the input hash map to 161. Independent
million-iteration checksums are 500000000000 and 437500500000. Both controls
use two mutable nominal objects with channel-erased receivers; nullable reads
skip every eighth value. Setup is outside the million-iteration loop.

The fixed window excludes 1,000 warmups, uses five process cohorts and 100 timed
samples per cohort (5,000 for await). It would verify 690,000 warmup and 118,000
timed results. For stable single-long loop arguments the existing adaptive
variant policy finishes after 128 calls. The earlier 100-warmup diagnostic
crosses that transition; it is not steady evidence.

The final compiler fails continuous quiet admission: no 60-second idle period
occurs within the 120-second admission limit. No final full-window measurement
starts. Two separate final-compiler diagnostics each check 10,000 excluded
warmup and 1,000 timed results. They are unranked and establish no
complete-frontier score.

| Final field workload | Able mean (ns) | Native Go mean (ns) | Able / Go | Qualification |
| --- | ---: | ---: | ---: | --- |
| dynamic_open_fields | 711755.828 | 1215853.512 | 0.585396 | unranked |
| dynamic_nullable_open_fields | 1940297.866 | 1287463.650 | 1.507070 | unranked |

No unrelated process is stopped or changed; no gate is weakened or earlier
score transferred. The preceding compiler 93d46db2 separately passes admission
before unrelated activity interrupts its eighteenth row. Seventeen complete
rows retain 170,000 excluded warmup and 17,000 timed checksums, with means and
checksums independently verified but unranked. Its original nullable diagnostic
is 4.436286x Go. Those results belong to that compiler, not the final one.
The earlier 68-workload prototype fails admission without measurement.

Delayed JFR recordings sample JIT-compiled code; absence of an allocation class
from samples does not prove exactly zero allocation. Virtual-thread allocated
bytes are unsupported here. Raw recordings, printed events, commands, failed
installation setup, old interpreted/tiering samples and before-source failures
are retained by hash. Large recordings remain under /var/tmp.

The companion source manifest binds final sources, builds, both executables,
all benchmark inputs, parent provenance and archived/raw evidence hashes.
Full v12 conformance and the universal warmed 1.02 requirement remain open.
