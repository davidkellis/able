# Graal dynamic-call linking pilot

Date: 2026-10-23

The active mission is complete v12 semantics on GraalVM and native-Go-level
application performance, including runtime-defined code. This record retains
the first concrete correction to the prototype's dynamic call boundary.
It is not evidence of full conformance or application-level Go parity.

## Changes

`emitDynFunc` now emits primitive `(J...)J` `invokedynamic` instructions.
The runtime bootstraps exact method handles into mutable call sites and
publishes replacement targets with `MutableCallSite.syncAll`. A valid hot
call no longer performs a namespace lookup, allocates argument arrays, boxes
integers, or invokes reflection. Reflection remains cold metadata discovery
during registration. The current source-level import ABI is still `i64`.

A separate arithmetic run with `PrintCompilation`/`PrintInlining` shows JVMCI
level-4 compilation of the dynamically loaded `Program.step` and its caller
`Program.run`. The stable target is selected for inlining through
`linkToCallSite`. Selected trace lines and the raw trace fingerprint are in
`2026-10-23-graal-dynamic-link-jit.txt`; diagnostic-run timings do not replace
the pilot's measured samples.

Missing and incompatible symbols use throwing targets that can later relink;
bootstrap does not permanently poison an instruction. Changed arity, argument
types, and return types replace the old target with an appropriate failure.
Failed compilation leaves the prior published definition intact. Dynamic
loaders share `Dyn`/`DynPackage`, so dynamically compiled callers observe the
host's registry and subsequent definitions.

The pilot also reproduced an inherited compiler panic on `xs[n % 4]`.
Euclidean arithmetic reset the assembler's entire operand stack at branches,
dropping outer operands. It now preserves the stack prefix for `%`, `//`,
and `/%`. Expected-output and Go-compiler parity tests cover nested arguments,
array literals/indexing, negative division, and arithmetic contexts.

The reflection baseline and linked candidate both include that identical
Euclidean correctness correction. The as-found baseline cannot compile the
array/text kernels. Source and compiler fingerprints in the JSON document
this controlled comparison.

Before/after compiler artifacts and the reconstructed reflection sources are
retained locally under `/var/tmp/able-graal-dynamic-lgul093x/`; the harness
removes its timed workspaces after recording results.

## Reproducible measurement

Harness: `v12/graal/bench_dynamic.py`; sources and native Go controls:
`v12/graal/benchmarks/dynamic/`.

- Oracle GraalVM JDK 25.0.4 and Go 1.26.5.
- CPU 0 affinity, one logical processor; JVM `-Xbatch`,
  `-XX:ActiveProcessorCount=1`, `-Xms128m`, `-Xmx512m`.
- One process per implementation/kernel, five verified warmups followed by
  five verified timed repetitions. These are in-process repetitions, not
  five independent process cohorts.
- Arithmetic/array: 2,000,000 iterations; text: 500,000.
- Every result is checked against an independent Python checksum; Go and
  both JVM versions must agree. Input bounds keep all integer results within
  `i64`. References use direct calls and normal Go optimization/inlining.
- Timed scope is only the warmed `run` method. Process launch and runtime
  source compilation are excluded. First-definition time is retained
  separately and was approximately 0.98-1.17 seconds in this pilot.
- Allocation counts cover the calling Java thread or the Go process during
  the run. Warmups, raw samples, exact sources/artifacts, and settings are
  retained in the adjacent JSON.

| Kernel | Native Go mean | Reflection mean | Linked mean | Baseline / linked | Linked / Go | Linked allocation / iteration |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Arithmetic | 2.606 ms | 43.276 ms | 2.657 ms | 16.29x | 1.02x | 0 bytes |
| Local array | 1.360 ms | 46.449 ms | 7.947 ms | 5.85x | 5.84x | 48 bytes |
| Unicode substring/text | 10.047 ms | 16.504 ms | 3.372 ms | 4.89x | 0.34x | 24 bytes |

Checksums: arithmetic `65345064013`, array `2500002500000`, text `2769233`.

These small kernels establish that typed linking removes a substantial
boundary cost. They do not support a broad speed claim: array execution still
misses native Go badly, string implementations make different storage and
optimization choices, and launch/first-compilation latency remains separate.
No old Go/bytecode scorecard was regenerated or relabeled as JVM evidence.

## Validation and maintenance

- All existing JVM tests pass in bounded groups. Short/expected-output,
  dynamic invalidation, and package tests: 9.453 seconds. Full Go-output
  parity plus nested-Euclidean parity: 53.354 seconds.
- Dynamic tests execute generated call sites across missing-name recovery,
  warm target replacement, new arity, argument/return shape changes, failed
  compilation, virtual-thread publication, selector aliases, argument
  evaluation order, and dynamic-to-dynamic calls after redefinition.
- `javap` verifies an emitted `(JJJJ)J` dynamic call without an argument-array
  carrier or the old `callLong` helper.
- Split the inherited 4,279-line test file, preserving all 113 source
  constants and 45 expected-output cases. Every JVM compiler Go/Java source
  file is now below 1,000 lines; class-image and bootstrap emission are
  separate modules.
- The full repository runner reproduces the inherited
  `CompiledStaticBoundaryCensusTest.test_inputs_are_content_addressed`
  failure (`96dcfc...` recorded versus `c5077f...` current frontier). Its
  historical record was not altered to manufacture a pass.

## Next work

Build the complete spec-to-test coverage inventory and extend numeric and
dynamic boundary support to run representative existing applications. Use
those verified workloads to establish independent warmed and cold cohorts.
Profile the remaining array allocation/escape behavior through general
lowering and JIT evidence; avoid an array-size or benchmark-specific rule.
The current import ABI, general eval/value interchange, nominal class
identity, namespace operations, error conversion, and full concurrency
coverage remain incomplete.

This matters because eliminating reflective calls is one necessary boundary
correction; the remaining allocation and conformance gaps still prevent the
native-Go application goal from being met.
