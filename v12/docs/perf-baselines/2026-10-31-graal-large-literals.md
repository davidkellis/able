# Large literals on the JVM

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. The [design note](../../design/graalvm-large-literals.md) describes the
shared loader and immutable JVM holders.

Selected compiler: `able-graal-large-literals-compiler5`, SHA-256
`45a26483e2f985509c08ca4d1fbec22c27ecb565bd59a0640c05591f9ac23d31`. The final frozen closure is revision 6: its last change only
corrects the import-capable test helper. The closed revision-6 rebuild is
byte-identical to the measured revision-5 binary. Fourteen selected source,
fixture and benchmark inputs extend the [previous checkpoint](2026-10-31-graal-unary-callable-contexts.md).
No Java runtime, AST/parser, interpreter/checker semantics, stdlib or spec change.

## Correctness

Full JVM short passes in 500.361s (1689 pass events).
Both full strict Go interpreter suites pass in 295.268s/281.628s test elapsed.
Driver, parser/typechecker and scoped vet pass. Compatibility is 418/451, with
all preceding 450 input inventories, oracles and statuses unchanged. Remaining
counts: 9 compile errors, 3 output mismatches, 10 diagnostic-unverified and 11
setup-unverified. These are not counted as conformance successes, and 227
normative headings remain unverified by the corpus harness.

All 11 exact programs agree across the JVM and both Go modes: the valid large
source, shared fixture, eight static/dynamic boundary/NUL/Unicode programs and
large-literal redefinition. Independent Go SHA-256 versus JVM MessageDigest
checks establish actual string content. The shared fixture prints eight lines.
Holder sharing/reset, Unicode scalar boundaries, complete line acquisition and
JVM method bounds have separate controls. Removing large-literal lowering,
source-line reading or registry reset makes the corresponding test fail.

All 78 checksum smokes pass (156 excluded warmup and 780 sample checksums),
retaining all 187 prior inputs and adding two (189). Smoke times are unranked.
The root wrapper still fails three historical spec-fingerprint checks, expected
2dbcd789... versus current ac4e7359...; historical evidence is unchanged.

Initial probes omitted a required string-helper import or placed independent
programs in one Go source package; their failures remain as harness drafts.
Import-bearing JVM tests now use compileFile, since compileSource intentionally
does not resolve imports. A no-preload dynamic stdlib import draft still fails
both Go modes while passing the JVM; valid comparison entries preload the
same import outside the runtime definition. That existing source-backed import
gap remains open. The preceding compiler/Go CLI both reject the valid long-line
probe; removing only the new JVM literal path emits an invalid classfile.

## Performance

The new runtime-defined workload alternates two 90,000-byte constants and
checks equality/reduces by three or five over one million iterations. Native
Go uses the same bounded selection, equality and reduction. An independent
even/odd-count oracle expects 4,000,000. Cached literal access is the measured
operation; initial class construction and dynamic compilation are warmup.

Five alternating cohorts each exclude 10,000 warmups and retain 100 samples
per implementation. All 100,000 warmup and 1,000 sample checksums pass.
Quiet admission: True. Observed build/test interference:
False. Timed JVM/Able compilation/invalidation
clean: True/
True (2ms clock margin).
Measurement status: `phase_clean`.

JVM/native-Go ratio: **0.045359**; JVM mean 87495.8ns versus
Go 1928974.1ns. Cohort ratios: 0.042714, 0.043308, 0.053616, 0.043684, 0.043525. Paired-ratio descriptive
95% interval: 0.039627–0.051112. This meets this workload’s target. Retain raw
sample dispersion and compilation events; no other workload qualifies through
this row. Allocation accounting is unavailable for the JVM. Prior unary/binary
union qualifications and every older miss retain their own compiler scopes.

A separate, unranked inspection of the actual warmed ArgumentProfile body
finds vectorized parity/reduction using AVX-512 operations. The native Go step
retains a runtime.memequal call. Cached immutable values permit the JVM to
simplify equality in this fixed-count workload; this explains the unusually
small ratio without establishing generic string throughput. After warmup,
1,024 independently checked varied counts (including zero, odd counts and the
maximum) still return the expected values. Assembly, commands and those
controls are retained separately from the primary timing.

## Reproduction

Work directory: `/var/tmp/able-graal-large-literals1`. The
[source manifest](2026-10-31-graal-large-literals-source-manifest.json) links the
frozen selected source, compiler/reference binaries, suite/corpus results,
independent oracles, failed drafts, regression controls, raw benchmark work
directories, phase logs and publication audit. Artifacts use standard tar/xz
with ordinary hard links for identical files; runtime caches are excluded.
Preceding source and evidence layers remain linked and unchanged.
