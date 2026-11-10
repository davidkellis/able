# Guarded integer reduction checkpoint

Private i64 reductions in structurally bounded while loops now use a prefix
range proof and runtime guards. In-range additions use primitive arithmetic;
failed guards use ordinary checked addition at the original operation.
All terms still evaluate once, in order, including dynamically redefined calls.
Full v12 and universal warmed execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-checked-reductions-closed`, SHA-256
`a6ffd5d01166f8763f17b5aeb816f20cc3de655ff7ed3913562bef9de8911578`. Its candidate is identical.
Source snapshot: `/var/tmp/able-graal-checked-reductions-final-source`.
The source manifest binds matching compiler/reference rebuilds, dependencies,
raw trials and every preceding immutable checkpoint artifact.

## Correctness and proof limits

The counter, invariant bound and accumulator must be private signed i64 locals.
The strict forward counter advances exactly once per completed iteration, and
each selected accumulator has one direct write. Closure/spawn creation, nested
loops, continue and extra/captured/global writes prevent the proof.
Counter >=0, bound <=2^30, initial sum in [-2^62,2^62-1] and each term in
[-2^32,2^32-1] prove every prefix fits i64. A bad term permanently selects
checked addition before committing that operation. Callee purity and target
stability are not assumed. These are general primitive rules.

Tests cover structural exclusions, independent arbitrary-precision range
checks, both overflow directions, first-invalid-term fallback, initial guard
failure, once-only effects, captures, empty and independent loops, multiple
accumulators, operand prefixes and warmed mid-loop dynamic redefinition.
All three checked CLIs agree on identical overflow, prefix and dynamic examples.
The existing Go checker rejects an empty OverflowError struct pattern against
Error; the equivalent typed pattern preserves the concrete error check in the
shared examples. Early invalid test-source and import-helper failures remain
in the evidence. Final examples use valid syntax and the package compiler.

The full JVM short suite passes in 188.849s, focused checks in 6.877s, and vet
passes. Ported conformance stays 349/394; compiler-only stays 341/394.
All 394 preceding fixture inputs and all respective passes are preserved, with
no compiler panic. Reference and canonical library sources are unchanged;
preceding strict Go suites remain bound by their source audit. The fresh root
wrapper retains its performance-ledger failure after 394 seeded fixtures.
The native resource still matches the preceding exact toolchain reproduction.

Eighteen ported compile failures, six output mismatches and 21 diagnostic/setup
cases remain. The 227 numbered spec headings still need normative review.
No parser, AST, normative spec, shared fixture, canonical library or Go runtime
changes are made. Existing reference/platform gaps remain documented.

## Warmed performance

The quiet whole window passes 46/55 means at <=1.02x native Go, with
9 misses and no benchmark failures. All 118,000 excluded warmup and
104,000 timed checksums match. No independent builds/tests run concurrently.
Every preceding workload, Able/native source, harness, flags, affinity and
budget is preserved, including corrected native cast controls and await's
longer 1000-warmup/5000-sample budget. Launch and dynamic compilation remain
outside execution timing. Every miss and cohort remains visible.

The typed u32 transport pilot averages 0.130697x Go
(0.040092ms Able, 0.306758ms Go per million operations).
The u128 transport pilot averages 0.145351x Go
(0.041639ms Able, 0.286474ms Go per million operations).
These sources allow inlining and identity-work elimination; they demonstrate
these concrete reductions and transport boundaries, not general application
parity or wide-arithmetic throughput. The preliminary pre-reset probes remain
diagnostic. There are 13 pass/miss changes among the same 55 workloads.
The raw audit records improvements and regressions without replacing trials.

A separate CPU-pinned diagnostic decodes all 477 bytes of the final specialized
method. Graal uses AVX-512 `vpaddq` for its main reduction and a scalar
remainder, polling between bounded chunks. All 200 warmup and five sample
checksums match; installation stays separate. This explains this pilot's
generated code on this machine and replaces no primary timing result.
The compiler itself emits ordinary JVM bytecode.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.620896 | 1.641569 | 0.626339 | pass |
| array / frontier | 1.344180 | 0.264570 | 0.196826 | pass |
| text / frontier | 10.156696 | 3.306986 | 0.325597 | pass |
| bool_array / frontier | 3.534463 | 2.569301 | 0.726928 | pass |
| text_array / frontier | 3.081218 | 3.327388 | 1.079894 | performance_miss |
| wide_array / frontier | 5.451852 | 2.534660 | 0.464917 | pass |
| float_arithmetic / frontier | 1.137090 | 1.557889 | 1.370067 | performance_miss |
| wide_bool_array / frontier | 1.991800 | 1.064840 | 0.534612 | pass |
| wide_text_array / frontier | 3.980938 | 5.519450 | 1.386470 | performance_miss |
| spawn_roundtrip / frontier | 3.581423 | 0.010844 | 0.003028 | pass |
| spawn_yield / frontier | 4.281281 | 0.162138 | 0.037871 | pass |
| spawn_handoff / frontier | 4.028314 | 5.323890 | 1.321617 | performance_miss |
| interface_values / frontier | 1.005434 | 0.061902 | 0.061568 | pass |
| wide_integer / frontier | 3.584264 | 0.084939 | 0.023698 | pass |
| wide_integer_division / frontier | 3.695452 | 3.433635 | 0.929152 | pass |
| interface_composition / frontier | 11.710941 | 0.057084 | 0.004874 | pass |
| array_method_fold / frontier | 1.544024 | 0.096230 | 0.062324 | pass |
| ufcs_pattern / frontier | 0.585518 | 0.830921 | 1.419121 | performance_miss |
| union_payload / frontier | 1.135493 | 0.829796 | 0.730781 | pass |
| function_overloads / frontier | 0.893708 | 0.080545 | 0.090124 | pass |
| partial_callables / frontier | 2.825214 | 0.191917 | 0.067930 | pass |
| pipe_calls / frontier | 1.292256 | 0.118889 | 0.092001 | pass |
| generator_linear / frontier | 0.014196 | 0.005886 | 0.414656 | pass |
| generator_callback / frontier | 0.085307 | 0.010572 | 0.123923 | pass |
| union_interfaces / frontier | 0.645453 | 0.162016 | 0.251012 | pass |
| named_implementations / frontier | 0.608429 | 0.122250 | 0.200927 | pass |
| qualified_composites / frontier | 0.562883 | 0.073977 | 0.131425 | pass |
| operator_protocols / frontier | 1.730395 | 1.497177 | 0.865223 | pass |
| inherited_implementations / frontier | 0.452024 | 0.090576 | 0.200379 | pass |
| index_protocols / frontier | 1.239830 | 0.957188 | 0.772032 | pass |
| module_reexports / frontier | 0.444163 | 0.041151 | 0.092648 | pass |
| generic_result_context / frontier | 0.445912 | 0.045786 | 0.102680 | pass |
| outcome_unions / frontier | 0.603573 | 0.863764 | 1.431086 | performance_miss |
| method_result_context / frontier | 0.442413 | 0.045636 | 0.103152 | pass |
| primitive_string_source / frontier | 0.667370 | 0.549704 | 0.823688 | pass |
| generic_default_constraints / frontier | 0.450069 | 0.109768 | 0.243891 | pass |
| generic_static_factories / frontier | 0.443287 | 0.072502 | 0.163556 | pass |
| hash_kernel / frontier | 0.752875 | 0.181413 | 0.240961 | pass |
| map_literal / frontier | 0.148420 | 0.032941 | 0.221946 | pass |
| recursive_quicksort / frontier | 1.945564 | 2.495511 | 1.282667 | performance_miss |
| generic_closures / frontier | 1.609890 | 1.042219 | 0.647385 | pass |
| poly_closure_values / frontier | 6.996734 | 1.307464 | 0.186868 | pass |
| await_protocol / frontier | 0.181923 | 0.185429 | 1.019269 | pass |
| float_literal_context / frontier | 1.482079 | 0.510711 | 0.344591 | pass |
| dynamic_scalar_context / mixed-scalars | 1.632853 | 2.150497 | 1.317018 | performance_miss |
| dynamic_scalar_context / source-backed | 1.645366 | 2.128943 | 1.293903 | performance_miss |
| union_struct_patterns / closed-struct | 1.457681 | 0.985932 | 0.676370 | pass |
| open_struct_fields / open-struct | 1.443391 | 1.000072 | 0.692863 | pass |
| raw_kernel_channels / raw-kernel | 3.033998 | 2.912744 | 0.960035 | pass |
| constructor_interfaces / constructors | 0.442725 | 0.046298 | 0.104576 | pass |
| os_environment / environment | 29.007866 | 26.733472 | 0.921594 | pass |
| filesystem_metadata / metadata | 5.772257 | 5.682760 | 0.984495 | pass |
| dynamic_integer_results / integer-results | 15.408858 | 7.130479 | 0.462752 | pass |
| dynamic_typed_integers / typed-integers | 0.306758 | 0.040092 | 0.130697 | pass |
| dynamic_wide_integers / wide-integers | 0.286474 | 0.041639 | 0.145351 | pass |

## Evidence and remaining work

[Source manifest](2026-10-28-graal-guarded-integer-reductions-source-manifest.json),
[raw performance summary](2026-10-28-graal-guarded-integer-reductions-performance-summary.json),
[input audit](2026-10-28-graal-guarded-integer-reductions-performance-input-audit.json),
[ported conformance](2026-10-28-graal-guarded-integer-reductions-canonical1.json), and
[implementation notes](../../design/graalvm-guarded-integer-reductions.md).

Complete nominal/erased dynamic values, nil/unit, general dynamic inference and
contextual arguments, overloads, untyped rebinding, concurrency observables,
remaining conformance failures and normative review. Profile retained misses
before extending general lowering. Loops outside the proved structure/ranges
retain checked arithmetic. The indexed-write result decision is pending.
Full v12 and universal warmed 1.02x native Go remain unmet.
