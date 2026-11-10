# Dynamic nil/void checkpoint

Nil/void dynamic arguments, contextual results, primitive formatting and direct
truth consumers now use semantic ABI tags and cold link adapters. Void coercion
discards a produced value, as section 4.2 requires; nil remains distinct.
Full v12 and universal warmed execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-dynamic-absence-closed`, SHA-256
`f436a279c932ac81a8ab258d58ccd663a87109951876c06defac846581e0dea5`. Its candidate is identical.
Source snapshot: `/var/tmp/able-graal-dynamic-absence-final-source`.
The source manifest binds matching compiler/reference rebuilds, dependencies,
raw trials and preceding immutable checkpoint artifacts.

## Correctness

Nil has explicit metadata despite its Object carrier. Unit uses the existing
singleton; the complete runtime manifest now includes its class before hashing,
preserving identity through dynamic loaders. Primitive parameter/result discard
adapters evaluate their source once. Void cannot satisfy a nil assertion.
Formatting and direct condition/negation consumers follow each newly linked
primitive result without forcing an integer result. Stable calls retain typed
targets and no per-call reflection, symbol lookup or new scalar carrier.

The Go common coercion helper now discards for void parameters and typed
bindings. Exact typed match patterns remain distinct: nil must not match void.
The rejected broad-coercion reference trial reproduces exactly. The old
cancellation fixture raced a completed task against cancel; its revised task
waits cooperatively for cancellation, preserving its error oracle under both
schedulers. Both Go modes pass 20 repetitions. No future runtime code changes.

Tests cover exact nil/void calls and identity, inferred nil, mixed arguments,
once-only effects, void coercion, nil assertions, warmed mismatch/recovery,
formatting, truth and negation. A cross-thread oracle preserves exact 15,000
void effects per absence phase; the preceding scalar oracle retains every
phase and its exact 40,000 effects. The same final semantic fixture agrees
across all three checked CLIs. Raw Go void-rendering differences remain
recorded; the semantic fixture avoids asserting an unspecified shared spelling.

Full JVM short passes in 257.219s, final focused checks in 11.312s, full Go
packages in 94.485s / 93.531s, and vet passes. The fresh root wrapper still fails
its existing performance-ledger assertion after 395 seeded fixtures. Early
invalid expectations/invocation flags, the broad match regression and the
cancellation race are retained, together with their final corrections.
Native toolchain/resource and canonical library inputs remain unchanged.

Ported conformance is 350/395 and compiler-only is 342/395, preserving all 394
previous fixture inputs and respective passes with no compiler panic. Eighteen
ported compile failures, six output mismatches and 21 diagnostic/setup cases
remain. All 227 numbered headings still need normative review. No parser,
AST schema, normative spec or canonical library change is made.

## Warmed performance

The complete quiet window passes 47/56 means at <=1.02x native Go, with
9 misses and no benchmark failures. All 120,000 excluded warmup and
105,000 timed checksums match. No independent checks/builds run concurrently.
The preceding 55 workloads, sources, native controls, harnesses, flags, CPU
budget/affinity and sample counts are unchanged. Await retains its longer
1000-warmup/5000-sample budget. Initial installation/compilation and warmup
remain separate. Every miss and cohort is retained.

The new nil/void transport pilot averages 0.141837x Go:
0.040336ms Able and 0.284380ms Go per million operations.
Its cohort ratios are 0.144535, 0.144048, 0.136288, 0.140843, 0.144036.
Native Go uses ordinary functions, a nil pointer and an empty unit value,
including explicit discard conversion. Both optimizers may inline/eliminate
identity and discard work. This measures this boundary/reduction, not general
application parity or arbitrary dynamic values. The one-warmup smoke remains
diagnostic. There are 0 classification changes among preceding
55 workloads; the raw audit retains each without replacing trials.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.646265 | 1.633669 | 0.617349 | pass |
| array / frontier | 1.345630 | 0.268945 | 0.199865 | pass |
| text / frontier | 10.156765 | 3.328388 | 0.327702 | pass |
| bool_array / frontier | 3.529913 | 2.565596 | 0.726816 | pass |
| text_array / frontier | 3.083403 | 3.450691 | 1.119118 | performance_miss |
| wide_array / frontier | 5.502510 | 2.579996 | 0.468876 | pass |
| float_arithmetic / frontier | 1.137170 | 1.574915 | 1.384943 | performance_miss |
| wide_bool_array / frontier | 1.996668 | 1.088355 | 0.545086 | pass |
| wide_text_array / frontier | 3.993322 | 4.753096 | 1.190261 | performance_miss |
| spawn_roundtrip / frontier | 3.555740 | 0.010712 | 0.003012 | pass |
| spawn_yield / frontier | 4.377148 | 0.164991 | 0.037694 | pass |
| spawn_handoff / frontier | 4.024177 | 5.355334 | 1.330790 | performance_miss |
| interface_values / frontier | 1.076280 | 0.062907 | 0.058448 | pass |
| wide_integer / frontier | 3.573077 | 0.084390 | 0.023618 | pass |
| wide_integer_division / frontier | 3.710003 | 3.507956 | 0.945540 | pass |
| interface_composition / frontier | 11.727737 | 0.056894 | 0.004851 | pass |
| array_method_fold / frontier | 1.546172 | 0.096952 | 0.062705 | pass |
| ufcs_pattern / frontier | 0.586473 | 0.842198 | 1.436040 | performance_miss |
| union_payload / frontier | 1.139882 | 0.765686 | 0.671724 | pass |
| function_overloads / frontier | 0.885795 | 0.080612 | 0.091006 | pass |
| partial_callables / frontier | 2.867111 | 0.205168 | 0.071559 | pass |
| pipe_calls / frontier | 1.289910 | 0.116794 | 0.090544 | pass |
| generator_linear / frontier | 0.013701 | 0.005848 | 0.426831 | pass |
| generator_callback / frontier | 0.084556 | 0.010539 | 0.124643 | pass |
| union_interfaces / frontier | 0.644191 | 0.156298 | 0.242627 | pass |
| named_implementations / frontier | 0.599956 | 0.118443 | 0.197420 | pass |
| qualified_composites / frontier | 0.563097 | 0.073729 | 0.130935 | pass |
| operator_protocols / frontier | 1.732072 | 1.172008 | 0.676651 | pass |
| inherited_implementations / frontier | 0.447067 | 0.091204 | 0.204004 | pass |
| index_protocols / frontier | 1.236243 | 0.956045 | 0.773347 | pass |
| module_reexports / frontier | 0.450816 | 0.040487 | 0.089808 | pass |
| generic_result_context / frontier | 0.444137 | 0.045651 | 0.102785 | pass |
| outcome_unions / frontier | 0.604933 | 0.842487 | 1.392694 | performance_miss |
| method_result_context / frontier | 0.442272 | 0.045168 | 0.102128 | pass |
| primitive_string_source / frontier | 0.664836 | 0.551736 | 0.829883 | pass |
| generic_default_constraints / frontier | 0.448164 | 0.109171 | 0.243596 | pass |
| generic_static_factories / frontier | 0.441961 | 0.071806 | 0.162472 | pass |
| hash_kernel / frontier | 0.755308 | 0.178750 | 0.236659 | pass |
| map_literal / frontier | 0.147831 | 0.032119 | 0.217270 | pass |
| recursive_quicksort / frontier | 1.963837 | 2.499379 | 1.272702 | performance_miss |
| generic_closures / frontier | 1.617788 | 1.051284 | 0.649828 | pass |
| poly_closure_values / frontier | 6.745068 | 1.296237 | 0.192176 | pass |
| await_protocol / frontier | 0.184529 | 0.185453 | 1.005006 | pass |
| float_literal_context / frontier | 1.465504 | 0.507128 | 0.346043 | pass |
| dynamic_scalar_context / mixed-scalars | 1.632329 | 2.153573 | 1.319325 | performance_miss |
| dynamic_scalar_context / source-backed | 1.647611 | 2.175635 | 1.320478 | performance_miss |
| union_struct_patterns / closed-struct | 1.433120 | 1.011166 | 0.705570 | pass |
| open_struct_fields / open-struct | 1.433361 | 1.029995 | 0.718587 | pass |
| raw_kernel_channels / raw-kernel | 3.036263 | 2.894315 | 0.953249 | pass |
| constructor_interfaces / constructors | 0.443348 | 0.045973 | 0.103696 | pass |
| os_environment / environment | 30.311894 | 26.736836 | 0.882058 | pass |
| filesystem_metadata / metadata | 5.802485 | 5.682195 | 0.979269 | pass |
| dynamic_integer_results / integer-results | 15.551296 | 7.271554 | 0.467585 | pass |
| dynamic_typed_integers / typed-integers | 0.306541 | 0.040702 | 0.132779 | pass |
| dynamic_wide_integers / wide-integers | 0.287963 | 0.040217 | 0.139660 | pass |
| dynamic_absence / absence | 0.284380 | 0.040336 | 0.141837 | pass |

## Evidence and remaining work

[Source manifest](2026-10-28-graal-dynamic-absence-values-source-manifest.json),
[raw performance summary](2026-10-28-graal-dynamic-absence-values-performance-summary.json),
[input audit](2026-10-28-graal-dynamic-absence-values-performance-input-audit.json),
[ported conformance](2026-10-28-graal-dynamic-absence-values-canonical1.json), and
[implementation notes](../../design/graalvm-dynamic-absence-values.md).

Complete nominal/erased dynamic values, outcomes/interfaces/callbacks, general
result inference and contextual arguments, general eval values, overloads,
untyped rebinding, lifecycle/host gaps, remaining conformance failures and
normative review. Uncontextualized dynamic results still choose the existing
i64 lane. Operand-returning dynamic logical expressions remain incomplete.
Preserve nominal identity for legacy concurrency fixtures and implement the
missing canonical Ratio protocol in source rather than a named compiler path.
The indexed-write result decision is pending. Full v12 and universal warmed
1.02x native Go remain unmet.
