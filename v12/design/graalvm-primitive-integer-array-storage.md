# Primitive integer Array storage

Date: 2026-10-26
Status: partial v12; correctness and both full performance series archived.
Full v12 and universal warmed 1.02 native Go parity remain unmet.

## Representation

Array backing storage now follows primitive integer width: byte[], short[] and
int[] for 8-, 16- and 32-bit integers, including 32-bit Unicode scalars.
Signed and unsigned 64-bit integers retain long[]. Scalar parameters, results
and fields retain their existing long carrier. Loads sign-extend then mask
unsigned values; stores narrow only values whose primitive type has already
been checked. Float, boolean, wide-integer and nominal reference storage retain
their existing representations.

This is a primitive element rule at the language Array/kernel boundary, not a
named stdlib container optimization. No HashMap, collection or user nominal
type receives a new lowering rule. Clone, reserve, growth, slice, iteration,
aliasing and option-returning reads use the shared Array implementation.

A shared backing-array constructor permits a kernel producer to transfer a
fresh buffer. UTF-8 encoding adopts the fresh byte[] returned by the JDK and
avoids both allocating a long[] and widening every byte. UTF-8 decoding reads
the byte[] with its logical length, including when capacity contains stale or
malformed bytes. It retains strict validation and error byte offsets. Created
Strings remain immutable snapshots when either source or exported bytes change.
The bridge contract is spec 6.12.0. No normative spec, AST/parser, kernel source
or stdlib source changed.

## Rejected approach

Two direct long[] decoder prototypes passed 89,141 JDK oracle inputs, including
malformed sequences and exact byte offsets. Their small mixed-input gains were
outweighed by large ASCII regressions of 45% and 227%. Neither was retained in
production. Source, classes, all samples and commands are preserved under
2026-10-26-graal-utf8-storage-pilot; its source snapshot is
/var/tmp/able-graal-utf8-storage-pilot-source.

## Correctness and open reference differences

The JVM short suite passes (60.908s aggregate), as do vet and both full strict
Go interpreter suites (105.069s tree, 104.429s bytecode). The new shared integer
Array fixture covers all signed/unsigned widths through 64 bits and preserves
limits through aliases, mutation, copying, reserve, growth, slice and iteration.
The final fixture uses canonical i32 kernel arguments; targeted strict Go/JVM
checks pass after that test-only correction. The preceding full-suite results
remain recorded, and the compiler binary is unchanged. JVM tests also cover
Unicode scalars and String snapshots with stale malformed
bytes beyond logical length. The strict UTF-8 oracle checks 89,141 inputs through
both the full-buffer and logical-prefix APIs, including mutation after decode.

Three-run corpora: 251/365 selected; 287/365 frozen/corrected canonical. All 364
preceding fixture inputs and passes remain. The repository wrapper validates
365 seeded entries, then retains its historical evidence-ledger failure before
Go suites. All 227 numbered spec headings still need full normative review.

The initial new fixture exposed signed-minimum literal rejection in both Go
interpreters. It now constructs those same minimum values arithmetically in
the shared control; the original literal probe remains stronger JVM coverage.
Both preceding and current JVM compilers print all eight expected true lines;
both Go modes raise integer overflow at the first -128_i8 literal.

Sparse and out-of-range raw integer slots remain an existing discrepancy:
both JVM compilers print 0,0,5 while both Go interpreters print nil,nil,5.
Initialized-value storage tests do not resolve that language/kernel question.
Preserve the exact probe and complete the required nil/value representation.
The native Go compiler's strict shared-fixture build still requests eight
fallbacks for integer literal type mismatches. A CLI build with stdlib
precompilation disabled reaches generated Go compilation, which fails because
the legal source variable copy shadows emitted calls to Go's builtin copy.
Both failures remain explicit. Initial controls used i64 kernel arguments;
the final fixture uses canonical i32 arguments without changing its element
limits, copy variable or expected output. Initial source, reports and failed
commands remain retained.

## Measurements so far

The first complete 39-row comparison retains the preceding protocol: five
alternating cohorts, 50 excluded warmups and ten timed samples. Current passes
17/39; its paired preceding compiler passes 16/39 in that run. String is
2.278119x native Go and 1.030046x the preceding compiler. No new pass is claimed
for a workload whose emitted hot code is unchanged.

Platform-thread allocation diagnostics show String dropping from 136 to 96
bytes per step. That diagnostic is separate from the virtual-thread primary
scorecard. Follow-up virtual-thread measurements with 100 and 200 warmups show
materially faster current execution, while the original short measurement
windows are sensitive to periodic pauses. The 200-warmup, 100-sample String
control averages 1.369ms current, 1.750ms preceding and 0.671ms native Go.
All samples, including pauses, remain in the reports.

The complete matched 200/100 comparison passes **14/39** for both current and
preceding compilers; **25 cases miss**. String is **2.080073x Go** and
**0.847078x the preceding compiler**, about 15.3% faster. The longer protocol
retains 117,000 warmup and 58,500 timed checksum checks. It uses every sample,
including regular GC costs. Initial 50/10 results remain a separate series;
its apparent passes do not replace the stronger result.

GC traces confirm periodic young collections in the short String windows.
The longer window reduces their sampling-phase bias. No collector option,
benchmark source, native algorithm or expected checksum changed. Source/artifact
hashes, commands, source programs, native controls and helper caches are retained
in 34 benchmark directories (404 files). The final signature-only fixture
correction happened after timing; the measured compiler and all 39 benchmark
inputs remain identical. Three-run corpora were rerun on the final fixture.
Native application parity and full language coverage remain unestablished.

The full longer scorecard is retained below; the limit is 1.0200x.

| Kernel | Current / Go | Current / preceding JVM |
|---|---:|---:|
| `arithmetic` | 1.0219x | 0.9948x |
| `array` | 1.7532x | 1.0211x |
| `text` | 0.3002x | 1.0108x |
| `bool_array` | 0.8410x | 1.0002x |
| `text_array` | 1.1934x | 1.0256x |
| `wide_array` | 1.5891x | 0.9646x |
| `float_arithmetic` | 1.5194x | 1.0062x |
| `wide_bool_array` | 0.7545x | 0.9985x |
| `wide_text_array` | 1.3568x | 1.0007x |
| `spawn_roundtrip` | 0.0014x | 1.0225x |
| `spawn_yield` | 0.0376x | 1.0655x |
| `spawn_handoff` | 1.9603x | 1.0915x |
| `interface_values` | 0.8869x | 1.0130x |
| `wide_integer` | 0.1965x | 0.9452x |
| `wide_integer_division` | 0.8872x | 0.9954x |
| `interface_composition` | 0.0420x | 0.9584x |
| `array_method_fold` | 0.8836x | 0.9916x |
| `ufcs_pattern` | 1.5630x | 0.9971x |
| `union_payload` | 1.1274x | 1.0045x |
| `function_overloads` | 1.9078x | 0.9934x |
| `partial_callables` | 0.9352x | 0.9999x |
| `pipe_calls` | 1.1297x | 1.0040x |
| `generator_linear` | 1.2002x | 0.9754x |
| `generator_callback` | 0.2037x | 1.0667x |
| `union_interfaces` | 1.6663x | 0.9801x |
| `named_implementations` | 2.1254x | 0.9760x |
| `qualified_composites` | 1.1840x | 0.9844x |
| `operator_protocols` | 1.2633x | 1.0091x |
| `inherited_implementations` | 2.1251x | 0.9985x |
| `index_protocols` | 1.4291x | 1.0255x |
| `module_reexports` | 1.3801x | 0.9826x |
| `generic_result_context` | 1.8830x | 0.9804x |
| `outcome_unions` | 1.8174x | 1.0118x |
| `method_result_context` | 1.9573x | 1.0059x |
| `primitive_string_source` | 2.0801x | 0.8471x |
| `generic_default_constraints` | 1.8917x | 0.9804x |
| `generic_static_factories` | 1.8061x | 1.0016x |
| `hash_kernel` | 0.1938x | 1.0219x |
| `map_literal` | 0.3813x | 0.9878x |

Compiler: /var/tmp/ablegraal-v12-packed-integers-final
SHA-256: f6fea32ae2d4a74514e0745fb707b3acd125b80052fb4d56457813a611006c46
Evidence prefix: 2026-10-26-graal-packed-integers.

## Remaining work

Resolve raw-slot nil semantics and complete primitive/kernel ABI validation.
Profile the remaining String and checked arithmetic costs before choosing
another optimization. Runtime heterogeneous proof dispatch, dependent contexts,
backward inference, iterator-only spreads, capability capture/propagation,
PersistentQueue/List, host/IO and general dynamic values/types remain open.
