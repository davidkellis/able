# Native grapheme boundaries and text-length checkpoint

Native String length/iteration/split now use extended grapheme boundaries.
Private scalar-replaced String arrays retain exact UTF-8 lengths across
literal writes and internal copies. Imported canonical String methods and
erased iterator size remain incomplete. Full v12 and universal warmed
execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-graphemes-closed`, SHA-256
`bbbae8ebd63ba53865edf76fba0eb2737278bdb51397b31e4f37373f44c9602d`. Its probe has identical bytes. Source snapshot:
`/var/tmp/able-graal-graphemes-final-source`.
The manifest binds matching compiler/reference rebuilds, production dependencies,
raw reports, Unicode/license inputs and the preceding immutable checkpoint.

## Correctness

One immutable regex Pattern supplies Unicode extended clusters. Native cursors
own their matchers. Direct/held loops and next() share boundaries, while size()
counts the remaining suffix without consuming the iterator. Empty-delimiter
split uses those boundaries. Grapheme byte snapshots remain independent after
mutation. Dynamic definitions/redefinition use the same compiler and runtime.

The independent Unicode 16 oracle passes all 1,093 published cases through
the actual generated iterator. Each step checks its expected payload and two
non-consuming remaining-size observations, followed by exhaustion/close.
Additional tests cover empty inputs, combining/emoji/flag sequences, byte
snapshots and warmed dynamic redefinition. The original incorrect JVM test
expectation for `e` + combining acute changes from two clusters to one, keeping
the two-scalar assertion. No shared exec fixture/oracle is changed.

The text-array optimization applies only to primitive String literals/copies
whose private array cannot escape. Cache exact UTF-8 sizes in typed locals,
snapshot them with assignment RHS values and consume them only when normal
method lookup selects the intrinsic. Preserve bounds, full-width indexes,
argument order, aliases, captures and source callback effects. Other nominal
types and unknown writes retain general lowering. No global cache or named
container rule is introduced.

Canonical source `count_graphemes`/iterators still contain scalar stubs.
Imported counts/splits can therefore disagree with native clusters, and erased
`Iterator Grapheme` lacks size. Raw checked Go/JVM probes retain these failures;
they are not parity passes. General source segmentation and iterator/interface
completion remain required. No source methods are suppressed by this change.

Final JVM short passes in 277.925s, focused checks in 4.537s, full strict Go
packages in 136.800s / 141.563s, and vet passes. The repository wrapper retains its
existing performance-ledger failure. Reference, parser/AST/spec, exec fixtures,
canonical libraries and native resource/toolchain inputs are unchanged.
Ported conformance remains 351/395 and compiler-only remains 343/395, retaining
all 395 input hashes and every preceding pass with no compiler panic.
Seventeen ported compile errors, six output mismatches, 21 diagnostic/setup
cases and all 227 normative-heading reviews remain.

## Warmed performance

The complete quiet window passes 48/56 means at <=1.02x native Go, with
8 speed misses and no benchmark failures. Every 120,000 excluded warmup
and 105,000 timed checksum matches. No independent tests/builds overlap timing.
All preceding 56 sources, native controls, harnesses, oracles, flags, affinity
and sample budgets are unchanged. Await retains 1000 warmups/5000 samples;
other rows retain 200/100, all with five process cohorts. Initial compilation,
installation and warmup are separate. All cohorts/misses remain visible.

Final text-array ratios are 0.775113x Go and
0.342155x for wide text arrays. The separate paired trial
compares before/current against the same native Go control: 1.085938x to
0.749011x and 1.182972x to 0.340167x respectively. All five cohorts and their
checksums are retained. JFR records repeated `Str.lenBytes` work before the
optimization; it is diagnostic and does not prove exact allocation counts.
There are 4 classification changes in the complete window;
the audit lists each. Unrelated-row timing variation is not a causal speedup.

| Workload / group | Go ms | Able ms | Able / Go | Status |
| --- | ---: | ---: | ---: | --- |
| arithmetic / frontier | 2.642544 | 1.647045 | 0.623280 | pass |
| array / frontier | 1.369986 | 0.272146 | 0.198649 | pass |
| text / frontier | 10.219440 | 3.334665 | 0.326306 | pass |
| bool_array / frontier | 3.575411 | 2.597619 | 0.726523 | pass |
| text_array / frontier | 3.124788 | 2.422063 | 0.775113 | pass |
| wide_array / frontier | 5.541236 | 2.555988 | 0.461267 | pass |
| float_arithmetic / frontier | 1.138962 | 1.569715 | 1.378199 | performance_miss |
| wide_bool_array / frontier | 2.000443 | 1.092704 | 0.546231 | pass |
| wide_text_array / frontier | 3.974822 | 1.360007 | 0.342155 | pass |
| spawn_roundtrip / frontier | 3.509786 | 0.010369 | 0.002954 | pass |
| spawn_yield / frontier | 4.335881 | 0.178086 | 0.041073 | pass |
| spawn_handoff / frontier | 4.043947 | 5.178416 | 1.280535 | performance_miss |
| interface_values / frontier | 1.008736 | 0.061978 | 0.061441 | pass |
| wide_integer / frontier | 3.559040 | 0.083920 | 0.023579 | pass |
| wide_integer_division / frontier | 3.711787 | 3.529489 | 0.950887 | pass |
| interface_composition / frontier | 11.789179 | 0.056817 | 0.004819 | pass |
| array_method_fold / frontier | 1.543804 | 0.096899 | 0.062767 | pass |
| ufcs_pattern / frontier | 0.579969 | 0.822257 | 1.417761 | performance_miss |
| union_payload / frontier | 1.138782 | 0.789897 | 0.693634 | pass |
| function_overloads / frontier | 0.883429 | 0.083516 | 0.094536 | pass |
| partial_callables / frontier | 2.790270 | 0.199009 | 0.071322 | pass |
| pipe_calls / frontier | 1.309638 | 0.117380 | 0.089627 | pass |
| generator_linear / frontier | 0.014039 | 0.006104 | 0.434788 | pass |
| generator_callback / frontier | 0.084920 | 0.010386 | 0.122307 | pass |
| union_interfaces / frontier | 0.644604 | 0.155084 | 0.240588 | pass |
| named_implementations / frontier | 0.599147 | 0.118822 | 0.198319 | pass |
| qualified_composites / frontier | 0.563518 | 0.073929 | 0.131193 | pass |
| operator_protocols / frontier | 1.723040 | 1.139342 | 0.661239 | pass |
| inherited_implementations / frontier | 0.445262 | 0.096786 | 0.217368 | pass |
| index_protocols / frontier | 1.238365 | 0.960050 | 0.775256 | pass |
| module_reexports / frontier | 0.443388 | 0.039756 | 0.089664 | pass |
| generic_result_context / frontier | 0.450166 | 0.047575 | 0.105682 | pass |
| outcome_unions / frontier | 0.605875 | 0.862894 | 1.424211 | performance_miss |
| method_result_context / frontier | 0.443219 | 0.044521 | 0.100449 | pass |
| primitive_string_source / frontier | 0.665561 | 0.532377 | 0.799893 | pass |
| generic_default_constraints / frontier | 0.438598 | 0.107137 | 0.244271 | pass |
| generic_static_factories / frontier | 0.441960 | 0.073062 | 0.165313 | pass |
| hash_kernel / frontier | 0.753141 | 0.178096 | 0.236471 | pass |
| map_literal / frontier | 0.148331 | 0.032360 | 0.218162 | pass |
| recursive_quicksort / frontier | 1.979745 | 2.524418 | 1.275123 | performance_miss |
| generic_closures / frontier | 1.613597 | 1.050012 | 0.650727 | pass |
| poly_closure_values / frontier | 6.717324 | 1.291082 | 0.192202 | pass |
| await_protocol / frontier | 0.181054 | 0.182320 | 1.006991 | pass |
| float_literal_context / frontier | 1.481784 | 0.517670 | 0.349356 | pass |
| dynamic_scalar_context / mixed-scalars | 1.632126 | 2.163032 | 1.325285 | performance_miss |
| dynamic_scalar_context / source-backed | 1.634745 | 2.131809 | 1.304062 | performance_miss |
| union_struct_patterns / closed-struct | 1.433594 | 1.030850 | 0.719067 | pass |
| open_struct_fields / open-struct | 1.431993 | 1.021204 | 0.713135 | pass |
| raw_kernel_channels / raw-kernel | 3.016767 | 3.090169 | 1.024331 | performance_miss |
| constructor_interfaces / constructors | 0.444623 | 0.045361 | 0.102022 | pass |
| os_environment / environment | 28.785615 | 26.679038 | 0.926818 | pass |
| filesystem_metadata / metadata | 5.857250 | 5.726355 | 0.977652 | pass |
| dynamic_integer_results / integer-results | 15.485036 | 7.143027 | 0.461286 | pass |
| dynamic_typed_integers / typed-integers | 0.306422 | 0.039907 | 0.130237 | pass |
| dynamic_wide_integers / wide-integers | 0.287473 | 0.042236 | 0.146920 | pass |
| dynamic_absence / absence | 0.293917 | 0.039900 | 0.135754 | pass |

## Evidence and remaining work

[Source manifest](2026-10-28-graal-native-graphemes-text-lengths-source-manifest.json),
[performance summary](2026-10-28-graal-native-graphemes-text-lengths-performance-summary.json),
[input audit](2026-10-28-graal-native-graphemes-text-lengths-performance-input-audit.json),
[paired trial](2026-10-28-graal-native-graphemes-text-lengths-text-ab.json),
[ported conformance](2026-10-28-graal-native-graphemes-text-lengths-canonical1.json),
and [implementation notes](../../design/graalvm-native-graphemes-text-lengths.md).

Complete canonical source graphemes/iterator size, general dynamic/erased values,
outcomes/interfaces/callbacks, inference/contextual arguments/eval, host/async
and remaining semantic gaps. Profile all retained speed misses and finish the
normative review. The indexed-write result decision remains pending. Native
Unicode cases and these timings establish neither full String conformance nor
universal native-Go parity.
