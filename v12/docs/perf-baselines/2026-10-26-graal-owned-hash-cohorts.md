# Warmed owned hash storage checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 39,500 warmup and 7,900 timed checksums match. All 39 preceding native controls and Able/module inputs remain frozen. The map row uses ordinary builtin Go maps in its timed loop. Hash and map rows also retain a registered-storage control. Escaped integer-handle retention remains part of execution costs. All samples and misses are retained.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.982502 | 1.002933 |
| array | 1.642005 | 1.021140 |
| text | 0.301772 | 0.992370 |
| bool_array | 0.806143 | 1.001175 |
| text_array | 1.156806 | 0.986241 |
| wide_array | 1.559890 | 0.992623 |
| float_arithmetic | 1.432763 | 1.014078 |
| wide_bool_array | 0.680324 | 0.999099 |
| wide_text_array | 1.328758 | 0.999569 |
| spawn_roundtrip | 0.001180 | 1.118224 |
| spawn_yield | 0.024916 | 0.993081 |
| spawn_handoff | 1.179395 | 1.002435 |
| interface_values | 0.729618 | 0.990062 |
| wide_integer | 0.160829 | 0.999230 |
| wide_integer_division | 0.885175 | 0.996542 |
| interface_composition | 0.035114 | 1.008982 |
| array_method_fold | 0.841927 | 0.998064 |
| ufcs_pattern | 1.487321 | 0.998272 |
| union_payload | 1.028242 | 1.001139 |
| function_overloads | 1.711263 | 0.999407 |
| partial_callables | 0.899923 | 0.851067 |
| pipe_calls | 1.016652 | 1.000910 |
| generator_linear | 1.297096 | 1.005573 |
| generator_callback | 0.151970 | 0.997911 |
| union_interfaces | 1.525487 | 1.005675 |
| named_implementations | 1.891924 | 0.995480 |
| qualified_composites | 0.932298 | 0.998350 |
| operator_protocols | 1.188759 | 1.000712 |
| inherited_implementations | 1.841454 | 1.009394 |
| index_protocols | 1.284153 | 0.999090 |
| module_reexports | 1.036514 | 1.009312 |
| generic_result_context | 1.582792 | 1.006734 |
| outcome_unions | 1.607068 | 1.000012 |
| method_result_context | 1.568661 | 0.994119 |
| primitive_string_source | 4.207164 | 1.169887 |
| generic_default_constraints | 1.592691 | 1.005135 |
| generic_static_factories | 1.515910 | 0.997860 |
| hash_kernel | 0.257114 | 0.947470 |
| map_literal | 1.000824 | 0.712259 |

17/39 meet 1.02; 22 miss. Full v12, representative application parity and universal native speed remain unestablished.
