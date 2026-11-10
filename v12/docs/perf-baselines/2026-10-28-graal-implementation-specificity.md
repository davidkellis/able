# Overlapping interface implementation checkpoint

The JVM compiler now selects overlapping interface implementations using
declaration patterns under v12 section 10.2.5. The existing specificity and
named-override fixture passes without changing its source or oracle.
Full v12 and universal warmed execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-impl-specificity-closed`, SHA-256
`f4a94403a7ce5c7ec68c61b1a5aba2452dadc3bb6b7a5bd8868360ccfb43e2ca`. Source snapshot:
`/var/tmp/able-graal-impl-specificity-final-source`.
The source manifest binds matching compiler/reference/rejected-trial rebuilds,
dependencies, raw reports and the preceding immutable checkpoint.

## Correctness

Retain distinct dictionaries instead of rejecting a second method eagerly.
Freeze target patterns, obligations and variable correlations before receiver
substitution. Compare concrete/generic targets, inherited constraint strength,
closed union subsets and more-instantiated generic arguments. Resolve each
interface before the ordinary callable pool, including protocol operators,
generic discovery, defaults and upcasts. Named/private/captured evidence keeps
its identity. Static selection retains ordinary direct JVM calls and views;
no runtime candidate scan is added.

Tests cover the existing fixture, members, generic defaults and overrides,
operators, partial constructors, renamed impl parameters, aliases, constrained
functions, existential views, imported captured dictionaries, repeated type
variables, incomparable constraints/argument positions and exhaustive candidate
diagnostics. The first full JVM run rejected candidate `4cbb6ca9adad81357b46bf47cb2a827fac2afd2b404f33594ade861c7c7f3578`:
an eager interface re-instantiation lost a fresh caller's argument proof.
Physical/alias pattern binding now observes the captured arguments directly.
Retain that failure and its exactly reconstructed compiler separately.

Final JVM short passes in 255.998s, focused checks in 3.566s, full strict Go
packages in 141.008s / 131.866s, and vet passes. The fresh root wrapper still fails
its existing performance-ledger assertion. No reference, parser, AST schema,
normative spec, fixture or canonical library source changes are made.
Native resource/toolchain inputs match the preceding exact reproduction.

Ported conformance is 351/395 and compiler-only is 343/395. All 395 preceding
fixture input hashes and every preceding pass are preserved, with no compiler
panic. Seventeen ported compile errors, six output mismatches, 21 unverified
diagnostic/setup cases and all 227 normative-heading reviews remain.

The protocol/explicit-generic-method probe agrees across both checked Go modes
and the JVM. Three additional probes expose retained reference differences:
inherited constraint selection and repeated variables are rejected by the Go
checker, and the partial-constructor generic member fails at Go runtime.
These are recorded differences, not cross-runtime parity passes. Neither
spec relaxation nor Go production changes are used to hide them.

## Warmed performance

The complete quiet window passes 46/56 means at <=1.02x native Go, with
10 speed misses and no benchmark failures. All 120,000 excluded warmup
and 105,000 timed checksums match. No independent checks/builds overlap the
window. Every preceding workload, source, native control, harness, oracle,
flag, affinity and sample budget is unchanged. Await retains its longer
1000-warmup/5000-sample budget. Installation/compilation and initial warmup
are excluded from these steady measurements. All raw cohorts and misses are
retained. There are 1 pass/miss changes; they do not establish
causal improvements or regressions without separate investigation.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.619624 | 1.634177 | 0.623821 | pass |
| array / frontier | 1.360240 | 0.262034 | 0.192638 | pass |
| text / frontier | 10.322569 | 3.352986 | 0.324821 | pass |
| bool_array / frontier | 3.524657 | 2.551691 | 0.723954 | pass |
| text_array / frontier | 3.097129 | 3.347013 | 1.080682 | performance_miss |
| wide_array / frontier | 5.539575 | 2.563557 | 0.462771 | pass |
| float_arithmetic / frontier | 1.145696 | 1.573966 | 1.373808 | performance_miss |
| wide_bool_array / frontier | 1.997129 | 1.085250 | 0.543405 | pass |
| wide_text_array / frontier | 3.990554 | 4.818278 | 1.207421 | performance_miss |
| spawn_roundtrip / frontier | 3.525678 | 0.010704 | 0.003036 | pass |
| spawn_yield / frontier | 4.335003 | 0.178323 | 0.041136 | pass |
| spawn_handoff / frontier | 4.066753 | 4.755680 | 1.169405 | performance_miss |
| interface_values / frontier | 1.010646 | 0.062221 | 0.061566 | pass |
| wide_integer / frontier | 3.551684 | 0.084145 | 0.023692 | pass |
| wide_integer_division / frontier | 3.692930 | 3.463663 | 0.937917 | pass |
| interface_composition / frontier | 11.747154 | 0.057405 | 0.004887 | pass |
| array_method_fold / frontier | 1.549533 | 0.101955 | 0.065797 | pass |
| ufcs_pattern / frontier | 0.581682 | 0.808452 | 1.389852 | performance_miss |
| union_payload / frontier | 1.135116 | 0.841085 | 0.740969 | pass |
| function_overloads / frontier | 0.881914 | 0.079285 | 0.089902 | pass |
| partial_callables / frontier | 2.798082 | 0.220010 | 0.078629 | pass |
| pipe_calls / frontier | 1.296115 | 0.115142 | 0.088836 | pass |
| generator_linear / frontier | 0.016562 | 0.007075 | 0.427153 | pass |
| generator_callback / frontier | 0.084932 | 0.010573 | 0.124490 | pass |
| union_interfaces / frontier | 0.657362 | 0.157572 | 0.239704 | pass |
| named_implementations / frontier | 0.597406 | 0.118692 | 0.198678 | pass |
| qualified_composites / frontier | 0.565699 | 0.074523 | 0.131735 | pass |
| operator_protocols / frontier | 1.717713 | 1.152393 | 0.670888 | pass |
| inherited_implementations / frontier | 0.445559 | 0.093230 | 0.209244 | pass |
| index_protocols / frontier | 1.236070 | 0.967116 | 0.782412 | pass |
| module_reexports / frontier | 0.442505 | 0.040110 | 0.090643 | pass |
| generic_result_context / frontier | 0.444331 | 0.045333 | 0.102026 | pass |
| outcome_unions / frontier | 0.606122 | 0.853333 | 1.407855 | performance_miss |
| method_result_context / frontier | 0.448818 | 0.044536 | 0.099229 | pass |
| primitive_string_source / frontier | 0.666150 | 0.552458 | 0.829330 | pass |
| generic_default_constraints / frontier | 0.439422 | 0.107184 | 0.243920 | pass |
| generic_static_factories / frontier | 0.443128 | 0.071851 | 0.162145 | pass |
| hash_kernel / frontier | 0.759334 | 0.190042 | 0.250274 | pass |
| map_literal / frontier | 0.147184 | 0.032412 | 0.220214 | pass |
| recursive_quicksort / frontier | 1.963200 | 2.567405 | 1.307766 | performance_miss |
| generic_closures / frontier | 1.628855 | 1.051246 | 0.645389 | pass |
| poly_closure_values / frontier | 6.707076 | 1.295524 | 0.193158 | pass |
| await_protocol / frontier | 0.180553 | 0.184638 | 1.022624 | performance_miss |
| float_literal_context / frontier | 1.469237 | 0.513879 | 0.349759 | pass |
| dynamic_scalar_context / mixed-scalars | 1.632981 | 2.176430 | 1.332796 | performance_miss |
| dynamic_scalar_context / source-backed | 1.635361 | 2.129403 | 1.302100 | performance_miss |
| union_struct_patterns / closed-struct | 1.437413 | 1.005026 | 0.699191 | pass |
| open_struct_fields / open-struct | 1.440273 | 1.005673 | 0.698252 | pass |
| raw_kernel_channels / raw-kernel | 3.006400 | 3.026816 | 1.006791 | pass |
| constructor_interfaces / constructors | 0.442067 | 0.045714 | 0.103410 | pass |
| os_environment / environment | 29.218284 | 26.680106 | 0.913130 | pass |
| filesystem_metadata / metadata | 5.726575 | 5.703711 | 0.996007 | pass |
| dynamic_integer_results / integer-results | 15.363401 | 7.134198 | 0.464363 | pass |
| dynamic_typed_integers / typed-integers | 0.306222 | 0.040413 | 0.131972 | pass |
| dynamic_wide_integers / wide-integers | 0.287222 | 0.040539 | 0.141140 | pass |
| dynamic_absence / absence | 0.285981 | 0.040219 | 0.140635 | pass |

## Evidence and remaining work

[Source manifest](2026-10-28-graal-implementation-specificity-source-manifest.json),
[performance summary](2026-10-28-graal-implementation-specificity-performance-summary.json),
[input audit](2026-10-28-graal-implementation-specificity-performance-input-audit.json),
[ported conformance](2026-10-28-graal-implementation-specificity-canonical2.json),
and [implementation notes](../../design/graalvm-implementation-specificity.md).

Complete broader dynamic/erased values, outcomes/interfaces/callbacks, general
result inference/contextual arguments and eval results, remaining host/async
and semantic gaps, reference differences and normative review. Arbitrary
higher-order and variable-containing union-pattern inclusion is not proved
by these tests. Profile each retained performance miss. The indexed-write
result question remains pending. Full v12 and universal 1.02 remain unmet.
