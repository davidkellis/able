# Warmed inherited implementation checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 28,750 warmup and 5,750 timed checksums match. All preceding 28 native controls stay frozen. inherited_implementations adds concrete forward child/parent declarations with required generic methods, Self copying, and shared mutation; every native call is confirmed inlined. The preceding compiler rejects the concrete row. The preliminary generic row compiled but failed at runtime on that compiler; its preflight and interrupted primary attempt remain separate. All required checks and both preflights finish before the restarted primary gate. No samples are filtered. Checked disables only positive constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.988824 | 1.003821 |
| array | 1.627667 | 1.008780 |
| text | 0.299453 | 0.996265 |
| bool_array | 0.805655 | 0.983092 |
| text_array | 1.156044 | 1.005344 |
| wide_array | 1.567659 | 0.998540 |
| float_arithmetic | 1.401091 | 1.000931 |
| wide_bool_array | 0.678365 | 1.002524 |
| wide_text_array | 1.324425 | 0.998024 |
| spawn_roundtrip | 0.001057 | 0.985457 |
| spawn_yield | 0.025769 | 0.982556 |
| spawn_handoff | 1.196438 | 1.002797 |
| interface_values | 0.721917 | 1.000135 |
| wide_integer | 0.164687 | 1.008172 |
| wide_integer_division | 0.879747 | 1.002203 |
| interface_composition | 0.035106 | 0.988697 |
| array_method_fold | 0.840501 | 0.998697 |
| ufcs_pattern | 1.485314 | 1.003138 |
| union_payload | 1.063363 | 1.018408 |
| function_overloads | 1.721722 | 0.984135 |
| partial_callables | 0.896400 | 0.903560 |
| pipe_calls | 0.977533 | 0.996342 |
| generator_linear | 1.312229 | 1.007830 |
| generator_callback | 0.149286 | 0.989767 |
| union_interfaces | 1.486751 | 1.003266 |
| named_implementations | 1.880333 | 0.999591 |
| qualified_composites | 0.919474 | 0.997436 |
| operator_protocols | 1.182652 | 0.998934 |
| inherited_implementations | 1.815144 | unsupported |

15/29 meet 1.02; 14 miss. All raw regressions remain. No full-v12, representative application or universal speed claim is established.
