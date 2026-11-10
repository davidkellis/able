# Warmed constrained implementation and UTF-8 checkpoint

Five alternating cohorts, 50 excluded warmups and ten timed samples. All 50,000
warmup and 10,000 timed checksums match, including the separate explicit-map
spelling comparison. All 39 preceding native controls and Able/module inputs
remain frozen. Timings belong to the immutable measured candidate; the final
extra-proof and Self-capture corrections emits identical complete static/dynamic benchmark
class images on all 39 exact comparison inputs. Final checksum probes are
correctness tests, not another timing run. All raw samples, misses and A/B
regressions remain. Virtual-thread allocation counters are unavailable.

The original-codec control retains all measured implementation fixes and restores
only strict NIO decoding and charset-name encoding. The checked control disables
only positive constant remainder masking. The explicit spelling comparison uses
the same native algorithm and adds no application row.

| Workload | Current / Go | Current / preceding JVM | Current / original-codec control |
| --- | ---: | ---: | ---: |
| arithmetic | 0.992459 | 0.973949 | 1.021984 |
| array | 1.627110 | 1.037479 | 1.021019 |
| text | 0.292920 | 0.985116 | 0.991650 |
| bool_array | 0.801043 | 1.002490 | 0.998157 |
| text_array | 1.161871 | 1.017424 | 1.019936 |
| wide_array | 1.437569 | 1.006012 | 1.010075 |
| float_arithmetic | 1.407473 | 0.960384 | 0.973506 |
| wide_bool_array | 0.680703 | 1.000259 | 1.007385 |
| wide_text_array | 1.320763 | 0.963210 | 0.949031 |
| spawn_roundtrip | 0.001009 | 0.993789 | 1.000169 |
| spawn_yield | 0.024602 | 0.887165 | 0.937283 |
| spawn_handoff | 1.189209 | 0.989549 | 0.991436 |
| interface_values | 0.732874 | 1.023398 | 0.995259 |
| wide_integer | 0.159012 | 1.004774 | 0.996765 |
| wide_integer_division | 0.894315 | 0.990382 | 1.002999 |
| interface_composition | 0.034264 | 1.006113 | 1.008505 |
| array_method_fold | 0.801626 | 1.004110 | 1.000601 |
| ufcs_pattern | 1.664023 | 1.089413 | 1.106985 |
| union_payload | 1.028440 | 1.009813 | 0.977815 |
| function_overloads | 1.735387 | 0.998025 | 0.986920 |
| partial_callables | 0.904817 | 0.996284 | 0.997826 |
| pipe_calls | 0.982323 | 0.974255 | 0.963189 |
| generator_linear | 1.265556 | 1.064009 | 1.009415 |
| generator_callback | 0.170337 | 1.022453 | 1.051052 |
| union_interfaces | 1.510583 | 0.991001 | 0.991847 |
| named_implementations | 1.929187 | 0.979134 | 0.975389 |
| qualified_composites | 1.009414 | 1.092912 | 1.088484 |
| operator_protocols | 1.225600 | 0.992813 | 1.003136 |
| inherited_implementations | 1.803903 | 0.994512 | 0.993371 |
| index_protocols | 1.317710 | 1.005890 | 0.989201 |
| module_reexports | 1.036126 | 0.988773 | 1.002743 |
| generic_result_context | 1.580301 | 1.000388 | 1.009029 |
| outcome_unions | 1.629040 | 0.989319 | 0.993095 |
| method_result_context | 1.610978 | 1.013719 | 1.016662 |
| primitive_string_source | 2.266767 | 0.610660 | 0.614139 |
| generic_default_constraints | 1.561232 | 0.992353 | 0.995226 |
| generic_static_factories | 1.521285 | 0.982175 | 0.985205 |
| hash_kernel | 0.234788 | 0.999859 | 1.009177 |
| map_literal | 0.615846 | 0.998376 | 0.989423 |

Explicit map: 0.605321x Go.

17/39 meet 1.02; 22 miss. String improves 38.6% versus the original-codec
control to 2.266767x Go and still misses. Full v12, representative application
parity and universal native speed remain unestablished.
