# Source checking modes: fresh warmed comparison

Full JVM: 1412 roots/3553 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3380 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All earlier IDs and statuses remain, and every individual case is below one
minute. Both scoped vet checks and a byte-identical cold compiler pass.
The default off-mode corpus remains 502/521: nine compile and ten diagnostic
cases remain separate. Every earlier source/oracle/status is preserved, with
two executions of each passing fixture. In explicit strict mode, all ten
existing negative diagnostic fixtures match their exact locations/messages
without emitting an artifact. This does not establish full normative acceptance.

All 27 fresh default-mode warmed rows qualify at <=1.02x native Go, with five
cohorts, complete checksums and clean JIT windows. Each implementation/cohort
has 1000 samples, except bound Array with 10000 for the same 100000 input.
The imported open worker retains its explicit two-second excluded settling
interval, independently checked in raw timestamps. Compilation, installation,
first execution and warmup costs remain separately recorded. Earlier compiler
timings do not transfer; broader applications remain unqualified.
The open callable-spawn row uses a private output phase-name helper whose two
branches each receive 1024 pre-warm calls. Its earlier inline-label harness
deoptimized during measurement; that complete attempt remains unqualified.
Canonical harness source and timed guest calls remain unchanged.

Limits remain 3 GiB/zero swap with an 8 GiB host reserve; no OOM was observed.
Verified cleanup reclaimed 6.561 GiB logical data and
6.645 GiB allocated file data. Fifteen prior sealed workspaces
remain unchanged. Three existing wrapper fingerprint failures and native Go
AOT evidence remain separate. Full v12 and universal warmed parity remain open.

| Workload | JVM / Go | Paired 95% upper | JVM warmups | Samples/cohort/implementation |
| --- | ---: | ---: | ---: | ---: |
| uncontextualized_results | 0.215235 | 0.244274 | 20000 | 1000 |
| eager_operator_returns | 0.085948 | 0.114008 | 20000 | 1000 |
| call_operand_returns | 0.081393 | 0.093417 | 20000 | 1000 |
| open_callable_spawn | 0.053880 | 0.063488 | 200000 | 1000 |
| foreign_provider | 0.204305 | 0.219522 | 20000 | 1000 |
| foreign_mixed | 0.164429 | 0.176207 | 20000 | 1000 |
| dynamic_generic_exports | 0.194323 | 0.207352 | 20000 | 1000 |
| dynamic_generic_open | 0.211683 | 0.225565 | 20000 | 1000 |
| imported_spawn_call | 0.000659 | 0.000727 | 200000 | 1000 |
| imported_spawn_generic | 0.145322 | 0.155280 | 200000 | 1000 |
| imported_spawn_open | 0.143741 | 0.155728 | 400000 | 1000 |
| dynamic_concrete_overloads | 0.205609 | 0.209948 | 20000 | 1000 |
| dynamic_concrete_open | 0.217098 | 0.223757 | 20000 | 1000 |
| dynamic_concrete_spawn | 0.000722 | 0.001000 | 200000 | 1000 |
| retained_generic_call | 0.216517 | 0.234717 | 20000 | 1000 |
| retained_overloaded_call | 0.218321 | 0.227453 | 20000 | 1000 |
| retained_spawn_call | 0.000760 | 0.001085 | 200000 | 1000 |
| generic_member_spawn | 0.005880 | 0.005937 | 200000 | 1000 |
| generic_member_typed | 0.000650 | 0.000717 | 200000 | 1000 |
| generic_member_worker | 0.145528 | 0.152688 | 400000 | 1000 |
| dynamic_method_call | 0.218979 | 0.222326 | 20000 | 1000 |
| dynamic_method_bound | 0.195871 | 0.205386 | 20000 | 1000 |
| dynamic_method_worker | 0.249123 | 0.311294 | 800000 | 1000 |
| dynamic_array_call | 0.819693 | 0.845301 | 20000 | 1000 |
| dynamic_array_bound | 0.757744 | 0.840455 | 20000 | 10000 |
| definition_factory | 0.122350 | 0.125765 | 20000 | 1000 |
| canonical_array_completion | 0.074231 | 0.100527 | 400000 | 1000 |

[Evidence](../graal-source-checking-modes-2026-11-06.json) and [design](../../design/graalvm-source-checking-modes.md). Checking uses the existing off-mode benchmark compilation; changing a frontend option is not a runtime optimization claim.
