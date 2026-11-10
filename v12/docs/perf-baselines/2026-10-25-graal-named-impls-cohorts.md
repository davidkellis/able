# Warmed named implementation checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 25,750 scored warmup and 5,150 timed checksums match. The preceding 25 rows keep frozen native sources; named_implementations adds inlinable concrete Go functions. The previous compiler is unsupported on that new row. Checked disables only positive constant remainder masking.

The initial 22-row batch overlapped a short Go fixture check. Its full 22,000 warmup and 4,400 timed checksums/results remain diagnostic evidence in cohorts.json. Scoring uses the explicitly named isolated-cohorts.json batch after all validation/profiles finish; no samples are filtered.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.985858 | 0.996953 |
| array | 1.624233 | 0.991760 |
| text | 0.296619 | 0.900302 |
| bool_array | 0.786200 | 1.006082 |
| text_array | 1.107074 | 0.903411 |
| wide_array | 1.592437 | 1.003446 |
| float_arithmetic | 1.587989 | 1.068138 |
| wide_bool_array | 0.670687 | 0.986887 |
| wide_text_array | 1.318754 | 1.005001 |
| spawn_roundtrip | 0.001196 | 1.088450 |
| spawn_yield | 0.026197 | 1.019147 |
| spawn_handoff | 1.175912 | 1.000469 |
| interface_values | 0.703759 | 1.000688 |
| wide_integer | 0.157861 | 0.984028 |
| wide_integer_division | 0.842087 | 0.897727 |
| interface_composition | 0.034279 | 0.904489 |
| array_method_fold | 0.768901 | 1.034577 |
| ufcs_pattern | 1.502176 | 1.013839 |
| union_payload | 1.051466 | 1.002160 |
| function_overloads | 1.733830 | 1.008440 |
| partial_callables | 0.893052 | 0.992726 |
| pipe_calls | 1.017613 | 0.995391 |
| generator_linear | 1.207861 | 1.030875 |
| generator_callback | 0.149961 | 0.899369 |
| union_interfaces | 1.505763 | 1.000880 |
| named_implementations | 1.885634 | unsupported |

14/26 meet 1.02; 12 miss. All raw regressions and the diagnostic first batch remain. No full-v12, representative application or universal speed claim is established.
