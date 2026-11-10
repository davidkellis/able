# Warmed primitive String boundary checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 34,750 warmup and 6,950 timed checksums match. All preceding 34 native controls remain frozen. primitive_string_source dynamically compiles the canonical constructor, byte mutation after construction, and a UTF-8 kernel round trip using the immutable canonical dependency snapshot. The preceding JVM rejects this row. Native helper and conversions inline without heap escapes. Required checks finish before primary timing; samples are never filtered. Checked disables only positive constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.986509 | 1.000388 |
| array | 1.580146 | 0.983353 |
| text | 0.300357 | 0.998688 |
| bool_array | 0.811100 | 1.002267 |
| text_array | 1.161283 | 1.008379 |
| wide_array | 1.562894 | 0.996694 |
| float_arithmetic | 1.404302 | 0.986301 |
| wide_bool_array | 0.683019 | 0.999120 |
| wide_text_array | 1.343260 | 1.007770 |
| spawn_roundtrip | 0.001039 | 0.938189 |
| spawn_yield | 0.027497 | 1.067299 |
| spawn_handoff | 1.169201 | 0.998107 |
| interface_values | 0.725109 | 1.001163 |
| wide_integer | 0.163824 | 0.994233 |
| wide_integer_division | 0.885237 | 0.998585 |
| interface_composition | 0.034724 | 1.002538 |
| array_method_fold | 0.843910 | 0.985176 |
| ufcs_pattern | 1.491594 | 0.985646 |
| union_payload | 1.037614 | 1.005199 |
| function_overloads | 1.731380 | 1.001587 |
| partial_callables | 0.902199 | 1.001660 |
| pipe_calls | 1.010977 | 1.002001 |
| generator_linear | 1.317041 | 0.991254 |
| generator_callback | 0.149657 | 0.968409 |
| union_interfaces | 1.494248 | 1.016185 |
| named_implementations | 1.919151 | 1.013310 |
| qualified_composites | 0.923511 | 0.992698 |
| operator_protocols | 1.222349 | 1.009784 |
| inherited_implementations | 1.766616 | 0.904324 |
| index_protocols | 1.315977 | 0.875951 |
| module_reexports | 1.034162 | 0.993254 |
| generic_result_context | 1.588066 | 1.009423 |
| outcome_unions | 1.585497 | 0.994146 |
| method_result_context | 1.621350 | 1.033023 |
| primitive_string_source | 3.580245 | unsupported |

15/35 meet 1.02; 20 miss. Every raw A/B regression remains. Full v12, representative application parity and universal native speed remain unestablished.
