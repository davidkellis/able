# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten measured samples per implementation. Source compilation and process launch are excluded. Kernel evidence does not establish full v12 or application parity.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 1.07716 |
| array | 1.58000 |
| bool_array | 0.88307 |
| text_array | 1.33650 |
| wide_array | 1.41145 |
| wide_bool_array | 0.75021 |
| wide_text_array | 1.38005 |
| text | 0.34027 |
| float_arithmetic | 1.38268 |
| spawn_roundtrip | 0.22262 |
| spawn_yield | 0.73001 |
| spawn_handoff | 9.93797 |
| interface_values | 0.69812 |

Seven rows exceed 1.02. All 1,300 warmup and 1,300 timed checksums match. Virtual-thread allocation data is unavailable, not zero.
