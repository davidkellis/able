# Opaque polymorphic values: native Go comparison — 2026-11-06

Compiler: `544189632acee6d05448df47fe7188fc01c5dee32010b85e443b755ab3326e41`. Source closure: `b91a1a47928d66b5a31126a00834dcda2808032429d489301381827fc376436a`.

[Implementation and validation](../../design/graalvm-opaque-polymorphic-values.md).

| Workload | Graal mean ns | Native Go mean ns | Graal / Go | Paired descriptive 95% interval |
| --- | ---: | ---: | ---: | ---: |
| scoped_generic_bound | 27808 | 42106 | 0.660429103 | 0.443334–0.878397 |
| polymorphic_field | 513569 | 1513349 | 0.339359048 | 0.291043–0.397553 |
| polymorphic_profile | 38397 | 1677281 | 0.022892402 | 0.021835–0.024013 |
| uncontextualized_results | 10554 | 46990 | 0.224610134 | 0.202916–0.246152 |
| eager_operator_returns | 3883 | 49668 | 0.078184313 | 0.075164–0.081313 |
| call_operand_returns | 3991 | 52169 | 0.076506496 | 0.071828–0.081336 |
| open_callable_spawn | 2933 | 46227 | 0.063441159 | 0.047032–0.078390 |
| foreign_provider | 10599 | 61111 | 0.173435993 | 0.143326–0.210284 |
| foreign_mixed | 11115 | 71282 | 0.155927993 | 0.137447–0.175828 |
| dynamic_generic_exports | 11304 | 53613 | 0.210837152 | 0.193054–0.228640 |
| dynamic_generic_open | 12268 | 53940 | 0.227433285 | 0.207242–0.249046 |
| imported_spawn_call | 38 | 64172 | 0.000593957 | 0.000474–0.000728 |
| imported_spawn_generic | 10188 | 59020 | 0.172624415 | 0.091066–0.261054 |
| imported_spawn_open | 9645 | 48514 | 0.198807969 | 0.105926–0.294852 |
| dynamic_concrete_overloads | 10818 | 51769 | 0.208969782 | 0.184632–0.233923 |
| dynamic_concrete_open | 11915 | 68434 | 0.174104008 | 0.118239–0.260894 |
| dynamic_concrete_spawn | 63 | 80488 | 0.000783460 | 0.000535–0.001070 |
| retained_generic_call | 13219 | 61353 | 0.215461483 | 0.206202–0.224327 |
| retained_overloaded_call | 12751 | 70928 | 0.179776014 | 0.135581–0.240796 |
| retained_spawn_call | 71 | 95656 | 0.000740838 | 0.000430–0.001133 |
| generic_member_spawn | 701 | 92317 | 0.007595007 | 0.006610–0.008544 |
| generic_member_typed | 627 | 103794 | 0.006039065 | 0.005334–0.006808 |
| generic_member_worker | 11674 | 65641 | 0.177847743 | 0.136433–0.221793 |
| dynamic_method_call | 16531 | 72296 | 0.228661423 | 0.191496–0.268967 |
| dynamic_method_bound | 13743 | 69820 | 0.196842640 | 0.142966–0.256843 |
| dynamic_method_worker | 10402 | 48747 | 0.213383110 | 0.162238–0.266694 |
| dynamic_array_call | 89047 | 110613 | 0.805026532 | 0.664772–0.948503 |
| dynamic_array_bound | 52106 | 67976 | 0.766531168 | 0.727628–0.807839 |
| definition_factory | 6754 | 39727 | 0.170015474 | 0.150085–0.190540 |
| canonical_array_completion | 2693 | 42808 | 0.062899324 | 0.045624–0.081261 |
| scoped_generic_call | 21584 | 30819 | 0.700358474 | 0.521421–0.887460 |
| nullable_tail_call | 3622 | 26175 | 0.138376112 | 0.133497–0.143336 |
| explicit_nullable_tail_call | 3877 | 26029 | 0.148944724 | 0.110105–0.188438 |
| generic_completion_error | 197768 | 342589 | 0.577273718 | 0.499022–0.666674 |
| lexical_generic_member | 59272 | 482265 | 0.122902590 | 0.116726–0.129213 |

All 35 rows qualify on this exact compiler. Every paired cohort and upper
interval meets 1.02; every timed JIT window is clean. Launch, installation,
cold specialization and initial warmup are recorded separately. All cohorts
and normal host activity are retained. Each result is independently checksummed.

Verified streams: 350; excluded warmup values: 33117500; timed values: 800000.

The two new rows retain a generic function in a dynamic nominal field. One
accumulates its supplied index; the other alternates runtime i8/bool arguments
while updating the same captured cell. Go references use equivalent captured
function fields. No Able compiler output supplies a timing baseline.

Rejected candidates, the 5.19x/1.58x mixed-profile diagnostics, preliminary
short windows and their original sources remain separate evidence. None is
silently replaced by these qualified records. The source3 refresh left the
bound scoped-member row unqualified. Extending the layout comparison alone
still left one source4 cohort at 1.083x. The compiler now advertises whether
a method actually has two layouts; single-layout methods link one guarded
body instead of profiling duplicate bodies. All rows were rerun afterward.
The source6 closure additionally promotes the verified branch-free phase-label
harness. Its other 5,923 inputs, including every compiler/test input, match
source5. The executable is identical. The rejected phase-boundary deoptimization
and its replacement five-cohort run remain separate records.
The generic-member worker also retains a rejected scheduler-compilation window
and an unchanged-source retry with 1.6 million excluded warmups.
Three Array/scoped rows retain their original short-window failures. Each
uses one predeclared replacement with 10,000 timed samples per cohort instead
of 1,000; compiler, guest, harness and native Go sources stay unchanged.

Full normative v12, captured implementation dictionaries, recursive callable
graphs, foreign execution and representative concurrent/IO application
qualification remain incomplete. These selected results establish no universal
speed guarantee.

Raw data, timestamps and JIT reviews: the selected per-row directories in the linked JSON. The initial refresh is `/var/tmp/able-graal-poly-fields-ldd5expx/qualification12`; retained replacements are in `qualification13` through `qualification17`.
[Machine-readable evidence](../graal-opaque-polymorphic-values-2026-11-06.json).
