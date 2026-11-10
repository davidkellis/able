# Native indexed outcomes — 2026-10-29

Native reads/writes now preserve inspectable Errors; successful indexed writes
return the staged RHS. Compound getter Errors stop before arithmetic/set. Scalar,
affine and packed storage remain available. Static payload uses handle/narrow
Results explicitly; runtime-defined/source-backed code keeps checked uses and
static imports stay static. Parenthesized assignment handlers, handled Future
receivers/method values and false/nil/Error truthiness have regression coverage.

The selected compiler reproduces `03c9c212429e976038454f4b89be9f7dca705d59bcf7cdbce54a91fc991fb8bb`.
The corrected reference reproduces `e37d5fe385df9028773a5d5f44e85ccfea43d4e10a29e85375a963c4721eb465`.
Full JVM short passes (346.447 seconds), as do both strict Go interpreter modes,
the checker suite, vet and all 1,093 Unicode cases. Current canonical validation
is **380/419**, preserving all preceding 419 inputs and statuses after the
explicitly recorded static-source migration. Thirteen compile failures, ten
unverified diagnostic cases, five output mismatches and eleven unverified setup
cases remain. Passing fixtures do not establish full normative coverage.

Proven String byte sizes remain cached through indexed outcomes and handlers
that cannot return replacements. Bounds, handler effects, RHS/key order and
callable lookup are preserved. Disassembly confirms eligible programs avoid
array storage and repeated UTF-8 encoding. The unranked warmed paired diagnostic
improves both text-array workloads in every cohort (cached/preceding mean time
0.635692x and 0.282096x); all 30,000 excluded warmup / 3,000 timed checksums match.
It ran on a shared machine and does not establish an accepted native-speed gate.

All sixty workload compilation/checksum smokes also pass (180 warmup / 900
sample checksums). Their short windows establish no performance ratio. The full
qualified controller could not obtain sixty continuous idle seconds during its
120-second admission period; no timing started. Historical 56/60 remains attached
to the preceding floating-guard compiler and unchanged old benchmark bootstrap.
The separate bootstrap adapter removes unused static duplicates while retaining
exact runtime definitions, native controls, checksum oracles and timed loops.

The root wrapper retains its dated performance-ledger source-closure failure.
Full v12 and the universal warmed 1.02 limit remain unmet. Next work includes
static-checker omissions, runtime indexed callable/argument ordering, broader
dynamic/erased/concurrency behavior and the four historical performance misses.
Source closures, original workspace bytes and rejected trials remain preserved.
See [design](../../design/graalvm-native-index-outcome-values.md).
