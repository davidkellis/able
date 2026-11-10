# Warmed index protocol checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 29,750 warmup and 5,950 timed checksums match. All preceding 29 native controls stay frozen. index_protocols dynamically defines captured Index reads and IndexMut statement writes, preserving shared mutation, returned setter failure and read-error fallback. The preceding compiler rejects this new row. Go build diagnostics confirm every native getter/setter call inlines and the nominal allocation does not escape. Seven-count JVM/native preflights and all required checks finish before primary timing. No samples are filtered. Checked disables only positive constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.983031 | 1.004623 |
| array | 1.597763 | 1.000250 |
| text | 0.303819 | 1.004676 |
| bool_array | 0.807329 | 1.001749 |
| text_array | 1.171742 | 1.012922 |
| wide_array | 1.565552 | 0.995860 |
| float_arithmetic | 1.408519 | 0.980748 |
| wide_bool_array | 0.661512 | 0.994656 |
| wide_text_array | 1.340305 | 1.022428 |
| spawn_roundtrip | 0.001024 | 0.956277 |
| spawn_yield | 0.026025 | 1.015904 |
| spawn_handoff | 1.194713 | 1.014694 |
| interface_values | 0.751362 | 1.031288 |
| wide_integer | 0.162656 | 1.006037 |
| wide_integer_division | 0.884249 | 1.003994 |
| interface_composition | 0.034375 | 0.995204 |
| array_method_fold | 0.862858 | 1.023229 |
| ufcs_pattern | 1.482668 | 1.001554 |
| union_payload | 1.042591 | 0.997966 |
| function_overloads | 1.694068 | 1.000256 |
| partial_callables | 0.893670 | 0.993849 |
| pipe_calls | 1.015744 | 0.995878 |
| generator_linear | 1.326787 | 1.000482 |
| generator_callback | 0.152083 | 0.966332 |
| union_interfaces | 1.465902 | 0.999733 |
| named_implementations | 1.898260 | 1.004077 |
| qualified_composites | 0.926106 | 0.991030 |
| operator_protocols | 1.209743 | 0.983028 |
| inherited_implementations | 1.837055 | 1.018314 |
| index_protocols | 1.322134 | unsupported |

15/30 meet 1.02; 15 miss. All raw regressions remain. No full-v12, representative application or universal speed claim is established.
