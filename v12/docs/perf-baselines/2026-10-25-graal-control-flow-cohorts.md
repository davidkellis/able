# Warmed control-flow and static callback checkpoint

Five alternating cohorts, fifty warmups and ten timed samples per process. All 18,500 warmup and 3,700 timed checksums match. The 22 preceding rows retain frozen native Go controls. Two generator rows retain unchanged native Go iter.Seq controls and add an exact current compiler overlay disabling only static callback expansion. The baseline compiler is the frozen generator checkpoint on all rows. Launch, source compilation, first definition and warmup are excluded from steady measurements and recorded separately. The earlier ten-warmup run included a JIT compilation in the first timed generator sample in every cohort; it is retained as insufficient-warmup evidence, not a steady scorecard. Fifty-warmup JIT traces show no Program compilation during the measured generator samples.

| Workload | Current / Go | Current / JVM baseline |
| --- | ---: | ---: |
| arithmetic | 1.006595 | 1.018622 |
| array | 1.576192 | 0.968748 |
| text | 0.279476 | 1.013342 |
| bool_array | 0.807831 | 1.001517 |
| text_array | 1.154810 | 0.985526 |
| wide_array | 1.568774 | 0.994775 |
| float_arithmetic | 1.408256 | 0.998530 |
| wide_bool_array | 0.674330 | 0.992813 |
| wide_text_array | 1.317502 | 0.981643 |
| spawn_roundtrip | 0.001010 | 0.995438 |
| spawn_yield | 0.025619 | 0.981665 |
| spawn_handoff | 1.173213 | 0.992585 |
| interface_values | 0.726484 | 1.002621 |
| wide_integer | 0.162456 | 1.002900 |
| wide_integer_division | 0.893086 | 1.006638 |
| interface_composition | 0.034397 | 0.996098 |
| array_method_fold | 0.833364 | 0.977061 |
| ufcs_pattern | 1.467234 | 0.991617 |
| union_payload | 1.006443 | 1.005958 |
| function_overloads | 1.732402 | 0.978616 |
| partial_callables | 0.907111 | 1.010553 |
| pipe_calls | 1.016438 | 0.983376 |
| generator_linear | 1.357851 | 1.030062 |
| generator_callback | 0.151295 | 0.000527 |

15/24 meet 1.02. 9 miss. Callback expansion improves this callback kernel 1899.24x against the preceding JVM and 1889.04x against the exact disabled control, but remains 0.151x native Go. Linear generators remain 1.358x Go.

Current/baseline rows above 1.02 (retained, including timing variation): {"generator_linear": 1.0300618275643836}. No full-v12, application-parity or universal 1.02 claim is established. Allocation counters for the primary virtual-thread runs remain unavailable. Diagnostic JIT profiles are separate from primary timing.
