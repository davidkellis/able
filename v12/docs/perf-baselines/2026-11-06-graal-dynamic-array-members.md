# Open native Array member performance

Full JVM: 1396 roots/3530 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3378 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All preceding IDs and statuses remain; every terminal case stays below one minute.
Both scoped vet checks and a byte-identical cold compiler pass. Compatibility is
501/520: nine compile and ten diagnostic comparisons remain. This is a corpus
comparison, not complete normative acceptance.

All 25 fresh warmed rows qualify at <=1.02x Go, with five cohorts and 1000 measured
samples per implementation/cohort, checked results, all cohorts retained and clean
JIT windows. Initial warmup is separately recorded. Other applications remain
unqualified. Limits stayed at 3 GiB/zero swap with an 8 GiB host reserve; no OOM was
observed. Verified session cleanup reclaimed 9.430 GiB logical data;
thirteen prior frozen workspaces remain unchanged. The three old wrapper
fingerprint failures and native Go AOT evidence remain separate.

| Workload | JVM / Go | Paired descriptive 95% upper bound | Result |
| --- | ---: | ---: | --- |
| uncontextualized_results | 0.201257 | 0.205111 | qualified |
| eager_operator_returns | 0.080662 | 0.084126 | qualified |
| call_operand_returns | 0.079117 | 0.081958 | qualified |
| open_callable_spawn | 0.058089 | 0.061733 | qualified |
| foreign_provider | 0.204182 | 0.208547 | qualified |
| foreign_mixed | 0.164110 | 0.170362 | qualified |
| dynamic_generic_exports | 0.184816 | 0.239397 | qualified |
| dynamic_generic_open | 0.215509 | 0.287879 | qualified |
| imported_spawn_call | 0.000582 | 0.000754 | qualified |
| imported_spawn_generic | 0.146739 | 0.194185 | qualified |
| imported_spawn_open | 0.185640 | 0.232325 | qualified |
| dynamic_concrete_overloads | 0.133788 | 0.158242 | qualified |
| dynamic_concrete_open | 0.226477 | 0.296214 | qualified |
| dynamic_concrete_spawn | 0.000709 | 0.000955 | qualified |
| retained_generic_call | 0.197126 | 0.222882 | qualified |
| retained_overloaded_call | 0.219908 | 0.262592 | qualified |
| retained_spawn_call | 0.000706 | 0.000912 | qualified |
| generic_member_spawn | 0.007709 | 0.013928 | qualified |
| generic_member_typed | 0.000611 | 0.000757 | qualified |
| generic_member_worker | 0.154083 | 0.241822 | qualified |
| dynamic_method_call | 0.218554 | 0.251695 | qualified |
| dynamic_method_bound | 0.194245 | 0.236718 | qualified |
| dynamic_method_worker | 0.221201 | 0.280326 | qualified |
| dynamic_array_call | 0.658576 | 0.836016 | qualified |
| dynamic_array_bound | 0.704907 | 0.876201 | qualified |

The first clean bound row failed at 4.649358x Go. Its raw run remains separate from the final compiler. See [evidence](../graal-dynamic-array-members-2026-11-06.json) and [design](../../design/graalvm-dynamic-array-members.md). Full v12 and the universal/application target remain unfinished.
