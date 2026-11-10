# Semantic Bytecode Empty Binding-Refresh Skip Retained

Date: 2026-09-14

Decision: retain. `refreshBindings` returns immediately when a frame has no
live capture bindings. Occupancy is tracked when bindings are first installed.
This is an empty-scan skip, not a typed-register ABI, stack transport,
two-tier opcode split, or fetch copy. Live captures still reload through
`loadBinding`. `store` is unchanged. No compiler, bytecode image/ABI, stdlib,
legacy interpreter/runtime, language, selection, dependency, application,
named container, non-primitive nominal special case, or WASM path changed.

## Immediate question

Fetch-class value copies and Array/GC redundant clones are closed. Remaining
shared CPU included `refreshBindings` at about 5% in the governing trio. That
function walks every register's binding slot after `OpInvoke` (and a few
resume opcodes) so a callee that mutates a captured binding is visible.

The closed register-ABI experiments changed how values live in slots. They
did not measure whether those post-invoke scans are empty. If occupancy is
~100% zero, the scan is wasted work on the existing representation.

The question was whether skipping the empty walk, while still reloading when
`liveBindings > 0`, is a new owner class with three-unlike-program reach.

The answer is yes.

## Occupancy inventory

A temporary observer counted live versus empty `refreshBindings` calls in one
verifier-backed run of each governing application, then was removed.

| Application | Calls | Empty | Live | Slots scanned | Live slots | Empty fraction |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Channel Rollup | 7,586,324 | 7,586,324 | 0 | 172,289,085 | 0 | 1.000000 |
| Document Pipeline | 8,138,205 | 8,136,153 | 2,052 | 178,622,237 | 2,052 | 0.999748 |
| Sensor Calibration | 9,142,061 | 9,142,061 | 0 | 209,268,958 | 0 | 1.000000 |

Document's 2,052 live refreshes are one slot each (closures). Channel and
Sensor never have a live capture during refresh. Combined wasted scans are
560 million zero slots.

Inventory SHA-256
`c003ff2c4ef0d73f1e4427fd0bbb22234f0758e0b399bb93bc6837e9f70b1146`.

## Production-neutral model

The model compares scanning 24 zero slots with an occupancy-zero return. Live
reload still calls `loadBinding` after `storeBinding`. Occupancy increments
only on first install and clears on frame release.

| Path | Allocations/run | ns/op samples |
| --- | ---: | --- |
| Scan 24 zeros | 0.00 | 8, 8, 8, 8, 8 |
| Occupancy skip | 0.00 | 0, 0, 0, 0, 0 |

Skip won all five CPU repetitions.

## Retained implementation

`executionFrame` carries `liveBindings`. `setBinding` increments when a slot
goes from empty to occupied. `releaseFrame` zeros occupancy. `refreshBindings`
returns if occupancy is zero; otherwise it still walks and reloads through
`loadBinding`. `store` still writes the register and updates a live binding
cell when present.

## Repeated application A/B

Protocol: CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes,
isolated caches, one miss warmup per mode, five alternating pairs,
semantic-bytecode selection, cache hit, external verification. Baseline is
the retained `callDispatch`-pointer CLI.

Baseline CLI: 50,876,392 bytes, SHA-256
`0bea966026690b2538eaeda60f029dcfe57bf0eecf4035b23a98bd4160c64211`.
Retained CLI: 50,876,896 bytes (+504), SHA-256
`b1171d496f5e3ddbca299a19cb4b13aa3865654cebc6c7d76f7bb97eec2d3a25`.

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 1.64, 1.64, 1.65, 1.65, 1.65 | 1.56, 1.57, 1.57, 1.57, 1.58 | 1.646 -> 1.570 | -4.62% | 5/5 |
| Document Pipeline | 1.54, 1.52, 1.56, 1.54, 1.58 | 1.46, 1.50, 1.47, 1.46, 1.49 | 1.548 -> 1.476 | -4.65% | 5/5 |
| Stencil Reduction | 0.59, 0.59, 0.59, 0.60, 0.59 | 0.57, 0.57, 0.57, 0.57, 0.57 | 0.592 -> 0.570 | -3.72% | 5/5 |
| Signal Dispatch | 0.50, 0.50, 0.50, 0.50, 0.50 | 0.49, 0.47, 0.48, 0.48, 0.47 | 0.500 -> 0.478 | -4.40% | 5/5 |
| Transform Chain | 1.06, 1.05, 1.07, 1.06, 1.06 | 0.98, 0.99, 0.98, 0.99, 0.99 | 1.060 -> 0.986 | -6.98% | 5/5 |
| Policy Callbacks | 0.28, 0.27, 0.27, 0.27, 0.28 | 0.27, 0.26, 0.27, 0.27, 0.26 | 0.274 -> 0.266 | -2.92% | 3/5 |
| Sensor Calibration | 2.13, 2.12, 2.16, 2.13, 2.13 | 2.04, 2.03, 2.07, 2.04, 2.03 | 2.134 -> 2.042 | -4.31% | 5/5 |

All 70 timed processes selected, hit cache, produced the stable hash, and
verified. The candidate wins 33 pairs, loses 0, and ties 2 (policy). All 15
governing pairs win. Geometric candidate/baseline is 0.954791, a 4.521%
improvement.

Scaled Python/Ruby ratios: Channel 45.81x / 35.81x, Document 85.38x / 40.38x,
Stencil 8.25x / 6.61x, Signal 8.71x / 6.86x, Transform 9.39x / 9.41x, Policy
6.33x / 6.60x, Sensor 89.51x / 34.69x.

Raw timings SHA-256
`5aa0699c9986348dee6b724c15d1a155936a031060946250d260220144e3c20b`.

## Refreshed profile evidence

Governing candidate CPU profiles selected, hit cache, and verified.
`refreshBindings` is 10 ms / 0.60% on Channel, 10 ms / 0.69% on Document, and
below the sample floor on Sensor (was ~5% / 90-110 ms). `store` remains and
was not changed.

## Verification and scope

- the focused model passed in 11.783 seconds;
- `go test ./internal/semanticabi` passes in 0.002 seconds;
- `go test ./internal/semanticabi/programlower` passes in 49.496 seconds;
- `go test ./cmd/able` passes in 39.064 seconds;
- the full semantic-runtime package passes in 264.458 seconds;
- the semantic runtime dependency graph contains neither `pkg/interpreter`
  nor `pkg/runtime`;
- `executor.go` is 628 lines, `executor_frame.go` is 867, and the new test
  file is 175 lines; and
- large work used disk-backed `/var/tmp/able-bind-refresh.zUyTK7`, removed
  after retaining the evidence.

No able-stdlib update was needed.

## Next recommendation

Do not reopen `store` / typed registers / stack transport. Remaining shared
CPU is real `runFrame` opcode work and O(1) `store`. Fetch copies, empty
binding scans, and Array/GC redundant clones are closed.

Why: occupancy skip removed the empty post-invoke walk. Live captures still
reload.

What it entails: pick a new exact owner class with three-app evidence, or
write a production-neutral register-ABI invalidation that is not typed slots,
stack transport, two-tier opcodes, or this occupancy skip. Then the same
seven-application A/B and profile gate.

Why it is important: the bytecode mission is still ~6.3x-90x Python.
