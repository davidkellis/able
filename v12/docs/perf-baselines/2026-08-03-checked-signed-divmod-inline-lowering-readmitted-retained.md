# Checked signed divmod inline lowering: readmitted and retained

Date: 2026-08-03

Decision: retain a general compiler lowering for statically typed signed
primitive `//`, `%`, and `/%`.

Machine-readable companion:
`2026-08-03-checked-signed-divmod-inline-lowering-readmitted-retained.json`.

## Outcome

The readmitted candidate clears every retention gate across Sudoku Masks,
Monte Carlo Pi, and Versioned Telemetry:

| Application | Baseline mean | Candidate mean | Semantic mean | Paired improvement | Improved pairs | Candidate/semantic |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Sudoku Masks | 1.3789 s | 1.0414 s | 1.4850 s | 24.43% | 9/9 | 0.7013x |
| Monte Carlo Pi | 0.1336 s | 0.1085 s | 0.1901 s | 18.78% | 9/9 | 0.5708x |
| Versioned Telemetry | 1.2311 s | 0.8965 s | 1.0567 s | 27.23% | 9/9 | 0.8481x |

All three candidates are faster than their semantics-matched Go controls.
Telemetry moves from 1.1656x semantic Go to 0.8481x, crossing the project's
1.052632x compiled target with a substantial guard band.

The negative controls do not contradict the target result. Amplified Binary
Event Log improves 1.92% geometrically with two reversals. Concurrent Tree
Folds improves 4.30% across 2,700 verified processes per lane with one
reversal. Both remain below the 5% materiality threshold, consistent with the
first rejected A/B.

## General lowering

Static signed `i8`, `i16`, `i32`, `i64`, and `isize` operations now:

1. evaluate both operands exactly once and in source order;
2. transfer the existing `DivisionByZeroError` control when the divisor is
   zero;
3. transfer the existing overflow control for minimum/-1;
4. execute native typed Go `/` and `%`;
5. adjust a negative remainder to Able's Euclidean result;
6. return the primitive result or populate the existing native `DivMod<T>`
   carrier.

Unsigned, `i128`/`u128`, dynamic, irreducibly polymorphic, and fallback routes
are unchanged. This is a primitive language rule, not an application,
container, stdlib, or non-primitive nominal special case.

The retained compiler files are
`generator_binary_divmod_inline.go`, the two general call sites in
`generator_binary.go`, and `compiler_divmod_inline_test.go`. The files are 47,
945, and 86 lines respectively.

## Monte Carlo semantic control

The public Monte Carlo Go implementation uses `math/rand.Float64` and
`math.Hypot`, while Able uses a deterministic signed-`i64` recurrence. An
isolated control now preserves:

- checked `i64` multiplication;
- Euclidean signed division/remainder and both failure cases;
- checked `i32` loop and inside-count increments;
- the exact deterministic recurrence and floating-point conversions;
- the five source workloads and output formatting.

Its focused arithmetic and deterministic-output tests pass. Its complete
stdout is byte-identical to both fresh strict Able products and passes the
public verifier. The complete semantic-control module suite also passes.

## Artifact and boundary integrity

Fresh baseline and candidate products for all five applications passed two
forward/reverse public-verifier cohorts. Every generated graph contains 96
packages and omits `able/interpreter-go/pkg/interpreter`.

The baseline application bodies contain 2, 2, 17, 9, and 21 calls to
`__able_divmod_signed`. Candidate application bodies contain zero; the only
remaining occurrence is the dormant general helper definition needed by
unchanged dynamic routes. Output is byte-identical across baseline, candidate,
and semantic lanes.

Nine balanced rounds began only after CPU 13 passed three consecutive samples
at or below 5% busy and 5% I/O wait. Three initially noisy gates were rejected
and retried. The authoritative lane verified 5,499 timed processes:

- 81 target baseline/candidate/semantic processes;
- 18 amplified Binary Event baseline/candidate processes;
- 5,400 default Tree Folds baseline/candidate processes.

## Allocation

Five order-balanced exact main-phase measurements per lane are neutral:

| Application | Baseline bytes / objects | Candidate bytes / objects |
| --- | ---: | ---: |
| Sudoku Masks | 618,856 / 15,018 | 618,856 / 15,018 |
| Monte Carlo Pi | 568 / 31 | 568 / 31 |
| Versioned Telemetry | 430,787,377.6 / 13,325,303.4 | 430,787,337.6 / 13,325,303.0 |
| Binary Event Log | 42,770,452.8 / 798,761.0 | 42,770,452.8 / 798,760.8 |
| Concurrent Tree Folds | 536,936 / 16,591.0 | 536,968 / 16,591.2 |

The candidate changes execution, not allocation, GC, boxing, or an
interpreter transition.

## CPU mechanism

All 252 profiling processes verified. Merged main profiles show:

| Application | Baseline helper | Candidate helper | Baseline/candidate total samples |
| --- | ---: | ---: | ---: |
| Sudoku Masks | 0.57 s (13.64%) | absent | 4.18 / 3.06 s |
| Monte Carlo Pi | 0.18 s (13.43%) | absent | 1.34 / 1.01 s |
| Versioned Telemetry | 0.90 s (23.81%) | absent | 3.78 / 2.78 s |
| Binary Event Log | 0.15 s (11.19%) | absent | 1.34 / 1.24 s |
| Concurrent Tree Folds | 0.01 s (11.11%) | absent | 0.09 / 0.12 s |

Candidate Sudoku is dominated by its native search and bit-count bodies.
Candidate Monte Carlo is 99.01% its native application body. Candidate
Telemetry is divided among its application body, required allocation/GC, and
nominal/interface work. No exact avoidable generated/runtime owner remains
material across all three targets.

## Compilation and size

Three order-balanced forced `go build -a` pairs per target used a shared
disk-backed cache, one Go worker, and a 1 GiB Go memory limit:

| Application | Baseline mean | Candidate mean | Paired geometric delta | Peak RSS |
| --- | ---: | ---: | ---: | ---: |
| Sudoku Masks | 43.283 s | 43.160 s | -0.29% | 910,600 KiB |
| Monte Carlo Pi | 31.507 s | 30.873 s | -2.01% | 272,992 KiB |
| Versioned Telemetry | 43.480 s | 43.907 s | +0.99% | 905,652 KiB |

All 18 builds finish below one minute. Generated trees grow only
0.020%-0.042%, while all five candidate binaries shrink by 272-5,216 bytes.

## Verification

The following bounded groups pass:

- generated shape, signed widths/signs, evaluation order, zero/overflow
  recovery, and native `DivMod<isize>` execution;
- division-by-zero, division-ops, divmod, and divmod-overflow compiler
  fixtures;
- exact division-by-zero and overflow diagnostic parity;
- native DivMod carrier, generic interface, HashMap interface, Result/Option,
  and specialized interface guards;
- `go test ./cmd/ablec`;
- the complete isolated semantic-control module suite;
- profiling-hook tests and scorecard integrity checks.

The checked evidence ledger is also synchronized and conservatively selects
12 invalidated closures: all 11 compiled closures plus cross-family
architecture ownership. Their sole reason is expected
`scope-content-drift:compiler-production`; this tranche does not falsely
advance closure evidence it did not refresh.

The checked-in public-target scoreboard is not relabeled with these numbers.
The authoritative A/B uses a newly equivalent Monte Carlo control, amplified
Binary Event, and repeated Tree processes; substituting them into rows with
different public contracts would corrupt the scorecard. This dated record is
the authoritative lowering decision until the next coherent scorecard
refresh.

## Safety and cleanup

All products, profiles, allocation records, forced builds, and caches stayed
under disk-backed
`/var/tmp/able-v12-divmod-readmit-20260803.DfMBpU`. Product builds were
serialized under a 6 GiB cgroup; measurements used 3 GiB; Go used
`GOMEMLIMIT=1GiB`, `GOGC=50`, and one build worker. No task artifact entered
RAM-backed `/tmp`, no process was killed, and the system journal contains no
memory-pressure or OOM event during the tranche.

After record validation, the exact 2,043,256 KiB disposable workspace is
removed. The deletion is not recoverable.

## Next

Refresh the 12 compiler-drifted closures, including the semantics-matched
sustained compiled gate, and reconcile the shared compiler-production
snapshot only after every selected closure is current. Consolidate Fib,
Matrix Multiply, TapeLang, Sudoku, Monte Carlo, and Telemetry controls in one
equivalent-Go report.

Why: this candidate moves the final sustained semantic miss, Telemetry, from
1.1656x to 0.8481x Go, and its target candidate profiles expose no next shared
avoidable generated owner. A coherent refresh is required before declaring
the compiled performance gate closed.

What it entails: refresh the compiled public scorecard and per-closure
evidence with repeated verifier-backed Able/Go processes, current profiles,
and interpreter-free dependency checks. Rebuild the six strict/semantic
controls, require every sustained row to remain at or below 1.052632x
equivalent Go, keep incompatible contracts out of public rows, reconcile the
cross-family closure last, and atomically advance the ledger. If green, move
the active performance lane to the fresh bytecode Python/Ruby frontier.

Why it matters: it converts this successful local decision into a complete
compiled-goal result and prevents continued compiled profiling after the
evidence says the remaining mission is bytecode competitiveness.
