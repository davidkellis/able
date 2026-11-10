# Floating conversion trials

Four primitive conversion candidates were tested after the parameter-storage
checkpoint. None is selected. Production code has been restored, and rebuilding
retains compiler SHA-256
`654c77e797870d84fba5a61ab2a6c46976ef462b52a7b64af87ea58c265ba147`.

The retained addition is an independent numeric boundary test. It compares
integer-to-f32/f64 results against Java conversions for signed 64/32-bit and
unsigned 16/32-bit inputs, named range/precision boundaries, 4,096 seeded random
values and existing operand-stack prefixes. The restored compiler passes that
test and the existing floating cast boundary checks (1.229s).

## Candidates and disposition

| Candidate | Correctness checks | Performance disposition |
| --- | --- | --- |
| Ordered bounds inside the existing cold converted-endpoint guard | Focused numeric checks pass (4.219s). NaN, infinities and exact endpoints retain their rules. | Five-row pilot admits a quiet start, completes float arithmetic at 1.063122x Go / 0.991764x preceding JVM, then stops on unrelated activity during mixed scalars. Incomplete and unselected. |
| Direct validation of the converted result, retaining the original integer | Focused checks pass (4.200s). Zero checks NaN, MIN checks its exact valid input, MAX is saturation, and -1 is valid. | Pilot completes float arithmetic at 1.059776x Go / 0.995588x preceding JVM, plus mixed/source controls, then stops on unrelated activity during float literal context. Incomplete and unselected. |
| Smaller physical conversion with a runtime signed-i64 range branch | Numeric checks, including the new boundary test, pass (5.725s). Larger inputs retain l2f/l2d. | Quiet admission fails without timing. A separate concurrent five-row diagnostic is unranked; its mixed results establish no accepted improvement. Unselected. |
| Declared-small-integer conversion only, with no i64 runtime branch | Focused checks pass (5.979s). Only declared integer ranges fitting signed i32 receive i2f/i2d. | Quiet admission fails without timing. No diagnostic was run for this final candidate. Unselected. |

All benchmark sources, native controls, oracles and 179 input hashes remain
unchanged. Paired pilots use five cohorts, 1,000 excluded warmups and 100 timed
samples, CPU 0 and the existing JVM flags. Their explicit 15-second admission
differs from earlier 60-second admission, and whole-window monitoring remains
active. No interrupted pilot qualifies as a complete five-row comparison or a
complete 73-workload gate. Completed rows keep their original compiler hashes;
no scores transfer to the selected compiler.

The concurrent width diagnostic retains all 75,000 warmup and 7,500 timed
checksums. Its ratios versus the preceding JVM are 1.137654 for float arithmetic,
0.903003 for mixed scalars, 0.947155 for source-backed values, 0.944113 for float
literal context and 1.208359 for boolean arrays. Background activity and adaptive
JIT choices prevent causal performance conclusions from these numbers. They are
recorded as unranked evidence, not accepted wins or regressions.

## Restored state and continuation

The production diff against the preceding selected compiler is empty. Only
`integer_float_width_test.go` remains as additional conformance coverage.
The complete prior JVM check and 73 checksum smokes retain the same artifact;
the fresh restored test supplements them. Go runtimes, fixture inputs/oracles,
specification and canonical stdlib are unchanged by these trials. The preceding
407/440 input-qualified JVM comparison remains applicable; it was not rerun.

Inspect the actually selected hidden argument-specialized body before proposing
another cast change. Separate primitive conversion costs from reduction guards,
inlining and loop shape. Retain the incomplete pilots, concurrent measurements,
all source variants and generated artifacts. Quiet measurement remains necessary
before selecting a speed claim. Continue independent language-completeness work
while the shared host is busy.

The selected compiler still lacks full v12 coverage and a complete native-speed
gate. The float miss, generic first-use proofs, heterogeneous captured/conditional
locals, nominal conversion and namespace publication remain open. The normative
227-heading audit and stale repository census input digest also remain open.

The dated record links the archived source and evidence manifest.
