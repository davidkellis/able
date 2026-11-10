# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Compilation, launch, and warmup are excluded from sample time. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.99084 |
| array | 1.60820 |
| text | 0.33682 |
| bool_array | 0.80824 |
| text_array | 1.16328 |
| wide_array | 1.56326 |
| float_arithmetic | 1.36679 |
| wide_bool_array | 0.67674 |
| wide_text_array | 1.33971 |
| spawn_roundtrip | 0.21908 |
| spawn_yield | 0.73048 |
| spawn_handoff | 9.96754 |
| interface_values | 0.82133 |
| wide_integer | 0.15951 |
| wide_integer_division | 0.88438 |
| interface_composition | 0.03471 |
| array_method_fold | 0.69660 |

6 rows exceed 1.02. All 1,700 warmup and 1,700 timed checksums match. Virtual-thread allocation counters remain unavailable, rather than zero.
