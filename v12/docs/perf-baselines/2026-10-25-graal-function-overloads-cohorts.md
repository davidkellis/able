# Warmed dynamic kernels

Five alternating cohorts, ten warmups and ten timed samples per implementation. The first nineteen rows compare native Go, the frozen cleanup/scope compiler, and this compiler. The new overload row compares native Go/current; the predecessor cannot compile it. Compilation, launch, first definition, and warmup are excluded from timed execution. All 2,950 warmup and 2,950 timed checksums match. Production virtual-thread allocation counters remain unavailable. These kernels do not establish full v12 or application parity.

| Workload | Current / native Go | Current / baseline |
| --- | ---: | ---: |
| arithmetic | 0.98965 | 0.99951 |
| array | 1.37944 | 0.98329 |
| text | 0.33685 | 0.99575 |
| bool_array | 0.80604 | 0.99784 |
| text_array | 1.15248 | 1.00207 |
| wide_array | 1.54669 | 0.99841 |
| float_arithmetic | 1.38784 | 0.99403 |
| wide_bool_array | 0.67916 | 1.00586 |
| wide_text_array | 1.35771 | 1.02554 |
| spawn_roundtrip | 0.21598 | 0.99431 |
| spawn_yield | 0.72808 | 0.99983 |
| spawn_handoff | 11.37310 | 1.11680 |
| interface_values | 0.72327 | 0.99826 |
| wide_integer | 0.16359 | 1.00105 |
| wide_integer_division | 0.87387 | 1.00284 |
| interface_composition | 0.03550 | 1.02715 |
| array_method_fold | 0.81485 | 1.00358 |
| ufcs_pattern | 1.46099 | 1.00046 |
| union_payload | 0.75695 | 0.99907 |
| function_overloads | 1.69881 | unsupported |

12/20 rows meet 1.02; eight miss. The primary blocking-handoff row is 11.7% slower than the frozen compiler. Separate controls record variation and class-image comparisons; they do not replace the primary results. The rejected scratch-initialization experiment verified another 450 warmup and 450 timed checks, passed JVM tests, and showed no warmed improvement. Its raw sources, test log, and measurements are preserved separately.
