# Warmed generator and preceding kernels

Five alternating cohorts, ten warmups and ten timed samples. All 3,700 warmup and 3,700 timed checksums match. The 22 preceding rows use frozen preceding Go sources and compare the pipe JVM/current. Two generator rows use equivalent Go iter.Seq controls and exact stackful-only/direct-only/current compilers. Compilation, launch, first definition and warmup are excluded from steady times and retained separately. Virtual-thread allocation counters are unavailable.

| Workload | Current / Go | Current / JVM baseline |
| --- | ---: | ---: |
| arithmetic | 0.97930 | 1.00126 |
| array | 1.59495 | 1.01044 |
| text | 0.33656 | 0.99558 |
| bool_array | 0.79744 | 0.98281 |
| text_array | 1.17306 | 1.01850 |
| wide_array | 1.57035 | 0.99973 |
| float_arithmetic | 1.39437 | 1.00100 |
| wide_bool_array | 0.67246 | 0.99343 |
| wide_text_array | 1.33620 | 1.00552 |
| spawn_roundtrip | 0.22104 | 1.00624 |
| spawn_yield | 0.73921 | 1.00953 |
| spawn_handoff | 10.38718 | 1.01701 |
| interface_values | 0.71550 | 1.00231 |
| wide_integer | 0.15995 | 0.99987 |
| wide_integer_division | 0.87895 | 0.98300 |
| interface_composition | 0.03451 | 1.00574 |
| array_method_fold | 0.81570 | 1.00074 |
| ufcs_pattern | 1.44845 | 0.93810 |
| union_payload | 1.03300 | 0.99867 |
| function_overloads | 1.72642 | 1.01839 |
| partial_callables | 0.90246 | 0.98691 |
| pipe_calls | 1.00435 | 0.99821 |
| generator_linear | 70.71827 | 0.01492 stackful; 0.09291 direct |
| generator_callback | 564.68236 | 0.99629 stackful; 1.00241 direct |

13/24 meet 1.02. Eleven miss, including both generator forms. Fusion improves the linear case about 67x against stackful execution, but is still about 71x Go; callbacks remain about 565x Go. All old JVM A/B ratios remain within 1.02. The provisional first run used changed Go control dispatch and reported 14/24; the final old-row comparison uses frozen control sources, retaining union_payload as a miss. No full-v12, application-parity or universal 1.02 claim is established.
