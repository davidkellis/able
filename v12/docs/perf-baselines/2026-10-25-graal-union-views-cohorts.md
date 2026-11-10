# Warmed union-interface checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 24,750 warmup and 4,950 timed checksums match. The preceding 24 rows keep frozen native sources; union_interfaces adds an inlinable concrete Go control. Baseline is the preceding JVM and is unavailable on the new row. Checked disables only constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.991015 | 0.979901 |
| array | 1.636980 | 1.015880 |
| text | 0.303065 | 1.000147 |
| bool_array | 0.801482 | 0.999371 |
| text_array | 1.186133 | 1.018192 |
| wide_array | 1.577599 | 1.005503 |
| float_arithmetic | 1.405060 | 0.997430 |
| wide_bool_array | 0.680488 | 0.993467 |
| wide_text_array | 1.336178 | 0.999551 |
| spawn_roundtrip | 0.001039 | 1.000370 |
| spawn_yield | 0.025964 | 1.023046 |
| spawn_handoff | 1.169938 | 0.992118 |
| interface_values | 0.725827 | 1.003165 |
| wide_integer | 0.160764 | 0.980991 |
| wide_integer_division | 0.958977 | 1.082736 |
| interface_composition | 0.034709 | 1.001418 |
| array_method_fold | 0.835094 | 1.001266 |
| ufcs_pattern | 1.488774 | 0.997251 |
| union_payload | 1.026038 | 0.992262 |
| function_overloads | 1.724608 | 0.988806 |
| partial_callables | 0.897072 | 1.006031 |
| pipe_calls | 1.006942 | 0.995047 |
| generator_linear | 1.340781 | 1.008456 |
| generator_callback | 0.151785 | 0.984773 |
| union_interfaces | 1.484328 | unsupported |

14/25 meet 1.02; 11 miss. All raw regressions remain. The three-row parameter-profile pilot is separate, independently reconstructs, and was withdrawn after an 8.71% floating-point regression. No full-v12, representative application or universal speed claim is established.
