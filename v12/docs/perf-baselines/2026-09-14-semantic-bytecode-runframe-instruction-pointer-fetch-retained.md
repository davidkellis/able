# Semantic Bytecode runFrame Instruction Pointer Fetch Retained

Date: 2026-09-14

Decision: retain. `runFrame` fetches each compiled instruction by pointer
instead of copying the 256-byte record on every opcode. This is a dispatch
fetch rule over a frozen image. It is not a typed-register ABI, stack
transport, two-tier opcode split, or member/index change. No compiler,
bytecode image/ABI, stdlib, legacy interpreter/runtime, language, selection,
dependency, application, named container, non-primitive nominal special case,
or WASM path changed.

## Immediate question

The runFrame census closed unused argument-slice literals (zero governing
reach) and restated that `runFrame` as a *register representation* remains
closed. The remaining shared CPU was the loop itself: 47.7M-57.4M opcodes
per governing application, with `runFrame` 27.66%-32.68% flat.

The closed frame/register experiments changed how values live in slots
(typed registers, stack transport, register-native members). They did not
measure instruction-record fetch. Each `executableInstruction` is 256 bytes
(`callDispatch` is 72). The current loop did `instruction :=
code.instructions[pc]`, copying that record before the switch.

The question was whether fetching by pointer, without mutating the frozen
image or changing `executionValue` / bindings / the semantic ABI, is a valid
checked invalidation of that closed route.

The answer is yes.

## Production-neutral model

The model compares copy-by-value fetch with pointer fetch on a 1024-opcode
stream mixed like the governing census (Move, Invoke, LoadConst, Branch,
Binary, Jump, GetMember, Return). It also guards:

- instruction width remains 256 bytes;
- operand slices alias the frozen image;
- pointer fetch returns the image record;
- independent images do not alias;
- live `newStruct` execution does not mutate compiled opcodes.

| Path | Allocations/run | ns/op samples (1024-opcode consume) |
| --- | ---: | --- |
| Copy-by-value | 0.00 | 6700, 6022, 9593, 10563, 10940 |
| Pointer fetch | 0.00 | 1483, 1697, 2781, 2927, 3004 |

Pointer fetch won all five CPU repetitions.

## Retained implementation

`runFrame` now takes `&code.instructions[pc]`. Handlers still read fields
through that pointer. Compile-time preparation is unchanged. The image stays
immutable after compile; execution does not assign instruction fields.

This does not reopen typed registers, stack transport, two-tier switches, or
`store` / `refreshBindings` / `loadBinding`.

## Repeated application A/B

Protocol: CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes,
isolated baseline/candidate image caches, one untimed miss warmup per mode,
five alternating pairs, semantic-bytecode selection, cache hit, and external
verification. Busy-CPU preflight omitted. Baseline is the retained newStruct
owned-carrier CLI.

Baseline CLI: 50,875,960 bytes, SHA-256
`fa04fbf89d4e721d110c30bb1e796bcaa6f1c2f79cc5a75d7a48c58426d5658c`.
Retained CLI: 50,876,280 bytes (+320), SHA-256
`a3bd68fb4afbf444df73dd09af162f483256f630617664027cb8357b01c69752`.

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 1.91, 1.89, 1.90, 1.94, 2.03 | 1.70, 1.71, 1.72, 1.73, 1.80 | 1.934 -> 1.732 | -10.44% | 5/5 |
| Document Pipeline | 1.86, 1.81, 1.85, 1.90, 1.85 | 1.61, 1.62, 1.60, 1.63, 1.60 | 1.854 -> 1.612 | -13.05% | 5/5 |
| Stencil Reduction | 0.69, 0.68, 0.69, 0.70, 0.73 | 0.62, 0.62, 0.61, 0.61, 0.61 | 0.698 -> 0.614 | -12.03% | 5/5 |
| Signal Dispatch | 0.57, 0.56, 0.57, 0.57, 0.56 | 0.52, 0.51, 0.52, 0.53, 0.51 | 0.566 -> 0.518 | -8.48% | 5/5 |
| Transform Chain | 1.20, 1.20, 1.20, 1.21, 1.20 | 1.11, 1.09, 1.09, 1.15, 1.09 | 1.202 -> 1.106 | -7.99% | 5/5 |
| Policy Callbacks | 0.29, 0.29, 0.29, 0.29, 0.29 | 0.27, 0.28, 0.27, 0.28, 0.28 | 0.290 -> 0.276 | -4.83% | 5/5 |
| Sensor Calibration | 2.42, 2.43, 2.41, 2.43, 2.45 | 2.21, 2.19, 2.20, 2.19, 2.23 | 2.428 -> 2.204 | -9.23% | 5/5 |

All 70 timed processes selected, hit cache, produced the stable application
hash, and verified. The candidate wins 35/35 pairs, including all 15
governing comparisons. Geometric candidate/baseline is 0.905285, a 9.471%
improvement.

Scaled against the prior verified Python/Ruby cohort using this
baseline/candidate ratio: Channel 48.83x / 38.17x, Document 91.03x / 43.05x,
Stencil 8.63x / 6.91x, Signal 9.26x / 7.29x, Transform 10.18x / 10.22x,
Policy 6.33x / 6.61x, Sensor 94.05x / 36.45x. The 95% mission remains open.

Raw timings: sibling `-raw-runs.tsv`, SHA-256
`ab4ef258aef33463544b7e56cbf714ccb2c8da12c10f7cf8ef8853edf02c69f2`.

## Refreshed profile evidence

One candidate CPU/allocation profile per application selected, hit cache, and
verified. Channel `runFrame` flat is 22.40% (410 ms of 1830 ms) versus 29.90%
(610 ms of 2040 ms) on the prior retained binary; that 200 ms matches the
wall-clock pair delta. Sensor `runFrame` flat is 15.35% versus 27.66%.
`runtime.memmove` on Channel is 80 ms; Sensor still shows 510 ms memmove from
remaining Array/pattern copies, not instruction-record fetch.

`store` and `refreshBindings` remain visible and stay the closed register ABI.
They were not changed.

## Verification and scope

- the focused model passed in 13.961 seconds;
- `go test ./internal/semanticabi` passes in 0.002 seconds;
- `go test ./internal/semanticabi/programlower` passes in 50.208 seconds;
- `go test ./cmd/able` passes in 39.201 seconds;
- the full semantic-runtime package passes in 241.322 seconds;
- the semantic runtime dependency graph contains neither `pkg/interpreter`
  nor `pkg/runtime`;
- `executor_frame.go` is 852 lines and the new test file is 200 lines; and
- large work used disk-backed `/var/tmp/able-insn-fetch.aBfNie`, removed after
  retaining the evidence.

No able-stdlib update was needed.

## Next recommendation

Do not reopen `store` / `refreshBindings` / `loadBinding` as a register ABI.
Inventory remaining copies in the same *fetch* class, especially passing
72-byte `callDispatch` by value on 7.59M-9.14M invokes, and Sensor's leftover
`memmove`.

Why: instruction-record copy is gone; those leaves are the next exact
dispatch-fetch or required-copy questions.

What it entails: prove a three-unlike-program redundant fetch/copy that is
not typed registers; model pointer/borrow versus value copy; then the same
seven-application A/B and profile gate.

Why it is important: the bytecode mission is still ~6.3x-94x Python, but the
closed register ABI is not this fetch rule.
