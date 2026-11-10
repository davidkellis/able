# Dynamic 128-bit integer checkpoint

Typed i128/u128 dynamic arguments and results now use the existing two-word
primitive carrier, explicit signedness evidence and cold widening adapters.
Formatting/discard share the same parameter validation. Full v12 and universal
warmed execution within 1.02x equivalent native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-wide-dynamic-closed`, SHA-256
`89d5dbee3091f47cdf1807f579943424b01297b3dbe258ceff873886ad1c995f`. Its candidate is identical.
Source snapshot: `/var/tmp/able-graal-wide-dynamic-final-source`.
The source manifest binds compiler/reference rebuilds, dependencies, raw data
and every preceding immutable checkpoint artifact.

## Correctness

Tests cover both i128 limits, the u128 maximum, typed parameters/results,
argument/result widening, nested dynamic calls, formatting/interpolation,
discard, once-only argument effects and same-carrier redefinition. Small
values do not permit narrowing or unsafe signedness/character conversions.
The cross-thread publication oracle adds wide targets and safe return
widening, retaining all preceding phases and its exact 40,000 void-effect
count. Unsupported Array/nominal argument guards replace the former wide
unsupported assertion; wide calls have positive and negative runtime coverage.

The complete JVM short suite passes in 205.896s; focused checks pass in 7.876s;
vet passes. Both Go modes and the checked JVM CLI agree on identical wide-limit,
widening and nested-call sources. Reference/stdlib sources are unchanged;
preceding strict checks are retained by input audit. The fresh root wrapper
still fails its existing performance-ledger assertion after 394 seeded fixtures.
The Linux native resource and exact reproduced toolchain inputs are unchanged.

Ported conformance remains 349/394 and compiler-only conformance remains
341/394 on its preceding frozen library. All 394 existing fixture inputs and
all respective passes are preserved, with no compiler panic. Eighteen ported
compile failures, six output mismatches and 21 diagnostic/setup cases remain.
Every one of the 227 numbered headings still needs normative review. No parser,
AST, normative spec, shared fixture, canonical library or Go runtime changes
are made. Existing reference conversion/rescue differences remain documented.

## Warmed performance

The quiet whole window passes 33/55 means at <=1.02x native Go, with
22 misses and no failed benchmarks. All 118,000 excluded warmup and
104,000 timed checksums match. There are no independent concurrent build/test
jobs. Launch, dynamic installation/compilation and recorded warmup remain
separate from execution timing. All preceding 54 workloads and comparison
inputs are unchanged, including corrected native cast controls, JVM flags,
CPU affinity/budget and await's longer 1000-warmup/5000-sample budget.

The new u128 transport pilot averages 1.289963x native Go:
0.370367ms Able versus 0.287114ms Go
per million operations. Its five cohort ratios are
1.354489, 1.255811, 1.256924, 1.282345, 1.300255.
The Go control uses a two-word value, ordinary identity call and full struct
comparison. The Able source observes both words by equality. Both optimizers
may eliminate identity work. This is boundary evidence; it establishes
neither general 128-bit application parity nor wide arithmetic throughput.
The one-warmup smoke remains diagnostic and replaces no acceptance sample.
There are 0 pass/miss classification changes among the preceding
54 workloads; each remains visible in the audit and raw records.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.632531 | 2.123445 | 0.806617 | pass |
| array / frontier | 1.359447 | 1.137913 | 0.837041 | pass |
| text / frontier | 10.481305 | 3.449608 | 0.329120 | pass |
| bool_array / frontier | 3.568425 | 2.673005 | 0.749071 | pass |
| text_array / frontier | 3.082621 | 3.433407 | 1.113795 | performance_miss |
| wide_array / frontier | 5.495050 | 2.778052 | 0.505555 | pass |
| float_arithmetic / frontier | 1.145682 | 1.539166 | 1.343450 | performance_miss |
| wide_bool_array / frontier | 2.026713 | 1.250167 | 0.616845 | pass |
| wide_text_array / frontier | 3.962096 | 4.452384 | 1.123745 | performance_miss |
| spawn_roundtrip / frontier | 3.500475 | 0.013518 | 0.003862 | pass |
| spawn_yield / frontier | 4.276215 | 0.162473 | 0.037995 | pass |
| spawn_handoff / frontier | 4.041425 | 4.996057 | 1.236212 | performance_miss |
| interface_values / frontier | 1.030602 | 0.522172 | 0.506667 | pass |
| wide_integer / frontier | 3.571807 | 0.696579 | 0.195021 | pass |
| wide_integer_division / frontier | 3.689146 | 3.507077 | 0.950648 | pass |
| interface_composition / frontier | 11.759326 | 0.455001 | 0.038693 | pass |
| array_method_fold / frontier | 1.552448 | 0.786523 | 0.506634 | pass |
| ufcs_pattern / frontier | 0.581501 | 0.872177 | 1.499873 | performance_miss |
| union_payload / frontier | 1.146021 | 0.912071 | 0.795859 | pass |
| function_overloads / frontier | 0.886343 | 0.956252 | 1.078873 | performance_miss |
| partial_callables / frontier | 2.801455 | 1.285818 | 0.458982 | pass |
| pipe_calls / frontier | 1.286828 | 0.797199 | 0.619507 | pass |
| generator_linear / frontier | 0.014633 | 0.011323 | 0.773835 | pass |
| generator_callback / frontier | 0.085436 | 0.016166 | 0.189213 | pass |
| union_interfaces / frontier | 0.641157 | 0.688265 | 1.073474 | performance_miss |
| named_implementations / frontier | 0.601006 | 0.775595 | 1.290493 | performance_miss |
| qualified_composites / frontier | 0.561606 | 0.525060 | 0.934927 | pass |
| operator_protocols / frontier | 1.707088 | 1.417921 | 0.830608 | pass |
| inherited_implementations / frontier | 0.446954 | 0.635850 | 1.422630 | performance_miss |
| index_protocols / frontier | 1.236432 | 1.045555 | 0.845622 | pass |
| module_reexports / frontier | 0.443325 | 0.530266 | 1.196111 | performance_miss |
| generic_result_context / frontier | 0.443478 | 0.535241 | 1.206915 | performance_miss |
| outcome_unions / frontier | 0.603913 | 0.852841 | 1.412193 | performance_miss |
| method_result_context / frontier | 0.442063 | 0.612484 | 1.385512 | performance_miss |
| primitive_string_source / frontier | 0.670556 | 0.565161 | 0.842825 | pass |
| generic_default_constraints / frontier | 0.439403 | 0.601500 | 1.368903 | performance_miss |
| generic_static_factories / frontier | 0.443474 | 0.632421 | 1.426061 | performance_miss |
| hash_kernel / frontier | 0.753689 | 0.187612 | 0.248925 | pass |
| map_literal / frontier | 0.151538 | 0.032765 | 0.216214 | pass |
| recursive_quicksort / frontier | 1.953682 | 2.625802 | 1.344028 | performance_miss |
| generic_closures / frontier | 1.620205 | 1.178587 | 0.727431 | pass |
| poly_closure_values / frontier | 6.737510 | 1.374256 | 0.203971 | pass |
| await_protocol / frontier | 0.182754 | 0.187627 | 1.026664 | performance_miss |
| float_literal_context / frontier | 1.482762 | 1.753071 | 1.182301 | performance_miss |
| dynamic_scalar_context / mixed-scalars | 1.644378 | 2.389410 | 1.453079 | performance_miss |
| dynamic_scalar_context / source-backed | 1.635529 | 2.314251 | 1.414986 | performance_miss |
| union_struct_patterns / closed-struct | 1.464994 | 1.205816 | 0.823086 | pass |
| open_struct_fields / open-struct | 1.435295 | 1.145659 | 0.798204 | pass |
| raw_kernel_channels / raw-kernel | 3.051901 | 3.052949 | 1.000343 | pass |
| constructor_interfaces / constructors | 0.441706 | 0.355872 | 0.805675 | pass |
| os_environment / environment | 28.688282 | 26.456828 | 0.922217 | pass |
| filesystem_metadata / metadata | 5.760920 | 5.681587 | 0.986229 | pass |
| dynamic_integer_results / integer-results | 15.358635 | 7.027364 | 0.457551 | pass |
| dynamic_typed_integers / typed-integers | 0.305582 | 0.352059 | 1.152093 | performance_miss |
| dynamic_wide_integers / wide-integers | 0.287114 | 0.370367 | 1.289963 | performance_miss |

## Evidence and remaining work

[Source manifest](2026-10-28-graal-wide-dynamic-integers-source-manifest.json),
[raw performance summary](2026-10-28-graal-wide-dynamic-integers-performance-summary.json),
[input audit](2026-10-28-graal-wide-dynamic-integers-performance-input-audit.json),
[ported conformance](2026-10-28-graal-wide-dynamic-integers-canonical1.json), and
[implementation notes](../../design/graalvm-wide-dynamic-integers.md).

Complete nominal/erased dynamic values, nil/unit, general dynamic inference and
contextual arguments, overloads, untyped rebinding, concurrency observables,
remaining conformance failures and normative review. Uncontextualized dynamic
result inference still uses its existing i64 lane. Profile speed misses before
selecting a general optimization. The indexed-write result question is pending.
Full v12 and universal warmed 1.02x native Go remain unmet.

## Pinned JIT diagnostic

A separate diagnostic uses the same CPU-0 affinity and processor/heap flags,
with inlining and compiled-code printing enabled. Its 200 warmup and five
sample checksums match; its timings replace no acceptance result. Graal/JVMCI
inlines step/value, the long-to-wide construction and wide comparison.

The final specialized method's 736 machine-code bytes were extracted without
gaps and decoded with objdump. The shown iteration body has no indirect
dynamic call, wide-carrier allocation or wide comparison remaining. It retains
checked-add overflow branches and safepoint polling. Native Go reduces to an
add/increment/compare/backedge loop. This makes general checked-reduction and
loop lowering concrete optimization candidates. It is an inference from a
diagnostic code shape, not causal proof of the entire 1.289963x primary gap.
Overflow behavior must remain intact; no unchecked benchmark shortcut is
licensed by the bounded input used here. Raw logs, decoded bytes/disassembly
and command/affinity metadata are retained in the source manifest.
