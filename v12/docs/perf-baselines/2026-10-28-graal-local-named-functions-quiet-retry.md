# Local named functions: second quiet-window attempt

Compatibility remains 371/411 with the current frozen canonical library and
358/411 with the older library; all 410 preceding inputs and passes are
preserved. No new full timing window is accepted. The second bounded attempt:
Measurement failed or overlapped unrelated activity; retain without promotion.
The last accepted preceding score remains 50/57; current 59-workload performance
is unverified. Full v12 and universal warmed execution within 1.02 times native
Go remain unmet.

This is a timing-only supplement to [the implementation checkpoint](2026-10-28-graal-local-named-functions.md).
No production, parser, fixture, stdlib, benchmark or control source changes.
Parent source manifest SHA-256: c1057c4fc0ce541674c8a09732512a3453835e4a128da3e80b142f3931532f7e.
Compiler SHA-256: 503618652317935bdd2b9192739d4325f26bc8cb8f4237f58e51dd30d06d19e8.
Reference SHA-256: c71b4f5802821b11bef2992a731f4704815c6264733024373b51b347a313cead.

The first bounded admission was unavailable. Unrelated host tests then finished;
this second attempt repeats the same 60-second continuous idle requirement and
120-second maximum admission wait. A one-second observer monitors the whole window.
Every raw warmup and sample record is retained separately; measured execution
excludes the recorded initial warmup/compilation costs.

No new full timing window is accepted. The second bounded attempt: Measurement
failed or overlapped unrelated activity; retain without promotion. The last
accepted preceding score remains 50/57; current 59-workload performance is
unverified.

| Workload group | Workload | Able / native Go mean | Observed status |
| --- | --- | ---: | --- |
| frontier | arithmetic | 0.628519919 | pass |
| frontier | array | 0.187453714 | pass |
| frontier | text | 0.333247429 | pass |
| frontier | bool_array | 0.727054816 | pass |
| frontier | text_array | 0.757754771 | pass |
| frontier | wide_array | 0.475976132 | pass |
| frontier | float_arithmetic | 1.160188222 | performance_miss |
| frontier | wide_bool_array | 0.563232246 | pass |
| frontier | wide_text_array | 0.346908917 | pass |
| frontier | spawn_roundtrip | 0.003220664 | pass |
| frontier | spawn_yield | 0.041306542 | pass |
| frontier | spawn_handoff | 1.317372470 | performance_miss |
| frontier | interface_values | 0.059313480 | pass |
| frontier | wide_integer | 0.023330892 | pass |
| frontier | wide_integer_division | 0.939002958 | pass |
| frontier | interface_composition | 0.004785047 | pass |
| frontier | array_method_fold | 0.064158548 | pass |
| frontier | ufcs_pattern | 0.172737936 | pass |
| frontier | union_payload | 0.556024529 | pass |
| frontier | function_overloads | 0.090364135 | pass |
| frontier | partial_callables | 0.070689104 | pass |
| frontier | pipe_calls | 0.088979424 | pass |
| frontier | generator_linear | 0.434235543 | pass |
| frontier | generator_callback | 0.122331979 | pass |
| frontier | union_interfaces | 0.247712095 | pass |
| frontier | named_implementations | 0.203049757 | pass |
| frontier | qualified_composites | 0.124295687 | pass |
| frontier | operator_protocols | 0.632841573 | pass |
| frontier | inherited_implementations | 0.204301350 | pass |
| frontier | index_protocols | 0.137362986 | pass |
| frontier | module_reexports | 0.103060627 | pass |
| frontier | generic_result_context | 0.121440927 | pass |
| frontier | outcome_unions | 0.211863688 | pass |
| frontier | method_result_context | 0.115909383 | pass |
| frontier | primitive_string_source | 0.805840809 | pass |
| frontier | generic_default_constraints | 0.238232602 | pass |
| frontier | generic_static_factories | 0.166688734 | pass |
| frontier | hash_kernel | 0.297207173 | pass |
| frontier | map_literal | 0.188861069 | pass |
| frontier | recursive_quicksort | 1.270599620 | performance_miss |
| frontier | generic_closures | 0.647835983 | pass |
| frontier | poly_closure_values | 0.189881256 | pass |
| frontier | await_protocol | 1.040678142 | performance_miss |
| frontier | float_literal_context | 0.333317332 | pass |
| mixed-scalars | dynamic_scalar_context | 1.375170823 | performance_miss |
| source-backed | dynamic_scalar_context | 1.301075480 | performance_miss |
| closed-struct | union_struct_patterns | 0.508101791 | pass |
| open-struct | open_struct_fields | 0.560385841 | pass |
| raw-kernel | raw_kernel_channels | 1.020515982 | performance_miss |
| constructors | constructor_interfaces | 0.118944979 | pass |
| environment | os_environment | 0.930128722 | pass |
| metadata | filesystem_metadata | 0.987019850 | pass |
| integer-results | dynamic_integer_results | 0.458721014 | pass |
| typed-integers | dynamic_typed_integers | 0.130347571 | pass |
| wide-integers | dynamic_wide_integers | 0.141740655 | pass |
| absence | dynamic_absence | 0.144765760 | pass |
| canonical-ratio | canonical_ratio | 1.375229087 | performance_miss |
| named-values | named_generic_values | 2.000785361 | performance_miss |
| method-values | unbound_method_values | 1.743927367 | performance_miss |

These observed statuses establish acceptance only when the full observer and
input/checksum audits pass. Partial or contaminated results are not a passing
window. The original 50/57 score belongs to its earlier frozen compiler.

Full JVM suite, final targeted checks, both full strict Go suites, checker/vet,
shared checked CLI cases and all 1,093 Unicode cases are inherited from the exact
same implementation checkpoint. The root wrapper ledger failure and remaining
local UFCS/inferred recursion probes remain open. No test rerun is implied by
this supplement; all production and fixture hashes are checked against the parent.

The adjacent manifest preserves the implementation parent, frozen reconstruction,
all sources/dependencies, timing controller, raw reports, retained controls,
native resources and independent final audit. Source manifests chain through
immutable snapshots; the implementation checkpoint's earlier admission record
is preserved without modification.
