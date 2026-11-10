# Semantic Bytecode Post-Occupancy Owner Frontier No-Go

Date: 2026-09-14

Decision: retain no production or test code. After empty binding-refresh skip,
the current governing trio has no exact removable owner shared by three unlike
programs that is outside closed fetch, occupancy, Array/GC-copy, store, member,
and arithmetic routes.

No compiler, bytecode image/ABI, stdlib, legacy interpreter/runtime, language,
selection, dependency, application, named container, non-primitive nominal
special case, or WASM path changed.

## Immediate question and answer

The previous handoff said remaining shared CPU is real `runFrame` opcode work
and O(1) `store`, and asked for a *new* owner class with three-app evidence,
or a register-ABI invalidation that is not typed slots, stack transport,
two-tier opcodes, or occupancy skip.

The answer is that no such class is present on the current binary. Cache-hit
CPU profiles of Channel, Document, and Sensor intersect on opcode-loop
bodies, required matching/arithmetic/classification, pooled argument copies,
O(1) stores, and pool `memclr`. Each of those is closed or required.

## Measurement protocol

The retained occupancy-skip CLI (50,876,896 bytes, SHA-256
`b1171d496f5e3ddbca299a19cb4b13aa3865654cebc6c7d76f7bb97eec2d3a25`) was
rebuilt once. Each governing application ran one verifier-backed cache-miss
warmup and one cache-hit CPU+alloc profile on logical CPU 2 with
`GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`. Busy-CPU preflight omitted. All six
processes selected semantic bytecode before evaluation; timed profiles were
cache hits and verified.

## Shared leaves and classification

| Leaf | Channel | Document | Sensor | Classification |
| --- | ---: | ---: | ---: | --- |
| `Executor.runFrame` flat | 0.29 s / 19.08% | 0.32 s / 22.54% | 0.38 s / 18.81% | opcode execution after fetch copies gone |
| `executionFrame.store` | 0.04 s | 0.04 s | 0.12 s | O(1) register write; do not reopen |
| `executionFrame.loadArguments` | 0.03 s | 0.04 s | 0.02 s | pooled invoke marshalling |
| `integerKind` | 0.03 s | 0.02 s | 0.03 s | required primitive classification |
| `matchPattern` / `matchClausePattern` | 0.05 s / 0.15 s cum | 0.04 s / 0.11 s cum | 0.03 s / 0.14 s cum | required matching; pattern buffer retained |
| `runtime.memclrNoHeapPointers` | 0.08 s | 0.06 s | 0.05 s | `releaseFrame` pool clear |
| `runtime.memmove` | 0.10 s host-registry | 0.02 s floor | 0.48 s Array/Collect | not a three-app redundant clone |
| `binaryPredecoded` / `integerBinaryResult` | 0.07 s cum | 0.08 s / 0.05 s cum | present under binary | required arithmetic; whole-op predecode rejected |
| `refreshBindings` | 0.02 s | below top 25 | below floor | occupancy skip already retained |
| `NewFields` | below top semantic | 0.03 s / 0.10 s cum | 0.01 s | required live field storage |

Rejected as a *new* class:

- extending occupancy skip to `store` reopens the closed store route for an
  O(1) binding check;
- passing register indexes instead of `loadArguments` is argument transport
  (register ABI);
- skipping `releaseFrame` `clear` would leak pooled-frame references;
- fusing `MoveValue` into later ops is register IR / stack transport;
- two-tier opcode splits and typed slots remain closed.

The retained inventory is the sibling `-inventory.tsv`, SHA-256
`1dc7765d33cf112d2f07fece69027a45d3e082ec1e15d93893d7425e14d48a4d`.

## Why production did not change

There is no exact redundant leaf with three-unlike-program reach that is
outside the closed classes. Fetch copies, empty binding scans, and Array/GC
clones stay closed. The register ABI is not invalidated.

## Verification and scope

- all six census processes selected semantic bytecode and verified;
- no production or test file changed;
- the disposable `/var/tmp` scratch tree is removed after retaining the
  census.

The seven rows remain 6.33x-89.51x Python and 6.60x-40.38x Ruby against the
prior verified reference cohort.

## Next recommendation

Do not continue fetch, occupancy-skip, or Array/GC copy-removal. Do not
reopen `store`, typed registers, stack transport, or two-tier opcode splits.

Why: the current governing frontier contains only required opcode work and
closed routes.

What it entails: a later tranche must introduce a genuinely new owner class
with three-app evidence, or an explicit checked invalidation whose model is
none of: typed slots, stack transport, two-tier opcodes, instruction/dispatch
value copies, empty binding scans, or Array/GC backing clones. Then the same
seven-application A/B and profile gate.

Why it is important: the bytecode mission is still ~6.3x-90x Python, but
repeating closed classes will not move unlike programs.
