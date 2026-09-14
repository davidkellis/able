# Semantic Bytecode Retained Frontier Selects Lazy Result Fallback

Date: 2026-08-18

Decision: retain no production or test code and select eager operand-derived
integer result fallback as the next production-neutral feasibility target.

The exact profiled executable SHA-256 is
`8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`,
matching the retained prepared-primitive-constant binary. This tranche changed
no executor, heap, semantic ABI, compiler, stdlib, legacy interpreter,
language, dependency, primitive carrier, nominal lowering, benchmark rule, or
WASM path.

## Immediate question and answer

Prepared primitive constants removed the previously selected decoder work.
The question was which exact direct owner on that retained binary should
advance next across the expanded 12-application cohort.

The refreshed intersection selects an eager fallback beneath retained
primitive result metadata. `integerBinaryResult` currently calls:

```text
resolvePrimitiveResultAux(..., promoteIntegerAux(left.aux(), right.aux()))
```

Go evaluates the `promoteIntegerAux` argument before
`resolvePrimitiveResultAux` can return a known aux already stored on the
executable instruction. Known-result binary operations therefore classify
both operand widths and discard the fallback. Object disassembly confirms the
unconditional `promoteIntegerAux` call immediately precedes
`resolvePrimitiveResultAux`.

The eligible rule is only to make that fallback lazy. Unknown or dynamic
result metadata must still perform the same promotion. This does not predecode
an operation, change arithmetic, alter an operand carrier, or reopen the
rejected whole-operation primitive-integer route.

## Measurement protocol

The binary was rebuilt once and hash-checked before measurement. Runs were
serialized on logical CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a
120-second timeout, source-root-only resolution, the goroutine executor,
disk-backed `/var/tmp`, one isolated semantic image cache per application, and
one warmup before profiling. Active-workstation CPU load was not an admission
gate.

Five fresh processes for each application captured CPU and alloc-space
profiles simultaneously. All 60 profiled processes were cache hits, selected
semantic bytecode before evaluation, produced one stable hash per application,
and passed the canonical external Ruby verifier. All 12 warmups also selected
and verified.

The raw run table hashes to
`031f2a684fa414d5e1ae9eab16302e8129e8f9465586f09f110951d0225f48ac`.
The per-application summary hashes to
`b8bcaa4944c62d12649d9730c239ddadb6ba914e7187f6a4115669da33b27808`.
The complete CPU and allocation intersections hash respectively to
`0db6dfa084389539eaabfe2508ee71bd37e5e1ff3c70136059b8e93565a299c8`
and
`3b81f609f6e55e4dd0a8aedeae067c027ba40b17d72e77698f0382cc59dad624`.

## Refreshed frontier

CPU and allocation values are merged across five processes per application.
Candidate selection uses per-application reach, not aggregate weight, so the
long fixed-width row cannot authorize a one-program optimization.

| Application | CPU total | Mean wall | Mean RSS | Allocation total |
| --- | ---: | ---: | ---: | ---: |
| Array slice window | 2.89 s | 0.633737 s | 92,412 KiB | 146.79 MiB |
| Distance field | 5.53 s | 1.163091 s | 78,692 KiB | 135.63 MiB |
| Fixed width 128 | 90.13 s | 18.122004 s | 179,438 KiB | 6,168.67 MiB |
| Future await race | 0.20 s | 0.084943 s | 69,869 KiB | 66.77 MiB |
| Future pipeline | 3.98 s | 0.854569 s | 191,294 KiB | 10,537.73 MiB |
| Mutex ledger | 0.98 s | 0.244958 s | 116,312 KiB | 277.83 MiB |
| Audio voices | 6.79 s | 1.412915 s | 149,763 KiB | 810.32 MiB |
| Packet codecs | 5.32 s | 1.118236 s | 118,670 KiB | 404.46 MiB |
| Scene tiles | 2.00 s | 0.455974 s | 118,551 KiB | 293.77 MiB |
| State machines | 0.76 s | 0.202548 s | 102,217 KiB | 142.63 MiB |
| Stateful pipeline | 2.63 s | 0.587142 s | 195,673 KiB | 5,587.05 MiB |
| Tree folds | 1.03 s | 0.260536 s | 111,627 KiB | 183.91 MiB |
| Aggregate | 122.24 s | — | — | 24,755.57 MiB |

## Selected exact owner

`promoteIntegerAux` owns 0.25 flat and 0.45 cumulative seconds in the merged
corpus. It has direct samples in distance field, fixed width, mutex ledger,
audio voices, and scene tiles, plus an inclusive sample in Future pipeline.
The selected subtree allocates no sampled bytes or objects.

| Application | Flat CPU | Cumulative CPU |
| --- | ---: | ---: |
| Distance field | 0.03 s | 0.05 s |
| Fixed width 128 | 0.17 s | 0.31 s |
| Future pipeline | below flat floor | 0.01 s |
| Mutex ledger | 0.02 s | 0.03 s |
| Audio voices | 0.02 s | 0.03 s |
| Scene tiles | 0.01 s | 0.02 s |

The enclosing `resolvePrimitiveResultAux` owns another 0.08 flat / 0.11
cumulative seconds. Bare `integerKind` owns 0.69 seconds across ten rows, but
it remains required primitive classification and Go already compiles its
switch as a bounds check plus jump table. It is not independently selected.

## Excluded larger owners

Larger repeated samples do not advance:

- `runFrame`, frame store, binding refresh, arguments, and register work remain
  closed frame routes;
- `resolveMember`, `getMember`, `baseTypeName`, symbol lookup, and their map/
  string descendants are closed or required member/index/type routes;
- `integerBinaryResult`, arithmetic, immediate packing, heap cells, and
  primitive classification are required work outside the selected discarded
  fallback;
- mutable `cloneFields` samples retain the `Heap.Resolve` snapshot contract;
- `NewFields`, slots, layouts, structs, arrays, strings, and backing storage
  are required semantic state;
- `HostRegistry.Update` owns 15,416.90 MiB but appears only in Future pipeline
  and stateful pipeline, failing the three-unlike-program gate;
- legacy small-integer-box initialization remains interpreter-package ballast;
  and
- parser, loader, image decode/validation, profiler setup, Go runtime/GC, cgo,
  maps, strings, and bytes are launch/runtime mechanisms rather than one
  removable Able owner.

## Verification and scope

- all 12 isolated warmups selected, produced stable output, and verified;
- all 60 profiled processes hit cache, selected before evaluation, produced
  their application's stable hash, and verified;
- governing program parity/zero-crossing, masked static-call association, and
  all retained primitive-result-aux guards pass together in 28.806 seconds
  (29.31 seconds wall, 187,576 KiB peak RSS);
- ordinary compiler/interpreter crossings remain zero;
- measured-process peak RSS was 208,464 KiB;
- the scratch tree peaked at 57 MiB on disk-backed `/var/tmp`; and
- no production or test source changed, so a broad code suite was not required.

The external scoreboard is unchanged because production execution is
unchanged.

## Next recommendation

Build a production-neutral lazy-result-fallback feasibility model and exact
12-application reach inventory before authorizing a live A/B.

Why: profiles prove that eager operand promotion is broadly sampled and
discarded whenever the retained instruction has a known result aux, but they
do not count the exact known/unknown binary distribution or every operand aux
combination.

What it entails: temporarily count eligible non-comparison integer binary
operations by application, prepared-known state, result aux, left/right aux,
small/wide carrier, and fallback outcome; repeat the inventory for stability
and remove the observer. Build a test-owned resolver that returns a known aux
without evaluating promotion and invokes the exact current promotion only for
unknown metadata. Prove parity for all signed/unsigned widths, indirect bits,
mixed widths, dynamic results, comparisons, errors, small/wide values, static
nominal dispatch, zero allocations, and unchanged instruction/code sizes.
Require material known-result reach in at least three unlike applications and
repeated direct model speedups before any live candidate.

Why it is important: this removes work whose result is already encoded in the
crossing-free native instruction while preserving the dynamic fallback. It is
a narrowly general step toward native typed execution without boxing,
interpreter crossings, nominal specialization, or broader operation
predecoding.
