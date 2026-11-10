# Graal scoped generic members — 2026-11-06

Compiler: `275c03517b69e1102247e83ff50a7ca60fbf165f7bd30fc49fea4e780fa08a5a`. Source: `77e09ce205a8bb78fe19158f97a22f9eb2e14ec0c04d65666db0a7cdd6a635c0`,
5822 frozen inputs. Evidence: `/var/tmp/able-graal-scoped-owners-t4_zry9h`.

29/29 fresh representative warmed rows qualify at
Able elapsed / equivalent native Go elapsed <= 1.02. Every row retains five
cohorts, checksums, a paired descriptive 95% interval and JIT phase review.
Qualification also requires every cohort and the interval upper bound <= 1.02.
Initial compilation, installation, first execution and warmup remain separate.
Normal host activity is allowed; no cohorts are filtered for host quietness.

| Workload | Ratio | Paired interval | Qualified |
| --- | ---: | ---: | --- |
| uncontextualized_results | 0.205834 | 0.199942–0.211745 | yes |
| eager_operator_returns | 0.076742 | 0.074301–0.079238 | yes |
| call_operand_returns | 0.079301 | 0.078588–0.080020 | yes |
| open_callable_spawn | 0.055509 | 0.052057–0.059028 | yes |
| foreign_provider | 0.202570 | 0.196234–0.209247 | yes |
| foreign_mixed | 0.166398 | 0.164950–0.167860 | yes |
| dynamic_generic_exports | 0.205802 | 0.202492–0.209171 | yes |
| dynamic_generic_open | 0.226140 | 0.212821–0.239453 | yes |
| imported_spawn_call | 0.000642 | 0.000621–0.000665 | yes |
| imported_spawn_generic | 0.143381 | 0.140481–0.146293 | yes |
| imported_spawn_open | 0.154265 | 0.130911–0.177708 | yes |
| dynamic_concrete_overloads | 0.210146 | 0.202186–0.218117 | yes |
| dynamic_concrete_open | 0.215407 | 0.210792–0.220139 | yes |
| dynamic_concrete_spawn | 0.000644 | 0.000612–0.000676 | yes |
| retained_generic_call | 0.218625 | 0.214122–0.223209 | yes |
| retained_overloaded_call | 0.220759 | 0.218111–0.223443 | yes |
| retained_spawn_call | 0.000666 | 0.000648–0.000685 | yes |
| generic_member_spawn | 0.006152 | 0.006008–0.006296 | yes |
| generic_member_typed | 0.005270 | 0.003921–0.007382 | yes |
| generic_member_worker | 0.151870 | 0.125261–0.178894 | yes |
| dynamic_method_call | 0.218363 | 0.213510–0.223281 | yes |
| dynamic_method_bound | 0.205185 | 0.202913–0.207484 | yes |
| dynamic_method_worker | 0.228750 | 0.206538–0.252155 | yes |
| dynamic_array_call | 0.793180 | 0.776933–0.809606 | yes |
| dynamic_array_bound | 0.785441 | 0.742179–0.829006 | yes |
| definition_factory | 0.120985 | 0.119031–0.122961 | yes |
| canonical_array_completion | 0.095344 | 0.084335–0.106281 | yes |
| scoped_generic_call | 0.646298 | 0.637441–0.655271 | yes |
| scoped_generic_bound | 0.665983 | 0.654952–0.677217 | yes |

Each implementation/cohort has 1000 timed samples, except the inherited bound
Array row with 10000 samples for the same 100000 input. JVM warmup counts remain
recorded per workload; native Go receives 100 excluded warmups. The generic
imported-spawn harness now has a fixed two-second excluded carrier hold after
warmup. Its original unqualified scheduler-compilation window remains preserved.
Both generic and open-worker settling gaps are independently checked from raw
clocks. Timed guest bodies and canonical workload sources are unchanged.

The scoped bound-call gap was 25.524485x in compiler5. A generated non-observing
view marker and direct guarded mutable profile sites expose the native binding
factory and its captured aliases to Graal. Rejected write-path outlining and
exact native-closure bridge variants remain recorded. A sampled Java frame did
not establish an out-of-line write; Graal inlining diagnostics identified the
actual observation/factory barriers.

The completed JVM suite has 1442 roots, 3583 terminal passes and 2 skips. Every
preceding ID/status remains; all terminal cases finish below one minute. The
unchanged complete Go/frontend lanes are retained after input verification;
new shared cases pass both strict Go fixture/parity harnesses. Combined Go
coverage is 3384 terminal passes/3 skips per mode; frontends 835 passes/1 skip.
Scoped vet, ten exact strict negative fixtures and an identical cold build pass.

The corpus is 504/523: nine compile and ten default diagnostic cases remain
separate. Every preceding source/oracle/status is preserved and passing fixtures
execute twice. Three existing wrapper fingerprint failures remain separate.
Kernel nil gaps now preserve equivalent !nil/?Error/explicit-union spellings and
native original storage. General tasks retain virtual threads. Bounds, opaque
schemes, remaining foreign graphs and normative/application acceptance remain
open. These measurements do not establish full v12 or universal native-Go parity.

All jobs use the verified 3 GiB/zero-swap runner with an 8 GiB host reserve.
No OOM was observed. Short unsampled scopes are recorded as unobserved, never
measured zero. Sixteen preceding frozen workspaces remain unchanged.

Owned cleanup reclaimed 15.919 GiB logical and 16.183 GiB allocated file data, after individual archive-member verification. Shared/global caches and earlier frozen evidence were untouched.
