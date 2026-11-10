# Warmed typed-pattern checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 24,000 warmup and 4,800 timed checksums match. The 24 unchanged rows retain frozen strong native Go controls. Baseline is the preceding interface-context compiler; checked disables only constant remainder masking. Compilation, launch, initial definition and warmup are separate.

| Workload | Current / Go | Current / previous JVM | Current / checked control |
| --- | ---: | ---: | ---: |
| arithmetic | 0.989975 | 0.994335 | 0.997284 |
| array | 1.632024 | 1.019436 | 1.007297 |
| text | 0.304033 | 1.001506 | 1.007822 |
| bool_array | 0.806429 | 1.000822 | 0.994220 |
| text_array | 1.158121 | 1.002747 | 0.985524 |
| wide_array | 1.560437 | 0.990880 | 0.995867 |
| float_arithmetic | 1.424322 | 1.014097 | 1.013764 |
| wide_bool_array | 0.679709 | 0.981389 | 0.997354 |
| wide_text_array | 1.328637 | 0.996031 | 0.996812 |
| spawn_roundtrip | 0.001019 | 1.013017 | 1.013882 |
| spawn_yield | 0.025252 | 0.990632 | 0.997682 |
| spawn_handoff | 1.177102 | 0.988513 | 1.001708 |
| interface_values | 0.726535 | 0.976046 | 1.005436 |
| wide_integer | 0.163741 | 0.989142 | 1.006115 |
| wide_integer_division | 0.894550 | 1.004162 | 1.010598 |
| interface_composition | 0.034868 | 0.997160 | 0.998893 |
| array_method_fold | 0.822337 | 0.999674 | 1.001157 |
| ufcs_pattern | 1.509342 | 1.018864 | 1.007765 |
| union_payload | 1.037271 | 0.983975 | 0.984617 |
| function_overloads | 1.723120 | 1.000808 | 0.999961 |
| partial_callables | 0.888666 | 0.991743 | 0.986600 |
| pipe_calls | 1.015930 | 1.002347 | 1.001046 |
| generator_linear | 1.282725 | 1.002519 | 1.003476 |
| generator_callback | 0.151574 | 0.993127 | 0.999176 |

14/24 meet 1.02; 10 miss. Current/previous JVM ratios above 1.02: {}. No application parity, full-v12 or universal 1.02 claim is established. All raw rows, including regressions, are retained. Source changes address semantics; these measurements do not establish a general performance improvement. Primary virtual-thread allocation counts remain unavailable. Initial failing test/corpus reports are intermediate and excluded from this final scorecard; their complete source states are not archived.
