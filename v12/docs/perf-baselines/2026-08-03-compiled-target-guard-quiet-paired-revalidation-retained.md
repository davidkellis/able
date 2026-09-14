# Compiled target-guard quiet paired revalidation retained

Date: 2026-08-03

## Decision

Retain the revalidation evidence and no compiler, runtime, interpreter,
bytecode VM, canonical-stdlib, benchmark, dependency, language, frozen
workspace, or WASM change.

All 80 timed processes passed their public verifiers: ten alternating Able/Go
pairs each for Fib, Binary Trees, Matrix Multiply, and Pi Digits. Binary Trees
and Pi Digits meet the project's 95%-of-Go target. Fib and Matrix Multiply
remain real target misses. Because only two unlike regressions remain in this
control cohort, no exact owner can satisfy the required three-program breadth
gate and profiling was not admitted.

## Result

| Application | Able mean | Go mean | Able / Go | Paired geometric ratio (95% CI) | Target |
| --- | ---: | ---: | ---: | ---: | --- |
| Fib | 3.4651 s | 3.1789 s | 1.0900x | 1.0902x [1.0470, 1.1351] | no |
| Binary Trees | 9.2662 s | 9.5410 s | 0.9712x | 0.9715x [0.9500, 0.9935] | yes |
| Matrix Multiply | 1.0151 s | 0.8983 s | 1.1301x | 1.1298x [1.1119, 1.1479] | no |
| Pi Digits | 1.0803 s | 1.1552 s | 0.9352x | 0.9353x [0.9294, 0.9413] | yes |

Odd pairs ran Able first; even pairs ran Go first, and even rounds reversed the
application order. The exact arithmetic mean ratios are the target authority;
paired geometric ratios and confidence intervals show within-pair dispersion.

## Product integrity

- All four applications rebuilt with `--no-fallbacks`.
- Each exact generated module resolves 96 dependencies.
- No dependency graph contains `able/interpreter-go/pkg/interpreter`.
- All four generated-tree hashes exactly match the 2026-08-02 corpus.
- Executable hashes differ because ordinary untrimmed Go fingerprints are
  build-path-sensitive. Rebuilding the unchanged Fib tree under a second path
  produced another hash and a 24-byte size difference. Current executable
  sizes differ from the prior corpus by no more than 0.034%.

The unchanged generated trees rule out drift between the 2026-08-02 corpus
products and this revalidation. The earlier apparent Binary Trees and Pi
Digits degradation was host contention. Fib and Matrix Multiply remain
current optimization targets.

## Host and safety protocol

The initial cohort used a simultaneous five-sample quiet gate at
busy <= 5% and I/O wait <= 5%, selecting logical CPUs `5,4,7,14`.
Serial applications used the first CPU and Binary Trees used all four.
MarketLab service cgroups and identified manual process trees were reversibly
frozen/stopped, with an exit trap restoring them after every attempt.

A newly launched MarketLab DuckDB refresh was detected before round 10, after
rounds 1-9 had completed. The runner stopped before any round-10 sample,
restored external work, then resumed only round 10 on the same CPU pool after
a ten-second settle, memory/heavy-process checks, and a 15% intrusion guard.
No measured process overlapped a detected heavy workload.

The task used disk-backed `/var/tmp`, `GOMEMLIMIT=1GiB`, `GOGC=50`, a 24 GiB
available-memory floor, and Go 1.26.5. Before building, 17 verified-dead Go
build trees were removed, including about 218 MiB from RAM-backed `/tmp`.
After publication, the exact task workspace (about 546 MiB) and
validation-created `v12/__pycache__` were removed; no task path remains.

## Evidence

- `2026-08-03-compiled-target-guard-quiet-paired-revalidation-retained-raw.json`
- `2026-08-03-compiled-target-guard-quiet-paired-revalidation-retained.json`
- Prior corpus:
  `2026-08-02-corrected-opaque-host-strict-corpus-preserved-compiled.json`

## Next

Profile Fib, Matrix Multiply, and Binary Trees for one exact material owner
shared by all three unlike generated products.

Why: Fib and Matrix Multiply are durable misses, but two applications are not
enough to admit a general compiler/runtime optimization. Binary Trees is a
materially long native-carrier control that now beats Go.

What it entails: collect current main-phase CPU and allocation profiles,
identify the largest exact generated/runtime owner present in all three unlike
applications, and run verifier-backed balanced A/B/Go measurements only if
that owner exists. Binary Trees must remain non-regressing. Retain no code if
there is no shared material owner.

Why it matters: this resumes the immediate goal of keeping Able primitives on
native Go carriers and avoiding semantic-boundary boxing without promoting a
two-program coincidence or a benchmark-specific rule.
