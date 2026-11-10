# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per native Go/baseline/current implementation. Compilation, launch, and warmup are excluded. All 2,850 warmup and 2,850 timed checksums match. Production virtual-thread allocation counters remain unavailable. Kernel evidence does not establish full v12, every newly supported cleanup path, or application parity.

| Workload | Current / native Go | Current / baseline |
| --- | ---: | ---: |
| arithmetic | 0.97989 | 0.99268 |
| array | 1.58979 | 0.99394 |
| text | 0.34102 | 0.99979 |
| bool_array | 0.80416 | 1.00070 |
| text_array | 1.16305 | 1.00024 |
| wide_array | 1.58288 | 1.00839 |
| float_arithmetic | 1.36859 | 0.98964 |
| wide_bool_array | 0.68903 | 0.99687 |
| wide_text_array | 1.34802 | 0.98259 |
| spawn_roundtrip | 0.22082 | 0.99032 |
| spawn_yield | 0.71975 | 0.99806 |
| spawn_handoff | 10.20365 | 1.00013 |
| interface_values | 0.85350 | 1.00637 |
| wide_integer | 0.16213 | 1.00273 |
| wide_integer_division | 0.87544 | 0.99477 |
| interface_composition | 0.03458 | 1.00044 |
| array_method_fold | 0.66189 | 0.99569 |
| ufcs_pattern | 1.42477 | 1.00636 |
| union_payload | 0.79619 | 1.01078 |

12/19 rows meet 1.02; seven miss. Every row is within 1.08% of the frozen union/outcome predecessor. Missing application and full-language measurements remain failures to establish the requested goal.
