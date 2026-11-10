# Graal dynamic imported type headers — 2026-11-07

All 38 selected warmed workloads qualify against equivalent handwritten standalone
native Go. Initial compilation and JIT warmup are excluded and retained separately.
The new imported-interface row is 0.783325825x; its upper paired descriptive interval
is 0.797342933x. Worst selected mean is 0.783325825x. Every individual cohort and upper
descriptive interval is at most 1.02; timed JIT events and compilation spans are
clean with a 2ms margin. These intervals describe the five retained cohorts.

Go references are compiled directly with native `go build`, without Able runtime
imports or Able-to-Go generation. The new row uses the same mutable counter and
wrapping sum in both languages. The independent oracle is n(n-1)(n+1)/6 modulo
2^64. Native Go directly calls the concrete method; Able's dynamic consumer
imports producer type declarations and calls its implementation on an open value.

The 37 preceding workload/source/oracle sets are preserved and refreshed with
this compiler. All 380 raw streams, 33,319,000
warmup values and 820,000 timed values are independently
verified. Normal host activity is permitted; no quiet-host admission was used.

| Workload | Graal / native Go | Upper paired descriptive 95% interval | Qualified |
|---|---:|---:|---|
| scoped_generic_bound | 0.547939707 | 0.651771381 | yes |
| polymorphic_field | 0.376348876 | 0.379431388 | yes |
| polymorphic_profile | 0.025190390 | 0.025756051 | yes |
| uncontextualized_results | 0.207000378 | 0.212237981 | yes |
| eager_operator_returns | 0.079767299 | 0.080436624 | yes |
| call_operand_returns | 0.078807456 | 0.080156322 | yes |
| open_callable_spawn | 0.060923902 | 0.080139656 | yes |
| foreign_provider | 0.205073311 | 0.207170085 | yes |
| foreign_mixed | 0.165726012 | 0.166862949 | yes |
| dynamic_generic_exports | 0.204174774 | 0.206013194 | yes |
| dynamic_generic_open | 0.220050137 | 0.221220000 | yes |
| imported_spawn_call | 0.000784852 | 0.001191209 | yes |
| imported_spawn_generic | 0.146130477 | 0.149539523 | yes |
| imported_spawn_open | 0.144739012 | 0.149168642 | yes |
| dynamic_concrete_overloads | 0.208696238 | 0.217424184 | yes |
| dynamic_concrete_open | 0.223195156 | 0.231648902 | yes |
| dynamic_concrete_spawn | 0.000644138 | 0.000659913 | yes |
| retained_generic_call | 0.220195346 | 0.221422407 | yes |
| retained_overloaded_call | 0.219692476 | 0.222000319 | yes |
| retained_spawn_call | 0.000634567 | 0.000645192 | yes |
| generic_member_spawn | 0.006103568 | 0.006330936 | yes |
| generic_member_typed | 0.005868896 | 0.006108471 | yes |
| generic_member_worker | 0.147667238 | 0.152755672 | yes |
| dynamic_method_call | 0.220408735 | 0.223133127 | yes |
| dynamic_method_bound | 0.202232607 | 0.207772809 | yes |
| dynamic_method_worker | 0.249911192 | 0.290051232 | yes |
| dynamic_array_call | 0.779745183 | 0.786615355 | yes |
| dynamic_array_bound | 0.777362411 | 0.799840334 | yes |
| definition_factory | 0.115621764 | 0.119757856 | yes |
| canonical_array_completion | 0.084023985 | 0.088822834 | yes |
| scoped_generic_call | 0.648992329 | 0.653132614 | yes |
| nullable_tail_call | 0.129358928 | 0.143805515 | yes |
| explicit_nullable_tail_call | 0.131366556 | 0.142783688 | yes |
| generic_completion_error | 0.625449209 | 0.754426186 | yes |
| lexical_generic_member | 0.126754315 | 0.127089444 | yes |
| captured_dictionary | 0.384404797 | 0.390745405 | yes |
| open_interface_member | 0.773184252 | 0.796196806 | yes |
| imported_interface_header | 0.783325825 | 0.797342933 | yes |

Compiler: `e88d503341a7f48aa68c21a777d8a7e18f4f91aea231383710329159fb544c4d`. Frozen semantic inputs: 5955.
Workspace: `/var/tmp/able-graal-imported-declarations-tsbi78rc`. Detailed [validation](../graal-dynamic-type-imports-2026-11-07.json)
retains source hashes, raw records, cohorts, JIT phase reviews and original owners.
Full normative v12 and representative concurrent/IO application acceptance remain
open. These selected rows do not establish performance for every Able program.
