# Able v12 Roadmap

This file is the forward-looking roadmap and current handoff. Completed work
belongs in `LOG.md`, `v12/LOG.md`, and the dated records under
`v12/docs/perf-baselines/`; it should not accumulate here.

## Session Start

1. Read `AGENTS.md`, this file, and `spec/full_spec_v12.md` completely.
2. Read the latest entries in `LOG.md` and `v12/LOG.md`, plus every record
   linked from the current handoff.
3. Inspect the dirty worktree before editing. Preserve all existing changes and
   untracked files.
4. Work only in v12 unless a maintainer explicitly requests an archival v10 or
   v11 fix.
5. Follow the authoritative performance frontier below. Fix an existing
   correctness failure before continuing performance work.

## Mission

- Compiled Able applications must reach at least 95% of equivalent Go
  performance and should exceed Go where practical.
- Bytecode Able applications must reach at least 95% of equivalent Python and
  Ruby performance and should exceed both where comparable.
- Use broad, feature-covering benchmark applications. Retain only general
  compiler, runtime, VM, or canonical-stdlib rules that help unlike programs.
- Primitive Able types and static Arrays use native Go carriers. Non-primitive
  nominal types use shared nominal translation and semantic encoding; never
  add named-container or other non-primitive nominal compiler rules.
- Update `../able-stdlib` only for a general stdlib correction or optimization.
  Keep `v12/stdlib-deprecated-do-not-use` read-only.
- Do not begin WASM work until compiled and bytecode performance goals are met.

The architectural overview is
`v12/design/performance-competitiveness-vision.md`. The combined compiled and
bytecode comparison is
`v12/docs/perf-baselines/external-scoreboard-current.{json,md}`.

## Current Handoff

Start from:

- `v12/docs/perf-baselines/2026-08-18-semantic-bytecode-predecoded-struct-literal-metadata-retained.md`
- `v12/docs/perf-baselines/2026-08-18-semantic-bytecode-predecoded-struct-literal-metadata-retained.json`
- `v12/docs/perf-baselines/2026-08-18-semantic-bytecode-frame-pattern-binding-buffer-retained.md`
- `v12/docs/perf-baselines/2026-08-18-semantic-bytecode-frame-pattern-binding-buffer-retained.json`
- `v12/design/bytecode-single-owner-runtime-migration-plan.md`
- `v12/design/bytecode-single-owner-runtime-migration-adr.md`
- `v12/docs/perf-baselines/external-scoreboard-current.md`

The chronological completed state is in `LOG.md` and `v12/LOG.md`. Detailed
performance decisions live under `v12/docs/perf-baselines/`; completed task
narratives do not belong in this plan.

The compiled performance mission is closed: all 66 strict products verify,
their dependency graphs omit `pkg/interpreter`, and all sustained
semantics-matched Go gates meet the 1.052632x maximum. Do not reopen compiled
work without a checked invalidation.

Bytecode remains the sole unmet performance mission. `semantic-bytecode`
remains an opt-in, pre-start-selected whole-instance path; legacy bytecode
remains default. Primitive values and static Arrays stay native carriers. User
nominal types use shared definition/implementation records and semantic cells.
Ordinary execution may not use a conversion veneer or import legacy
interpreter/runtime ownership.

The retained semantic runtime now predecodes immutable `struct_literal|...`
metadata while call targets are prepared. One executor-owned plan per distinct
descriptor supplies mode, update count, and field names to execution without
repeated `SplitN`, Boolean/integer parsing, or field-list splitting. Plans
contain no runtime identity or semantic root, malformed diagnostics remain
late, and direct/internal calls retain the old decoding fallback.

The governing full-input inventory observes 1,206,036 executions over seven
unique descriptors in channel, document, and sensor. It covers named field
widths one, two, three, and six plus the static Array carrier. The model also
guards positional and update modes, ordered overrides, malformed metadata,
generic/package-qualified return types, concurrent reads, and cache reloads.
It reduces descriptor work from 2.00 allocations to zero and from roughly
215-227 ns/op to 18-21 ns/op.

A first live design that widened every call dispatch was rejected because it
regressed unrelated stencil, signal, and transform by 1.99%-4.15%. The
retained narrow index adds no dispatch field or universal invocation branch.
Five alternating A/B pairs across seven applications all verify: channel
improves 3.46%, document 3.23%, stencil 0.87%, signal 1.37%, and sensor 5.08%;
policy is exactly neutral and transform is a mixed +0.99% at 10 ms resolution.
All 15 governing comparisons win, and the geometric improvement is 1.881%.
The retained 50,875,824-byte CLI hashes to `f5a8a001...`.

Current allocation profiles place struct-literal metadata parsing below the
sample floor in channel, document, and sensor. Channel's remaining 0.64 MiB
`strings.genSplit` sample belongs only to input line splitting. The next exact
shared redundant owner is `newStruct -> SetCells -> cloneCells`, sampled at
6.50 MiB, 6.00 MiB, and 5.00 MiB in those applications.

The semantic runtime dependency graph still contains neither
`pkg/interpreter` nor `pkg/runtime`. Focused guards, full semanticruntime,
semanticabi, programlower, and `cmd/able` pass. All changed files remain below
1,000 lines. The bytecode mission remains open: the seven current rows are
still 6.65x-104.70x Python and 6.95x-49.51x Ruby against the prior verified
reference cohort.

The repository-wide `run_all_tests.sh` wrapper still stops on the inherited
compiled static-boundary census/frontier hash mismatch already recorded by the
semantic-runtime M1 evidence (`96dc...` recorded versus `c507...` current).
Do not rewrite that historical census without a checked compiled-mission
invalidation.

### Next tranche

Build a production-neutral ownership model for the fresh cell carrier created
by general `newStruct` before changing execution.

Why: refreshed profiles attribute the exact
`newStruct -> SetCells -> cloneCells` allocation to channel (6.50 MiB),
document (6.00 MiB), and sensor (5.00 MiB). The carrier is freshly constructed
and unused after the setter, making its public defensive copy the next exact
shared redundant owner, but ownership still needs verifier-backed proof.

What it entails: inventory construction counts and field widths in all three;
model zero/one/many fields, spare capacity, materialization and validation
failure, roots and collection, cache reload, and public `SetCells` isolation;
route only this private carrier through the existing unexported owned setter
if the model clears; then require the same seven-application repeated A/B and
allocation-profile gate.

Why it matters: removing one redundant cell-slice allocation and copy from
ordinary nominal struct construction advances the general single-owner
runtime without boxing native values, changing the ABI, recognizing a named
non-primitive type, or crossing into the legacy interpreter.

Do not repeat closed compiled checked-arithmetic, Array, frame/register,
call/member/index, GC, launch-floor, execution-context, interpreter-ballast,
mutable heap snapshot, or rejected interface-argument experiments without a
new checked invalidation. The exact runtime late-member and frame-owned
pattern-buffer routes are closed after retention. Keep large workspaces under
disk-backed `/var/tmp`, clean exact disposable artifacts, preserve the dirty
deferred WASM paths, and
do not begin WASM work. This active workstation does not guarantee quiet CPU;
use fixed affinity, serialization, repeated cohorts, and averages without a
busy-CPU preflight.

## Standing Roadmap

These are continuing release conditions, not unchecked implementation tasks.
A candidate direction is not authorization to implement without the
three-unlike-program evidence gate.

### 1. Compiled AOT lowering closure

- Keep every ordinary static application under `--no-fallbacks`; final
  dependency graphs must omit `pkg/interpreter`.
- Preserve native Go carriers through static calls and use `runtime.Value`
  only at explicit dynamic, irreducibly polymorphic, host/ABI, or
  runtime-service boundaries.
- Close lowering categories generically, with no application, benchmark,
  named-container, or non-primitive nominal branches.
- Measure an admitted change against equivalent Go implementations across at
  least three unlike applications.

### 2. Bytecode VM competitiveness

- Preserve typed primitive register, slot, stack, Array, call, and return
  lanes with sound invalidation at polymorphic and dynamic boundaries.
- Reopen quickening, native operations, or frame work only when invalidated
  current profiles show one exact shared cost.
- Eliminate timeouts and compare against Python/Ruby only through broad,
  verifier-backed applications.

### 3. Scoreboard, coverage, and release gates

- Update scoreboards after every material execution change.
- Keep performance thresholds report-only until an independent clear-pass
  family repeats the five-or-more-pair protocol with a stable guard band.
- Add applications only when the external suite expands or a reusable
  language/stdlib surface lands; do not create benchmark-only APIs.

### 4. Correctness gates

- Keep `./run_all_tests.sh` and `./run_stdlib_tests.sh` green.
- Keep tree-walker and bytecode behavior, diagnostics, typechecker output, and
  shared AST fixtures aligned when language/runtime behavior changes.

## Deferred Backlog

- WASM host callbacks, loading, scheduler/filesystem ABI, and further WASM
  implementation or design.
- Parser/tree-sitter expansion not required by active performance or
  correctness work.
- Broad stdlib redesign or migration not required by a general benchmark
  surface.
- Concurrency feature expansion beyond current v12 semantics.
- Historical design-note reconciliation unrelated to active work.

## Guardrails

- Treat `spec/full_spec_v12.md` and canonical Go AST definitions as the active
  language contract.
- Preserve semantics, identity, errors, control flow, concurrency, and dynamic
  fallback boundaries.
- Do not retry rejected benchmark-specific, one-family, named-container,
  non-primitive nominal, broad execution-context ABI, duplicate-runtime,
  foreign-backend, JIT, or executable-memory routes without new cross-program
  evidence. Retained single-owner stages authorize only their explicitly
  gated subset; they do not reopen those rejected routes or authorize default
  cutover.
- Use repeated measurements and averages. Preserve verifier output, exact
  settings, baseline/candidate artifacts, and machine-readable results.
- Put large build/profile workspaces under disk-backed `/var/tmp`, not the
  RAM-backed `/tmp`; remove disposable raw artifacts after recording results.
- Keep source files below 1,000 lines and individual tests below one minute.
- Every handoff must recommend what comes next, why, what it entails, and why
  it is important.
- Remove completed items from this file and record outcomes in `LOG.md`,
  `v12/LOG.md`, and a dated decision record.

## Completed-Work Index

- Project-wide history: `LOG.md`
- v12 history: `v12/LOG.md`
- Performance decisions: `v12/docs/perf-baselines/`
- Architecture and rejected routes: `v12/design/`
- Compiler lowering authorities:
  `v12/design/compiler-go-lowering-spec.md`,
  `v12/design/compiler-go-lowering-plan.md`, and
  `v12/design/compiler-native-lowering-guardrails.md`
