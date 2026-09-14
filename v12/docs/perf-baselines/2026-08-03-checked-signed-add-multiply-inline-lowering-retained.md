# Checked signed add/multiply inline lowering: retained

Date: 2026-08-03

## Decision

Retain the general compiler lowering for statically typed checked signed
primitive addition and multiplication. The generated success path now uses
native Go arithmetic and a local overflow test; Able overflow/control
construction remains behind the cold failure branch.

The candidate clears the three-unlike-application breadth gate:

| Application | Baseline geometric mean | Candidate geometric mean | Improvement | Candidate/semantic Go |
| --- | ---: | ---: | ---: | ---: |
| Versioned Telemetry Pipeline | 2.035857 s | 1.236703 s | **39.25%** | 1.1846x |
| Binary Event Log, amplified profile | 0.178676 s | 0.134188 s | **24.90%** | 1.6832x |
| Concurrent Tree Folds, 300-process batch | 1.392415 s | 1.100936 s | **20.93%** | 1.4459x |

All 81 timed lane executions passed their preserved public verifiers. Every
one of the nine baseline/candidate pairs improved in each application. The
candidate does not change measured main-phase allocation.

This is a primitive-wide rule. It does not inspect application names,
benchmarks, source families, containers, or non-primitive nominal types. It
does not add or cross an interpreter boundary.

## Lowering

The retained compiler change covers statically typed signed primitives:

- `i8`, `i16`, and `i32` multiplication widens both operands to `int64`,
  performs one native multiply, checks the declared primitive bounds, and
  narrows only after success;
- `i64` addition performs one native add and detects positive/negative
  wraparound from operand and result signs;
- `i64` multiplication performs one native multiply, checks both
  minimum-integer-times-negative-one cases, then uses a zero-safe reverse
  division check;
- existing `i8`/`i16`/`i32` checked addition and subtraction lowering and
  unsigned lowering remain unchanged;
- the generic helper path remains available whenever the operands are not
  statically signed primitives or the compiler cannot lower the surrounding
  control transfer.

Every path evaluates each operand once. Overflow still calls
`__able_raise_overflow` through the existing control-transfer lowering, so
rescue behavior, source metadata, call frames, and dynamic fallbacks retain
their prior semantics.

Focused generated-shape guards require the native operations and reject
application calls to `__able_checked_add_signed` and
`__able_checked_mul_signed`. An executable guard covers successful signed
boundaries plus recovery from maximum-plus-one, maximum-times-two, and
minimum-times-negative-one.

## Artifact and boundary integrity

All products were generated with `--no-fallbacks`, pass their public
verifiers, resolve 96 dependencies, and omit
`able/interpreter-go/pkg/interpreter`.

| Application/lane | Binary SHA-256 | Binary bytes | `compiled.go` SHA-256 | Go bytes |
| --- | --- | ---: | --- | ---: |
| Telemetry baseline | `e1521322e89ab656f1608200004a186313485a2f393526cc3db053442a532d4c` | 13,095,336 | `485159545a62259d5779a6e4d3e378cddf81ba72804c5054bf9e0620021e7963` | 4,019,962 |
| Telemetry candidate | `3f8dc0e4150920e1b2d0b801e436b7e603e365ec30079bc489bacae7c03edda3` | 13,093,512 | `684da5e07f574f1a55e05ca1a79c9828177ec7f351d72448f9c7f05e3bb94fa0` | 4,023,945 |
| Binary baseline | `bdf535c8bbc84f8d62e8765ff603a9ca74a2024767e0231662fd050143086b1c` | 14,063,144 | `527a236c1b0caeeced149afe5da0bbd86e3c762ef58c4127cd893c2899311807` | 4,254,688 |
| Binary candidate | `e1ac09b062dec428341712c883a65018a1ba2e2efc6c915fc71af3c11928dc69` | 14,061,296 | `681cf65f4153d181fa4effad32a3edc8911f7be4f8353d7ff4c79eb7d7d514ac` | 4,258,744 |
| Tree baseline | `859c4abc3749ea37b0e699d9ecfb8d4e713d2753c0ae9c24789830947015efa1` | 12,788,840 | `0c39b58140490faafe9a3a97ec97dd92345b9b172c04fba8ac9c387c62d982b9` | 4,234,652 |
| Tree candidate | `93e15548dd8ee1d65f1577d5048ca89abe902403d9b88f551800dcdde6c43302` | 12,784,808 | `500a53693a34ff012d09d3912230253402f3b8dd4e8b91537a9429335dc1a951` | 4,243,691 |

Generated source grows by only 0.10%, 0.10%, and 0.21%; binaries shrink by
0.01%, 0.01%, and 0.03%.

## Balanced runtime measurements

Nine Latin-square baseline/candidate/semantic-reference cohorts ran pinned to
CPU 15 with `GOMAXPROCS=1`. Telemetry used its unchanged default workload,
Binary Event used its existing amplified `--profile` workload, and each Tree
lane timed a batch of 300 unchanged default processes. Every output was
checked by the public verifier.

| Application | Baseline/candidate | Baseline/semantic | Candidate/semantic |
| --- | ---: | ---: | ---: |
| Telemetry | 1.6462x | 1.9502x | 1.1846x |
| Binary Event | 1.3315x | 2.2413x | 1.6832x |
| Tree Folds | 1.2648x | 1.8287x | 1.4459x |

The per-pair baseline/candidate ratios were:

- Telemetry: 1.6094x, 1.7739x, 1.5984x, 1.7500x, 1.5887x,
  1.5625x, 1.6480x, 1.6090x, and 1.6891x;
- Binary Event: every pair exceeded 1.20x;
- Tree Folds: every pair exceeded 1.16x.

## Allocation

Five balanced measurements per lane isolate the generated main phase and the
equivalent semantic calculation:

| Application/lane | Allocated bytes mean | Allocations mean | GC mean |
| --- | ---: | ---: | ---: |
| Telemetry baseline | 430,787,411.2 | 13,325,306.0 | 158.8 |
| Telemetry candidate | 430,787,398.4 | 13,325,306.0 | 159.0 |
| Telemetry semantic | 424,667,224.0 | 13,273,879.0 | 120.0 |
| Binary baseline | 42,770,513.6 | 798,760.8 | 16.6 |
| Binary candidate | 42,770,516.8 | 798,760.4 | 16.0 |
| Binary semantic | 11,409,688.0 | 262,203.0 | 2.0 |
| Tree baseline | 538,920.0 | 16,598.6 | 0.0 |
| Tree candidate | 538,920.0 | 16,598.6 | 0.0 |
| Tree semantic | 922,344.0 | 24,648.0 | 0.0 |

The baseline/candidate byte and object counts are identical within measurement
precision. The runtime improvement is therefore an execution-path result, not
an allocation or GC trade.

## CPU-profile mechanism

The merged profiles remove the intended helper frames:

| Application | Baseline samples | Candidate samples | Semantic samples | Removed baseline add/multiply |
| --- | ---: | ---: | ---: | ---: |
| Telemetry | 10.78 s | 6.24 s | 6.03 s | 3.77 s |
| Binary Event | 3.55 s | 2.48 s | 1.66 s | 0.97 s |
| Tree Folds | 1.45 s | 0.69 s | 0.66 s | 0.50 s |

Application calls to the generic signed add/multiply helpers are absent from
all candidate profiles. The remaining definitions are retained for dynamic
and internal fallback routes.

The largest generated-runtime owner repeated in all three candidate profiles
is now `__able_divmod_signed`: 1.55 seconds (24.84%) in Telemetry, 0.23
seconds (9.27%) in Binary Event, and 0.04 seconds (5.80%) in Tree Folds.

Merged profile hashes are:

| Application | Baseline | Candidate | Semantic |
| --- | --- | --- | --- |
| Telemetry | `311386115f8b7f33bad7bb24415fed9e07cc724e7ccb1322d4ed7d7ccdc5de8c` | `738c4474a831f1f2e2422c1c37504d4f85735c081830e73b2b82dffdc30e84e4` | `8cd05d04defbf3e1109ac28fc0be18fb690c932c2603c6ae37aa0721c074ceff` |
| Binary Event | `a4c17687c9d6fe346656d9e29b2f4f34f3966fbf988e794d9eeeb7e06fd9dcfd` | `f47347d7a3b2053be3c66dfd492f093cfde3c709ea7d7816680044c9a1260e08` | `250de0cffe41aaa9cc664edab5b1647d4e1e317b62a1d6406e6f3490091a65d9` |
| Tree Folds | `f19709dd190c2b1aeb9b585674afcb685ecc0840515a2d3992d0ff82b3e30a11` | `a5cc016b7ae58528eacd8f1cfaea8c8017c7d16a96373a3672b092f1237003d8` | `8ab71c49c1d51ae67f08b8faac5857850ab68aeb967d98d519b3d3e7cfc8089b` |

## Compilation cost

The first end-to-end Able builds were cold and noisy, especially Telemetry,
so the retention decision uses three balanced forced `go build -a` pairs per
generated application with one shared disk-backed cache, `GOMAXPROCS=1`,
`GOMEMLIMIT=1GiB`, and `GOGC=50`.

| Application | Baseline mean | Candidate mean | Paired geometric delta |
| --- | ---: | ---: | ---: |
| Telemetry | 42.547 s | 42.933 s | +0.91% |
| Binary Event | 42.457 s | 43.290 s | +1.97% |
| Tree Folds | 41.240 s | 42.110 s | +2.10% |

Peak RSS stayed below 0.94 GiB. This small generated-Go compile cost is
proportionate to the 20.9–39.3% runtime improvement and the near-neutral
source/binary sizes.

## Verification

The following bounded guards pass:

- generated-shape and executable `i64` checked-arithmetic tests;
- existing checked add/multiply overflow diagnostic fixtures, including exact
  recovery and source/call-frame output;
- fixed-integer, narrowing, contextual-literal, wide-integer, divmod, and
  fallback-free native-carrier guards;
- generic Enumerable, Iterator/filter-map, Result/Matcher, imported generic
  interface, HashMap, Array, and static-boundary guards;
- `go test ./cmd/ablec`.

The checked-in external public-target scoreboard and its selection/refresh
tests also pass. It was not relabeled with these measurements: Binary Event
uses its existing amplified profile contract, Tree Folds uses repeated
default-process batches, and the comparison lane is the stricter
semantics-matched Go control. Substituting those numbers into rows measured
under different public-target contracts would corrupt the scoreboard. This
dated record is the authoritative candidate A/B until the next complete
public-target refresh.

No stdlib, runtime, interpreter, bytecode VM, language, dependency,
benchmark-source, frozen-workspace, or WASM change was required.

## Safety and cleanup

All generated products, profiles, allocation captures, forced rebuilds, and
caches stayed under the disk-backed workspace
`/var/tmp/able-v12-checked-inline-20260803.K66pse`; none entered the RAM-backed
`/tmp`. Builds were serialized and used explicit Go memory limits; product
builds were capped at 6 GiB and profiles at 4 GiB. No process was killed and
no memory warning occurred.

After validating this record, its JSON companion, the logs, and the plan, the
exact 1,171,016 KiB workspace was removed. The path no longer exists and the
deletion is not recoverable.

## Next

Audit and, only if the static call shapes are sound, prototype general inline
lowering for statically typed signed Euclidean divmod.

Why: after checked add/multiply removal, `__able_divmod_signed` is the largest
generated-runtime owner repeated in all three unlike candidate profiles. It
accounts for 24.84%, 9.27%, and 5.80% of sampled CPU respectively.

What it entails: census `/` and `%` call shapes and result use, preserve
divide-by-zero and minimum-integer-divided-by-negative-one overflow control,
preserve Able's Euclidean quotient/remainder adjustment for negative values,
evaluate operands once, retain dynamic fallbacks, add exact semantic and
diagnostic guards, and repeat the balanced three-application A/B protocol.
Retain no code if the breadth bar does not clear.

Why it matters: it is the next evidence-backed primitive boundary between
generated Able and native Go. Removing it generically can move compiled
applications closer to native Go without adding nominal/container special
cases or crossing into the interpreter.
