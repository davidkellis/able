# Graal fixed generic completion arguments — native Go comparison

Every performance baseline below is an equivalent standalone Go program built directly with native `go build`. Able-to-Go output is used only for semantic parity checks. The [native input audit](/var/tmp/able-graal-error-arguments-2odcjugu/native-reference-audit1.json) binds all 32 rows to 18 Go reference files with standard-library imports and no forced noinline/reflection markers.

Compiler: `9971c0c9ec67c70f54871cf9b734b4519d34ec09dbb4b8257d441a88f2fbdf90`. Frozen input manifest: [source5.json](/var/tmp/able-graal-error-arguments-2odcjugu/source5.json), 5897 inputs. Source4 adds two already per-row-bound foreign Go sources; source5 expands regression coverage only. Compiler/runtime/benchmark bytes remain unchanged.

All **32/32** selected warmed rows qualify at **<=1.02x native Go execution time**. Ratios range 0.000517–0.808254. Each row retains all five alternating process cohorts; its ratio of means, every cohort ratio and the upper descriptive paired 95% interval are <=1.02. Raw checksums and JIT event/span windows are verified.

Initial launch, source compilation and warmup are excluded and recorded separately. Per-row warmup counts remain in their primary reports. Normal host activity is retained. The new completion row uses one million loop iterations, 20,000 excluded JVM warmups and 10,000 measured samples per cohort.

| Workload | Graal/native Go time | Paired 95% interval | Evidence |
|---|---:|---:|---|
| uncontextualized_results | 0.183060 | 0.161686–0.215334 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/uncontextualized_results/review1.json) |
| eager_operator_returns | 0.087949 | 0.066247–0.109443 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/eager_operator_returns/review1.json) |
| call_operand_returns | 0.078898 | 0.077279–0.080525 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/call_operand_returns/review1.json) |
| open_callable_spawn | 0.056902 | 0.055627–0.058182 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/open_callable_spawn/review1.json) |
| foreign_provider | 0.202756 | 0.196484–0.209137 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/foreign_provider/review1.json) |
| foreign_mixed | 0.160808 | 0.158347–0.163303 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/foreign_mixed/review1.json) |
| dynamic_generic_exports | 0.204847 | 0.198156–0.211644 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_generic_exports/review1.json) |
| dynamic_generic_open | 0.217226 | 0.212221–0.222447 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_generic_open/review1.json) |
| imported_spawn_call | 0.000620 | 0.000608–0.000632 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/imported_spawn_call/review1.json) |
| imported_spawn_generic | 0.153924 | 0.120879–0.188710 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/imported_spawn_generic/review1.json) |
| imported_spawn_open | 0.168230 | 0.134639–0.200060 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/imported_spawn_open/review1.json) |
| dynamic_concrete_overloads | 0.184372 | 0.152815–0.219733 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_concrete_overloads/review1.json) |
| dynamic_concrete_open | 0.209932 | 0.192860–0.228262 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_concrete_open/review1.json) |
| dynamic_concrete_spawn | 0.000517 | 0.000358–0.000736 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_concrete_spawn/review1.json) |
| retained_generic_call | 0.208494 | 0.186419–0.235196 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/retained_generic_call/review1.json) |
| retained_overloaded_call | 0.210460 | 0.180073–0.241842 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/retained_overloaded_call/review1.json) |
| retained_spawn_call | 0.000756 | 0.000443–0.001072 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/retained_spawn_call/review1.json) |
| generic_member_spawn | 0.005959 | 0.004944–0.006996 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/generic_member_spawn/review1.json) |
| generic_member_typed | 0.005873 | 0.005291–0.006469 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/generic_member_typed/review1.json) |
| generic_member_worker | 0.128115 | 0.104571–0.155558 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/generic_member_worker/review1.json) |
| dynamic_method_call | 0.233428 | 0.201118–0.266529 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_method_call/review1.json) |
| dynamic_method_bound | 0.223163 | 0.190713–0.256141 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_method_bound/review1.json) |
| dynamic_method_worker | 0.227792 | 0.211218–0.244829 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_method_worker/review1.json) |
| dynamic_array_call | 0.787495 | 0.770382–0.805536 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_array_call/review1.json) |
| dynamic_array_bound | 0.808254 | 0.763956–0.852621 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/dynamic_array_bound/review1.json) |
| definition_factory | 0.117638 | 0.105169–0.132145 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification6/definition_factory/review1.json) |
| canonical_array_completion | 0.093194 | 0.073940–0.113043 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/canonical_array_completion/review1.json) |
| scoped_generic_call | 0.643867 | 0.638017–0.649742 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/scoped_generic_call/review1.json) |
| scoped_generic_bound | 0.684274 | 0.647129–0.722234 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/scoped_generic_bound/review1.json) |
| nullable_tail_call | 0.120270 | 0.102611–0.141085 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/nullable_tail_call/review1.json) |
| explicit_nullable_tail_call | 0.129417 | 0.120437–0.139213 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification7/explicit_nullable_tail_call/review1.json) |
| generic_completion_error | 0.607699 | 0.517885–0.714116 | [review](/var/tmp/able-graal-error-arguments-2odcjugu/qualification4/generic_completion_error/review1.json) |

The initial compiler1 short completion window remains unqualified: mean 0.853517, with a 1.385989 cohort. Its larger calibration window qualifies at 0.724986. Both remain historical; all scores above use compiler2 and fresh cohorts. The original compiler2 factory and explicit nullable-tail windows are retained as unqualified because carrier OSR compilation overlapped one cohort in each; their selected retries increase only excluded JVM warmup to 200,000 and retain all five fresh cohorts.

Independent audit: 320 raw cohort streams, 21,416,000 checked values and 160 bound JIT logs. Raw XML/JSONL files are retained through verified gzip; [cleanup mappings](/var/tmp/able-graal-error-arguments-2odcjugu/cleanup1.json) preserve original and compressed hashes. Native sources, compiled artifacts and source views remain.

All heavy jobs use verified 3 GiB/zero-swap scopes and an 8 GiB host reserve. Peak through validation, audit and cleanup: 1.371 GiB; no OOM observed. Owned cleanup reclaims 8.101 GiB logical/8.204 GiB allocated.

This finite selection does not establish full v12 conformance or performance parity for every program. Broader concurrent/IO and long-lived application comparisons remain open. The Able Go interpreter constructor discrepancy is a separate semantic control and is not a native-Go timing baseline.

[Implementation and remaining work](../../design/graalvm-generic-completion-arguments.md). [Validation](../graal-generic-completion-arguments-2026-11-06.json).
