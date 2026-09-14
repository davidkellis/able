# Semantic-runtime M4P image preparation feasibility authorized

Date: 2026-08-03

Decision: authorize implementation of one exact-invalidated compact semantic
image cache through the existing sole instance constructor. This tranche
retains no production cache and no M4 runtime code.

## Why this tranche existed

The rejected M4 scheduler/effect candidate kept ordinary crossings at zero and
improved three governing applications, but Future Await Race averaged 124 ms
against 112 ms for legacy bytecode. Profiles placed the remaining short-row
cost before execution: whole-program checking/lowering, validation, freezing,
and executor preparation.

M4P therefore measured preparation independently of execution. It did not
relax preflight, add a second constructor, change engine selection, or retry
the scheduler.

## Exact candidate reconstruction

The complete 34/34 historical M4 patch transactions were replayed over the
retained M3R source in an isolated disk-backed `/var/tmp` copy. Generated
manifests were rebuilt. Focused semantic ABI, runtime, and CLI candidate guards
passed, and Future Await Race selected `semantic-bytecode` and produced the
verified `96:96412966:1`.

The historical performance binary was
`18b2947b392e5fd905c6c439f941caadec69a6d21b45ab9fdad42ac91578b8ce`.
The isolated rebuild was
`ee725d859c9fddb26d3c6de9f88ba54a1c88ab9718351b1a46cfa98e50952ccc`
because Go embedded the different source path in line-table bytes. The
decision relies on the complete source transaction lineage, focused behavior
guards, and preparation measurements, not a claim of binary byte identity.

## Designs measured

The canonical JSON image was rejected. On Future it cost 12.854 ms to decode,
saved only 6.620 ms after key verification, and projected M4 4.80% slower than
legacy.

The advancing design is an immutable compact `ProgramImage` record. The
feasibility carrier used `encoding/gob`; that encoding is not yet a permanent
on-disk ABI commitment. Every modeled hit:

1. verifies the exact source/dependency key;
2. decodes into a new immutable program image;
3. runs full `ValidateProgram`;
4. enters the existing `NewInstanceForProgram` authority, which performs its
   existing preflight and defensive ownership work;
5. changes no runtime-selection rule.

The key must include toolchain identity, semantic manifest and format,
canonical entry and execution profile, selected roots/source classes,
manifests and lockfiles, resolver override state, sorted closure paths and
content hashes, loaded-directory inventories, lowering options, and supported
host capabilities.

## Repeated results

Runs used logical CPU 2, `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, a disk-backed
workspace, and did not require the active workstation to be idle.

Two independent ten-sample cohorts exposed the expected process-floor noise.
The first measured 22.482 ms Future savings and authorized. The second measured
13.845 ms: all projected rows passed, but it missed the separate 14 ms Future
guard threshold by 0.155 ms and correctly returned no-go. No cohort was
discarded.

A larger 30-sample decision cohort passed:

| Application | Checked lowering | Key + decode/validate | Savings | Projected M4 | Legacy | Projected change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Fixed Width 128 | 34.696 ms | 2.859 ms | 31.837 ms | 8.192 s | 8.868 s | -7.62% |
| Distance Field | 40.352 ms | 3.495 ms | 36.858 ms | 1.329 s | 6.206 s | -78.58% |
| Array Slice Window | 21.295 ms | 1.957 ms | 19.337 ms | 0.671 s | 0.692 s | -3.08% |
| Future Await Race | 15.665 ms | 1.263 ms | 14.403 ms | 0.110 s | 0.112 s | -2.15% |

Across all 50 samples, conservative savings were 34.687, 39.974, 21.099,
and 15.907 ms respectively. The combined Future projection is 108.093 ms
against 112 ms legacy.

The model is deliberately conservative: it subtracts only checked lowering,
then charges fresh key verification plus compact decode and full validation.
It does not subtract loading, instance construction, preflight, or executor
preparation from the historical M4 wall times.

## Retained production-neutral scope

- Loader native-parse, AST-mapping, and origin-annotation phase observation.
- An opaque checked-program handoff that binds one loader result to its
  authoritative typecheck before lowering.
- A report-only four-application image-preparation command.
- Fast guards for deterministic compact records, canonical-image round trips,
  source content, package manifest, loaded-directory inventory, and selected
  root invalidation.

There is no new production cache, M4 scheduler/effect code, constructor,
selection behavior, compiler rule, stdlib change, language change, dependency
change, carrier rule, named-container special case, or WASM work.

## Decision and next work

M4P authorizes a cache implementation, not an M4 performance claim. The
30-sample decision and 50-sample aggregate clear every modeled row, while the
failed ten-sample guard shows that the final implementation must be judged by
larger repeated cohorts rather than a single short run.

Next implement one exact-invalidated compact image cache that feeds the
existing sole constructor. Add corruption, toolchain/manifest/options/root/
resolver/source/inventory invalidation, atomic publication, concurrency, and
miss/hit parity guards. Then measure real cache-hit and miss behavior across
all four applications before reconstructing M4. This is important because the
model shows enough startup budget, but only a production implementation can
prove that invalidation and filesystem behavior preserve that margin safely.
