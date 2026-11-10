# Warmed pipe/callable kernels

Five alternating cohorts, ten warmups and ten timed samples per implementation. Twenty-one preceding kernels compare native Go, frozen partial-callable JVM/current. New pipe_calls uses Go/current because the predecessor cannot compile it. Native Go closures remain directly in the loop and inline. All 3,250 warmup and 3,250 timed checksums match. Compilation, launch, first definition and warmup are excluded; virtual-thread allocation counters are unavailable.

| Workload | Current / Go | Current / JVM baseline |
| --- | ---: | ---: |
| arithmetic | 0.98806 | 1.00052 |
| array | 1.58535 | 1.00778 |
| text | 0.31789 | 0.99194 |
| bool_array | 0.80570 | 1.00189 |
| text_array | 1.15447 | 0.97752 |
| wide_array | 1.57175 | 0.99294 |
| float_arithmetic | 1.38465 | 0.99850 |
| wide_bool_array | 0.67932 | 1.00220 |
| wide_text_array | 1.32262 | 1.00044 |
| spawn_roundtrip | 0.21585 | 1.00488 |
| spawn_yield | 0.74162 | 0.99823 |
| spawn_handoff | 10.01007 | 1.00432 |
| interface_values | 0.71876 | 1.00319 |
| wide_integer | 0.16348 | 1.00756 |
| wide_integer_division | 0.88333 | 1.00175 |
| interface_composition | 0.03482 | 0.82562 |
| array_method_fold | 0.81857 | 0.99622 |
| ufcs_pattern | 1.45686 | 0.97373 |
| union_payload | 1.03499 | 0.97407 |
| function_overloads | 1.70869 | 0.95322 |
| partial_callables | 0.90380 | 0.99990 |
| pipe_calls | 0.97717 | unsupported |

13/22 meet 1.02. Nine miss, including union payload despite its improvement against the JVM baseline. Earlier passing measurements cannot replace that miss. The promoted checked doubling reaches 0.97717x Go on pipe calls; the pre-strength run and isolated experiment remain separate. No full v12 or application parity claim is established.
