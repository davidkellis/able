# Unary unions and callable contexts on the JVM

Full v12 and the universal warmed 1.02 native-Go target remain unmet. The
[design note](../../design/graalvm-unary-callable-contexts.md) describes native
unary dispatch and declared placeholder boundaries.

Selected candidate: `able-graal-unary-callables-compiler8`, SHA-256
`682bd526d288ca151bce74461f5c8f19750a8a354bc0de55f7bf4c1c0a372131`.
Its source closure extends the [preceding checkpoint](2026-10-31-graal-numeric-union-dispatch.md).
Twenty selected source/fixture/benchmark inputs are frozen in overlay 8.
The final compiler and measured binary-switch trial are byte-identical.
The Java runtime, Go interpreter/checker, parser/AST, canonical stdlib and spec
are unchanged.

## Correctness

Full revision-8 JVM short passes in 494.747s (1,675 pass events); both full
strict Go interpreter suites pass in 244.441s/243.691s test elapsed. Their
production and fixture inputs are unchanged by the final switch-only change.
Scoped vet and byte-identical closed rebuilds pass. Compatibility is 417/450,
with all preceding 449 source inventories, oracles and statuses unchanged.
The remaining counts are 9 compile errors, 3 output mismatches, 10 diagnostic-
unverified and 11 setup-unverified cases. All 77 checksum smokes pass (154
warmup/770 sample checksums), preserving 185 inputs and adding two (187). All 32 unary programs agree in three
runtimes. Twenty callable-scope programs pass independent v12 expectations on
the JVM; the Go modes retain their observed scope/typing gaps. The shared unary
fixture has 80 output lines. Preserve the original strict i128-literal checker
diagnostic and signed-zero draft; neither is counted as passing conformance.

The root test wrapper still fails three historical native-hot-tier checks on
the spec fingerprint (expected 2dbcd789..., current ac4e7359...). Old evidence
is not refreshed to bypass that failure. A corpus pass count is not a complete
review of the 227 normative headings.

## Performance

The new `dynamic_numeric_unary_ops` source is defined at runtime and runs one
million iterations. It sends an alternating i32/i64 value through a typed
placeholder callback performing complement, then matches its width and
negates/weights it by three or five. Its native Go control uses matching bounded
operations. The independent cycle/tail oracle expects 2,042,987,950 at one
million iterations.

Checksum smokes are unranked. Each complete primary admits 60 quiet seconds,
then records five alternating cohorts of 10,000 excluded warmups and 100 samples
per implementation/cohort. Each validates 100,000 warmup and 1,000 timed
checksums. Primary LogCompilation events and spanning tasks show no JVM/Able
compilation or invalidation during timed phases (2ms clock margin); no build/test
interference is observed. Raw cohort/sample dispersion is retained.

| Compiler scope | JVM / native Go | Paired-ratio descriptive 95% interval | Decision |
| --- | ---: | --- | --- |
| Unary/callable correction, revision 5 | 1.072721 | 1.064030–1.081347 | Miss |
| Constant-product domain trial | 1.067749 | 1.061087–1.074449 | Unselected; overlaps baseline and misses |
| General binary switch, revision 7/8 | 0.885893 | 0.880988–0.890828 | Meets this workload's target |

The selected run averages 974,057ns JVM versus 1,099,520ns Go. Cohort ratios:
0.889421, 0.879784, 0.888900, 0.887117 and 0.884318. The selected compiler SHA
matches the measured trial exactly. No universal performance or full-language
claim follows. JVM allocation accounting is unavailable.

The constant-product trial preserves 988 arithmetic boundary outcomes and six
single-evaluation controls in both static and dynamic programs across all three
runtimes. Its initial large dynamic probe fails on source-line/UTF-8 constant
limits; a split-literal form isolates the arithmetic. All original failures
remain. No product-trial source was copied into the project.

The selected two-case switch retains every invalid selector fallback and uses
wide outward jumps. JVM verification covers signed extremes, zero/one, nearby
invalid values, a category-2 operand prefix and a case body beyond 32KiB.
Removing its guard fails the test. Actual specialized hot-body assembly changes
cold call sites from nine to three; profile timings are unranked.
All 76 prior workloads and 185 inputs remain; the new row adds two inputs.
A fresh final-compiler comparison of the unchanged varying-promotion union row
averages 0.890918x native Go, improving on its preceding 1.043765x miss. Its
paired cohort ratios are 0.884480, 0.896645, 0.892154, 0.877242 and 0.904190;
the descriptive interval is 0.877935–0.903949. JVM mean is 928,450ns versus
1,042,127ns native Go. All five cohorts and the upper interval meet 1.02; its
100,000 warmup/1,000 sample checksums and primary phase review pass. No other
row qualifies through these results. The older interface-pattern 1.064227 and
seven unqualified native misses remain in their original measurement scopes.

## Reproduction

Work directory: `/var/tmp/able-graal-unary-callables1`. Frozen source, commands,
exact programs, actual reference outputs, failed drafts, counterfactuals,
suite/corpus reports, raw smokes and primary diagnostics are retained. The [source manifest](2026-10-31-graal-unary-callable-contexts-source-manifest.json)
links selected source, original-path artifacts, compiler identities, raw reviews
and the publication audit. The artifact archive uses standard tar/xz and tar
hard links for identical files; it includes final raw benchmark work directories
and excludes runtime caches. Preceding source layers remain linked and immutable.
