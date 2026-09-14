# Live Semantic-Heap Owned Initialization Retained

Date: 2026-08-18

Decision: retain the unexported validate-then-move initializer used only by
`Executor.allocateLayout`.

Baseline binary SHA-256:
`876bc00c882ff47e0a7ee74aaf275fd64bc22df06781362ed21ac98a3d4a2c83`.
Candidate and final binary SHA-256:
`fd3d7aad8a4d7610544b6c8473c6f0f4b22d341cef7aabc918d50a120efe87f2`.

## Retained rule

`Heap.allocateOwnedLayout` reserves an identity, validates the fresh field
slice, moves that slice into the slot, and publishes `Ready`. The helper and
its `initializeOwned` path are unexported. Only
`Executor.allocateLayout` calls it.

Public `AllocateTag`, `AllocateLayout`, and `Initialize` continue to deep
copy caller fields. `Resolve` and `Mutate` retain their snapshot contracts.
Program-argument construction remains outside the owned path. Validation runs
before ownership transfer, so invalid initialization remains unready and can
be retried. There is no layout, named-container, or non-primitive nominal
branch.

The live guards prove outer and nested slice identity on the private path;
public allocation and resolution isolation; parity with the retained model
across all 27 manifest layouts; invalid, repeated, released, and stale
lifecycle diagnostics; rooted cyclic reachability and unrooted collection;
and zero allocations in the initializer itself for scalar, byte, cell, and
object shapes.

Production files remain below the project limit: `heap.go` is 358 lines and
`executor_objects.go` is 654 lines. The live guard is 256 lines.

## Ten-pair six-application timing gate

Runs were serialized on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second timeout, isolated warm semantic-image
caches, source-root-only resolution, selection tracing, and external Ruby
verifiers. Variant order alternated inside every pair. This active workstation
was not required to have an idle CPU.

All 120 measured processes were warm-cache hits, selected semantic bytecode
before evaluation, passed verification, and produced one stable output hash
per application.

| Application | Baseline mean | Candidate mean | Change | Wins | Baseline RSS | Candidate RSS | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.489904440 s | 1.449404541 s | -2.7183% | 10/10 | 154,040.8 KiB | 146,867.2 KiB | -4.6569% |
| Packet codecs | 1.165097190 s | 1.144737697 s | -1.7475% | 10/10 | 118,898.0 KiB | 114,946.0 KiB | -3.3239% |
| Scene tiles | 0.489630444 s | 0.475165187 s | -2.9543% | 10/10 | 117,868.4 KiB | 117,234.8 KiB | -0.5375% |
| State machines | 0.216835425 s | 0.211914888 s | -2.2692% | 10/10 | 104,885.6 KiB | 98,681.6 KiB | -5.9150% |
| Stateful pipeline | 0.624024007 s | 0.603092239 s | -3.3543% | 10/10 | 189,670.0 KiB | 197,970.0 KiB | +4.3760% |
| Tree folds | 0.285140209 s | 0.272234692 s | -4.5260% | 9/10 | 115,828.4 KiB | 107,469.6 KiB | -7.2165% |

The geometric-mean candidate/baseline ratio is 0.970677551, a 2.932245%
wall-time improvement. The candidate wins 59 of 60 pairs and improves every
application mean. Peak RSS improves 2.95425% geometrically; stateful pipeline
is the one positive RSS row.

The raw timing table hashes to
`09433dbf02274b980285b78a14ceef839552002f0602852524cf34910552cf31`.

## Allocation causality

Three alternating allocation profiles per binary/application added 36
warm-cache verifier successes. The merged `alloc_space` results are:

| Application | Baseline total | Candidate total | Change | Baseline initialize copy | Candidate initialize copy |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 619,890,679 B | 465,098,269 B | -24.9709% | 53,487,848 B | absent |
| Packet codecs | 315,344,550 B | 277,803,501 B | -11.9048% | 27,268,432 B | absent |
| Scene tiles | 233,296,363 B | 239,827,047 B | +2.7993% | 9,963,256 B | absent |
| State machines | 137,069,879 B | 91,560,334 B | -33.2017% | below sample floor | absent |
| Stateful pipeline | 3,566,641,629 B | 3,473,617,969 B | -2.6082% | 33,560,912 B | absent |
| Tree folds | 189,225,487 B | 165,101,873 B | -12.7486% | 1,048,816 B | absent |

The intended `Heap.Initialize -> cloneFields` attribution disappears from
every candidate. It is directly sampled in five baseline rows; the shortest
state-machines row is below the sampling floor in both variants. Total sampled
allocation improves 14.682377% geometrically and 6.884555% by summed bytes.
Scene tiles has a 2.7993% sampled increase, but its exact initializer allocation
guard is zero and its ten-pair application timing improves 2.9543%.

The path-independent profile manifest hashes to
`e50827d499afdea19ca938d4acbfdaf820121350dea60df0f7eabf62261a1c61`.
The allocation summary hashes to
`7e35ec9ba27b03c633d2dbe87588ecaeca787129ec83eaa7b06f9923c7a121a8`.

## Verification and scope

- the retained feasibility and live ownership guards plus the eight-
  application execution refresh pass three times in 16.482 seconds;
- the six canonical executions retain exact outputs, zero ordinary
  crossings, zero retained roots, and complete collection;
- the complete semantic-runtime package passes in 80.507 seconds
  (81.30 seconds wall, 192,264 KiB peak RSS);
- `go test ./cmd/able` passes in 50.121 seconds (54.53 seconds wall,
  789,544 KiB peak RSS);
- all 168 warmup, timing, and profile processes selected semantic bytecode,
  passed verification, and retained stable output hashes; the 156 measured
  timing/profile processes were cache hits; and
- all work used bounded concurrency and disk-backed `/var/tmp`.

No ABI/image format, compiler, stdlib, legacy interpreter/runtime, language,
dependency, primitive carrier, nominal special case, benchmark-specific rule,
or WASM path changed. The external scoreboard remains unchanged because its
selected bytecode rows measure the legacy default mode; this tranche changes
only the opt-in semantic-bytecode executor.

## Next recommendation

Refresh simultaneous CPU and allocation profiles on the retained final binary
across all six selected applications, then choose the largest exact eligible
owner shared by at least three unlike programs.

Why: this change removes the selected initialization copy, so the previous
retained profile frontier is stale and cannot rank the next opportunity.

What it entails: collect at least five serialized warm profiles per
application with selection, verifier, stable-output, and zero-crossing proof;
intersect exact direct owners; exclude closed frame/member/index, mutable
snapshot, interpreter-ballast, GC/runtime, launch, and one-family routes; and
advance only a general compiler/runtime rule. If no shared owner clears the
broad evidence bar, retain no production change and record the no-go.

Why it is important: the bytecode mission is still far from Python/Ruby
parity. Selecting from the current retained binary keeps each tranche focused
on real crossing-free semantic execution cost instead of stale, benchmark-
specific, nominal-type, or already-closed mechanisms.
