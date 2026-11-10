# Warmed method context and inherent/interface tie checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 33,750 warmup and 6,750 timed checksums match. All preceding 33 native controls remain frozen. method_result_context dynamically compiles an ordinary generic inherent method, contextual callback and nominal alias mutation. The preceding JVM rejects the new row; unsupported does not pass. All native helpers/callbacks inline and the carrier does not escape. Required checks precede timing; no samples are filtered. Checked disables only positive constant remainder masking. Scope metadata explicitly describes this matrix.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.990542 | 0.997388 |
| array | 1.605746 | 0.987988 |
| text | 0.303615 | 1.000103 |
| bool_array | 0.798645 | 0.995179 |
| text_array | 1.168699 | 1.004026 |
| wide_array | 1.551826 | 0.988512 |
| float_arithmetic | 1.388819 | 1.004162 |
| wide_bool_array | 0.680825 | 0.992891 |
| wide_text_array | 1.339192 | 0.994603 |
| spawn_roundtrip | 0.001017 | 0.998197 |
| spawn_yield | 0.025573 | 1.004237 |
| spawn_handoff | 1.185126 | 0.989342 |
| interface_values | 0.719399 | 1.004535 |
| wide_integer | 0.164692 | 1.005911 |
| wide_integer_division | 0.844555 | 0.992050 |
| interface_composition | 0.034701 | 1.000436 |
| array_method_fold | 0.838298 | 0.998300 |
| ufcs_pattern | 1.492678 | 1.002242 |
| union_payload | 1.043516 | 1.003435 |
| function_overloads | 1.722973 | 1.000058 |
| partial_callables | 0.889693 | 1.002043 |
| pipe_calls | 1.012219 | 1.000991 |
| generator_linear | 1.360024 | 0.999264 |
| generator_callback | 0.152061 | 1.002330 |
| union_interfaces | 1.523401 | 1.003745 |
| named_implementations | 1.870024 | 1.001083 |
| qualified_composites | 0.921887 | 0.995098 |
| operator_protocols | 1.201937 | 0.997335 |
| inherited_implementations | 1.834951 | 1.002046 |
| index_protocols | 1.345324 | 1.018529 |
| module_reexports | 1.025411 | 0.998488 |
| generic_result_context | 1.578255 | 0.987259 |
| outcome_unions | 1.578764 | 0.993959 |
| method_result_context | 1.539177 | unsupported |

15/34 meet 1.02; 19 miss. Every raw A/B regression remains. Full v12, representative application parity and universal native speed remain unestablished.
