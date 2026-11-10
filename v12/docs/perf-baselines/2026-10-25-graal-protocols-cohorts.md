# Warmed operator protocol checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 27,750 warmup and 5,550 timed checksums match. All preceding 27 native controls stay frozen. operator_protocols adds a direct, concrete Go call sequence preserving replacement and alias mutation; every native operator call in the driver is confirmed inlined. The preceding JVM is unsupported on the new row. Checked disables only positive constant remainder masking. All validation completes before the benchmark gate opens; no samples are filtered.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.989815 | 0.997163 |
| array | 1.604167 | 1.001639 |
| text | 0.308980 | 1.008871 |
| bool_array | 0.807446 | 0.990921 |
| text_array | 1.144900 | 1.007215 |
| wide_array | 1.576104 | 0.998821 |
| float_arithmetic | 1.398753 | 1.003314 |
| wide_bool_array | 0.678667 | 0.995644 |
| wide_text_array | 1.326839 | 1.002660 |
| spawn_roundtrip | 0.001030 | 0.987801 |
| spawn_yield | 0.026131 | 0.997160 |
| spawn_handoff | 1.189654 | 1.000096 |
| interface_values | 0.710050 | 0.997667 |
| wide_integer | 0.162928 | 1.005117 |
| wide_integer_division | 0.878600 | 0.985064 |
| interface_composition | 0.035418 | 1.012707 |
| array_method_fold | 0.832940 | 1.002336 |
| ufcs_pattern | 1.487664 | 0.978588 |
| union_payload | 1.053083 | 1.011651 |
| function_overloads | 1.721853 | 0.982782 |
| partial_callables | 0.893644 | 1.004400 |
| pipe_calls | 1.014405 | 1.002365 |
| generator_linear | 1.274473 | 0.985131 |
| generator_callback | 0.153013 | 0.979204 |
| union_interfaces | 1.467151 | 1.001507 |
| named_implementations | 1.890760 | 1.004663 |
| qualified_composites | 0.924392 | 1.001743 |
| operator_protocols | 1.213319 | unsupported |

15/28 meet 1.02; 13 miss. All raw regressions remain. No full-v12, representative application or universal speed claim is established.
