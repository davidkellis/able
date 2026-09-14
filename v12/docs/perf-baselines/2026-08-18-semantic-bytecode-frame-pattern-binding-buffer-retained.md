# Semantic bytecode frame pattern-binding buffer retained

Date: 2026-08-18

Decision: retain.

## Immediate goal

Remove the repeated tentative-binding allocation attributed to
`Executor.matchClausePattern` without changing pattern semantics, frame
ownership, native carriers, the semantic ABI format, or the boundary to the
legacy interpreters.

The previous retained profile frontier sampled this owner at 32.50 MiB in
channel rollup, 26.00 MiB in document pipeline, and 31.00 MiB in sensor
calibration. Each clause allocated a fresh binding slice and a successful
clause then copied those values into storage already owned by the pooled
`executionFrame`.

## Constraints preserved

- Pattern matching remains transactional: failed patterns publish no values.
- A guard sees the successful pattern's bindings, and guard rejection clears
  them before another clause executes.
- Nested positional struct, static Array, and rest patterns preserve binding
  order and object identity.
- Recursive calls use separate active frames and cannot alias tentative state.
- Tentative cells remain heap roots until the clause is accepted or rejected.
- Frame release clears retained references.
- The semantic runtime continues to import neither `pkg/interpreter` nor
  `pkg/runtime`.

## Live inventory

A temporary opt-in diagnostic counted binding width and outcome in one
verifier-backed, warm-image execution of each governing application. It was
removed before the candidate build.

| Application | Width 0 fail | Width 0 success | Width 1 fail | Width 1 success | Width 6 success | Total clauses |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Channel rollup | 782,529 | 76,766 | 519,212 | 1,224,978 | 0 | 2,603,485 |
| Document pipeline | 956,480 | 20,548 | 433,153 | 1,369,090 | 0 | 2,779,271 |
| Sensor calibration | 847,360 | 31,744 | 314,113 | 1,160,706 | 8,192 | 2,362,115 |

The inventory covers both success and rollback at high volume. Sensor's
six-binding clauses provide a nontrivial sizing witness rather than proving
only the common one-binding case.

## Production-neutral model

The test-owned model compares the old allocate-per-clause behavior with reuse
of frame-owned capacity. Five fixed-CPU repetitions followed the allocation
check.

| Binding width | Baseline allocations/run | Model allocations/run | Production allocations/run | Baseline ns/op samples | Reuse ns/op samples |
| ---: | ---: | ---: | ---: | --- | --- |
| 1 | 1.00 | 0.00 | 0.00 | 62, 39, 40, 40, 73 | 23, 23, 23, 23, 47 |
| 6 | 1.00 | 0.00 | 0.00 | 158, 164, 157, 155, 155 | 81, 82, 81, 81, 82 |

The same feasibility guard proves nested struct/Array/rest order and identity,
failed-pattern and rejected-guard clearing, recursive-frame isolation, release
clearing, and collector rooting. The production path is included in the
allocation assertion so the model cannot authorize an implementation that
still allocates.

## Retained implementation

`matchClausePattern` now accepts the current frame-owned slice. It reslices
existing capacity to the clause width, clears reused cells, and allocates only
when a frame first needs a larger width. Failure and error paths clear and
truncate the tentative values. Success leaves them on that frame for the
existing bind/guard instructions, eliminating the second copy.

The frame buffer was added to both semantic heap root walks: ordinary
collection roots and the wide-arena live-chunk rotation. `clearPatternState`
continues to clear references before returning a frame to its code-owned pool.

This is a general execution-frame rule. It contains no application,
benchmark, member-name, primitive, container, or user-nominal branch.

## Repeated application A/B

Protocol:

- frozen baseline SHA-256
  `798005d1f444f19cff42bb88042511fe2266535f3389addcf208cb43ee3cbfd7`;
- retained candidate SHA-256
  `639c7502098a064865690dce6fd12e9774553e216f16e4509ad708d1f5daba05`;
- CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes;
- five alternating pairs per application after an untimed warmup;
- separate warm image caches for each binary and application;
- semantic-bytecode selection, cache hit, and external canonical-output
  verification required for every timed process;
- busy-CPU preflight intentionally omitted because this is an active
  workstation; repeated paired means are the noise control.

| Application | Baseline mean | Candidate mean | Change | Candidate wins |
| --- | ---: | ---: | ---: | ---: |
| Channel rollup | 2.040 s | 1.960 s | -3.92% | 5/5 |
| Document pipeline | 1.968 s | 1.882 s | -4.37% | 5/5 |
| Stencil reduction | 0.672 s | 0.668 s | -0.60% | 2/5 |
| Signal dispatch | 0.568 s | 0.562 s | -1.06% | 3/5 |
| Transform chain | 1.198 s | 1.204 s | +0.50% | 2/5 |
| Policy callbacks | 0.306 s | 0.304 s | -0.65% | 2/5 |
| Sensor calibration | 2.558 s | 2.464 s | -3.67% | 5/5 |

All 70 timed processes selected semantic bytecode, hit the prepared image, and
verified. The three high-volume allocation witnesses win all 15 pairs. The
remaining four rows are neutral at the timer's 10 ms resolution, including a
0.50% transform-chain increase. Across all seven rows the candidate/baseline
geometric ratio is 0.980159601, a 1.984% improvement.

The raw timing TSV hashes to
`af56649b70a3999bd3c9d2c79259b0bf8bb699930ba25a89dc9df79bf8a5d4c7`.
The candidate is 50,865,552 bytes, 160 bytes larger than the 50,865,392-byte
baseline.

## Refreshed attribution

One candidate CPU and alloc-space profile was collected for each application;
all seven selected semantic bytecode, hit the image cache, and verified.
`matchClausePattern` alloc-space is zero/below the sample floor in every row.
Its remaining cumulative CPU is 110 ms (5.73%) in channel, 140 ms (7.78%) in
document, and 110 ms (4.53%) in sensor; it is below the sample floor in the
other rows apart from call-stack-only policy samples. That is real matching
work rather than the removed tentative slice allocation.

The largest sampled allocation owners, `NewFields`, heap slots/layouts, and
struct backing cells, create required live semantic state and remain closed.
The next exact repeated redundant owner is parsing immutable
`struct_literal|...` builtin metadata during every execution. `strings.genSplit`
attributes 28.50 MiB through `structLiteral` in channel, 18.50 MiB in document,
and 21.50 MiB in sensor, plus 0.50 MiB in transform. This is not Able String
splitting; it is runtime decoding of frozen program metadata.

## Performance mission status

The retained candidate still trails the prior verified reference cohort:

| Application | Candidate/Python | Candidate/Ruby |
| --- | ---: | ---: |
| Channel rollup | 54.75x | 42.79x |
| Document pipeline | 102.84x | 48.63x |
| Stencil reduction | 9.58x | 7.68x |
| Signal dispatch | 9.91x | 7.81x |
| Transform chain | 10.92x | 10.97x |
| Policy callbacks | 6.79x | 7.09x |
| Sensor calibration | 103.53x | 40.13x |

The bytecode mission therefore remains open. The compiled mission remains
closed and was not changed.

## Verification

- Focused live pattern and feasibility guards pass three times; the verbose
  feasibility run completes in 0.40 s.
- `go test ./internal/semanticabi` passes in 0.002 s.
- `go test ./internal/semanticabi/programlower` passes in 59.125 s.
- `go test ./cmd/able` passes in 84.477 s at package level.
- Full `go test ./internal/semanticruntime` passes in 216.749 s, 217.33 s wall,
  at 856,232 KiB peak RSS with zero swaps.
- The semanticruntime dependency graph contains neither legacy runtime.
- All five changed files are below 1,000 lines.

No compiler, semantic ABI format, stdlib, legacy interpreter/runtime,
language, dependency, benchmark, non-primitive nominal, or WASM change was
made.

## Next tranche

Build a production-neutral predecoded struct-literal metadata model across
channel rollup, document pipeline, and sensor calibration before changing
execution.

Why: those three unlike applications allocate 28.50 MiB, 18.50 MiB, and 21.50
MiB respectively by repeatedly splitting immutable `struct_literal|...`
metadata. Required object storage is larger but is not redundant; this is the
largest exact shared removable owner left by the candidate profiles.

What it entails: inventory unique literal descriptors, execution counts,
positional/named/update modes, and malformed cases; decode descriptors once
into code-owned immutable plans; prove parity for field order, updates,
duplicate/unknown fields, static Array handling, generic/package-qualified
return types, malformed diagnostics, concurrency, roots, and image-cache
reloads; measure allocation and repeated CPU before production work; then run
the same seven-application five-pair verifier gate if the model clears.

Why it matters: program metadata is already fixed before execution. Removing
its repeated string splitting and transient name slices advances the
single-owner semantic runtime without boxing values, specializing a nominal
type, changing the ABI, or crossing into the legacy interpreter.
