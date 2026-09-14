# Semantic Bytecode Post-Result-Aux Retained Frontier No-Go

Date: 2026-08-18

Decision: retain no production or test code. The refreshed retained-binary CPU
and allocation frontier contains no exact, removable, general owner shared by
at least three unlike applications after the required exclusions.

The exact profiled executable SHA-256 is
`9821ba56b74c5da516b6c1922a0d4593259dbd4d72559e78ff91371d38d019a6`,
matching the retained primitive-result-aux binary. This tranche changed no
executor, heap, semantic ABI, compiler, stdlib, interpreter, language,
dependency, primitive carrier, nominal lowering, benchmark rule, or WASM path.

## Immediate question and answer

The retained result-aux rule removed the prior
`auxForType -> integerAuxForName` hot-loop normalization subtree. The question
was which exact direct owner on that binary should advance next.

There is no eligible owner in the refreshed intersection. Larger repeated
samples belong to already closed frame/member/index paths, mutable heap
snapshots, required semantic state, interpreter package ballast, launch work,
Go runtime/GC machinery, a one-application host path, or the rejected
whole-operation integer predecode. The smaller repeated helpers are the work
itself—string-table access, integer-kind decoding, arithmetic/result
construction, immediate packing, and required object construction—not an
independently removable representation or boundary owner.

## Measurement protocol

The binary was rebuilt once and its hash checked before measurement. Runs were
serialized on logical CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a
120-second timeout, source-root-only resolution, the goroutine executor,
disk-backed `/var/tmp`, one isolated semantic image cache per application,
and one warmup before profiling. Active-workstation CPU load was not an
admission gate.

Five fresh processes for each of audio voices, packet codecs, scene tiles,
state machines, stateful pipeline, and tree folds captured CPU and alloc-space
profiles simultaneously. All 30 were warm-cache hits, selected semantic
bytecode before evaluation, produced one stable output hash per application,
and passed the canonical external Ruby verifier.

The raw 30-run table is retained in the sibling `-raw-runs.tsv` with SHA-256
`40fcddb8cc3c795b35f480ef323ea1d2934ac81d03c0102587282123b88bb7b5`.
The merged-owner summary is retained in the sibling `-summary.tsv` with
SHA-256
`2876d1ec06d38a1511771d2c362b319fe30834995617e582ba6721edf30b2b22`.

## Refreshed frontier

CPU values are merged samples across five processes per application.
Alloc-space values are also five-process totals. A zero means the owner was
below the allocation or CPU sampling floor, not proof that the operation never
occurred.

| Application | CPU total | Mean wall | Mean RSS | Allocation total |
| --- | ---: | ---: | ---: | ---: |
| Audio voices | 6.78 s | 1.404 s | 147,362 KiB | 822.09 MiB |
| Packet codecs | 5.31 s | 1.120 s | 119,022 KiB | 425.64 MiB |
| Scene tiles | 2.07 s | 0.462 s | 116,925 KiB | 356.64 MiB |
| State machines | 0.76 s | 0.202 s | 100,424 KiB | 158.33 MiB |
| Stateful pipeline | 2.66 s | 0.586 s | 199,681 KiB | 5,528.11 MiB |
| Tree folds | 1.06 s | 0.266 s | 105,029 KiB | 235.31 MiB |
| Aggregate | 18.64 s | — | — | 7,526.11 MiB |

The exact repeated direct-owner intersection is:

| Owner | Reach | Flat CPU | Cumulative CPU | Decision |
| --- | ---: | ---: | ---: | --- |
| `Executor.runFrame` | 6/6 | 1.50 s | 15.32 s | closed frame/register route |
| `Executor.resolveMember` | 4/6 | 0.98 s | 8.08 s | closed member/type route |
| `baseTypeName` | 3/6 | 0.33 s | 2.22 s | closed member/type normalization |
| `Executor.getMember` | 6/6 | 0.33 s | 0.43 s | closed member/index route |
| `Executor.symbol` | 4/6 | 0.26 s | 0.26 s | required checked string-table access |
| `cloneFields` | 6/6 | 0.23 s | 0.63 s | mutable `Heap.Resolve` snapshot contract |
| `executionFrame.store` | 5/6 | 0.20 s | 0.20 s | closed frame/register route |
| `executionFrame.refreshBindings` | 5/6 | 0.16 s | 0.60 s | closed frame/binding route |
| `Executor.integerBinaryResult` | 6/6 | 0.14 s | 0.37 s | arithmetic plus rejected whole-operation predecode |
| `Executor.newStruct` | 6/6 | 0.09 s | 0.96 s | required nominal semantic state |
| `integerKind` | 4/6 | 0.08 s | 0.08 s | required primitive aux decoding |
| `fieldIndex` | 5/6 | 0.08 s | 0.08 s | closed member/index route |
| `Executor.loadBinding` | 6/6 | 0.08 s | 0.73 s | closed frame/register route |

No direct allocation owner clears the gate either:

- `HostRegistry.Update` owns 5,321,052,721 sampled bytes but appears only in
  stateful pipeline;
- legacy small-integer-box initialization owns 797,838,612 bytes across all
  six programs and is fixed interpreter-package ballast;
- `cloneFields` owns 432,595,096 bytes across four material sampled rows, all
  attributable to the retained mutable snapshot contract;
- `NewFields` owns 167,808,656 bytes across four material rows and creates
  required semantic field storage;
- struct objects, heap slots, layouts, arrays, strings, and their backing
  storage are required live state; and
- parser, loader, image decode/validation, profiler setup, Go allocation, GC,
  cgo, map, byte, and string mechanisms are launch/runtime mechanisms rather
  than one exact removable Able owner.

The result-aux subtree is absent as expected. Reopening the rejected
whole-operation predecode merely because `integerBinaryResult` remains broadly
reached would ignore its prior negative end-to-end gate.

## Verification and scope

- all six isolated warmups selected, produced stable output, and verified;
- all 30 profiled processes were cache hits, selected before evaluation,
  produced their application's stable hash, and verified;
- the six-application and governing program parity/zero-crossing guards passed
  together in 20.258 seconds, with 20.85 seconds wall time and 192,936 KiB peak
  RSS;
- ordinary compiler/interpreter crossings remain zero;
- measured-process peak RSS was 209,472 KiB;
- the complete scratch tree peaked at 54 MiB on disk-backed `/var/tmp`;
- no source or test file changed, so a broad code suite was not required; and
- the disposable scratch tree is removed after retaining this evidence.

The external scoreboard is unchanged. Its published bytecode rows still use
the legacy default engine, while this frontier concerns opt-in semantic
bytecode. The retained result-aux record remains authoritative for the current
3.23x-13.66x gap to equivalent Python/Ruby applications.

## Next recommendation

Expand the semantic-bytecode profiling cohort with at least six unlike,
externally verified applications outside the current six before selecting
another live optimization.

Why: the current cohort's shared frontier is saturated by closed or required
paths. More samples of the same six cannot create an eligible owner, and
choosing a one-family or sub-sample-floor helper would invite
benchmark-specific work.

What it entails: qualify at least six existing benchmark applications from
different feature families on the exact retained binary; require semantic
selection, stable external verification, and zero ordinary crossings; warm
isolated caches; collect five serialized simultaneous CPU/allocation profiles
per new application; then intersect exact owners across both the expanded and
current cohorts under the same exclusions. This remains evidence-only until a
general owner is shared by at least three unlike applications.

Why it is important: broader feature coverage is the safest way to find the
next general representation or boundary cost while preserving native
primitive carriers, avoiding boxing and compiler/interpreter crossings, and
refusing named-container or application-specific shortcuts.
