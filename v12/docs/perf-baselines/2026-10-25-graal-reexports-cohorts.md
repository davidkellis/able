# Warmed module re-export checkpoint

Five alternating cohorts, fifty warmups and ten samples. All 30,750 warmup and 6,150 timed checksums match. All preceding thirty native controls stay frozen. module_reexports dynamically compiles imported nominal state, shared mutation and a generic helper through a diamond of source wildcard exports. The preceding compiler rejects the exact row with the same module roots. Go build diagnostics confirm every native call inlines and the carrier allocation does not escape. Seven-count JVM/native preflights and original required checks finish before primary timing. A later reference-only failed-binding panic fix is validated after timing; the JVM compiler rebuild remains byte-identical. The importing comparison/profile entry uses a separate source directory; the failed combined-directory comparison and initial wrong-root probe remain archived. No samples are filtered. Checked disables only positive constant remainder masking.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.992289 | 1.000199 |
| array | 1.595254 | 0.986515 |
| text | 0.303690 | 1.002306 |
| bool_array | 0.808644 | 0.987673 |
| text_array | 1.151523 | 0.993121 |
| wide_array | 1.572654 | 0.996171 |
| float_arithmetic | 1.396037 | 1.002163 |
| wide_bool_array | 0.668204 | 0.998842 |
| wide_text_array | 1.360005 | 1.023817 |
| spawn_roundtrip | 0.001370 | 0.992644 |
| spawn_yield | 0.025721 | 0.987940 |
| spawn_handoff | 1.168201 | 0.987337 |
| interface_values | 0.728554 | 1.004237 |
| wide_integer | 0.162453 | 0.998014 |
| wide_integer_division | 0.885472 | 1.001764 |
| interface_composition | 0.034254 | 0.988694 |
| array_method_fold | 0.822351 | 0.878788 |
| ufcs_pattern | 1.481306 | 1.002833 |
| union_payload | 1.049512 | 1.016769 |
| function_overloads | 1.738532 | 1.001928 |
| partial_callables | 0.889551 | 0.999445 |
| pipe_calls | 1.018576 | 1.001329 |
| generator_linear | 1.295234 | 1.016051 |
| generator_callback | 0.146025 | 0.976463 |
| union_interfaces | 1.541095 | 1.020168 |
| named_implementations | 1.885235 | 0.990714 |
| qualified_composites | 0.933430 | 1.007840 |
| operator_protocols | 1.199323 | 0.999204 |
| inherited_implementations | 1.817276 | 0.997237 |
| index_protocols | 1.345938 | 1.017228 |
| module_reexports | 1.036515 | unsupported |

15/31 meet 1.02; 16 miss. All raw regressions remain. No full-v12, representative application or universal speed claim is established.
