# Warmed nominal factory context checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 36,750 warmup and 7,350 timed checksums match. All preceding 36 native controls and the preceding String kernel inputs remain frozen. The new generic_static_factories row dynamically compiles generic static factories, chained receiver inference, contextual callbacks and aliased optional fields. Its native factories/helpers inline without heap escapes. The preceding JVM cannot compile the new row. Required checks finish before timing; all samples and every miss are retained. Checked disables only positive constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.993119 | 1.003453 |
| array | 1.637334 | 1.012364 |
| text | 0.299935 | 0.997695 |
| bool_array | 0.805841 | 1.003345 |
| text_array | 1.135809 | 0.993295 |
| wide_array | 1.574389 | 0.993493 |
| float_arithmetic | 1.405935 | 0.986561 |
| wide_bool_array | 0.685467 | 1.007239 |
| wide_text_array | 1.302509 | 0.999381 |
| spawn_roundtrip | 0.001032 | 0.969851 |
| spawn_yield | 0.026040 | 0.983078 |
| spawn_handoff | 1.171650 | 0.989870 |
| interface_values | 0.734567 | 1.003381 |
| wide_integer | 0.164142 | 0.989318 |
| wide_integer_division | 0.883967 | 0.957032 |
| interface_composition | 0.035181 | 0.997402 |
| array_method_fold | 0.820085 | 1.000607 |
| ufcs_pattern | 1.493621 | 1.006807 |
| union_payload | 1.033550 | 1.007304 |
| function_overloads | 1.711673 | 0.994910 |
| partial_callables | 0.922472 | 1.008866 |
| pipe_calls | 1.009266 | 1.001967 |
| generator_linear | 1.288581 | 0.988964 |
| generator_callback | 0.151719 | 1.008153 |
| union_interfaces | 1.457940 | 0.998231 |
| named_implementations | 1.884988 | 0.996364 |
| qualified_composites | 0.926016 | 0.989523 |
| operator_protocols | 1.194306 | 0.996686 |
| inherited_implementations | 1.828021 | 1.007079 |
| index_protocols | 1.283740 | 1.001575 |
| module_reexports | 1.027330 | 1.001302 |
| generic_result_context | 1.586876 | 1.004533 |
| outcome_unions | 1.602628 | 1.005660 |
| method_result_context | 1.574990 | 0.997033 |
| primitive_string_source | 3.610626 | 1.003965 |
| generic_default_constraints | 1.572206 | 0.996225 |
| generic_static_factories | 1.527380 | unsupported |

15/37 meet 1.02; 22 miss. Every raw A/B regression remains. Full v12, representative application parity and universal native speed remain unestablished.
