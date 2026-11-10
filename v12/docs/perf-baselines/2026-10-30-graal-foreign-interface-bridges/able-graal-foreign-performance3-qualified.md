# Able Graal foreign interface bridges: qualified performance window

The complete 71-workload window passes quiet admission and one-second monitoring with no unrelated build/test activity observed. All preceding 70 workloads and 164 inputs are retained; the new foreign-interface row adds five inputs.

Each process excludes 1,000 recorded warmups. Five alternating cohorts measure 100 calls per workload except the unchanged 5,000-call await row. Launch, source compilation and installation are recorded separately from warmed execution. Native Go uses matched standalone controls on the same CPU.

**Result: 58/71 means meet JVM/native Go <= 1.02; 13 miss.** All 710,000 warmup and 120,000 timed checksums match. Every raw sample, mean and unrounded threshold decision is independently verified. These measurements cover these workloads; full v12 and the universal speed target remain unmet.

| Workload | JVM/native Go | Result |
| --- | ---: | --- |
| arithmetic | 0.587305 | pass |
| array | 0.153151 | pass |
| text | 0.314868 | pass |
| bool_array | 1.115215 | performance_miss |
| text_array | 0.736858 | pass |
| wide_array | 0.441846 | pass |
| float_arithmetic | 1.079686 | performance_miss |
| wide_bool_array | 1.041493 | performance_miss |
| wide_text_array | 0.315098 | pass |
| spawn_roundtrip | 0.000231 | pass |
| spawn_yield | 0.027032 | pass |
| spawn_handoff | 1.279375 | performance_miss |
| interface_values | 0.051264 | pass |
| wide_integer | 0.022063 | pass |
| wide_integer_division | 0.903935 | pass |
| interface_composition | 0.004447 | pass |
| array_method_fold | 0.054884 | pass |
| ufcs_pattern | 0.153818 | pass |
| union_payload | 0.462538 | pass |
| function_overloads | 0.076855 | pass |
| partial_callables | 0.059512 | pass |
| pipe_calls | 0.080270 | pass |
| generator_linear | 0.078512 | pass |
| generator_callback | 0.012796 | pass |
| union_interfaces | 0.161521 | pass |
| named_implementations | 0.189163 | pass |
| qualified_composites | 0.119110 | pass |
| operator_protocols | 0.580895 | pass |
| inherited_implementations | 0.189285 | pass |
| index_protocols | 0.126784 | pass |
| module_reexports | 0.077063 | pass |
| generic_result_context | 0.077714 | pass |
| outcome_unions | 0.189646 | pass |
| method_result_context | 0.076952 | pass |
| primitive_string_source | 0.709771 | pass |
| generic_default_constraints | 0.163046 | pass |
| generic_static_factories | 0.139145 | pass |
| hash_kernel | 0.186383 | pass |
| map_literal | 0.001550 | pass |
| recursive_quicksort | 1.216483 | performance_miss |
| generic_closures | 0.600664 | pass |
| poly_closure_values | 0.163460 | pass |
| await_protocol | 1.033230 | performance_miss |
| float_literal_context | 0.177901 | pass |
| mixed-scalars | 3.166388 | performance_miss |
| source-backed | 3.403347 | performance_miss |
| closed-struct | 0.468763 | pass |
| open-struct | 0.465546 | pass |
| raw-kernel | 0.932851 | pass |
| constructors | 0.078839 | pass |
| environment | 0.508469 | pass |
| metadata | 0.971502 | pass |
| integer-results | 0.674708 | pass |
| typed-integers | 15.566637 | performance_miss |
| wide-integers | 16.208445 | performance_miss |
| absence | 19.722106 | performance_miss |
| canonical-ratio | 1.019242 | pass |
| named-values | 0.187332 | pass |
| method-values | 0.190524 | pass |
| native-index-results | 0.558930 | pass |
| dynamic_indexed_callables | 0.395126 | pass |
| dynamic_callable_fields | 0.249229 | pass |
| dynamic_safe_callable_fields | 0.181640 | pass |
| dynamic_safe_bound_members | 0.006530 | pass |
| dynamic_callable_collision | 0.046681 | pass |
| dynamic_apply_collision | 0.121434 | pass |
| dynamic_generic_collision | 0.051979 | pass |
| dynamic_open_fields | 0.611897 | pass |
| dynamic_nullable_open_fields | 1.511735 | performance_miss |
| dynamic_interface_adapters | 1.088535 | performance_miss |
| foreign_interface_views | 0.637616 | pass |

The new foreign-interface workload adapts a transported foreign object once per invocation, then performs one million typed mutable method calls. It does not qualify repeated adaptation, nominal projections or megamorphic dispatch. The earlier three-cohort before/after comparison and JFR recordings remain unranked diagnostics. Virtual-thread allocation counters are unavailable; no zero-allocation claim is made.

An earlier 25-row partial window used compiler5 and was stopped to correct unbounded retention of consumer loaders. It is unqualified and is not combined with this final compiler6 window.

Compatibility is 400/435, preserving all preceding 434 sources, oracles and statuses. Four independent foreign-ABI desired-output probes still fail on the JVM; both Go modes pass those probes. The normative 227-heading review remains incomplete.

Details: [handoff](../../design/graalvm-foreign-interface-bridges.md) and [source/evidence manifest](2026-10-30-graal-foreign-interface-bridges-source-manifest.json).
