# Warmed explicit map types and primitive dictionaries checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 40,750 warmup and 8,150 timed checksums match. Array-factory controls exactly reproduce final2 and isolate static-final dictionary exposure on hash/map rows and the explicit spelling variant. All 39 preceding native controls and Able/module inputs remain frozen. The map row uses ordinary builtin Go maps in its timed loop. A separate explicit-map spelling comparison uses the same native algorithm and adds no duplicate application row. Escaped integer-handle retention remains part of execution costs. All samples and misses are retained.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.990866 | 0.990079 |
| array | 1.592708 | 0.978230 |
| text | 0.303218 | 1.002652 |
| bool_array | 0.808146 | 0.996344 |
| text_array | 1.152893 | 0.988746 |
| wide_array | 1.664849 | 1.067380 |
| float_arithmetic | 1.456218 | 1.030408 |
| wide_bool_array | 0.676889 | 0.995185 |
| wide_text_array | 1.323509 | 0.995377 |
| spawn_roundtrip | 0.001016 | 0.992107 |
| spawn_yield | 0.025187 | 0.977519 |
| spawn_handoff | 1.184652 | 0.996036 |
| interface_values | 0.860697 | 1.104144 |
| wide_integer | 0.162116 | 0.971403 |
| wide_integer_division | 0.899092 | 1.011121 |
| interface_composition | 0.035694 | 1.036952 |
| array_method_fold | 0.852940 | 1.001410 |
| ufcs_pattern | 1.488975 | 1.000302 |
| union_payload | 1.002982 | 0.985023 |
| function_overloads | 1.728297 | 1.001631 |
| partial_callables | 0.874950 | 0.985298 |
| pipe_calls | 1.014919 | 1.001730 |
| generator_linear | 1.326688 | 0.996880 |
| generator_callback | 0.157980 | 1.020513 |
| union_interfaces | 1.494105 | 0.996757 |
| named_implementations | 1.875135 | 0.993874 |
| qualified_composites | 0.935126 | 0.998003 |
| operator_protocols | 1.206363 | 0.994744 |
| inherited_implementations | 1.816844 | 0.993167 |
| index_protocols | 1.317612 | 0.989463 |
| module_reexports | 1.053224 | 1.014597 |
| generic_result_context | 1.583636 | 1.005659 |
| outcome_unions | 1.603703 | 0.985031 |
| method_result_context | 1.592248 | 1.001358 |
| primitive_string_source | 3.592882 | 0.994682 |
| generic_default_constraints | 1.613877 | 1.035069 |
| generic_static_factories | 1.520729 | 0.999047 |
| hash_kernel | 0.236338 | 0.906510 |
| map_literal | 0.623753 | 0.577684 |

Explicit spelling (same native algorithm, separate comparison): 0.624066x Go.

18/39 meet 1.02; 21 miss. Full v12, representative application parity and universal native speed remain unestablished.
