# Checked signed divmod inline lowering: no-go

Date: 2026-08-03

## Decision

Reject the general statically typed signed Euclidean divmod inline-lowering
candidate. Retain no candidate compiler or test code.

The candidate was semantically sound and removed every application call to
`__able_divmod_signed`, but its runtime benefit did not repeat broadly:

| Application | Baseline mean | Candidate mean | Semantic mean | Candidate improvement |
| --- | ---: | ---: | ---: | ---: |
| Versioned Telemetry | 1.1667 s | 0.8576 s | 1.0491 s | **26.49%** |
| Binary Event Log, `--profile` | 0.1243 s | 0.1231 s | 0.0808 s | 1.03% |
| Concurrent Tree Folds, 300 processes | 1.2828 s | 1.2794 s | 1.0322 s | 0.26% |

All nine Telemetry pairs improved. Binary and Tree pairs were mixed and their
geometric changes are noise-level. This fails the required three-unlike-
application bar, so the candidate was removed even though it is a general
primitive rule.

## Candidate and semantic audit

The experiment covered statically typed `i8`, `i16`, `i32`, `i64`, and
`isize` `//`, `%`, and `/%` operations. The candidate:

- evaluated each operand exactly once and in source order;
- transferred the existing `DivisionByZeroError` control for a zero divisor;
- transferred the existing `OverflowError` control for minimum integer
  divided by negative one;
- used native typed Go division/remainder followed by Able's Euclidean
  correction for negative remainders;
- preserved native `DivMod<T>` result carriers and exact source diagnostics;
- left unsigned, `i128`, dynamic, and fallback helper routes unchanged.

Focused generated-shape and executable tests covered every signed width, all
operand-sign combinations, operand evaluation order, zero recovery, overflow
recovery, and `DivMod<isize>` construction. Existing divmod executable and
diagnostic fixtures also passed. After the no-go decision, the candidate files
and exact `generator_binary.go` call-site changes were removed.

## Artifact and boundary integrity

Fresh baseline, candidate, and semantic products all passed their public
verifiers. Every generated product resolved 96 dependencies and omitted
`able/interpreter-go/pkg/interpreter`. Baseline and candidate output was
byte-identical for each application.

| Artifact | Baseline bytes | Candidate bytes | Generated-source delta |
| --- | ---: | ---: | ---: |
| Telemetry binary | 13,093,504 | 13,093,136 | +6,044 bytes (+0.150%) |
| Binary Event binary | 14,061,280 | 14,059,944 | +3,045 bytes (+0.072%) |
| Tree Folds binary | 12,784,792 | 12,783,680 | +7,046 bytes (+0.166%) |

The candidate slightly shrank every binary while modestly growing generated
source. These size results do not override the failed runtime breadth gate.

## Balanced runtime measurements

Nine Latin-square baseline/candidate/semantic cohorts ran pinned to CPU 15
with `GOMAXPROCS=1`. Telemetry used its default workload, Binary Event used
its preserved `--profile` workload, and each Tree lane ran 300 unchanged
default processes. All 81 lane executions passed their public verifiers.

| Application | Baseline/candidate | Baseline/semantic | Candidate/semantic |
| --- | ---: | ---: | ---: |
| Telemetry | 1.3604x | 1.1121x | 0.8175x |
| Binary Event | 1.0104x | 1.5395x | 1.5237x |
| Tree Folds | 1.0026x | 1.2427x | 1.2394x |

The baseline/candidate paired ratios were:

- Telemetry: 1.2727x, 1.2921x, 1.4375x, 1.4023x, 1.3370x,
  1.2791x, 1.3736x, 1.4872x, and 1.3780x;
- Binary Event: 0.9231x, 1.0000x, 0.9231x, 1.0833x, 1.0000x,
  1.0833x, 0.9286x, 1.1818x, and 1.0000x;
- Tree Folds: 0.9462x, 1.0400x, 1.0242x, 1.0894x, 0.9437x,
  0.9697x, 0.9155x, 1.0593x, and 1.0508x.

## Allocation

Five balanced lightweight main-phase measurements per lane show no material
baseline/candidate change:

| Application/lane | Allocated bytes mean | Allocations mean | GC mean |
| --- | ---: | ---: | ---: |
| Telemetry baseline | 430,787,334.4 | 13,325,303.0 | 159.4 |
| Telemetry candidate | 430,787,340.8 | 13,325,303.0 | 159.0 |
| Telemetry semantic | 424,667,224.0 | 13,273,879.0 | 117.8 |
| Binary baseline | 42,770,443.2 | 798,760.6 | 16.4 |
| Binary candidate | 42,770,449.6 | 798,760.8 | 15.8 |
| Binary semantic | 11,409,630.4 | 262,203.4 | 2.0 |
| Tree baseline | 538,888.0 | 16,598.4 | 0.0 |
| Tree candidate | 538,920.0 | 16,598.6 | 0.0 |
| Tree semantic | 922,344.0 | 24,648.0 | 0.0 |

The candidate's effect is an execution-path change, not allocation, GC,
boxing, or a compiler/interpreter transition.

## CPU-profile mechanism

Five Telemetry, twenty Binary Event, and five hundred Tree profiles per lane
were merged after every execution passed its public verifier:

| Application | Baseline samples | Candidate samples | Semantic samples | Baseline divmod |
| --- | ---: | ---: | ---: | ---: |
| Telemetry | 6.01 s | 4.26 s | 5.56 s | 1.65 s (27.45%) |
| Binary Event | 2.55 s | 2.42 s | 1.58 s | 0.23 s (9.02%) |
| Tree Folds | 0.74 s | 0.79 s | 0.52 s | 0.04 s (5.41%) |

`__able_divmod_signed` is absent from all three candidate profiles. The
post-removal owners diverge: Telemetry is dominated by application and
allocation work, Binary Event by primitive HashMap hash/equality bridging,
and Tree Folds by nominal fold bodies and Go runtime work. No exact new
generated owner repeats materially across all three.

Merged profile hashes are:

| Application | Baseline | Candidate | Semantic |
| --- | --- | --- | --- |
| Telemetry | `e316892b4537d705350b023483bcbf76668234511abfd5777dd1a8e2de62b98a` | `5bf7435a8521d11dc4c6fe683bb630ecbbaed1135d765de3fad9d68a50c9e82e` | `c6e631f063879c33c6bb3c8c283c2d0321be5d7e5a5c7288f000d4ff4d37be13` |
| Binary Event | `e3e297d79add76aa2e9190e7d3b5cbc639aa6338fb115fc7af64b57ae61c2209` | `e4da3f63f240aedaa7508c5b229a8ee3a79255439e6196091ac6eb7dd9e3662b` | `29c2cd1da019339acda3d3b562452d738d05092466f222810741c18794c23406` |
| Tree Folds | `fc1b5695252f3586e0883ca121df9deb76c0189d027d96d5a25a6b138678de69` | `53584a0554744a4d561842e2251df8f041fc0ae3cdb814b06a86f17cf71f4959` | `0fe88c3ff643d6e1455b2439a7df5677be340dc791186115f5879996ee08b6c6` |

## Compilation cost

Three balanced forced `go build -a` pairs per application used one shared
disk-backed cache with `GOMAXPROCS=1`, `GOMEMLIMIT=1GiB`, and `GOGC=50`.

| Application | Baseline mean | Candidate mean | Paired geometric delta |
| --- | ---: | ---: | ---: |
| Telemetry | 42.320 s | 43.010 s | +1.62% |
| Binary Event | 47.870 s | 44.983 s | -5.95% |
| Tree Folds | 43.137 s | 42.520 s | -1.42% |

Ambient variation is visible in Binary's individual 43.42–50.54 second
spread. Peak RSS stayed below 0.90 GiB, all builds completed below one minute,
and there is no stable compile-cost regression.

## Verification and safety

After removing the candidate, the retained compiler passes:

- `TestCompilerDivModConcreteCarrierStaysNative`;
- executable division-by-zero, division-ops, divmod, and divmod-overflow
  fixtures;
- exact division-by-zero and divmod-overflow diagnostic parity.

All builds and measurements were serialized under explicit memory limits and
kept in a disk-backed `/var/tmp` workspace. No task artifact entered the
RAM-backed `/tmp`, no process was killed for memory pressure, and no memory
warning occurred. After validating this record and the logs, the exact
1,039,168 KiB disposable workspace was removed; its path no longer exists and
the deletion is not recoverable.

## Next

Refresh the generated-code and generated-runtime owner census across all 47
stable strict compiled applications using the retained compiler.

Why: removing divmod experimentally exposed no next exact owner shared by the
three witnesses, while retaining divmod fails the broad A/B bar. A corpus-wide
refresh is needed to find a different cost that is material in three unlike
programs rather than optimizing Telemetry or one container family.

What it entails: rebuild and verify the current strict products under
serialized memory caps; confirm interpreter-free dependency graphs; collect
representative current profiles; map hot generated/runtime frames back to
application source and native-carrier boundaries; and admit a prototype only
if one exact avoidable owner repeats materially in at least three unlike
applications. If none does, retain no compiled code and move the active
performance lane to the current bytecode frontier.

Why it matters: this preserves the route toward native Go performance while
enforcing the project's generality rule. It prevents a locally attractive
primitive or named-container change from becoming permanent without evidence
that unlike Able programs benefit.
