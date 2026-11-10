# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Source compilation and process launch are excluded. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.97265 |
| array | 1.59729 |
| bool_array | 0.80592 |
| text_array | 1.15863 |
| wide_array | 1.58482 |
| wide_bool_array | 0.67965 |
| wide_text_array | 1.31229 |
| text | 0.34819 |
| float_arithmetic | 1.38505 |
| spawn_roundtrip | 0.21841 |
| spawn_yield | 0.71380 |
| spawn_handoff | 10.06056 |
| interface_values | 0.74115 |
| wide_integer | 0.16209 |
| wide_integer_division | 0.87609 |
| interface_composition | 0.03507 |

6 rows exceed 1.02. All 1,600 warmup and 1,600 timed checksums match. Virtual-thread allocation data is unavailable, not zero.
