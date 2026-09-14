# 47-product generated-owner census: signed divmod readmitted

Date: 2026-08-03

Decision: readmit a general primitive signed Euclidean divmod lowering
experiment. Retain no compiler, generated-runtime, runtime, interpreter,
bytecode, stdlib, language, dependency, benchmark, frozen-workspace, or WASM
production change in this census tranche.

Machine-readable companion:
`2026-08-03-47-product-generated-owner-census-divmod-readmitted.json`.

## Question

After rejecting the first signed-divmod candidate, does the complete current
47-application stable strict corpus expose one exact avoidable generated-code
or generated-runtime CPU owner that is material in at least three unlike
applications?

The admission threshold is at least 5% flat CPU in three unlike applications,
with one exact owner and a general compiler/runtime rule. Application names,
named containers, non-primitive nominal types, one-family rules, and already
closed execution-context or GC routes are ineligible.

## Current strict products

The retained compiler rebuilt all 47 applications with `--no-fallbacks`.
The corpus runner used two forward/reverse cohorts with one timed run per
cohort, serialized execution, CPU affinity 12-15, a 55-second execution
timeout, and a 90-second build timeout.

All 94 timed processes passed their public verifiers. Every one of the 47
dependency graphs omits `pkg/interpreter`: 46 graphs resolve 96 packages and
Base64 resolves 119.

The measurement was diagnostic rather than scorecard-promotable because it
intentionally reused the current retained Go comparisons instead of rebuilding
Go references. Selected two-run Able means were:

| Application | Mean seconds |
| --- | ---: |
| Binary Trees | 10.750 |
| TapeLang Alphabet | 3.775 |
| Fib | 3.745 |
| Base64 | 2.355 |
| Quicksort | 1.810 |
| K-Nucleotide | 1.520 |
| Sudoku Masks | 1.445 |
| Versioned Telemetry | 1.345 |
| Matrix Multiply | 1.170 |
| JSON | 0.700 |
| Monte Carlo Pi | 0.165 |

The corpus report, dependency ledger, profile-status ledger, and profile-hash
ledger have SHA-256 values recorded in the JSON companion.

## Profile protocol

Thirteen representative current products were profiled. Sustained
applications received three main-phase profiles, Monte Carlo ten, amplified
Binary Event Log twenty, and short Concurrent Tree Folds 500. All 560 profile
processes passed their public verifier.

This sampling covers recursive primitive work, allocation-heavy trees, nested
Arrays, sorting, Sudoku search, host encoding and parsing, deterministic
numeric recurrence, Tape/Array execution, generic collections, nominal and
interface dispatch, and concurrency. The exact run counts, merged CPU totals,
and merged-profile hashes are in the JSON companion.

## Exact owner intersection

`main.__able_divmod_signed` is the only exact generated owner clearing the
5%-in-three-unlike-applications gate:

| Application | Flat CPU | Profile CPU | Flat share | Application calls |
| --- | ---: | ---: | ---: | ---: |
| Sudoku Masks | 0.67 s | 4.48 s | 14.96% | 2 |
| Monte Carlo Pi | 0.25 s | 1.38 s | 18.12% | 2 |
| Versioned Telemetry | 0.87 s | 3.52 s | 24.72% | 17 |
| Binary Event Log | 0.24 s | 2.64 s | 9.09% | 9 |
| Concurrent Tree Folds | 0.05 s | 0.68 s | 7.35% | 21 |

The call counts exclude the generated helper definition and the copied
compiler-source definition in retained generated trees.

Sudoku's two `i32` quotient calls compute box indices. Monte Carlo's two
`i64` remainder calls implement its deterministic recurrence. Telemetry
contains both `i32` and `i64` remainder work. These are primitive language
operations with one shared semantics-preserving lowering rule, not named
container or non-primitive nominal cases.

This is new cross-program evidence for the previously rejected route. The
earlier A/B measured Telemetry, Binary Event, and Tree Folds; only Telemetry
improved materially. Sudoku and Monte Carlo were not in that experiment and
now show larger helper shares than either previous negative control. The
guardrail against repeating a rejected experiment therefore permits one new
formal A/B over these newly identified witnesses.

## Owners not admitted

- K-Nucleotide and Binary Event share material primitive HashMap hash/equality
  bridge work, but only two applications reach the gate. A named-HashMap
  compiler rule would also violate the nominal-lowering guardrail.
- Fib, Matrix Multiply, Quicksort, and TapeLang are dominated by application
  bodies already executing as native Go.
- Base64 and JSON are dominated by native Go host/library work.
- Binary Trees is dominated by application allocation and Go GC. That is a
  one-application, already closed route.
- No profiled strict application crosses into `pkg/interpreter`.

No second exact avoidable generated/runtime owner clears the broad gate.

## Comparator constraint

Sudoku and Versioned Telemetry already have isolated semantics-matched Go
controls. Monte Carlo does not. Its public Go implementation uses
`math/rand.Float64` and `math.Hypot`; Able uses a deterministic signed-`i64`
multiply/remainder recurrence and squared-distance comparison. The public Go
program is therefore suitable for output verification but not for attributing
the cost of equivalent lowering.

The next experiment must first add an isolated Monte Carlo Go control that
preserves the Able recurrence, fixed-width checked arithmetic, Euclidean
remainder, conversion, and comparison contracts.

## Resource safety

All large artifacts stayed in one disk-backed `/var/tmp` workspace. Builds
were serialized under `MemoryMax=6G`, `MemorySwapMax=6G`, `GOMAXPROCS=1`,
`GOMEMLIMIT=1GiB`, and `GOGC=50`. No task artifact entered RAM-backed `/tmp`,
no task process was killed, and the system journal contains no memory-pressure
or OOM event during the tranche. The exact disposable workspace size is
recorded before deletion and the workspace is removed after publication.

## Next tranche

Build and test the Monte Carlo semantic Go control, then reinstate the already
audited general statically typed signed Euclidean divmod candidate. Run at
least five, preferably nine, quiet order-balanced
baseline/candidate/semantic-reference pairs across Sudoku Masks, Monte Carlo
Pi, and Versioned Telemetry. Re-run Binary Event Log and Concurrent Tree Folds
as negative controls, and compare allocations, generated source and binary
size, forced compile time, dependency graphs, and focused divmod semantics.

Retain the lowering only if all three newly admitted target applications show
repeatable material improvement and neither negative control nor any semantic,
allocation, or compilation guard regresses.

This work matters because it tests a primitive-wide native-carrier lowering
against two new independent witnesses while keeping the compiler/interpreter
boundary absent. It is the only current census-backed compiled route that can
move multiple unlike Able programs toward equivalent native Go performance
without introducing a benchmark, container, or nominal special case.
