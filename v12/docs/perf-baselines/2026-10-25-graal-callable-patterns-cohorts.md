# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Compilation, launch, and warmup are excluded from sample time. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.98674 |
| array | 1.58339 |
| text | 0.33987 |
| bool_array | 0.80163 |
| text_array | 1.15592 |
| wide_array | 1.57401 |
| float_arithmetic | 1.38513 |
| wide_bool_array | 0.67402 |
| wide_text_array | 1.34381 |
| spawn_roundtrip | 0.22014 |
| spawn_yield | 0.72768 |
| spawn_handoff | 10.03343 |
| interface_values | 0.71997 |
| wide_integer | 0.16143 |
| wide_integer_division | 0.85232 |
| interface_composition | 0.03405 |
| array_method_fold | 0.67232 |
| ufcs_pattern | 1.44379 |

7 rows exceed 1.02. All 1,800 warmup and 1,800 timed checksums match. Virtual-thread allocation counters remain unavailable, rather than zero.
