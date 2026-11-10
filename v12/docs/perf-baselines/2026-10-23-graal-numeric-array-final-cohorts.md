# Numeric lowering and wide local arrays: retained measurements

Date: 2026-10-23. **Full v12 conformance and the 1.02 native Go limit remain unmet.** The independently run exec corpus passes 40/286 fixtures; the numeric/array controls below do not substitute for full language or application coverage.

Five independent alternating cohorts compare the preceding numeric compiler, the retained compiler, and native Go. Each process has 10 warmups and 10 timed runs, with 1,350 verified timed and 1,350 verified warmup results across nine kernels. JVM launch/source compilation/JIT warmup are excluded from steady timing and recorded separately. Native Go has direct calls and may inline; JVM execution uses stable dynamically defined targets. All processes share the recorded CPU affinity and one active processor. Correctness tests completed before timing began.

| Kernel | Go ms | Before ms | Retained ms | Retained / Go | Before / retained |
|---|---:|---:|---:|---:|---:|
| arithmetic | 2.664 | 2.613 | 2.598 | 0.975 | 1.006 |
| array | 1.348 | 2.142 | 2.128 | 1.578 | 1.006 |
| bool_array | 3.535 | 4.690 | 4.659 | 1.318 | 1.007 |
| text_array | 3.092 | 3.647 | 3.547 | 1.147 | 1.028 |
| wide_array | 5.478 | 10.193 | 9.138 | 1.668 | 1.115 |
| wide_bool_array | 1.991 | 6.280 | 2.472 | 1.241 | 2.541 |
| wide_text_array | 3.435 | 4.927 | 4.507 | 1.312 | 1.093 |
| text | 10.134 | 3.378 | 3.416 | 0.337 | 0.989 |
| float_arithmetic | 1.158 | 1.676 | 1.680 | 1.450 | 0.998 |

Retain comparisons for small arrays, JVM tableswitch dispatch for arrays with at least 16 elements, and packed primitive bits for non-escaping bool literals with 16–64 elements. The existing complete use/escape proof still controls eligibility. All array kernels retain zero steady backing allocations. Wider numeric, boolean, and string-reference kernels improve in every paired cohort; the three mechanisms operate on cardinality and primitive representation, without named-container or benchmark-specific rules.

The seven-element boolean row uses comparison dispatch: packed bits at small cardinalities had no repeatable advantage. The earlier all-array tableswitch experiment is rejected because smaller arrays regressed (the boolean kernel took 1.73 times the preceding backend time). Its raw data and the intermediate packed-bit pilot remain separate, unchanged records. These experiments are not the retained artifact.

All four original array rows, both additional wide rows, and float arithmetic still miss the <=1.02 Go limit. Arithmetic and text have faster point estimates, but broad application coverage and formal warmup/uncertainty admission remain open. No aggregate mean can clear these misses.

The current compiler also carries explicit Able ABI metadata for cold dynamic publication. Narrow/unsigned integer signatures cannot impersonate i64 when their JVM descriptors coincide, and generated/private/imported helper methods are excluded from the published entry-package function table. The valid hot path remains the exact method-handle target. Source/runtime-helper compilation, metadata publication, and invalidation costs retain separate measurements.

Validation: short JVM tests pass in 14.096s; the full Go-output/array parity group passes in 55.158s with one explicit unavailable error-message oracle (the corresponding Graal spec-output test still runs). Vet passes. Additional tests visit every index of a wide switched array and all 64 packed bits, including runtime initializer order, bit 63, mutation, negative indexes, and indexes above 32 bits. Dynamic tests reject i8/u64 descriptor collisions and recover after compatible redefinition.

The repository wrapper still stops at its inherited static-boundary/frontier hash mismatch (recorded 96dcfc3a…, current c5077f06…). The historical evidence was not rewritten. All changed JVM Go/Java files remain below 1,000 lines.

Adjacent JSON contains source/artifact/compiler hashes, toolchains, flags, affinity, independent checksums, raw cohorts, allocations, artifact build time, and first dynamic-definition timings. The source manifest identifies the retained compiler sources; the executable remains at `/var/tmp/ablegraal-v12-final`. The verified conformance report retains all failures. Next close the normative coverage gaps and profile float conversion/range checks and residual array selection costs before selecting another general lowering change.
