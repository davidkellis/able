# Open interface members: warmed GraalVM versus native Go

Compiler: `a43a210d5c857f538a81e291812dfe5062f5b085bbd384e7810b9dcfc009c73e`.
Semantic source inventory: `a9614b4fddf01cac9f70bb84fc5c30720bd406f76b84bc3f9544ab13a2bf55a4` (5947 inputs).

All 37 selected rows qualify at warmed Able time / native Go time <=1.02. The new open interface row is 0.774617230x; its upper descriptive paired 95% interval is 0.804974450x. Worst selected mean: 0.786641915x. Every individual cohort and upper interval passes, with clean timed JIT events and compilation spans (2ms margin).

Baselines are handwritten standalone Go source built directly with native go build (22 verified reference paths), not Able-to-Go output. All prior workload source/oracle bytes and all five cohorts remain retained. Native Go receives 100 excluded warmups; JVM warmups remain workload-specific and are stored in each report. The new row uses 10,000 JVM warmups and 500 timed calls per cohort. Normal host activity is permitted; no quiet-host gate is used.

Independently verified 370 raw streams, 33,268,500 warmup checksums and 815,000 timed checksums. Source compilation, launch and initial warmup are excluded from the steady ratio and retained separately.

| Workload | Warmed ratio to native Go | Upper descriptive 95% interval |
| --- | ---: | ---: |
| scoped_generic_bound | 0.513587465 | 0.543025524 |
| polymorphic_field | 0.377593392 | 0.381467185 |
| polymorphic_profile | 0.024772577 | 0.025637581 |
| uncontextualized_results | 0.199610170 | 0.206868246 |
| eager_operator_returns | 0.083912860 | 0.101806185 |
| call_operand_returns | 0.079093718 | 0.080020131 |
| open_callable_spawn | 0.054398384 | 0.058476683 |
| foreign_provider | 0.206998582 | 0.211742869 |
| foreign_mixed | 0.166862902 | 0.174874819 |
| dynamic_generic_exports | 0.205259658 | 0.206358200 |
| dynamic_generic_open | 0.218206169 | 0.219450492 |
| imported_spawn_call | 0.000691160 | 0.000839997 |
| imported_spawn_generic | 0.144496862 | 0.148942865 |
| imported_spawn_open | 0.147571378 | 0.150217550 |
| dynamic_concrete_overloads | 0.204184840 | 0.214104903 |
| dynamic_concrete_open | 0.219870924 | 0.221860862 |
| dynamic_concrete_spawn | 0.000692883 | 0.000911154 |
| retained_generic_call | 0.218099944 | 0.225292385 |
| retained_overloaded_call | 0.221869091 | 0.235290784 |
| retained_spawn_call | 0.000655057 | 0.000673459 |
| generic_member_spawn | 0.006110658 | 0.006445997 |
| generic_member_typed | 0.006122747 | 0.006380700 |
| generic_member_worker | 0.143794871 | 0.149838874 |
| dynamic_method_call | 0.219966375 | 0.222351195 |
| dynamic_method_bound | 0.202787087 | 0.206787701 |
| dynamic_method_worker | 0.237782167 | 0.251673283 |
| dynamic_array_call | 0.786641915 | 0.800562911 |
| dynamic_array_bound | 0.786048784 | 0.813780782 |
| definition_factory | 0.121065240 | 0.121921389 |
| canonical_array_completion | 0.087189998 | 0.089360117 |
| scoped_generic_call | 0.646746958 | 0.650275945 |
| nullable_tail_call | 0.137637680 | 0.140183437 |
| explicit_nullable_tail_call | 0.160250786 | 0.208132360 |
| generic_completion_error | 0.562240747 | 0.670539090 |
| lexical_generic_member | 0.126172156 | 0.126540237 |
| captured_dictionary | 0.374866794 | 0.385895950 |
| open_interface_member | 0.774617230 | 0.804974450 |

Full v12 and representative concurrent/IO application acceptance remain open. General tasks use virtual threads. These selected measurements do not establish untested workloads or the broader completion goal.

Raw evidence: `/var/tmp/able-graal-open-interface-ouwpjhgk`. [Validation](../graal-open-interface-members-2026-11-07.json).
