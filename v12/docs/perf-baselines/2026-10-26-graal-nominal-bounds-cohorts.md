# Warmed nominal declaration bounds checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 40,000 warmup and 8,000 timed checksums match. All 39 preceding native controls and Able/module inputs remain frozen. Static and dynamically installed benchmark class images are identical to the preceding typed-maps checkpoint. This phase changes validation; timing variation does not establish a runtime optimization. The explicit-map spelling comparison uses the same native algorithm and adds no application row. All samples and misses are retained.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.991966 | 1.002726 |
| array | 1.585095 | 0.992263 |
| text | 0.302202 | 0.980342 |
| bool_array | 0.805367 | 0.994494 |
| text_array | 1.167533 | 0.989545 |
| wide_array | 1.565900 | 0.977615 |
| float_arithmetic | 1.409376 | 0.996741 |
| wide_bool_array | 0.684977 | 1.004514 |
| wide_text_array | 1.324820 | 0.977543 |
| spawn_roundtrip | 0.001291 | 1.060981 |
| spawn_yield | 0.025478 | 1.017832 |
| spawn_handoff | 1.168012 | 0.999067 |
| interface_values | 0.682715 | 0.989956 |
| wide_integer | 0.153654 | 0.989600 |
| wide_integer_division | 0.882238 | 0.997317 |
| interface_composition | 0.034642 | 1.015326 |
| array_method_fold | 0.816321 | 0.995468 |
| ufcs_pattern | 1.503259 | 0.869327 |
| union_payload | 1.020490 | 1.001318 |
| function_overloads | 1.741419 | 1.009763 |
| partial_callables | 0.889751 | 0.998164 |
| pipe_calls | 1.012613 | 1.002561 |
| generator_linear | 1.347355 | 1.012660 |
| generator_callback | 0.151091 | 0.990228 |
| union_interfaces | 1.461474 | 0.995356 |
| named_implementations | 1.881512 | 0.991428 |
| qualified_composites | 0.928747 | 0.997627 |
| operator_protocols | 1.200238 | 0.991672 |
| inherited_implementations | 1.803328 | 0.999233 |
| index_protocols | 1.325009 | 1.003264 |
| module_reexports | 1.026101 | 0.993418 |
| generic_result_context | 1.581627 | 1.001433 |
| outcome_unions | 1.629286 | 1.011462 |
| method_result_context | 1.555566 | 0.994978 |
| primitive_string_source | 3.626613 | 0.990166 |
| generic_default_constraints | 1.582327 | 1.001862 |
| generic_static_factories | 1.468374 | 1.009706 |
| hash_kernel | 0.231591 | 1.000607 |
| map_literal | 0.602515 | 0.988839 |

Explicit spelling (same native algorithm, separate comparison): 0.612385x Go.

17/39 meet 1.02; 22 miss. Full v12, representative application parity and universal native speed remain unestablished.
