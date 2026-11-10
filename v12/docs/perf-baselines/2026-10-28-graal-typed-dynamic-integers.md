# Typed dynamic integer and character boundary checkpoint

The JVM compiler now supports typed long-carried integer/character dynamic
arguments and results, with cold semantic type validation and safe widening.
Full v12 and universal warmed execution within 1.02x equivalent native Go
remain unmet.

Compiler: `/var/tmp/ablegraal-v12-typed-scalars-closed`, SHA-256
`d559f26748c068715d5fb0327388bda8488bf87ae388f7585774cd61e535bb97`. Its candidate is identical.
Source snapshot: `/var/tmp/able-graal-typed-scalars-final-source`.
The linked source manifest binds compiler/reference reproductions, dependencies,
raw data, failed attempts and previous immutable artifacts.

## Correctness and scope

All nine integer/character lanes pass exact-type argument/result tests at their
limits. Formatting, interpolation, discard, safe integer widening, same-carrier
redefinition, argument effects and invalid conversions have focused coverage.
The cross-thread oracle includes typed i32/u64/char targets and retains its
exact void-effect count. Stable successful calls remain primitive MethodHandles;
no new per-call metadata parse, reflection, argument array or boxing is added.

The complete JVM short suite passes in 202.662s; focused checks pass in 13.691s;
vet passes. Initial old i32-to-i64 rejection and unsupported-u64-argument
assertion failures remain recorded. Their replacements require valid widening,
all exact lanes, unsafe-conversion rejection and unsupported i128/u128 guards.

Ported conformance remains 349/394. Compiler-only conformance on the frozen OS
library remains 341/394. Every preceding fixture input and pass is preserved;
there are no compiler panics. Eighteen ported compile failures, six output
mismatches and 21 unverified diagnostic/setup cases remain. All 227 numbered
headings still need normative review; fixture counts are not full-spec proof.

Both checked Go modes agree on nine positive exact-type examples and safe
widening. Negative probes reveal existing reference gaps: some narrowing/sign
conversions accept value-fitting numbers, while some mismatches bypass Able
rescue as fatal host diagnostics. These are recorded differences, not parity
passes. The JVM preserves the explicit normative boundary error requirement.
Reference/stdlib sources remain unchanged (1326 reference files, 155 library
inputs); preceding strict checks are retained by audit. The fresh root wrapper
still fails its existing performance-ledger test after 394 seeded fixtures.
The Linux native resource/toolchain inputs match the preceding reproduced
kernel byte for byte. Existing Linux/platform limitations remain documented.

## Warmed performance

The quiet whole window passes 33/54 workload means at <=1.02x native Go,
with 21 misses and no failed benchmarks. All 116,000 excluded warmup and
103,000 timed checksums match. No independent build/test jobs overlap the window.
Launch, source compilation/installation and recorded warmup remain separate
from execution timing. JVM flags, CPU affinity/budget and sampling budgets
remain unchanged, including await's 1000 warmups/5000 samples per process.

All preceding 53 workloads remain, with 52 comparison input sets unchanged.
The integer-formatting native control intentionally changes: review found a
redundant range guard around an Able wrapping integer cast (section 6.3.5 N2).
The new typed pilot had the same diagnostic-control mistake. Both corrected
Go controls use native bit-pattern casts. Original sources, whole trials and
the one-warmup smoke remain retained; the smoke is not acceptance evidence.
The input audit identifies the exact changes. No Able workload, checksum,
iteration count, timing harness or sampling budget was changed.

The corrected formatting pilot averages 0.455944x Go.
The new typed u32 argument/result pilot averages 1.250060x Go:
0.382338ms Able versus 0.305856ms Go
per million operations. Its cohort ratios are
1.257590, 1.236546, 1.319341, 1.205715, 1.230807.
There are 0 pass/miss classification changes among the
preceding workloads; the raw audit records each one. A whole-window mean or
an isolated pilot never establishes application-level or universal parity.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.628192 | 2.142807 | 0.815316 | pass |
| array / frontier | 1.362327 | 1.125643 | 0.826265 | pass |
| text / frontier | 10.353971 | 3.388427 | 0.327259 | pass |
| bool_array / frontier | 3.532696 | 2.656895 | 0.752087 | pass |
| text_array / frontier | 3.086473 | 3.406899 | 1.103816 | performance_miss |
| wide_array / frontier | 5.563147 | 2.788337 | 0.501216 | pass |
| float_arithmetic / frontier | 1.138924 | 1.523728 | 1.337866 | performance_miss |
| wide_bool_array / frontier | 1.979541 | 1.221818 | 0.617223 | pass |
| wide_text_array / frontier | 3.946565 | 4.482000 | 1.135671 | performance_miss |
| spawn_roundtrip / frontier | 3.519084 | 0.014616 | 0.004153 | pass |
| spawn_yield / frontier | 4.296582 | 0.171108 | 0.039824 | pass |
| spawn_handoff / frontier | 4.081420 | 5.317045 | 1.302744 | performance_miss |
| interface_values / frontier | 1.022268 | 0.516742 | 0.505485 | pass |
| wide_integer / frontier | 3.594653 | 0.694722 | 0.193265 | pass |
| wide_integer_division / frontier | 3.688994 | 3.528150 | 0.956399 | pass |
| interface_composition / frontier | 11.896425 | 0.446835 | 0.037560 | pass |
| array_method_fold / frontier | 1.552998 | 0.787750 | 0.507245 | pass |
| ufcs_pattern / frontier | 0.582523 | 0.856448 | 1.470237 | performance_miss |
| union_payload / frontier | 1.133200 | 0.847646 | 0.748011 | pass |
| function_overloads / frontier | 0.880123 | 0.949886 | 1.079265 | performance_miss |
| partial_callables / frontier | 2.785574 | 1.284313 | 0.461059 | pass |
| pipe_calls / frontier | 1.291030 | 0.791736 | 0.613259 | pass |
| generator_linear / frontier | 0.014194 | 0.011612 | 0.818137 | pass |
| generator_callback / frontier | 0.085580 | 0.016075 | 0.187831 | pass |
| union_interfaces / frontier | 0.642515 | 0.682645 | 1.062458 | performance_miss |
| named_implementations / frontier | 0.611300 | 0.773379 | 1.265138 | performance_miss |
| qualified_composites / frontier | 0.563460 | 0.535322 | 0.950062 | pass |
| operator_protocols / frontier | 1.722413 | 1.415313 | 0.821703 | pass |
| inherited_implementations / frontier | 0.451819 | 0.645459 | 1.428580 | performance_miss |
| index_protocols / frontier | 1.236259 | 1.039203 | 0.840603 | pass |
| module_reexports / frontier | 0.448814 | 0.526341 | 1.172737 | performance_miss |
| generic_result_context / frontier | 0.441713 | 0.534492 | 1.210044 | performance_miss |
| outcome_unions / frontier | 0.662396 | 1.038262 | 1.567434 | performance_miss |
| method_result_context / frontier | 0.442468 | 0.612332 | 1.383900 | performance_miss |
| primitive_string_source / frontier | 0.667325 | 0.540986 | 0.810679 | pass |
| generic_default_constraints / frontier | 0.443882 | 0.628994 | 1.417029 | performance_miss |
| generic_static_factories / frontier | 0.445701 | 0.633342 | 1.421003 | performance_miss |
| hash_kernel / frontier | 0.748499 | 0.175733 | 0.234780 | pass |
| map_literal / frontier | 0.148472 | 0.032378 | 0.218078 | pass |
| recursive_quicksort / frontier | 1.949270 | 2.495103 | 1.280019 | performance_miss |
| generic_closures / frontier | 1.654426 | 1.201838 | 0.726438 | pass |
| poly_closure_values / frontier | 6.784443 | 1.389030 | 0.204737 | pass |
| await_protocol / frontier | 0.183176 | 0.192003 | 1.048184 | performance_miss |
| float_literal_context / frontier | 1.466453 | 1.754817 | 1.196640 | performance_miss |
| dynamic_scalar_context / mixed-scalars | 1.634419 | 2.398484 | 1.467485 | performance_miss |
| dynamic_scalar_context / source-backed | 1.686335 | 2.369105 | 1.404884 | performance_miss |
| union_struct_patterns / closed-struct | 1.457990 | 1.190157 | 0.816300 | pass |
| open_struct_fields / open-struct | 1.430531 | 1.139400 | 0.796487 | pass |
| raw_kernel_channels / raw-kernel | 3.051971 | 3.066650 | 1.004809 | pass |
| constructor_interfaces / constructors | 0.443703 | 0.375117 | 0.845423 | pass |
| os_environment / environment | 29.737535 | 26.559504 | 0.893131 | pass |
| filesystem_metadata / metadata | 5.778761 | 5.677682 | 0.982508 | pass |
| dynamic_integer_results / integer-results | 15.445862 | 7.042442 | 0.455944 | pass |
| dynamic_typed_integers / typed-integers | 0.305856 | 0.382338 | 1.250060 | performance_miss |

## Evidence and next work

[Source manifest](2026-10-28-graal-typed-dynamic-integers-source-manifest.json),
[raw timing summary](2026-10-28-graal-typed-dynamic-integers-performance-summary.json),
[input audit](2026-10-28-graal-typed-dynamic-integers-performance-input-audit.json),
[ported conformance](2026-10-28-graal-typed-dynamic-integers-canonical1.json), and
[implementation notes](../../design/graalvm-typed-dynamic-integers.md).

Complete wide/nominal/erased dynamic values, nil/unit and general inference,
untyped rebinding, concurrency observables, the remaining conformance failures
and normative review. Profile retained speed misses before selecting a general
lowering/runtime correction. The indexed-write result question remains pending.

The diagnostic JIT trace shows Graal/JVMCI inlining the dynamic step/value and
integer wrapping helpers. Generated bytecode retains checked accumulation and
a cooperative polling site. Early C1 inlining failures are followed by Graal
inlining, so they do not establish a persistent call barrier. This unpinned,
instrumented diagnostic is not an acceptance comparison and replaces no
primary sample. An assembly-level, affinity-matched root cause remains open.
