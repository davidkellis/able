# Generated-body three-application owner gate: no-go

Date: 2026-08-03

## Decision

Close this owner tranche with no compiler, runtime, interpreter, bytecode VM,
canonical-stdlib, language, dependency, benchmark, frozen-workspace, or WASM
production change.

There is no exact material CPU or allocation owner shared by Fib, Matrix
Multiply, and Binary Trees. Consequently no performance candidate entered
balanced A/B/Go measurement.

Retain one benchmark-tool correctness fix: the standalone Go reference
phase-profile wrapper now recognizes only an actual column-zero `main`
declaration and ignores commented-out `main` text. Matrix Multiply contains
two historical commented declarations, which exposed the defect. A focused
regression test covers that source shape. This change cannot affect generated
Able applications or their performance.

## Product integrity

All three Able products rebuilt with `--no-fallbacks`, passed their public
verifiers, resolve exactly 96 packages, and omit
`able/interpreter-go/pkg/interpreter`. Their complete generated trees match
the corrected 2026-08-02 corpus byte-for-byte:

| Application | Generated-tree SHA-256 |
| --- | --- |
| Fib | `b76f27c4dc6f73a6deac24e054d9294425fe467f92a739c9d9514d2bf526ec20` |
| Matrix Multiply | `24151d667335f5359e292cb0c93e184fb4ed63a6f4e486b2a362d1d6ff19ef64` |
| Binary Trees | `ac57ff8c4d0663ad7a9a1bc2bb17f8b12fc0b08143b6f3378479e7c9ba2140d3` |

The instrumented Go references also passed the same public verifiers.

## CPU ownership

Only the registered Able main phase was sampled. Twenty Able and eight Go
reference profile processes all verified. Repeated reference calls accumulated
stable samples without profiling wrapper/bootstrap work.

| Application | Able profiles | Able sampled CPU | Dominant Able flat owner | Flat | Go sampled CPU | Dominant Go flat owner | Flat |
| --- | ---: | ---: | --- | ---: | ---: | --- | ---: |
| Fib | 5 | 17.01 s | generated `fib` | 99.71% | 18.54 s | `fib` | 99.68% |
| Matrix Multiply | 12 | 11.12 s | generated `matmul` | 98.02% | 13.14 s | `matmul` | 98.86% |
| Binary Trees | 3 | 132.34 s | `runtime.tryDeferToSpanScan` | 23.95% | 89.62 s | `runtime.tryDeferToSpanScan` | 23.62% |

Fib has no material flat runtime/helper owner. Matrix Multiply likewise stays
inside its generated numeric kernel; its next owner is generated matrix
construction at 0.81%. Binary Trees instead has the same allocation/GC shape
as Go: span scanning, small-object allocation, heap-bit maintenance, and tree
construction/checking.

At a 1% flat threshold, the exact three-application owner intersection is
empty. Launcher, profile-hook, and `runtime.main` parents have zero flat CPU
and are not reducible steady-state work.

## Allocation ownership

Three independent lightweight main-phase samples per implementation and
application were exact and stable:

| Application | Able bytes | Able allocations | Go bytes | Go allocations |
| --- | ---: | ---: | ---: | ---: |
| Fib | 336 | 12 | 376 | 5 |
| Matrix Multiply | 32,898,664 | 8,028 | 32,867,800 | 4,013 |
| Binary Trees | 9,820,322,776 mean | 613,767,071.7 mean | 9,820,951,338.7 mean | 613,767,211 mean |

Fib's 336-byte main phase rules out a material allocation owner shared across
all three. Binary Trees is already allocation-equivalent to Go. Matrix
Multiply's safe rate-one profile attributes 16,448,432 bytes/4,004 objects to
generated matrix construction and 16,448,408 bytes/4,003 objects to the
generated result matrix. That exact twofold row-object count is
Matrix-specific evidence and cannot clear the three-program generality gate.

Rate-one Binary Trees profiling was deliberately not attempted: its verified
lightweight counter reports about 613.8 million main-phase allocations.
Instrumenting every allocation would create disproportionate CPU and memory
risk and cannot change the empty intersection established by Fib.

## Host and safety

The initial five-sample quiet gate found no eligible CPU while unrelated Codex
Go tests were active, so profiling did not begin. After those tests exited,
logical CPUs `9,12,5,1` simultaneously passed busy <= 5% and I/O wait <= 5%.
Serial applications used one selected CPU; Binary Trees used the four-CPU
pool with `GOMAXPROCS=4` and the goroutine executor.

Five known MarketLab user-service cgroups and identified MarketLab workers
were paused reversibly around quiet gates and CPU cohorts. Exit traps restored
every task-paused process; all five services were active afterward. Unrelated
Codex processes were never paused.

The task used disk-backed `/var/tmp`, `GOMEMLIMIT=1GiB`, `GOGC=50`, and a
24 GiB available-memory floor. No Able process was killed and no memory
warning occurred. After publication and verification, the exact 426 MiB task
workspace and task-created Python cache were removed; no task path remains.

## Verification

- 48/48 profile processes passed public verifiers:
  - 28 CPU processes;
  - 18 lightweight allocation processes;
  - 2 safe exact-allocation processes.
- Six product/reference smoke processes passed public verifiers.
- Three dependency graphs contain 96 packages and omit the interpreter.
- Three generated trees exactly match the prior corpus.
- The Go reference wrapper regression test and actual Matrix reference
  generation/build/run pass.

Machine-readable evidence:
`2026-08-03-generated-body-three-application-owner-no-go.json`.

## Next

Compare emitted Go, compiler SSA, and assembly for the hot Fib and Matrix
Multiply functions against their equivalent Go references. Classify every
extra instruction pattern by a general compiler-lowering rule, then census
that rule in a third unlike corpus application whose generated computation is
also profile-material. Admit implementation only if the same rule is material
in all three.

Why: the current misses execute almost entirely inside direct generated
functions. The interpreter is absent, main-phase boxing is not material, and
there is no shared runtime owner left to optimize.

What it entails: preserve the exact sources, build comparable compiler
artifacts with inlining diagnostics/SSA/assembly, map differing instruction
sequences back to generated expressions, and select at most one syntax-level
or primitive-carrier lowering rule. Reject application-function, benchmark,
named-container, non-primitive nominal, and two-program special cases.

Why it matters: further progress toward Go-native compiled performance now
depends on making the emitted direct Go computation as simple as the hand
written reference, while retaining the language's general semantics and the
three-unlike-program evidence bar.
