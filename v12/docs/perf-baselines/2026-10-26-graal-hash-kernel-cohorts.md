# Warmed hash kernel checkpoint

Five alternating cohorts, fifty excluded warmups and ten samples. All 38,000 warmup and 7,600 timed checksums match. All preceding 37 native controls and String kernel inputs remain frozen. The new hash_kernel row exercises dynamically compiled kernel calls, aliased mutable handles, lookup, removal, traversal and sparse cloning. Its native control uses ordinary builtin Go maps in the timed loop. The preceding JVM cannot compile this row. Required checks finish before timing; all samples and every miss remain. Checked disables only positive constant remainder masking; hash-naive disables handle-field caching, unboxed numeric payloads and linear small-table lookup together. Hash storage is retained for the process lifetime; JVM virtual-thread allocation counters are unavailable.

| Workload | Current / Go | Current / preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.993061 | 0.994128 |
| array | 1.629819 | 1.001508 |
| text | 0.304654 | 1.011935 |
| bool_array | 0.737660 | 1.000954 |
| text_array | 1.144616 | 1.002823 |
| wide_array | 1.571788 | 0.998384 |
| float_arithmetic | 1.404102 | 0.995787 |
| wide_bool_array | 0.675978 | 0.991849 |
| wide_text_array | 1.322803 | 1.000281 |
| spawn_roundtrip | 0.001035 | 0.987796 |
| spawn_yield | 0.026907 | 1.035377 |
| spawn_handoff | 1.177009 | 0.987211 |
| interface_values | 0.721093 | 0.983714 |
| wide_integer | 0.164069 | 0.993366 |
| wide_integer_division | 0.887635 | 1.004242 |
| interface_composition | 0.035137 | 1.007028 |
| array_method_fold | 0.857080 | 0.995632 |
| ufcs_pattern | 1.472134 | 0.991065 |
| union_payload | 1.060870 | 0.992173 |
| function_overloads | 1.754911 | 1.008408 |
| partial_callables | 0.903874 | 0.998272 |
| pipe_calls | 1.010502 | 0.985909 |
| generator_linear | 1.326730 | 0.979170 |
| generator_callback | 0.154357 | 1.028372 |
| union_interfaces | 1.448868 | 0.999860 |
| named_implementations | 1.892429 | 1.012213 |
| qualified_composites | 0.921413 | 0.997215 |
| operator_protocols | 1.206017 | 1.003758 |
| inherited_implementations | 1.820558 | 1.003306 |
| index_protocols | 1.318032 | 0.998126 |
| module_reexports | 1.144853 | 0.905539 |
| generic_result_context | 1.571979 | 0.991171 |
| outcome_unions | 1.598910 | 0.997449 |
| method_result_context | 1.570452 | 0.993287 |
| primitive_string_source | 3.595826 | 0.994098 |
| generic_default_constraints | 1.580539 | 0.995806 |
| generic_static_factories | 1.527759 | 0.996176 |
| hash_kernel | 0.276022 | unsupported |

16/38 meet 1.02; 22 miss. Every raw A/B regression remains. Full v12, representative application parity and universal native speed remain unestablished.
