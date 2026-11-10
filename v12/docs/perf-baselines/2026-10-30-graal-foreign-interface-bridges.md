# Foreign nominal interface bridges: measurement record

The selected compiler is `a0700427`; full v12 and universal warmed JVM/native Go <= 1.02 remain unmet. Final JVM/full strict Go suites and scoped vet pass. Compatibility is 400/435, with all preceding 434 sources, oracles and statuses unchanged. All 71 checksum smokes pass with 169 inputs; the preceding 164 remain unchanged.

## Selected compiler: focused quiet window

| Workload | JVM mean ns | Native Go mean ns | JVM/Go |
| --- | ---: | ---: | ---: |
| Foreign interface calls | 973395.434 | 1533711.248 | 0.634667 |

Five alternating cohorts use 1,000 excluded recorded warmups and 100 timed calls per process, CPU 0, and the retained JVM flags. All 10,000 warmup and 1,000 timed checksums match. One-second monitoring observes no unrelated build/test activity. Raw samples, means, cohort counts and unrounded threshold decisions are independently checked.

The invocation adapts one transported foreign counter, then makes one million typed mutable calls. The Go control performs the matching interface assertion after buffered-channel transport. Its independent checksum is 499,999,833,333; counts 0 through 199 are checked by direct summation. Repeated adaptation, megamorphic methods and nominal projections are unqualified.

## Complete-frontier disposition

Two attempts on the selected compiler stop at commands 65 and 3 when unrelated Go builds appear. Neither complete window is qualified. All 64 completed reports from the first attempt are retained and independently checked. Windows are not composed; partial means are not promoted into a complete score.

The earlier complete compiler6 window (`a5941bd3`) passes quiet admission and scores 58/71 means at 1.02, retaining 13 misses, with all 710,000 warmup/120,000 timed checksums matching. Repeated import map updates explain large scalar regressions. The selected compiler links import visibility once; paired diagnostics are unranked and do not replace a new complete window. The old qualified window retains its own source scope.

| Compiler6 workload missing 1.02 | JVM/Go |
| --- | ---: |
| bool_array | 1.115215 |
| float_arithmetic | 1.079686 |
| wide_bool_array | 1.041493 |
| spawn_handoff | 1.279375 |
| recursive_quicksort | 1.216483 |
| await_protocol | 1.033230 |
| mixed-scalars | 3.166388 |
| source-backed | 3.403347 |
| typed-integers | 15.566637 |
| wide-integers | 16.208445 |
| absence | 19.722106 |
| dynamic_nullable_open_fields | 1.511735 |
| dynamic_interface_adapters | 1.088535 |

The earlier 25-row compiler5 partial window was stopped for consumer-loader retention and remains unqualified. Both old-source complete evidence and all failed/partial attempts are retained in the evidence index. The before/after bridge JFR comparison and import-link comparisons ran during validation and remain unranked. No zero-allocation or whole-runtime reclamation claim follows.

Original probes pass 18/18 results. Seven additional probes pass 17/21, with missing generic slots, unmaterialized implementations, nominal outcomes and separately published implementations retained as JVM failures; both Go modes pass them. Broad repository checks and the root wrapper retain inherited failures. Unicode was not rerun. The 227-heading normative review remains incomplete.

Details: [handoff](../../design/graalvm-foreign-interface-bridges.md) and [source/evidence manifest](2026-10-30-graal-foreign-interface-bridges-source-manifest.json).
