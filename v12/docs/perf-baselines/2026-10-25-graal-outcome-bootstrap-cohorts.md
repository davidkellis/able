# Warmed outcome/explicit-union conversion checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 32,750 warmup and 6,550 timed checksums match. All preceding 32 native controls remain frozen. outcome_unions dynamically compiles ordinary generic shorthand/explicit-union conversion and consumes both nil and present values. The preceding JVM rejects this new row; it remains unsupported, never a pass. All native conversion helpers inline into its direct loop. Required checks precede timing; no samples are filtered. Checked disables only positive constant remainder masking. Inherited incorrect scope prose remains archived with a separate correction; commands and row implementation sets determine the measured matrix.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.987775 | 0.999250 |
| array | 1.600254 | 0.993518 |
| text | 0.297978 | 0.993215 |
| bool_array | 0.807098 | 0.995140 |
| text_array | 1.156936 | 1.001061 |
| wide_array | 1.551512 | 0.998450 |
| float_arithmetic | 1.397442 | 1.000504 |
| wide_bool_array | 0.679935 | 0.996797 |
| wide_text_array | 1.320456 | 1.003531 |
| spawn_roundtrip | 0.001055 | 1.011577 |
| spawn_yield | 0.025998 | 1.021895 |
| spawn_handoff | 1.181458 | 1.000730 |
| interface_values | 0.717749 | 1.003277 |
| wide_integer | 0.161169 | 1.000716 |
| wide_integer_division | 0.892344 | 1.019855 |
| interface_composition | 0.035146 | 1.007528 |
| array_method_fold | 0.843463 | 0.983525 |
| ufcs_pattern | 1.494288 | 1.002761 |
| union_payload | 1.049563 | 0.994032 |
| function_overloads | 1.730853 | 1.003203 |
| partial_callables | 0.890637 | 1.013340 |
| pipe_calls | 1.017126 | 0.994039 |
| generator_linear | 1.364675 | 1.134525 |
| generator_callback | 0.154319 | 1.000661 |
| union_interfaces | 1.512159 | 1.000854 |
| named_implementations | 1.890354 | 0.999390 |
| qualified_composites | 0.933829 | 1.007354 |
| operator_protocols | 1.206073 | 0.999092 |
| inherited_implementations | 1.667108 | 0.978170 |
| index_protocols | 1.556778 | 1.180283 |
| module_reexports | 1.032401 | 0.998330 |
| generic_result_context | 1.564900 | 1.001106 |
| outcome_unions | 1.603881 | unsupported |

15/33 meet 1.02; 18 miss. All raw regressions remain. Full v12, representative application parity and universal native speed remain unestablished.
