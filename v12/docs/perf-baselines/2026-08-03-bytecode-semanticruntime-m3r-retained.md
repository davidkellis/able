# Bytecode semantic-runtime M3R retained

Date: 2026-08-03

## Decision

Retain M3R as an opt-in `semantic-bytecode` whole-instance execution path.
Legacy bytecode remains the default. Unsupported programs select a fresh
legacy bytecode instance before evaluation; execution errors after semantic
selection never fall back.

M3R closes the synchronous zero-crossing base required by M4. It changes no
Able language semantics, compiler carrier, canonical stdlib source,
dependency, or WASM path.

## Production representation

The retained executor predecodes reachable instruction/function metadata,
indexes function code directly, reuses per-code frames and argument slots,
and exposes all active registers through one enumerated frame root.

Wide primitive register values use an executor-private generation-checked
handle and auxiliary bits. No reserved `Cell.Aux` marker was retained.
Transient wide values materialize into canonical semantic-heap cells before
heap, global, root, or host escape. Nominal objects and Arrays continue
through the shared semantic heap and ordinary identity/tracing rules.

The semantic package still imports no legacy runtime, interpreter, compiler,
Go-binding adapter, or AST. The CLI owns AST-dependent whole-program lowering
and selects the semantic instance before `Execute`.

## Pre-start admission and fallback

`--exec-mode=semantic-bytecode` performs whole-program lowering, typechecking,
feature preflight, instance construction, and executor construction before
program evaluation. A rejected program then constructs a fresh legacy
bytecode interpreter. The default `bytecode` mode is unchanged.

During the production A/B gate, Array Slice Window exposed a general admission
cost: the CLI typechecked once and `LowerProgram` typechecked the same
`driver.Program` again. `LowerProgramWithCheck` now returns the exact check
result already used for call resolution, so semantic admission reports that
result without repeating analysis. The invalid-program guard proves that
diagnostics still prevent selection and output.

## Correctness and resource guards

The retained tests cover:

- stale wide-register generation rejection;
- wide escape materialization and rooting through collection;
- one consolidated active-frame root;
- rejection before root opening or heap allocation;
- pre-start selection and fresh legacy fallback;
- typecheck rejection before selection;
- canonical collection and identity behavior;
- production reverse-import exclusion; and
- the three governing applications with zero ordinary crossings and exact
  declared host-crossing counts.

The complete semantic ABI and semantic-runtime suites pass. The focused CLI
selection tests pass in 2.205s. A broad `cmd/able` attempt reached its 60s
limit inside an unrelated live Git dependency download; no timeout was
extended.

## Final five-pair production gate

The exact production binary had SHA-256
`65fa53a09d5be29f22c5d5a8332293d8712b1165c902c059e900f73e347e9dab`.
Measurements were serialized on logical CPU 2 with alternating order,
`GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, 55s per-process timeouts, and a
disk-backed `/var/tmp/able-v12-semanticruntime-m3r-20260803` workspace.
The active workstation was not required to become idle.

Every semantic and legacy output passed its external verifier, and every pair
was byte-identical.

| Application | Semantic samples | Legacy samples | Semantic mean | Legacy mean | Change |
|---|---|---|---:|---:|---:|
| Fixed Width 128 | 7.25, 9.44, 8.28, 6.59, 6.68 | 8.26, 9.45, 8.02, 7.67, 7.26 | 7.648s | 8.132s | -5.95% |
| Distance Field | 1.24, 1.17, 1.21, 1.22, 1.26 | 5.53, 5.63, 5.69, 5.35, 5.99 | 1.220s | 5.638s | -78.36% |
| Array Slice Window | 0.61, 0.61, 0.62, 0.67, 0.64 | 0.60, 0.62, 0.65, 0.71, 0.64 | 0.630s | 0.644s | -2.17% |

Paired geometric semantic/legacy ratios are 0.9353, 0.2165, and 0.9792.
No governing timing row regressed.

Fixed Width semantic peak-RSS samples were 177,832, 180,312, 181,788,
180,520, and 167,832 KiB, for a 177,656.8 KiB mean. Legacy samples averaged
203,137.6 KiB. M3R therefore lowers Fixed peak RSS by 12.54% and closes the
M3P memory gap.

## Retained state

M0-M3R are retained. The synchronous semantic subset owns values, identity,
collections, frames/control, errors/cleanup, and its declared scalar host
effects without an ordinary conversion boundary. Legacy bytecode remains the
default and remains the pre-start fallback for unsupported programs.

No named-container, non-primitive nominal, application, or benchmark-specific
rule was added. No `able-stdlib`, legacy runtime/interpreter, compiler,
language, dependency, or WASM change was required.

## Next recommendation

Complete M4: structured effects, dynamic boundaries, and concurrency.

Why next: M3R proves that the synchronous semantic owner is correct,
zero-crossing, and competitive in both time and Fixed memory. Unsupported
effect and identity-bearing programs are now the principal coverage barrier.

What it entails: add structured request/result records and stable IDs for
futures, channels, mutexes, await/cancel/wakeup, files, clocks, processes, and
extern objects; enumerate every host-retained semantic root; add Future Await
Race as a fourth governing application; and repeat deterministic scheduler,
leak, parity, zero-crossing, and five-pair gates.

Why it is important: broad bytecode applications cannot approach the
Python/Ruby target while concurrency and host-heavy programs always select
legacy. M4 expands coverage without restoring boxing, split heaps, or
mid-instance fallback.
