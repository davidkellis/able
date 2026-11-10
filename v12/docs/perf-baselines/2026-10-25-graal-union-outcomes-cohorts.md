# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per native Go/baseline/current implementation. Compilation, launch, and warmup are excluded. All 2,850 warmup and 2,850 timed checksums match. Production virtual-thread allocation counters remain unavailable. Kernel evidence does not establish full v12 or application parity.

| Workload | Current / native Go | Current / baseline |
| --- | ---: | ---: |
| arithmetic | 0.99624 | 1.00776 |
| array | 1.59362 | 0.99999 |
| text | 0.33952 | 0.99731 |
| bool_array | 0.80547 | 0.99511 |
| text_array | 1.16731 | 1.00250 |
| wide_array | 1.48491 | 0.99763 |
| float_arithmetic | 1.37984 | 0.99909 |
| wide_bool_array | 0.67813 | 1.00137 |
| wide_text_array | 1.31402 | 0.99944 |
| spawn_roundtrip | 0.21787 | 1.00605 |
| spawn_yield | 0.72348 | 0.99418 |
| spawn_handoff | 10.15889 | 1.00337 |
| interface_values | 0.91487 | 0.99725 |
| wide_integer | 0.16012 | 0.99949 |
| wide_integer_division | 0.87610 | 0.99892 |
| interface_composition | 0.03403 | 0.99209 |
| array_method_fold | 0.66507 | 0.99808 |
| ufcs_pattern | 1.46945 | 1.01778 |
| union_payload | 0.77790 | 1.00769 |

12/19 rows meet 1.02; seven miss. Typed and compact primitive storage experiments were rejected; their raw controls and source overrides are retained separately. A separate platform-thread diagnostic measures zero steady allocations for the two union kernels; those are not virtual-thread production allocation measurements.
