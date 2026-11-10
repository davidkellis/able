# Warmed map literal and primitive Clone checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 38,750 warmup and 7,750 timed checksums match. All 38 preceding native controls and source dependencies remain frozen. The new map_literal row uses ordinary builtin Go maps in its timed loop; no wrapper or noinline handicap. The preceding JVM cannot compile it. Registry retention remains part of execution costs. All samples/misses are retained.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.990573 | 0.997411 |
| array | 1.749494 | 1.049837 |
| text | 0.298301 | 0.993036 |
| bool_array | 0.808214 | 1.001625 |
| text_array | 1.158564 | 1.008595 |
| wide_array | 1.572228 | 1.004046 |
| float_arithmetic | 1.402872 | 0.998692 |
| wide_bool_array | 0.680471 | 0.998710 |
| wide_text_array | 1.351592 | 1.022684 |
| spawn_roundtrip | 0.001326 | 1.092800 |
| spawn_yield | 0.025797 | 0.993322 |
| spawn_handoff | 1.185197 | 0.996222 |
| interface_values | 0.734555 | 1.007128 |
| wide_integer | 0.162370 | 0.982951 |
| wide_integer_division | 0.883010 | 0.999496 |
| interface_composition | 0.035106 | 0.986109 |
| array_method_fold | 0.846655 | 0.988588 |
| ufcs_pattern | 1.481277 | 0.992829 |
| union_payload | 1.039788 | 0.997017 |
| function_overloads | 1.715571 | 0.994057 |
| partial_callables | 0.896005 | 0.968009 |
| pipe_calls | 1.033718 | 1.010137 |
| generator_linear | 1.362638 | 1.027067 |
| generator_callback | 0.149003 | 0.966207 |
| union_interfaces | 1.464779 | 0.998186 |
| named_implementations | 1.830765 | 0.997930 |
| qualified_composites | 0.930578 | 0.992984 |
| operator_protocols | 1.197693 | 0.987418 |
| inherited_implementations | 1.806220 | 0.987100 |
| index_protocols | 1.343690 | 1.015260 |
| module_reexports | 1.024668 | 0.992818 |
| generic_result_context | 1.584492 | 1.006645 |
| outcome_unions | 1.600973 | 0.995804 |
| method_result_context | 1.551330 | 1.006950 |
| primitive_string_source | 3.593545 | 1.002289 |
| generic_default_constraints | 1.579409 | 1.000601 |
| generic_static_factories | 1.543634 | 1.014351 |
| hash_kernel | 0.267514 | 0.916856 |
| map_literal | 1.346284 | unsupported |

15/39 meet 1.02; 24 miss. Full v12, representative application parity and universal native speed remain unestablished.
