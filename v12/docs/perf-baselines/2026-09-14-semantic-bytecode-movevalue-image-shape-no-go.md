# Semantic Bytecode MoveValue Image-Shape No-Go

Date: 2026-09-14

Decision: retain no production lowering or runtime change. Same-block
function-wide last-use `MoveValue` copies exist in all three governing
applications, but dropping them does not help unlike programs. A first
linear-only coalescer was incorrect on loop back-edges and unbounded-allocated
on Channel. The corrected unique-read model is production-neutral and 0
allocations, yet seven-application A/B is noise.

No compiler, bytecode image/ABI, stdlib, legacy interpreter/runtime, language,
selection, dependency, application, named container, non-primitive nominal
special case, or WASM path changed. The occupancy-skip CLI remains current.

## Immediate question and answer

Post-occupancy CPU is `runFrame` opcode work. `MoveValue` is 7.42M / 8.18M /
9.22M of that volume. The question was whether lowering emits redundant
same-type last-use copies that a producer-dest retarget could drop without
typed slots, stack transport, or two-tier opcodes.

The answer is that the static class has three-app reach, but the dynamic
saving is below the unlike-program gate. Required copies remain: cross-block
joins, live temps, type-changing void inits, and dest interference.

## Static inventory

Unique-read same-type last-use means the move is the source register's only
read in that function, the producer writes that source in the same block, types
match, and dest does not interfere between producer and move.

| Application | Moves | Same-type last-use | Type-change last-use | Other |
| --- | ---: | ---: | ---: | ---: |
| Channel Rollup | 825 | 225 | 462 | 138 |
| Document Pipeline | 876 | 240 | 485 | 151 |
| Sensor Calibration | 917 | 257 | 507 | 153 |

Shared same-type producers include Invoke (140 / 139 / 145) and BinaryValue
(51 / 66 / 72). Type-change is mostly LoadConst void inits (353 / 375 / 386).
Identity moves are 0. Other includes cross-block joins, extra reads (including
loop-carried uses), dest interference, and parameter/no-writer copies.

Inventory SHA-256
`64a4719aa6178bb9cf2c1219a7dfd947139e5f04f73f8bae813b20e0ac00f88b`.

## Production-neutral model

The leaf compares 1024 producer-plus-copy stores with 1024 producer-only
stores. Both paths allocate 0.00 per run. Copy samples were about 1.88-1.99 µs
and elided samples about 1.41-1.49 µs per 1024 ops. Elision won 5/5 CPU
repetitions. That is image-shape dest retarget, not a register ABI.

A linear-only "no reads after this index" rule is not that model. It treats
loop back-edges as dead and was rejected after Channel grew without bound.

## Repeated application A/B

Protocol: CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes,
isolated caches, one miss warmup per mode, five alternating pairs,
semantic-bytecode selection, cache hit, external verification. Busy-CPU
preflight omitted. Baseline is the occupancy-skip CLI without retarget.

Baseline CLI: 50,876,912 bytes, SHA-256
`4ff86fcc62754d6bd67a788783b2a9db73e3480c294b2fc78b55f38519f3525a`.
Candidate CLI (not retained): 50,889,760 bytes, SHA-256
`d5288c74b72a42e81af9061404eecb8ac4b51dd8315dcdbce563d1e426e36e6b`.

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 1.63, 1.56, 1.57, 1.70, 1.65 | 1.65, 1.57, 1.56, 1.65, 1.59 | 1.622 -> 1.604 | -1.11% | 3/5 |
| Document Pipeline | 1.50, 1.51, 1.56, 1.57, 1.53 | 1.52, 1.48, 1.51, 1.50, 1.75 | 1.534 -> 1.552 | +1.17% | 3/5 |
| Stencil Reduction | 0.64, 0.57, 0.57, 0.57, 0.58 | 0.58, 0.57, 0.56, 0.56, 0.56 | 0.586 -> 0.566 | -3.41% | 4/5 |
| Signal Dispatch | 0.48, 0.48, 0.48, 0.48, 0.48 | 0.47, 0.48, 0.47, 0.47, 0.47 | 0.480 -> 0.472 | -1.67% | 4/5 |
| Transform Chain | 0.98, 0.99, 0.99, 0.99, 0.98 | 0.96, 0.96, 0.97, 0.96, 1.01 | 0.986 -> 0.972 | -1.42% | 4/5 |
| Policy Callbacks | 0.28, 0.27, 0.27, 0.27, 0.27 | 0.27, 0.27, 0.27, 0.27, 0.27 | 0.272 -> 0.270 | -0.74% | 1/5 |
| Sensor Calibration | 2.24, 2.24, 2.25, 2.24, 2.23 | 2.30, 2.30, 2.23, 2.28, 2.28 | 2.240 -> 2.278 | +1.70% | 1/5 |

All 70 timed processes selected, hit cache, produced the stable hash, and
verified. Pair wins are 20, losses 9, ties 6. Governing pair wins are 7/15.
Geometric candidate/baseline is 0.992048, a 0.795% improvement.

Raw timings SHA-256
`7f3a157dba3fced5800e940835160d2253182ffa208b039eac514563806e52c6`.

## Why production did not change

The class is real and three-app, but dropping unique-read same-type copies
does not move Channel, Document, and Sensor together. Document and Sensor
means got worse. This is not typed slots, stack transport, two-tier opcodes,
fetch copies, occupancy skip, or Array/GC clones. Those routes stay closed.

The occupancy-skip CLI remains 50,876,896 bytes, SHA-256
`b1171d496f5e3ddbca299a19cb4b13aa3865654cebc6c7d76f7bb97eec2d3a25`.

## Verification and scope

- the unique-read census still reports 3/3 same-type last-use reach;
- `go test ./internal/semanticabi`, `./internal/semanticabi/flow`, and
  `./internal/semanticabi/programlower` pass;
- production `finish()` does not retarget;
- the disposable `/var/tmp/able-move-retarget.2QmEhj` scratch tree is removed
  after retaining the census.

The seven rows remain 6.33x-89.51x Python and 6.60x-40.38x Ruby against the
prior verified reference cohort.

## Next recommendation

Do not reopen MoveValue fusion, producer-dest coalescing, typed slots, stack
transport, or two-tier opcode splits. Fetch, occupancy skip, and Array/GC
copy-removal stay closed.

Why: unique-read same-type copies are lowering-redundant in the image and
still not a shared runtime win.

What it entails: pick a genuinely new owner class with three-app evidence
outside those closed routes, then the same seven-application A/B.

Why it is important: the bytecode mission is still ~6.3x-90x Python.
