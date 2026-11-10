# Warmed typed callable kernels

Five alternating cohorts, ten warmups and ten timed samples per implementation. Twenty prior workloads compare native Go, the frozen checked-export compiler and current. The new partial-callables row compares native Go/current; the predecessor cannot compile it. Native Go uses the stronger equivalent in-loop closure/method body. All 3,100 warmup and 3,100 timed checksums match. Compilation, launch, first definition and warmup are excluded. Virtual-thread allocations remain unavailable.

| Workload | Current / native Go | Current / baseline |
| --- | ---: | ---: |
| arithmetic | 0.99574 | 0.99522 |
| array | 1.38721 | 0.98455 |
| text | 0.33583 | 1.00521 |
| bool_array | 0.79662 | 1.00530 |
| text_array | 1.15733 | 0.99464 |
| wide_array | 1.57726 | 0.99786 |
| float_arithmetic | 1.41308 | 1.01183 |
| wide_bool_array | 0.67162 | 0.99934 |
| wide_text_array | 1.32618 | 1.00158 |
| spawn_roundtrip | 0.21199 | 0.97615 |
| spawn_yield | 0.75393 | 1.01486 |
| spawn_handoff | 9.71596 | 0.98226 |
| interface_values | 0.82262 | 1.12874 |
| wide_integer | 0.16304 | 1.00151 |
| wide_integer_division | 0.86068 | 0.99429 |
| interface_composition | 0.03491 | 1.00443 |
| array_method_fold | 0.85379 | 0.99846 |
| ufcs_pattern | 1.45520 | 0.98350 |
| union_payload | 0.77061 | 1.02018 |
| function_overloads | 1.70780 | 1.00091 |
| partial_callables | 0.90963 | unsupported |

13/21 meet 1.02; eight miss. Interface values are 12.9% slower than the JVM baseline, with one substantially slower current cohort; union payload is 2.02% slower. Diagnostic repeats do not replace these primary results. The overlapping-conformance and weaker native-helper runs are retained separately. These kernels do not establish full v12 or verified JVM application parity.
