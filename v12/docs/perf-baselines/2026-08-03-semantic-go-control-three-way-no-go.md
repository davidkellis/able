# Semantic Go control three-way gate: no-go

Date: 2026-08-03

## Decision

Close this tranche with no compiler, generated-runtime, interpreter, bytecode
VM, canonical-stdlib, language, dependency, benchmark, frozen-workspace, or
WASM production change.

Minimal handwritten Go controls now preserve the relevant Able contracts:

- Fib returns `(int32, *control)`, propagates failures from both recursive
  calls, and checks `i32` addition rather than wrapping.
- Matrix Multiply uses pointer-wrapped native Go slices with length-zero,
  capacity-`n`, append-based construction; signed `i32` indexing; explicit
  bounds failures; and no rectangular-row assumption.

Generated Able is 2.17% faster than the semantic Fib control and 4.41% slower
than the semantic Matrix control in the accepted geometric paired results.
The Matrix residual is below 5%, its paired range crosses parity, and its
generated assembly is already no larger in static instruction count than the
semantic control. No stable material residual was admitted, so the required
third-unlike-application gate was not opened.

## Diagnostic controls and parity

The controls live under `v12/tools/semantic-go-controls/` and are deliberately
separate from the canonical benchmark sources. They do not change the public
inputs or verifiers.

Focused tests cover:

- successful and overflowing checked `i32` addition/multiplication;
- successful Fib evaluation and checked command-line parsing;
- Array length-zero/capacity-`n` construction and append growth;
- successful and failing bounds access;
- ragged Matrix row rejection; and
- a small successful Matrix calculation.

`go test ./...` passes in 0.002 seconds for the changed Matrix package; the Fib
package is cache-fast and its uncached focused run previously completed in
0.004 seconds. A process-level parity case also passed: generated Able and the
semantic control both run Fib `47` with exit status 1, zero stdout, and the
same `integer overflow` stderr.

## Product integrity

Fib and Matrix Multiply were rebuilt with `--no-fallbacks`. Both exact
products pass their public verifiers, resolve 96 dependencies, and omit
`able/interpreter-go/pkg/interpreter`.

| Application | Argument | Generated `compiled.go` SHA-256 |
| --- | --- | --- |
| Fib | `45` | `3eaf44e3c411f57f8e0a22817c5b43c97588eec0df54302a51d1e2c4a7ed8782` |
| Matrix Multiply | `1000` | `153ac9c84d1c4999f2b649c75656f409fed73ebe20d6442dc603b81e598eeefa` |

## SSA and assembly

Normal Go 1.26.5 optimized builds were used for all three lanes. Static totals
include cold failure, allocation, write-barrier, slice-growth, and stack-growth
paths; they are not dynamic instruction counts.

| Application / lane | Text bytes | Instructions | Branches | Calls |
| --- | ---: | ---: | ---: | ---: |
| Fib generated Able | 229 | 68 | 6 | 6 |
| Fib semantic Go | 200 | 61 | 7 | 4 |
| Fib public Go | 84 | 27 | 3 | 3 |
| Matrix generated Able | 1,765 | 398 | 40 | 29 |
| Matrix semantic Go | 1,701 | 402 | 45 | 29 |
| Matrix public Go | 812 | 189 | 27 | 15 |

Fib's generated and semantic successful paths have the same two recursive
control-result tests, sign extension, checked 64-bit addition, range test, and
native result return. Their differences are cold failure construction and
call-frame enrichment.

Matrix's generated and semantic inner iterations both widen the `i32` loop
index, check both potentially ragged row lengths, load native `float64`
elements, and execute direct `MULSD` / `ADDSD`. The semantic control contains
no generic access-helper or formatter call in the successful hot loop.
Generated Able actually has four fewer static instructions and five fewer
branches than the control while retaining the same 29-call total.

The adjacent JSON records every SSA and objdump fingerprint.

## Three-way measurement

The harness pinned all workloads to CPU 2 with `GOMAXPROCS=1`. Before every
application cohort, CPU 2 passed three consecutive samples with no more than
5% busy time or I/O wait. The host was naturally busy, so the harness waited
between 1 and 23 preflight attempts instead of pausing unrelated work.

Six Latin-square lane orders were executed for each application. Application
order reversed on alternate rounds, and every lane occupied each timing
position exactly twice per application. All 36 timed processes completed
within 55 seconds and passed the public verifier; every
application/implementation lane produced one stable stdout hash.

The complete six-cohort raw evidence is retained. Applying the established
15% spread screen identified one timing-intruded cohort per application:

- Fib round 3 contained the maximum sample in all three lanes, including a
  5.159-second Able sample. Removing that whole cohort reduces lane spreads
  from 20.63%-52.51% to 4.56%-7.62%.
- Matrix round 4 contained the public lane's farthest observation from its
  median. Removing that whole cohort reduces the public spread from 15.96% to
  5.48%; the other lane spreads remain below 10%.

Five accepted cohorts remain for each application, every lane still appears
in every timing position, and no individual timing was removed from a retained
cohort.

| Application / lane | Accepted mean | Accepted geometric mean | Spread |
| --- | ---: | ---: | ---: |
| Fib generated Able | 3.499251 s | 3.498212 s | 7.62% |
| Fib semantic Go | 3.576845 s | 3.575758 s | 7.36% |
| Fib public Go | 3.191379 s | 3.190931 s | 4.56% |
| Matrix generated Able | 1.062583 s | 1.061985 s | 8.13% |
| Matrix semantic Go | 1.017526 s | 1.017106 s | 9.31% |
| Matrix public Go | 1.003681 s | 1.003461 s | 5.48% |

| Application | Able / semantic Go | Able / public Go | Semantic / public Go |
| --- | ---: | ---: | ---: |
| Fib | 0.978313x | 1.096298x | 1.120600x |
| Matrix Multiply | 1.044124x | 1.058322x | 1.013598x |

These are geometric means of same-cohort ratios. The unfiltered six-cohort
Able/semantic ratios are 1.017187x for Fib and 1.030996x for Matrix; both
remain below 5%, so the no-go decision does not depend on the spread-screen
exclusions.

Fib therefore reaches 102.22% of semantic-Go performance. Matrix reaches
95.77% of semantic-Go performance, satisfying the project target against an
equivalent implementation, while reaching 94.49% of the less strict public
reference in this cohort.

## Host and cleanup safety

All builds were serial and used the disk-backed workspace
`/var/tmp/able-v12-semantic-go-controls-20260803.c6SgbQ`. Able product builds
used a user cgroup with `MemoryHigh=4G` and `MemoryMax=6G`; Go builds used
`GOMEMLIMIT` of 1 GiB or 4 GiB for the two serialized generated-package SSA
captures, `GOGC=50`, and `GOMAXPROCS=1`.

Available memory remained about 46 GiB. No Able artifact was written under
RAM-backed `/tmp`, no process was killed, and no memory warning occurred.
About 12 MiB of superseded task-owned diagnostic outputs were removed during
the tranche. After durable evidence publication, the exact 655,332 KiB task
workspace was removed; the task path no longer exists. That deletion is not
recoverable, while the raw timing evidence and artifact fingerprints remain
checked in.

## Next

Audit comparator equivalence across the 47 stable strict compiled rows before
selecting another compiler candidate.

Why: Fib and Matrix show that the public Go gap can combine required Able
semantics, avoidable generated overhead, and process/host floors. The official
scoreboard currently treats those components as one number.

What it entails: classify each stable row's Go reference for matching checked
arithmetic, Array length/capacity/bounds behavior, failure/control behavior,
and launch-floor dominance; retain public Go as a reference; add semantic
controls only for sustained rows where the contract differs; and select at
least three unlike sustained misses with the same semantics-aligned residual.
Do not change production code during the audit.

Why it matters: this produces an achievable and honest 95%-of-equivalent-Go
denominator, prevents required language semantics from driving unsafe
optimizations, and identifies the next genuinely avoidable lowering or runtime
cost with enough breadth to justify implementation.
