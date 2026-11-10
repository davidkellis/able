# Semantic Bytecode callDispatch Pointer Fetch Retained

Date: 2026-09-14

Decision: retain. `invoke` borrows the frozen `callDispatch` on the compiled
instruction instead of copying the 72-byte record on every call. This is the
same dispatch-fetch class as instruction-pointer fetch. It is not a typed
register ABI, stack transport, two-tier opcode split, or member/index change.
No compiler, bytecode image/ABI, stdlib, legacy interpreter/runtime, language,
selection, dependency, application, named container, non-primitive nominal
special case, or WASM path changed.

## Immediate question

After instruction records were fetched by pointer, the next exact fetch copy
was `executor.invoke(instruction.dispatch, ...)`, which copies 72-byte
`callDispatch` on every `OpInvoke`. The prior governing census counted
7,586,324 / 8,137,181 / 9,142,061 pooled invokes in channel, document, and
sensor. Index/binary-dispatch literals still have zero reach there.

`invoke` only reads dispatch fields. Passing `&instruction.dispatch` does not
mutate the frozen image or change `executionValue`, bindings, or the semantic
ABI.

Sensor's leftover `memmove` was inventoried on the candidate: 510 ms / 23.50%
is `newArrayFrom` / `arrayBuiltin` / `Heap.Collect`, not this fetch copy.

## Production-neutral model

The model compares copy-by-value consume of 1024 mixed builtin/function/member
dispatch records with pointer consume. It also guards width, image isolation,
independent reloads, nil dispatch, and live execution not mutating compiled
builtins.

| Path | Allocations/run | ns/op samples (1024-dispatch consume) |
| --- | ---: | --- |
| Copy-by-value | 0.00 | 2762, 2782, 2762, 2825, 2856 |
| Pointer fetch | 0.00 | 1285, 1316, 1266, 1268, 1277 |

Pointer fetch won all five CPU repetitions.

## Retained implementation

`invoke` takes `*callDispatch` and rejects nil. `runFrame` passes
`&instruction.dispatch` and `&instruction.second`. Callers must not mutate
the borrowed record.

## Repeated application A/B

Protocol: CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes,
isolated caches, semantic-bytecode selection, cache hit, external
verification. Busy-CPU preflight omitted. Baseline is the retained
instruction-pointer-fetch CLI. The first five-pair cohort had channel
baseline outliers (2.13 s, 2.30 s). The quiet second warm-cache cohort is
the wall-clock authority.

Baseline CLI: 50,876,280 bytes, SHA-256
`a3bd68fb4afbf444df73dd09af162f483256f630617664027cb8357b01c69752`.
Retained CLI: 50,876,392 bytes (+112), SHA-256
`0bea966026690b2538eaeda60f029dcfe57bf0eecf4035b23a98bd4160c64211`.

Quiet cohort (five alternating pairs):

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 1.72, 1.84, 1.67, 1.65, 1.67 | 1.70, 1.73, 1.65, 1.63, 1.70 | 1.710 -> 1.682 | -1.64% | 4/5 |
| Document Pipeline | 1.61, 1.59, 1.58, 1.58, 1.58 | 1.58, 1.55, 1.56, 1.56, 1.56 | 1.588 -> 1.562 | -1.64% | 5/5 |
| Stencil Reduction | 0.60, 0.60, 0.61, 0.60, 0.60 | 0.60, 0.59, 0.60, 0.60, 0.60 | 0.602 -> 0.598 | -0.66% | 2/5 |
| Signal Dispatch | 0.51, 0.51, 0.51, 0.51, 0.51 | 0.51, 0.50, 0.50, 0.50, 0.50 | 0.510 -> 0.502 | -1.57% | 4/5 |
| Transform Chain | 1.07, 1.08, 1.07, 1.07, 1.07 | 1.06, 1.06, 1.06, 1.06, 1.07 | 1.072 -> 1.062 | -0.93% | 4/5 |
| Policy Callbacks | 0.26, 0.28, 0.26, 0.28, 0.28 | 0.28, 0.28, 0.28, 0.28, 0.28 | 0.272 -> 0.280 | +2.94% | 0/5 |
| Sensor Calibration | 2.21, 2.21, 2.20, 2.20, 2.22 | 2.19, 2.19, 2.21, 2.18, 2.21 | 2.208 -> 2.196 | -0.54% | 4/5 |

All 70 timed quiet-cohort processes selected, hit cache, produced the stable
hash, and verified. Geometric candidate/baseline is 0.994113, a 0.589%
improvement. Governing pair wins are 13/15. Policy's +8 ms sits on the 10 ms
timer floor of a 272 ms row and is not a consistent regression.

Scaled Python/Ruby ratios: Channel 48.03x / 37.54x, Document 89.54x / 42.35x,
Stencil 8.57x / 6.86x, Signal 9.11x / 7.18x, Transform 10.09x / 10.12x,
Policy 6.52x / 6.80x, Sensor 93.54x / 36.25x.

Quiet cohort SHA-256
`15d1ab2b1dce51d140d28758a31695cec061700eb0c08f40fe12e4d662eb01a2`.
Noisy first cohort SHA-256
`df1ef0cb1ff7be8bf1f479535192ac707105088e15574e33c6008d247f2a225b`.

## Refreshed profile evidence

Governing candidate CPU profiles selected, hit cache, and verified. Channel
`runFrame` flat is 13.50%. Sensor `memmove` remains 510 ms / 23.50% and is
attributed to `newArrayFrom` / `arrayBuiltin` / `Heap.Collect`, not
`callDispatch` fetch. `store` and `refreshBindings` were not changed.

## Verification and scope

- the focused model passed in 12.659 seconds;
- `go test ./internal/semanticabi` passes in 0.002 seconds;
- `go test ./internal/semanticabi/programlower` passes in 49.958 seconds;
- `go test ./cmd/able` passes in 39.049 seconds;
- the full semantic-runtime package passes in 254.942 seconds;
- the semantic runtime dependency graph contains neither `pkg/interpreter`
  nor `pkg/runtime`;
- `executor_frame.go` is 856 lines and the new test file is 189 lines; and
- large work used disk-backed `/var/tmp/able-dispatch-fetch.jRLphn`, removed
  after retaining the evidence.

No able-stdlib update was needed.

## Next recommendation

Do not reopen `store` / `refreshBindings` / `loadBinding`. Do not treat
Sensor `memmove` as another dispatch-fetch copy: it is Array construction and
collection.

Why: instruction-record and `callDispatch` value copies are gone. Remaining
Sensor `memmove` is `newArrayFrom` / `Collect`.

What it entails: inventory Array/GC copies as redundant versus required
before changing execution; if a redundant leaf has three-unlike-program
reach, model ownership transfer without boxing natives or changing the ABI;
then the same seven-application A/B and profile gate.

Why it is important: the bytecode mission is still ~6.5x-94x Python, and the
closed register ABI is still not this fetch class.
