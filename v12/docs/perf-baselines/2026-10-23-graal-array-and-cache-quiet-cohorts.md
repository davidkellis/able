# Graal local arrays and runtime-helper reuse

Date: 2026-10-23

Retained: conservative local array scalar replacement, reusable immutable Java
runtime helper artifacts, and spec-correct RHS-first plain indexed/field mutation.
The language remains partial and these kernels do not establish application-level
native Go parity.

## Governing measurement

Source/implementation details:
`v12/design/graalvm-local-array-scalar-replacement.md`. Raw data, checksums,
fingerprints, warmups, compilation/definition times, and every sample are in the
adjacent JSON. Earlier pilot/stage JSON files are exploratory; this quiet cohort
is the final retained compiler measurement.

- Five independent process cohorts with alternating baseline/candidate order.
- Five verified warmups and five timed repetitions in every process.
- Six kernels, 90 measurement processes, 450 timed and 450 warmup results.
- CPU 0 affinity; one logical processor; GraalVM 25.0.4; Go 1.26.5.
- JVM `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.
- Verification workloads were stopped for this cohort. Background workstation
  activity remains possible; raw process means are retained.
- Timed execution excludes JVM startup and source compilation. Artifact
  compilation and first runtime definition are recorded separately.
- Every result matches an independent Python checksum and native Go control.
  Native Go retains normal optimization and inlining; arithmetic inputs stay
  within `i64` limits.

## Warmed execution

| Kernel | Go mean | Before | After | Speedup | After / Go | Before → after bytes/iteration | Process pair wins |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Arithmetic control | 2.663 ms | 2.592 ms | 2.586 ms | 1.00x | 0.97x | 0 → 0 | 3/5 |
| Integer array (4 elements) | 1.368 ms | 7.933 ms | 2.145 ms | 3.70x | 1.57x | 48 → 0 | 5/5 |
| Boolean array (7 elements) | 3.565 ms | 6.672 ms | 4.658 ms | 1.43x | 1.31x | 24 → 0 | 5/5 |
| String array (5 elements) | 3.112 ms | 9.121 ms | 3.617 ms | 2.52x | 1.16x | 40 → 0 | 5/5 |
| Integer array (17 elements) | 5.719 ms | 15.174 ms | 10.492 ms | 1.45x | 1.83x | 152 → 0 | 5/5 |
| Unicode text control | 10.362 ms | 3.505 ms | 3.347 ms | 1.05x | 0.32x | 24 → 24 | 3/5 |

All four array kernels remove their per-iteration backing allocation and win
all five process pairs. The wider kernel improves less: selection/code-generation
cost remains after allocation removal. The array rows still take roughly
1.16-1.84 times native Go time; they have not reached the application goal.
The arithmetic/text controls show no new allocation; do not interpret their
small timing changes as a separate optimization.

## Definition and compilation latency

Each compiler label uses an isolated helper cache. The first artifact build
starts with that cache absent; subsequent definitions reuse immutable helpers.
This is infrastructure reuse, not caching the value/result of an Able program.

| Kernel | Before first definition | After first definition |
| --- | ---: | ---: |
| Arithmetic control | 1035.6 ms | 66.9 ms |
| Integer array (4 elements) | 1027.0 ms | 68.6 ms |
| Boolean array (7 elements) | 1031.8 ms | 68.5 ms |
| String array (5 elements) | 1032.0 ms | 67.5 ms |
| Integer array (17 elements) | 1086.1 ms | 71.1 ms |
| Unicode text control | 1077.3 ms | 73.2 ms |

The initial cold artifact build was 439.6 ms before and
561.3 ms after, including the candidate's first helper compilation.
That first cache miss is not eliminated. Later candidate artifact builds in this
cohort take about 6-7 ms; baseline rebuilds the Java helpers each time. Initial
artifact compilation was observed separately from the pinned execution phases,
so those observations are not a native-Go cold compilation comparison.

## Correctness and validation

- Short JVM tests, including actual subprocess cache/corruption/concurrency
  tests and new assignment-order cases, pass in 9.581 seconds.
- Full Go-output parity and numeric/escape array parity pass in 50.758 seconds.
- `go vet ./cmd/ablegraal` and `git diff --check` pass. Every JVM compiler
  Go/Java source remains below 1,000 lines.
- Tests verify arrays of primitive/reference elements, nested reads/writes,
  reference identity, aliases, returns, captures, resize/reassignment, huge
  bounds, evaluation order, and local-budget fallback. `javap` distinguishes
  actual storage elimination from cases requiring ordinary array objects.
- Plain indexed and field mutation now evaluate RHS before receiver/index,
  as required by spec 5.3; both ordinary and optimized paths are covered.
  The pure benchmark kernels have equal outputs under the pre-fix baseline.
- Some boolean/reference/typed-boundary programs still cannot use the Go
  compiler as an oracle: they need a missing interpreter bridge or fail to
  rescue a native bounds error. Those JVM cases retain spec-based outputs.
- The repository-wide runner still fails on the inherited static-boundary
  census/frontier identity mismatch (`96dcfc...` versus `c5077f...`). Its
  historical evidence was not rewritten.

## Artifacts and next work

Exact before/intermediate/after source snapshots and binaries are retained
under `/var/tmp/able-graal-arrays-ae3tsimz/`; source and compiler hashes are in
the JSON. The final candidate is `final-verified-ablegraal`.

Next bring representative applications into the comparison, finish the
primitive/dynamic/concurrency coverage they need, and inspect JIT/generated
code for the residual wider-array selection cost. Preserve observable semantics
and use shared primitive/kernel or nominal lowering, with no named-container,
array-width, benchmark-input, or expected-result shortcuts.

Process lessons: include allocation counts and independent process cohorts;
audit operation order against the spec rather than only the previous backend;
and profile cache lookup itself so a toolchain-version subprocess does not
replace one recurring compilation cost with another JVM launch.
