# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Source compilation and process launch are excluded. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 1.00834 |
| array | 1.47329 |
| bool_array | 0.79562 |
| text_array | 1.15285 |
| wide_array | 1.55925 |
| wide_bool_array | 0.68995 |
| wide_text_array | 1.35966 |
| text | 0.33917 |
| float_arithmetic | 1.40112 |
| spawn_roundtrip | 0.21330 |
| spawn_yield | 0.70977 |
| spawn_handoff | 10.11936 |
| interface_values | 0.60936 |
| wide_integer | 0.16223 |
| wide_integer_division | 0.85440 |

6 rows exceed 1.02. All 1,500 warmup and 1,500 timed checksums match. Virtual-thread allocation data is unavailable, not zero.
