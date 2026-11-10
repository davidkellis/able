# Safe member value typing — 2026-10-29

The whole-program checker now types captured safe members as nullable values,
including bound functions. Immediate safe calls use the ordinary callable
signature and wrap the completed call or residual partial. Nullable returns
flatten, and nullable callable fields still require explicit handling. No JVM
lowering, Go evaluator, grammar/AST or canonical stdlib source changes.

Compiler: `f1edaf14570407845372f88765364e474b0d0136b1114cde86ffee9168865dc9`.
Reference: `fbdfaf05849317233bb12ac82b471a5cd68b4a39860e863aa1b9d3804669820c`.
Initial frozen-overlay, closed-source and workspace builds reproduce both
hashes. The closed overlay maps 6,370 paths, retaining two preceding deletions.
Three checker production files and one test file change; all four are formatted
and shorter than 1,000 lines. The v12 spec retains its preceding hash.

Fresh full JVM short passes (479.701s package, 484.474s wall). Both full strict
Go interpreter packages pass (239.210s/239.519s package), as do the checker,
vet and all 1,093 Unicode cases. The fresh full compatibility audit is 392/427,
with two executions per runnable fixture. Every preceding source, oracle and
status is preserved. Eleven compile errors, ten unverified diagnostics,
three output mismatches and eleven unverified setup cases remain. All 227
numbered spec headings remain unverified in the normative review inventory.

The new type checks fail against the preceding frozen overlay and pass against
the corrected one. The new shared static fixture has twelve independently
authored output lines and passes on all three runtimes. Exact-source CLI replay
passes 54/56 static and 56/56 runtime-defined executions, versus 34/56 and 56/56
before. The remaining static pair rejects the direct array literal's size
method; keep those diagnostics separately visible. No old source or output
oracle is changed.

All sixty-four fresh checksum smokes pass across the preceding/current JVM
compilers and native Go, checking 192 excluded warmup and 960 timed checksums.
All 146 benchmark input hashes, native controls, independent oracles, flags and
measurement windows are unchanged. These short samples establish correctness
only.

Bootstrap JAR entry payloads match across all sixty-four pairs. Full
runtime-generated JAR entry comparisons differ, and seventeen rows also differ
in class bytes. The retained follow-up analysis decodes source-site metadata
and compares every class byte; it does not establish universal class equality.
For example, interface view class names encode each runtime source filename,
so different runtime directories change those names and references. Preserve
both analyses and raw JAR hashes. Do not infer performance equivalence or a
compiler optimization gain from unchanged lowering source.

The full sixty-four-workload window passes quiet admission and completes every
row. All 640,000 excluded warmup and 113,000 timed checksums match. The activity
monitor then rejects qualification: unrelated Go builds and tests appear in
1,007 observation samples after admission. These include service, jobs and CLI
test processes. No monitor rule is relaxed and no unrelated process is changed.
The raw means place 57/64 within 1.02, but that is diagnostic data rather than
an accepted score. The seven raw misses are:

| Workload | Able / native Go |
| --- | ---: |
| Float arithmetic | 1.079551 |
| Wide boolean arrays | 1.047939 |
| Spawn handoff | 1.205110 |
| Recursive quicksort | 1.244447 |
| Await protocol | 1.076778 |
| Filesystem metadata | 1.138780 |
| Canonical Ratio | 1.107093 |

All cohorts and samples remain, including outliers and means near the boundary.
No speed change is attributed to the checker correction. Historical 56/60
results are not transferred. The root wrapper retains its dated
performance-ledger mismatch.

After measurement, three isolated compiler experiments pass focused paired
reduction, loop/proof and float tests: remove counter bit projections, use
ordinary checked addition instead of the prefix-budget path, and combine both.
They retain conditions, checked overflow, the entry guard and both scheduler
polls. The working compiler remains unchanged. The separate five-cohort float
pilot fails idle admission and runs as an explicit diagnostic, retaining all
25,000 warmup and 2,500 timed checksums across native Go and four compilers.
Unmasked/checked/combined means are 0.967641/1.130020/0.930454 times the baseline;
the combined mean is 0.997764 times Go, but three of its five cohorts regress
against the baseline. Other cohorts also swing sharply. None establishes a
reliable gain or meets the qualification requirement; all remain unselected.
Preserve the three binaries, source overlays, focused tests and complete pilot.

Future long-run controllers should publish activity observations during the
run so an invalidated window can be recognized promptly. The complete current
rejection remains evidence; do not weaken or reinterpret the monitor afterward.

Full v12 conformance and universal warmed execution within 2% of native Go
remain unmet. See [design and next steps](../../design/graalvm-safe-member-typechecking.md),
the evidence directory with this basename, and its companion source manifest.
Raw sources, probes, build closure, benchmark samples and the unselected trial
remain under `/var/tmp/able-graal-safe-checker-*`.
