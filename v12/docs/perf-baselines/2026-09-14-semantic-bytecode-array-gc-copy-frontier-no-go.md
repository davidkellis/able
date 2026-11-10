# Semantic Bytecode Array/GC Copy Frontier No-Go

Date: 2026-09-14

Decision: retain no production or test code. After instruction-record and
`callDispatch` pointer fetch, Array/GC `memmove` is not a redundant copy
shared by three unlike programs. Sensor's 490 ms `memmove` is required Array
backing plus collection on one application. Channel's smaller `memmove` is
host-registry retained cells. Document is at the sample floor.

No compiler, bytecode image/ABI, stdlib, legacy interpreter/runtime, language,
selection, dependency, application, named container, non-primitive nominal
special case, or WASM path changed.

## Immediate question and answer

The previous handoff forbade treating Sensor `memmove` as another
dispatch-fetch copy and asked whether `newArrayFrom` / `Heap.Collect` hid a
redundant cell clone with three-unlike-program reach.

The answer is no. `newArrayFrom` already publishes through `setCellsOwned`.
Its remaining copy is the required `make([]Cell, len, cap)` backing store.
`Collect` walks roots and nils unmarked slots; its sampled `memmove` on Sensor
is `insertFree` on the free list during that same `newArrayFrom` allocation
stack, not a second clone of live Array cells. Public `cloneCells` /
`cloneFields` stay below the allocation sample floor.

## Measurement protocol

The retained `callDispatch`-pointer CLI (50,876,392 bytes, SHA-256
`0bea966026690b2538eaeda60f029dcfe57bf0eecf4035b23a98bd4160c64211`) was
rebuilt once. Each governing application ran one verifier-backed cache-miss
warmup and one cache-hit CPU+alloc profile on logical CPU 2 with
`GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`. Busy-CPU preflight omitted. Builtin counts
come from the earlier runFrame census of the same three programs.

## Inventory

Constructor builtins (`array_new`, `with_capacity`, `array_write`) execute
only in Sensor. Channel and Document only read/size existing Arrays.

| Application | `array_new` | `with_capacity` | `array_write` | `array_read` | `array_size` |
| --- | ---: | ---: | ---: | ---: | ---: |
| Channel Rollup | 0 | 0 | 0 | 777,702 | 947,617 |
| Document Pipeline | 0 | 0 | 0 | 956,481 | 998,628 |
| Sensor Calibration | 8,192 | 49,153 | 216,323 | 925,188 | 1,246,470 |

CPU `memmove` (cache-hit profiles, all selected/verified):

| Application | `memmove` | Attribution |
| --- | ---: | --- |
| Channel Rollup | 100 ms / 6.29% | 70 ms `HostRegistry.Update` (scheduler retained cells); 30 ms struct/slot growth |
| Document Pipeline | 20 ms / 1.32% | scheduler/hostEffect; below a material shared leaf |
| Sensor Calibration | 490 ms / 23.56% | one stack: `newArrayFrom` → `allocateLayout` → `Collect` → `insertFree` |

Allocation (flat):

| Owner | Channel | Document | Sensor | Classification |
| --- | ---: | ---: | ---: | --- |
| `NewFields` | 73.02 MiB | 43.01 MiB | 76.02 MiB | required live field storage |
| `newArrayFrom` | 3.64 MiB | 3.00 MiB | 3.50 MiB | required Array backing; already owned-publish |
| `Heap.Collect` | 1.01 MiB | below floor | 3.53 MiB | required mark map |
| `insertFree` | 4.87 MiB | below floor | 7.22 MiB | collection free-list, Sensor+Channel only |
| `HostRegistry.Update` | 2.37 MiB | below floor | below floor | Channel scheduler retained cells |
| `cloneCells` / `cloneFields` | below floor | below floor | below floor | public snapshot copies, not a hot owner |

The retained inventory is the sibling `-inventory.tsv`, SHA-256
`5384fbb63ee59c0aec7ec5d16325e4614d6ba3f269e12ac52a98c5ef44db6ea9`.

## Why production did not change

A live copy-removal on Sensor Array backing would be a named construction
path without three-unlike-program reach, and it would reopen the closed
Array/GC class without a new redundant leaf. Fetch-class value copies are
already gone. `store` / `refreshBindings` / `loadBinding` stay the closed
register ABI.

## Verification and scope

- all six census processes (warmup + hit) selected semantic bytecode and
  verified; timed profiles were cache hits;
- no production or test file changed;
- the disposable `/var/tmp` scratch tree is removed after retaining the
  census.

The external scoreboard is unchanged. The seven rows remain 6.52x-93.54x
Python and 6.80x-42.35x Ruby against the prior verified reference cohort.

## Next recommendation

Stop fetch-class and Array/GC copy-removal work. Do not reopen
`store` / `refreshBindings` / `loadBinding` without an explicit checked
invalidation of the register ABI.

Why: no remaining three-unlike-program redundant copy exists in the current
governing trio. Sensor `memmove` is required one-app Array/GC work.

What it entails: pick a new exact owner class with three-app evidence, or
write a production-neutral register-ABI invalidation that is not typed
slots, stack transport, or two-tier opcode splitting. Then the same
seven-application A/B and profile gate.

Why it is important: the bytecode mission is still ~6.5x-94x Python, but
repeating closed copy and register experiments will not move unlike programs.
