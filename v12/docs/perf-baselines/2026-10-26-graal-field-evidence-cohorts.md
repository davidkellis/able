# Warmed generic field evidence checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 40,000 warmup and 8,000 timed checksums match. All 39 preceding native controls and Able/module inputs remain frozen. Static and dynamically installed benchmark class images are identical to the preceding nominal-bounds checkpoint. This phase preserves generic evidence and ABI layout; timing variation on identical benchmark class images does not establish a runtime optimization. The explicit-map spelling comparison uses the same native algorithm and adds no application row. All samples and misses are retained.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.984451 | 0.989860 |
| array | 1.560829 | 0.999603 |
| text | 0.304232 | 0.996888 |
| bool_array | 0.807415 | 0.978781 |
| text_array | 1.159992 | 0.994298 |
| wide_array | 1.563798 | 0.996931 |
| float_arithmetic | 1.550435 | 1.114025 |
| wide_bool_array | 0.588677 | 0.985986 |
| wide_text_array | 1.331839 | 0.998637 |
| spawn_roundtrip | 0.001003 | 0.988013 |
| spawn_yield | 0.025690 | 1.005123 |
| spawn_handoff | 1.175921 | 1.009931 |
| interface_values | 0.706692 | 1.009691 |
| wide_integer | 0.161624 | 0.994910 |
| wide_integer_division | 0.895697 | 1.002544 |
| interface_composition | 0.034914 | 1.011339 |
| array_method_fold | 0.837226 | 1.011921 |
| ufcs_pattern | 1.478696 | 0.998743 |
| union_payload | 1.058494 | 1.005468 |
| function_overloads | 1.744844 | 1.007835 |
| partial_callables | 0.890588 | 0.994803 |
| pipe_calls | 1.010046 | 0.991220 |
| generator_linear | 1.300425 | 0.953468 |
| generator_callback | 0.145974 | 1.002082 |
| union_interfaces | 1.480203 | 0.995389 |
| named_implementations | 1.878606 | 0.999482 |
| qualified_composites | 0.935071 | 0.986874 |
| operator_protocols | 1.245616 | 1.050283 |
| inherited_implementations | 1.841222 | 0.999136 |
| index_protocols | 1.314462 | 0.986779 |
| module_reexports | 1.069507 | 1.010832 |
| generic_result_context | 1.723194 | 1.103738 |
| outcome_unions | 1.565974 | 0.983567 |
| method_result_context | 1.515198 | 0.991833 |
| primitive_string_source | 3.635243 | 0.987923 |
| generic_default_constraints | 1.579230 | 1.009240 |
| generic_static_factories | 1.535221 | 1.015086 |
| hash_kernel | 0.235473 | 1.002237 |
| map_literal | 0.590820 | 0.990556 |

Explicit spelling (same native algorithm, separate comparison): 0.608636x Go.

17/39 meet 1.02; 22 miss. Full v12, representative application parity and universal native speed remain unestablished.
