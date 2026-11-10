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

For the newer uncommitted October GraalVM compiler and the recovered Cursor
and Grok stopping points, also read
`v12/design/2026-10-23-agent-handoff-reconstruction.md`. The performance
handoff below describes September semantic-bytecode work; it has not been
reconciled with the October JVM prototype.

Start from:

- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-movevalue-image-shape-no-go.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-movevalue-image-shape-no-go.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-post-occupancy-owner-frontier-no-go.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-post-occupancy-owner-frontier-no-go.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-empty-binding-refresh-skip-retained.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-empty-binding-refresh-skip-retained.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-array-gc-copy-frontier-no-go.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-array-gc-copy-frontier-no-go.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-call-dispatch-pointer-fetch-retained.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-call-dispatch-pointer-fetch-retained.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-runframe-instruction-pointer-fetch-retained.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-runframe-instruction-pointer-fetch-retained.json`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-runframe-dispatch-frontier-no-go.md`
- `v12/docs/perf-baselines/2026-09-14-semantic-bytecode-runframe-dispatch-frontier-no-go.json`
- `v12/docs/perf-baselines/2026-09-13-semantic-bytecode-newstruct-owned-carrier-retained.md`
- `v12/docs/perf-baselines/2026-09-13-semantic-bytecode-newstruct-owned-carrier-retained.json`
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

The retained semantic runtime now transfers the fresh private `newStruct`
cell carrier through the existing unexported owned setter. Public `SetCells`
keeps defensive-copy isolation. Call-target preparation still predecodes
immutable `struct_literal|...` metadata.

The governing inventory observes 1,148,691 `newStruct` constructions in
channel, document, and sensor, covering widths one, two, three, and six.
Width-three and width-six carry `append` spare capacity (cap 4 and 8). Sensor
static-Array literals continue to bypass `newStruct`. The setter model is
1.00 allocations to 0.00 and about 49-189 ns/op to 17-31 ns/op.

A quiet second seven-application A/B on warm caches verifies all 70 timed
processes. Wall-clock is at the 10 ms floor (geometric +0.551%); governing
pair wins are 8/15. Retention is the allocation-profile removal of
`newStruct -> cloneCells`, not centisecond pair wins. Candidate profiles show
that copy gone; remaining `newStruct` flat allocation is the required backing
array (11.50 / 8.00 / 4.00 MiB).

`runFrame` now fetches frozen `executableInstruction` records by pointer
instead of copying the 256-byte struct on every opcode. That is a checked
invalidation of dispatch *fetch*, not of the typed-register ABI. A
production-neutral model is 0 allocations either way and about 6.0-10.9 µs
to 1.5-3.0 µs per 1024-opcode consume. Five alternating A/B pairs across
seven applications all verify and all 35 pairs win: channel -10.44%,
document -13.05%, stencil -12.03%, signal -8.48%, transform -7.99%, policy
-4.83%, sensor -9.23%. Geometric improvement is 9.471%. The retained
50,876,280-byte CLI hashed to `a3bd68fb...`. Channel `runFrame` flat was
22.40% versus 29.90% on the prior binary.

`invoke` now borrows frozen `callDispatch` by pointer (72 bytes) instead of
copying it on every call. The model is 0 allocations either way and about
2.76-2.86 µs to 1.27-1.32 µs per 1024-dispatch consume. A quiet second
seven-application A/B verifies all 70 timed processes: channel -1.64% (4/5),
document -1.64% (5/5), sensor -0.54% (4/5), geometric +0.589%. Governing
pair wins are 13/15. The retained 50,876,392-byte CLI hashes to `0bea9660...`.
Sensor `memmove` remains 490 ms via `newArrayFrom` / `Collect` / `insertFree`
on that one application; Channel's smaller `memmove` is `HostRegistry.Update`.
An Array/GC copy census retained no code: constructors have no three-app
reach, `newArrayFrom` already owned-publishes, and `cloneCells` is below the
sample floor.

`refreshBindings` now returns immediately when a frame has no live capture
bindings. Occupancy inventory was 100% empty on Channel and Sensor and
99.975% empty on Document (2,052 live closure refreshes). This is an
empty-scan skip, not a typed-register ABI. Five alternating A/B pairs across
seven applications all verify: all 15 governing pairs win, 33/35 pairs win,
geometric +4.521% (channel -4.62%, document -4.65%, sensor -4.31%). The
retained 50,876,896-byte CLI hashes to `b1171d49...`. Candidate profiles put
`refreshBindings` at 10 ms or below the floor.

A post-occupancy owner census retained no code. Shared CPU is `runFrame`
opcode bodies, O(1) `store`, pooled `loadArguments`, matching, `integerKind`,
and pool `memclr`. None is a new three-unlike-program redundant leaf.

A MoveValue image-shape census found unique-read same-type last-use copies in
all three governing applications (225 / 240 / 257 of 825 / 876 / 917 static
moves; shared Invoke and BinaryValue producers). That is lowering dest
retarget, not a register ABI. A linear-only coalescer unbounded-allocated on
Channel. The unique-read model is 0 allocations and about 1.88-1.99 µs to
1.41-1.49 µs per 1024 extra copies, but seven-application A/B is noise:
governing 7/15, geometric +0.795%, document and sensor means worse. Production
did not change.

The semantic runtime dependency graph still contains neither
`pkg/interpreter` nor `pkg/runtime`. This no-go re-ran semanticabi, flow, and
programlower; production runtime files were not changed. All changed files
remain below 1,000 lines. The bytecode mission remains open: the seven current
rows are still 6.33x-89.51x Python and 6.60x-40.38x Ruby against the prior
verified reference cohort.

The repository-wide `run_all_tests.sh` wrapper still stops on the inherited
compiled static-boundary census/frontier hash mismatch already recorded by the
semantic-runtime M1 evidence (`96dc...` recorded versus `c507...` current).
Do not rewrite that historical census without a checked compiled-mission
invalidation.

### Next tranche

Do not continue fetch, occupancy-skip, Array/GC copy-removal, or MoveValue
producer-dest coalescing. Do not reopen `store`, typed registers, stack
transport, or two-tier opcode splits.

Why: unique-read same-type `MoveValue` copies have three-app image reach and
still do not move unlike programs. Remaining shared CPU is required opcode
work and closed routes.

What it entails: a later tranche must introduce a genuinely new owner class
with three-app evidence, or an explicit checked invalidation whose model is
none of: typed slots, stack transport, two-tier opcodes, instruction or
`callDispatch` value copies, empty binding scans, Array/GC backing clones, or
MoveValue image-shape coalescing. Then the same seven-application A/B and
profile gate.

Why it matters: the bytecode mission is still ~6.3x-90x Python, but repeating
closed classes will not move unlike programs.

Do not repeat closed compiled checked-arithmetic, Array, frame/register,
call/member/index, GC, launch-floor, execution-context, interpreter-ballast,
mutable heap snapshot, or rejected interface-argument experiments without a
new checked invalidation. The exact runtime late-member, frame-owned
pattern-buffer, predecoded struct-literal metadata, newStruct owned-carrier,
unused runFrame argument-slice, instruction-record value-copy, callDispatch
value-copy, Array/GC redundant-copy, empty binding-refresh scan,
post-occupancy owner-frontier, and MoveValue image-shape coalescing routes
are closed after this census. Keep large
workspaces under disk-backed `/var/tmp`, clean exact disposable artifacts,
preserve the dirty deferred WASM paths, and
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
