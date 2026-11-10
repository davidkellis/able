# Ordinary lowering for safe method calls — 2026-10-29

Safe calls now evaluate their receiver once, skip lookup/arguments for nil,
then reuse ordinary callable resolution, generic/interface dictionaries,
partials and invocation. Void returns retain Unit; Result returns also retain
the nil alternative. Redundant safe calls are allowed. The old separate safe
array/scalar/nominal lowering paths are removed. There are no new named nominal
or container fast paths.

Compiler: `78f2c6a48ea101034acbab421dafe16276d7ef0c236721f6dc34df399d6c97ed`.
Reference: `57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b`.
Four compiler builds from frozen and working sources agree. The closed source
record has 6,366 paths, including two removed files. Reference production code,
the v12 spec and canonical stdlib sources are unchanged.

The corrected full JVM short suite passes (374.607s package, 375.760s wall).
Both full strict Go suites pass (258.850s/258.720s package), as do checker/vet
and all 1,093 Unicode cases. The fresh full audit passes 390/425, with two
executions per runnable fixture and every preceding source/oracle/status
preserved. Eleven compile errors, ten unverified diagnostics, three output
mismatches and eleven unverified setup cases remain; all 227 numbered spec
headings remain unreviewed by the inventory.

Fourteen JVM programs pass as static and runtime-defined code, retaining the
preceding callable-field tests. All twenty-eight runtime-defined probes agree
with both Go CLIs. Static Go CLI probing passes twenty-two of twenty-eight;
six checker rejections cover nullable partials, nullable-result chaining and
direct Array literal method lookup. The new shared fixture passes in strict
Go modes and on the JVM. Preserve these differing validation scopes.

The first full JVM run fails one legacy test that passed a safe nullable Result
into a non-nullable Result parameter. Its explicit nil-handling migration keeps
the original output oracle. A separate rejection regression fails on the old
compiler and passes here. The original source, failed full run, first malformed
baseline overlay and corrected reproduction remain archived. Compiler bytes
do not change with the test migration.

All 63 fresh compilation/checksum smokes pass, with 189 excluded warmup and
945 timed checksums across old/new JVM compilers and native Go. All 143 benchmark
input hashes remain unchanged. These short runs are correctness evidence only.
A separate float diagnostic confirms optimizing JVMCI compilation of generated
hot loops and checks 1,000 warmup/100 sample results; it is unranked because
validation ran concurrently. Its corrected analysis retains the original XML
and sample records.

Qualified warmed timing fails idle admission after the corrected validation:
unrelated active Go build/test, service, testutil and jobs processes remain
visible. No timing starts. The first timing controller separately stops at the
failed legacy test without measurement. Historical 56/60 belongs to its older
compiler; no historical timing is transferred. The root wrapper still fails
its dated performance-ledger selection check. Full v12 and the universal warmed
1.02 limit remain unmet. See [design](../../design/graalvm-safe-member-calls.md)
and the companion source manifest for exact evidence.
