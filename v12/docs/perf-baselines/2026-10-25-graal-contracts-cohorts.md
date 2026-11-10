# Warmed interface-context and remainder checkpoint

Five alternating cohorts, fifty warmups and ten timed samples per process. All 24,000 warmup and 4,800 timed checksums match. The 24 unchanged rows retain frozen strong Go controls. Baseline is the preceding control-flow compiler; checked disables only constant remainder masking. Source compilation, launch, first definition and warmup are separate. Current generator/future JIT traces have no Able compilation in measured samples.

| Workload | Current / Go | Current / previous JVM | Current / checked control |
| --- | ---: | ---: | ---: |
| arithmetic | 0.988706 | 1.005996 | 1.010829 |
| array | 1.589160 | 1.005199 | 0.991131 |
| text | 0.302913 | 0.997035 | 0.999814 |
| bool_array | 0.808369 | 1.005562 | 1.002523 |
| text_array | 1.159816 | 0.996555 | 0.993136 |
| wide_array | 1.570436 | 0.999156 | 0.994639 |
| float_arithmetic | 1.375527 | 0.992636 | 0.988438 |
| wide_bool_array | 0.679787 | 0.988158 | 1.009281 |
| wide_text_array | 1.346554 | 1.014734 | 1.003533 |
| spawn_roundtrip | 0.001015 | 0.883070 | 1.000089 |
| spawn_yield | 0.025703 | 1.029287 | 1.016525 |
| spawn_handoff | 1.167443 | 0.998066 | 0.997468 |
| interface_values | 0.707340 | 1.014269 | 1.010348 |
| wide_integer | 0.163774 | 1.015957 | 1.010137 |
| wide_integer_division | 0.884071 | 0.984673 | 0.999832 |
| interface_composition | 0.034096 | 0.961148 | 1.002275 |
| array_method_fold | 0.822932 | 0.972508 | 0.979910 |
| ufcs_pattern | 1.472069 | 1.009936 | 0.998230 |
| union_payload | 1.005442 | 1.031097 | 1.017207 |
| function_overloads | 1.719652 | 0.978958 | 1.002775 |
| partial_callables | 0.892601 | 1.002854 | 1.002854 |
| pipe_calls | 1.033411 | 1.017077 | 1.017453 |
| generator_linear | 1.261972 | 1.017234 | 1.022120 |
| generator_callback | 0.152952 | 1.005942 | 1.011134 |

14/24 meet 1.02; 10 miss. Current/previous JVM above 1.02: {"spawn_yield": 1.029287216825088, "union_payload": 1.0310970032474074}. No application parity, full-v12 or universal 1.02 claim is established.

The rejected counter experiment remains separate, with exact reconstructed source overlays and all regressions retained. It speeds up several kernels but regresses array and UFCS. It is absent from production. Constant remainder masking simplifies bytecode; these results do not establish a general steady-speed gain. Allocation counters for primary virtual-thread execution remain unavailable. The previous 15/24 and current 14/24 classifications include small timing variation near the threshold; all raw rows are retained.
