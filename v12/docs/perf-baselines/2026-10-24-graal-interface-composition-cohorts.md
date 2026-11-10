# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Source compilation and process launch are excluded. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.99050 |
| array | 1.58180 |
| bool_array | 0.80482 |
| text_array | 1.16767 |
| wide_array | 1.57305 |
| wide_bool_array | 0.68019 |
| wide_text_array | 1.30987 |
| text | 0.33031 |
| float_arithmetic | 1.37332 |
| spawn_roundtrip | 0.20946 |
| spawn_yield | 0.70978 |
| spawn_handoff | 9.72271 |
| interface_values | 0.72339 |
| wide_integer | 0.16102 |
| wide_integer_division | 0.87664 |
| interface_composition | 0.03464 |

6 rows exceed 1.02. All 1,600 warmup and 1,600 timed checksums match. Virtual-thread allocation data is unavailable, not zero.
