# Region-local storage and exact numeric flow joins

Full v12 and universal warmed runtime within 1.02 times native Go remain unmet.
This checkpoint extends native local versions to declarations confined to a
branch or iteration. It fixes inference of value-producing block tails after
planned writes, and prevents unconstrained flow joins from silently widening
distinct numeric alternatives. The
[design note](../../design/graalvm-region-local-versions.md) describes the proof
and remaining work.

The selected compiler is `able-graal-region-local-versions-compiler5`, SHA-256
`74e9e19090fcbb338459319b227eb7732f7e093f6b61a9973e32b1d9533cd2e7`.
Its frozen-overlay rebuild is byte-identical. The Go reference and spec hashes
remain those of the [sequential checkpoint](2026-10-31-graal-linear-local-versions.md).
No Java runtime, Go interpreter/checker, parser/AST or stdlib production changed.

## Correctness

Final broad validation uses frozen source revision 5.

- Full JVM short passes in 510.393 seconds, with 1,564 passing test/subtest
  events. Both full strict Go suites pass: 230.185 seconds tree-walker and
  196.526 seconds bytecode (wall time).
- Fresh compatibility is 415/448. All preceding 447 source inventories,
  expected outputs and statuses are unchanged. Nine compile errors, three
  output mismatches, ten unverified diagnostics and eleven unverified setup
  cases remain. All 227 normative heading reviews remain open.
- All 58 static/runtime-defined programs agree in the JVM and both Go modes.
- The shared fixture has 140 output lines, with all 29 cases in both static
  and dynamic forms. Both focused strict Go modes and parity pass.
- Four independent counterfactuals fail when removing region eligibility,
  block-tail replay, numeric exactness at flow joins or uniform operator
  projection. A named-union Add control returns 99 in both compiler versions.
- Seven supplemental numeric programs pass in the JVM. Each Go mode agrees
  on six; both retain f32 in a typed Array f64 element where required conversion
  makes the JVM's element f64. Unconstrained f32/f64 arrays, loop breaks,
  handlers, region promotion and an annotated loop return agree.
- Preserve the preceding six dynamic literal-context differences, combined
  protocol declaration-identity failure and typed-negative error differences.
  The new compact-comparison draft failures are recorded as a parser gap.
- Scoped vet passes. The root wrapper retains its historical native hot-tier
  spec-fingerprint failure. No historical fingerprint was refreshed.

The initial candidate's value-producing if arm caused an assembler stack-kind
panic. Block-tail replay fixes that; removing it reproduces the failure.
Early-break values and numeric arrays independently expose the previous silent
width conversion. Section 8.1.1 E1 requires exact numeric alternatives without
a conversion context; explicit annotations retain their conversions.

Revision 3 passes both full Go suites (234.437s/196.446s wall) and reaches
415/448 corpus passes, but its full JVM suite fails in 513.966s on a valid wide
addition around a rescue union. Its timing gate correctly stops without
measurement. The final candidate projects anonymous numeric union operands
only when all alternatives share the same operator promotion. It evaluates
each operand once and uses ordinary checked numeric lowering. The initial
projection draft collided with reserved scratch locals; the final path uses
the existing emission-stage allocator. Nonuniform promotions and other union
operator cases remain open. A named-error pattern draft fails in both Go
modes; the shared arithmetic probe catches its Error with a wildcard, while
the existing JVM wide-arithmetic test retains its named-error check.

## Performance

Recompiling the original source paths reproduces every entry in twelve JARs:
the preceding compound/interface static wrappers and their ten dynamic images.
The preceding compound primary result is 0.802930 times native Go; the earlier
interface-pattern mean of 1.064227 remains a miss. Those timings retain their
original compiler scope. The fresh primary compound run uses the same fixed
five-cohort, 10,000-warmup, 100-sample plan after broad checks.

The final compiler's fresh primary run admits 60 quiet seconds and records no
observed build/test interference. All 100,000 excluded warmup and 1,000 measured
checksums pass. Every measured phase is free of JVM compilation/invalidation
events or spanning compilation tasks within a 2 ms clock-alignment margin.

| Measurement | Result |
| --- | ---: |
| Native Go mean per million iterations | 0.934831 ms |
| JVM mean per million iterations | 0.772216 ms |
| JVM / native Go ratio of means | 0.826049 |
| Paired cohort ratios | 0.903246, 0.804677, 0.793488, 0.822420, 0.806258 |
| Descriptive paired-ratio 95% t interval | 0.770903–0.881133 |

All cohort means meet 1.02 for this workload. Preserve the variability: sample
first-half/second-half mean ratios range from 0.940527 to 1.158573, and two
warmup-tail ratios vary by more than eight percent. No samples or cohorts were
dropped. The differing preceding mean is not an A/B compiler regression result;
the generated benchmark entries are unchanged. JVM allocation accounting is
unavailable on the virtual-thread path, so no JVM allocation claim is made.

All 75 fresh checksum smokes pass: 150 warmup and 750 measured checksums, with
all 183 preceding input hashes unchanged. Smokes verify results and do not
qualify speed. The new primary result does not qualify other workloads or the
universal target.

## Reproduction

Work directory: `/var/tmp/able-graal-region-local-versions1`. The twelve frozen
source changes extend the preceding closed overlay. They include the region
collector, block-tail inference helper, numeric join/operator fixes, tests and shared
fixture/index. The failed drafts, exact programs, overlays, source/JAR entry
hashes, counterfactuals and broad/primary outputs remain retained.

The [source manifest](2026-10-31-graal-region-local-versions-source-manifest.json)
links the durable source and artifact archives.
Continue shared/captured storage, writes in other expression forms, callable
schemes, generic/nominal proofs, namespace publication, remaining corpus gaps,
the 227-heading normative audit and every retained native-speed miss.
