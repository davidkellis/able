# Floating casts and canonical math

The warmed float-context workload still misses the native Go limit. Correctness
and timing are tracked separately: a passing conversion boundary test does not
establish a speed improvement, and a speed improvement does not establish full
v12 coverage.

## Checked conversion

`emitFloatToLong` keeps its original JVM floating carrier. The f32 path uses
`Float.floatToRawIntBits`, masks the sign and compares the magnitude against the
bits of 2^63. The f64 path retains the previous long-bit guard. The hot accepted
path uses `f2l` or `d2l` respectively. The cold edge accepts exactly -2^63 and
raises `OverflowError` for the positive boundary, NaNs, infinities and larger
magnitudes. No range check is removed.

The boundary test checks both signs of named IEEE edges and 4,096 seeded random
64-bit patterns, including their narrowed f32 values. It repeats conversions
with an existing wide operand-stack prefix. The first f32 experiment exposed
an independent assembler bug: `iconst` truncated constants beyond signed 16-bit
range. The assembler now interns signed 32-bit integer constants and emits
`ldc_w` when needed. A generated class is executed on the JVM to verify integer
constant boundaries.

The accepted compiler is
`/var/tmp/ablegraal-v12-f32-bits-cast-current`, SHA
`005e56f124ede1e600e21f3aa197f03b90b681264bf1c568853027ce0ca98e72`.
JVM short tests, vet, a matching rebuild and three conformance roots pass their
regression checks: 265/373 selected, 301/373 in either canonical root. Every
preceding fixture source and pass is preserved.

The weighted float-context comparison excludes 200 recorded warmups and keeps
100 samples in each of five alternating cohorts. Native Go averages 1.458 ms,
the preceding copied-loop compiler 1.884 ms, and this compiler 1.736 ms. The
candidate is 0.921770x the preceding JVM and 1.190569x native Go. All five cohort
comparisons improve over that JVM. The native 1.02 limit remains unmet. Three
paired ordinary arithmetic/array/f64-arithmetic JARs have identical entries;
those byte comparisons establish that their generated f64 path was retained.

Two rejected approaches remain available with source freezes and raw logs.
Ordered floating bounds passed correctness but slowed the weighted pilot by
6.026%. A floating-magnitude guard also passed correctness; its weighted mean
was 1.035484x the preceding JVM, including a retained slow cohort. Neither is
used to claim an improvement. Ordinary GC samples and outliers are retained.

## Canonical math correction

The canonical source is the external `../able-stdlib` repository. The frozen
canonical input originally failed the numeric fixture because public
`math.floor` called `value.floor()`: both the free function and the Fractional
implementation were applicable. The approved inherent/interface tie rule does
not give methods priority over free receiver-first functions. The fix qualifies
the existing primitive helper inside each public floor/ceil/round/fract wrapper;
it does not change method resolution or add nominal compiler special cases.

The same investigation reproduced three numerical errors in those helpers:
negative zero was lost, adding 0.5 before rounding changed values just below a
tie and large odd integers, and the inclusive i64 upper bound allowed a cast of
2^63. The shared helpers now preserve zero, use the exclusive upper bound and
round by comparing the fractional remainder against +/-0.5. Existing tie-away
behavior remains. The pre-existing sqrt change in math.able is preserved.

An isolated copy of the new stdlib test passes strict tree-walker and bytecode
test discovery/execution. The complete external test discovery still encounters
existing unrelated checker failures, including old matcher-width errors in
math.test.able; those failures are retained. A standalone equivalent of all
20 boundary assertions passes both Go interpreters, native Go AOT and GraalVM.
Both full strict Go interpreter packages pass with the corrected controlled
stdlib input (100.330 s and 99.669 s).

After the ambiguous call is corrected, the shared math fixture exposes a JVM
formatting gap: the Error alternative of the nominal Result union cannot be
formatted. `stringify` now falls back to `Error.message()` after an explicit
`to_string` lookup, matching the existing shorthand result path and the spec's
error-printing rule. A JVM test exercises direct errors, Error-typed parameters,
nominal union alternatives and shorthand results. The numeric fixture passes.

The combined compiler is `/var/tmp/ablegraal-v12-math-error-current`, SHA
`f7a5c5f7e91d6892465975398ab8e88111a5afc9346a2aefc470679ef7ed83d0`.
JVM short tests pass in 78.518 s, vet is clean and its independent rebuild
matches. The original selected and canonical input roots remain unchanged;
the corrected math root is a separate controlled input, changing exactly two
stdlib production files. Raw before/after probes retain the old Go out-of-range
cast behavior and the JVM overflow rather than describing them as agreement.

## Remaining acceptance work

`v12/graal/bench_frontier.py` runs all 44 existing pilot workloads separately,
retaining individual failures, parent artifacts, raw runtime-generated JARs,
oracles, every excluded warmup and every timed checksum. It uses the existing
sources, native controls and Java timing harnesses. The longer fixed await
window is explicit because earlier short windows straddled the native limit.
The scorecard is incremental; a failed row does not erase earlier evidence.
After explicit module/kernel-root setup, the complete preceding-compiler window
passes 24/44 at the native limit with no benchmark failure. The accepted affine
array compiler passes 26/44 in a second complete window with unchanged benchmark
inputs and native controls. All warmup/timed checksums match; 18 speed misses
remain. See `graalvm-affine-local-arrays.md` for the paired and full results.

The historical performance-ledger check still fails in `run_all_tests.sh`
after verifying 373 seeded fixtures. It does not erase the independent strict
Go package results. Full normative coverage, dynamic ABI expansion and all
native-speed misses remain open; this tranche does not complete the mission.
