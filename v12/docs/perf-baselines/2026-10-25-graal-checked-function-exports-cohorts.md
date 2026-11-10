# Warmed dynamic kernels

Twenty workloads compare native Go, the frozen function-group compiler, and the checked-export compiler. Five alternating cohorts each retain ten warmups and ten timed samples per implementation. All 3,000 warmup and 3,000 timed checksums match. The run starts after the broad Go sweep completes. Compilation, launch, first definition, and warmup are excluded from timed execution. Production virtual-thread allocation counters remain unavailable.

| Workload | Current / native Go | Current / baseline |
| --- | ---: | ---: |
| arithmetic | 0.97962 | 0.99880 |
| array | 1.39734 | 1.01434 |
| text | 0.31239 | 1.00017 |
| bool_array | 0.80584 | 1.00084 |
| text_array | 1.16290 | 0.99858 |
| wide_array | 1.54954 | 0.98006 |
| float_arithmetic | 1.40967 | 1.01691 |
| wide_bool_array | 0.69144 | 1.01931 |
| wide_text_array | 1.32080 | 0.99589 |
| spawn_roundtrip | 0.21615 | 0.99507 |
| spawn_yield | 0.73061 | 1.01312 |
| spawn_handoff | 9.92967 | 0.99205 |
| interface_values | 0.73569 | 1.03195 |
| wide_integer | 0.16182 | 1.00035 |
| wide_integer_division | 0.88085 | 1.00002 |
| interface_composition | 0.03426 | 0.94857 |
| array_method_fold | 0.80158 | 0.99982 |
| ufcs_pattern | 1.44897 | 0.99775 |
| union_payload | 0.76277 | 0.98806 |
| function_overloads | 1.68451 | 0.99530 |

12/20 rows meet 1.02; eight miss. Interface values are 3.2% slower than the frozen compiler in this run, while interface composition is 5.1% faster. No JVM backend optimization is introduced by the checker change. Preserve process variation and all per-row results. The preceding checkpoint's handoff regression remains in its own report. Missing full v12 and verified JVM application measurements prevent a completion claim.
