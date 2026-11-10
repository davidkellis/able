# Able Graal interface adapters: qualified performance window

The complete 70-workload window passes quiet admission and one-second monitoring with no unrelated build/test activity observed. All preceding 69 workloads and 161 inputs are retained; the new adapter adds three inputs.

Each process excludes 1,000 recorded warmups. Five alternating cohorts measure 100 calls per workload except the unchanged 5,000-call await row. Launch, source compilation and installation are recorded separately from warmed execution. Native Go uses the matched standalone controls.

**Result: 63/70 means meet JVM/native Go <= 1.02; seven miss.** All 700,000 warmup and 119,000 timed checksums match. Every raw sample, reported mean and unrounded threshold decision is independently verified. This is performance evidence for these inputs, not full v12 conformance.

| Workload | JVM/native Go | Result |
| --- | ---: | --- |
| arithmetic | 0.587346 | pass |
| array | 0.180077 | pass |
| text | 0.314555 | pass |
| bool_array | 0.684649 | pass |
| text_array | 0.706412 | pass |
| wide_array | 0.440320 | pass |
| float_arithmetic | 1.078738 | performance_miss |
| wide_bool_array | 1.035105 | performance_miss |
| wide_text_array | 0.310389 | pass |
| spawn_roundtrip | 0.000144 | pass |
| spawn_yield | 0.026932 | pass |
| spawn_handoff | 1.235027 | performance_miss |
| interface_values | 0.051776 | pass |
| wide_integer | 0.022018 | pass |
| wide_integer_division | 0.899303 | pass |
| interface_composition | 0.004406 | pass |
| array_method_fold | 0.054952 | pass |
| ufcs_pattern | 0.151374 | pass |
| union_payload | 0.468254 | pass |
| function_overloads | 0.076913 | pass |
| partial_callables | 0.060223 | pass |
| pipe_calls | 0.079486 | pass |
| generator_linear | 0.066742 | pass |
| generator_callback | 0.011987 | pass |
| union_interfaces | 0.164926 | pass |
| named_implementations | 0.187828 | pass |
| qualified_composites | 0.118713 | pass |
| operator_protocols | 0.585085 | pass |
| inherited_implementations | 0.194687 | pass |
| index_protocols | 0.125141 | pass |
| module_reexports | 0.076978 | pass |
| generic_result_context | 0.077351 | pass |
| outcome_unions | 0.187721 | pass |
| method_result_context | 0.078495 | pass |
| primitive_string_source | 0.680790 | pass |
| generic_default_constraints | 0.160342 | pass |
| generic_static_factories | 0.138810 | pass |
| hash_kernel | 0.190667 | pass |
| map_literal | 0.092478 | pass |
| recursive_quicksort | 1.209610 | performance_miss |
| generic_closures | 0.571211 | pass |
| poly_closure_values | 0.168400 | pass |
| await_protocol | 0.992837 | pass |
| float_literal_context | 0.177924 | pass |
| mixed-scalars | 0.903833 | pass |
| source-backed | 0.903854 | pass |
| closed-struct | 0.469631 | pass |
| open-struct | 0.152943 | pass |
| raw-kernel | 0.926366 | pass |
| constructors | 0.078562 | pass |
| environment | 0.544065 | pass |
| metadata | 0.966681 | pass |
| integer-results | 0.457143 | pass |
| typed-integers | 0.112649 | pass |
| wide-integers | 0.127198 | pass |
| absence | 0.130613 | pass |
| canonical-ratio | 1.021108 | performance_miss |
| named-values | 0.863655 | pass |
| method-values | 0.861853 | pass |
| native-index-results | 0.565955 | pass |
| dynamic_indexed_callables | 0.231429 | pass |
| dynamic_callable_fields | 0.190068 | pass |
| dynamic_safe_callable_fields | 0.187724 | pass |
| dynamic_safe_bound_members | 0.006476 | pass |
| dynamic_callable_collision | 0.046693 | pass |
| dynamic_apply_collision | 0.121332 | pass |
| dynamic_generic_collision | 0.051944 | pass |
| dynamic_open_fields | 0.573752 | pass |
| dynamic_nullable_open_fields | 1.497201 | performance_miss |
| dynamic_interface_adapters | 1.070251 | performance_miss |

Canonical ratio remains a miss at its unrounded 1.021108 ratio. The new adapter measures 1.070251x Go and nullable field reads 1.497201x; direct field reads pass at 0.573752x. The earlier unranked paired compiler comparison is retained separately. Virtual-thread allocation counters are unavailable, so no zero-allocation claim follows from them.

Compatibility is 399/434 with explicit replay provenance; the normative 227-heading review remains incomplete. Foreign/unrecognized nominal interface adaptation remains unsupported. Full v12 and universal warmed 1.02 are not achieved.

Details: [handoff](../../design/graalvm-interface-adapters.md) and [source/evidence manifest](2026-10-30-graal-interface-adapters-source-manifest.json).
