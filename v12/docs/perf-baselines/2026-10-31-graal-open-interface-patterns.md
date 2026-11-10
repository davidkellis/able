# Checked interface patterns and primary warmed measurement

Compiler: `29deba30bcfa9b687170f1f5e0c640a96257afce8322187217b02784cb0ec84c`.
Specification: `ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
Full v12 and universal warmed execution within 1.02 of native Go remain unmet.

[Implementation and continuation](../../design/graalvm-open-interface-patterns.md)
explain the shared checked dictionary adapter, consumer-scoped projector,
reference gaps and the remaining mixed-width compound storage failure.
[Nullable profiling](../../design/graalvm-nullable-field-profiling.md) records
three rejected performance trials; the production Java runtime is unchanged.

## Correctness

- Full JVM short: pass, 450.483s; 1,361 passing leaf tests, longest 17.55s.
- Full strict Go tree-walker: pass, 169.230s wall time.
- Full strict Go bytecode: pass, 200.977s wall time.
- Each Go suite has 3,077 passing leaf tests; longest 9.56s/13.30s.
- Scoped vet, formatting and a byte-identical frozen-overlay rebuild pass.
- Compatibility: 413/446. All preceding 445 source/oracle/status records match.
- Remaining compatibility counts: nine compile errors, three mismatches,
  ten unverified diagnostic cases and eleven unverified setup cases.
- New shared fixture: 28 expected lines in both Go modes and the JVM.
- Four exact generic/interface/union/Future programs: 12 passing executions.
- Consumer-scope counterfactual: expected failure, A's private implementation
  incorrectly used by B when only the projector's scope key is removed.
- All 74 checksum smokes: 148 excluded warmup and 740 sample checks pass.
  All 179 preceding workload inputs remain; two new matched inputs are added.
- The root wrapper still fails its historical native hot-tier spec fingerprint.

These results establish the tested increment. The complete normative audit,
general flow/storage inference, generic proofs, nominal conversion and namespace
publication/lifetime remain open. Failed initial drafts, launcher/compiler
setup errors and the supplemental smoke-controller repair are retained.

## New interface-pattern workload

Able and native Go select two mutable struct receivers and a nonconforming
receiver through an erased channel boundary, assert the Read interface, call
its method or take the missing-implementation arm, and accumulate the result.
Each call performs one million iterations. Setup/close remain inside the call.
The independent checksum is 333333999999.

Five alternating cohorts use 10,000 excluded calls and 100 timed samples per
implementation. All 100,000 excluded warmup and 1,000 timed checksums pass.
The JVM uses GraalVM 25.0.4, `-Xbatch`, one active processor, 128MiB initial and
512MiB maximum heap; both implementations are pinned to CPU 0, with native Go
using GOMAXPROCS=1. Compilation, process launch and dynamic installation are
recorded separately from sampled method execution. Normal allocation/GC costs
remain included; virtual-thread allocation counters do not establish an exact
allocation rate.

| Native Go mean | JVM mean | JVM / Go | Requested limit |
| ---: | ---: | ---: | ---: |
| 3.768328ms | 4.010358ms | 1.064227 | 1.02 |

Paired cohort ratios are 1.070476, 1.102135, 1.109208, 0.978998 and 1.067451.
A descriptive 95% t interval from the five paired ratios is 1.001244–1.130063.
The mean misses the limit, and the uncertainty does not establish native parity.
No cohort or sample is removed.

The supplemental TimestampedBench harness keeps the original measured method
call, records its existing start timer, and emits one excluded epoch/nanotime
pair. The primary compilation logs can therefore be aligned with every sample
phase. No JVM compilation request/publication, reviewed invalidation/deoptimization
or spanning compilation task occurs in any timed phase, including a 2ms clock
margin. Timed first-half/second-half mean ratios range from 0.99301 to 1.00249.

Read-only monitoring admits the window after 60 seconds without observed
build/test work and records no such interference throughout measurement.
The shared host still has ordinary background activity; cohort variation is
retained in the reported uncertainty. This is a phase-verified measurement of
one supplemental workload. Earlier workload scores do not transfer to this
compiler, and the preceding seven misses remain unresolved.

## Replay and evidence

The [source manifest](2026-10-31-graal-open-interface-patterns-source-manifest.json)
binds selected sources, the complete parent closure, compiler binaries, raw
reports, primary timestamps/compilation logs, rejected trials and replay tools.
Archives deduplicate identical artifacts by SHA-256 and retain their original
path mappings. Historical source/evidence manifests remain unchanged.

The code closure is a delta over the preceding assignment-conversion closure.
Restore the parent closure and selected delta, apply the supplied Go overlay,
and build `./cmd/ablegraal` from `v12/interpreters/go`. The retained closed build
has the selected compiler's exact hash. Use a fresh extern cache when changing
runtime ABI, a disk-backed temporary directory, and the retained Java wrapper
for explicit-empty stderr conformance oracles. Primary benchmarks use the
retained controller/harness and record their effective Java flags.

Continue with general compound/shared storage and actual hot interface-adapter
profiles. Preserve the current baseline's virtualized semantic snapshots; all
three nullable-field candidates fail to justify selection.
