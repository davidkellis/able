# Semantic Bytecode newStruct Owned Cell Carrier Retained

Date: 2026-09-13

Decision: retain. General `newStruct` publishes its freshly constructed field
carrier through the existing unexported owned setter. Public `SetCells`
keeps copy isolation. No compiler, bytecode image/ABI, stdlib, legacy
interpreter/runtime, language, selection, dependency, application, named
container, non-primitive nominal special case, or WASM path changed.

## Immediate question

After predecoded struct-literal metadata was retained, allocation profiles
selected `newStruct -> SetCells -> cloneCells` as the next exact redundant
owner shared by Channel Rollup, Concurrent Document Pipeline, and Sensor
Calibration (6.50 MiB, 6.00 MiB, and 5.00 MiB). The carrier is built privately
and unused after the setter. The question was whether that slice can move
into the heap without a second backing-array copy, while public `SetCells`
callers still get a defensive copy.

The answer is yes. `setCellsOwned` already exists for executor-private Array
storage. `newStruct` is the same class of caller: it allocates `structFields`,
never observes it after publish, and already uses `allocateOwnedLayout`.

## Governing inventory

A temporary opt-in observer counted field width and spare capacity in one
verifier-backed, cache-miss semantic-bytecode run of each governing
application. The observer was removed before the baseline binary was frozen.

| Application | Width 1 | Width 2 | Width 3 | Width 6 | Spare-capacity rows | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Channel Rollup | 0 | 442,447 | 0 | 0 | 0 | 442,447 |
| Document Pipeline | 0 | 413,632 | 1,028 | 0 | 1,028 of width 3 (cap 4) | 414,660 |
| Sensor Calibration | 1,280 | 282,368 | 0 | 7,936 | 7,936 of width 6 (cap 8) | 291,584 |

Combined reach is 1,148,691 constructions. Widths one, two, three, and six
are all live. Width-three and width-six grow through `append` and therefore
carry spare capacity; transferring ownership preserves that capacity, matching
the old `cloneCells` contract. Sensor's 57,345 static-Array literals do not
enter `newStruct` (they return the native storage handle). Zero-width structs
are covered by the model and by production empty definitions, not by these
inputs. The retained inventory is the sibling `-inventory.tsv`, SHA-256
`8ef6c618d5477ba052c601bfe8c1641ba71d99ad888df41a0c6fab404a2572d9`.

## Production-neutral model

The model compares public `SetCells` with `setCellsOwned` on
`LayoutStructInstance` and includes live `newStruct` for roots and failure.

It guards:

- public copy isolation versus owned carrier identity;
- zero, one, many (six), and spare-capacity carriers;
- validation failure that publishes no cells;
- materialization failure that publishes no struct instance after the
  definition object is warmed;
- owned heap initialization, collection of unrooted objects, and independent
  cache-reload executors that do not alias storage; and
- production `newStruct` of zero-field and six-field values that remain
  reachable across a collection trigger.

Allocation and five local CPU samples isolate the setter:

| Path | Allocations/run | ns/op samples |
| --- | ---: | --- |
| Public `SetCells` | 1.00 | 57, 49, 146, 189, 167 |
| Owned setter | 0.00 | 17, 19, 28, 31, 31 |

## Retained implementation

`newStruct` now calls `setCellsOwned` for the private `structFields` slice.
Public `SetCells` is unchanged. Heap `allocateOwnedLayout` already consumed
the field record, so this removes only the extra cell-slice copy.

## Repeated application A/B

Protocol: CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, serialized processes,
isolated baseline/candidate image caches, semantic-bytecode selection, cache
hit, and external verification on every timed process. Busy-CPU preflight
omitted. The first five-pair cohort hit workstation outliers (channel
baseline 3.88 s, sensor candidate 2.82 s). The quiet second warm-cache cohort
is the wall-clock authority.

Baseline CLI: 50,875,960 bytes, SHA-256
`0096a12dfc1979e84cca527874fbc9ac77f7978ef0b17d81d7f2fa9b95c2c017`.
Retained CLI: 50,875,960 bytes, SHA-256
`fa04fbf89d4e721d110c30bb1e796bcaa6f1c2f79cc5a75d7a48c58426d5658c`.

Quiet cohort (five alternating pairs):

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 2.00, 2.01, 2.02, 1.97, 1.92 | 2.06, 1.97, 2.01, 1.97, 1.93 | 1.984 -> 1.988 | +0.20% | 2/5 |
| Document Pipeline | 1.87, 1.84, 1.88, 1.92, 1.97 | 1.83, 1.84, 1.91, 1.91, 1.96 | 1.896 -> 1.890 | -0.32% | 3/5 |
| Stencil Reduction | 0.72, 0.73, 0.77, 0.71, 0.72 | 0.72, 0.70, 0.79, 0.72, 0.71 | 0.730 -> 0.728 | -0.27% | 2/5 |
| Signal Dispatch | 0.67, 0.58, 0.58, 0.62, 0.59 | 0.59, 0.60, 0.61, 0.61, 0.59 | 0.608 -> 0.600 | -1.32% | 2/5 |
| Transform Chain | 1.27, 1.28, 1.37, 1.47, 1.40 | 1.30, 1.24, 1.33, 1.33, 1.36 | 1.358 -> 1.312 | -3.39% | 4/5 |
| Policy Callbacks | 0.34, 0.32, 0.33, 0.35, 0.32 | 0.32, 0.33, 0.40, 0.31, 0.34 | 0.332 -> 0.340 | +2.41% | 2/5 |
| Sensor Calibration | 3.05, 2.59, 2.65, 2.80, 2.73 | 2.85, 2.63, 2.78, 2.78, 2.63 | 2.764 -> 2.734 | -1.09% | 3/5 |

All 70 timed quiet-cohort processes selected, hit cache, produced the stable
application hash, and verified. Geometric candidate/baseline is 0.994486, a
0.551% improvement. Governing pair wins are 8/15. Wall-clock is at the 10 ms
timer floor for a copy of about 32-128 bytes per construction; the allocation
gate, not centisecond pair wins, is the retention authority for this owner.

The noisy first cohort is retained as
`-raw-runs-cohort1.tsv`. The quiet cohort is `-raw-runs-cohort2.tsv`.

Against the prior verified reference cohort the mission is unchanged: Channel
is 54.53x Python and 42.62x Ruby, Document 104.70x and 49.51x, Stencil 9.81x
and 7.86x, Signal 10.12x and 7.97x, Transform 11.06x and 11.11x, Policy 6.65x
and 6.95x, and Sensor 103.61x and 40.16x.

## Refreshed profile evidence

One candidate CPU/allocation profile per application selected, hit its warm
cache, and verified. In the three governing allocation profiles,
`cloneCells` is absent under `newStruct`. Remaining `newStruct` flat
allocation is the required private backing array: 11.50 MiB channel, 8.00 MiB
document, 4.00 MiB sensor. Children are `NewFields`, heap slot/layout
reservation, and `SetObjects` — required live object storage previously
closed as redundant-copy targets.

Transform still samples `cloneFields` / `cloneCells` on the public heap-copy
path, not on `newStruct`. CPU in the three governing programs remains
`Executor.runFrame` at 27.66%-32.68% flat.

## Verification and scope

- the focused model passed after the production change in 14.250 seconds;
- `go test ./internal/semanticabi` passes in 0.003 seconds;
- `go test ./internal/semanticabi/programlower` passes in 57.482 seconds;
- `go test ./cmd/able` passes in 46.786 seconds;
- the full semantic-runtime package passes in 262.890 seconds;
- the semantic runtime dependency graph contains neither `pkg/interpreter`
  nor `pkg/runtime`;
- changed source is 678 lines and the new test file is 477 lines; all touched
  files remain below 1,000 lines; and
- large work used disk-backed `/var/tmp/able-newstruct-own.EgdzpB` and that
  tree is removed after retaining the evidence.

No able-stdlib update was needed.

## Next recommendation

Do not treat `NewFields`, heap slot reservation, or the remaining
`newStruct` backing array as redundant copies. They are required live object
storage.

Why: refreshed candidate profiles attribute those exact leaves to every
governing application after the extra `cloneCells` copy is gone, matching the
already-closed "required live semantic state" classification.

What it entails: if further allocation work continues, first prove a
*redundant* leaf with a new inventory. The largest shared CPU owner is now
`Executor.runFrame` (about 28%-33% flat). That is a dispatch-loop question,
not another cell-carrier copy.

Why it is important: another copy-removal on required object storage would
reopen a closed class. The bytecode mission still needs a general reduction
that moves unlike programs, and the remaining exact copy in construction is
gone.
