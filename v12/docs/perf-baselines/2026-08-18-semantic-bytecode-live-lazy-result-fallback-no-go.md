# Semantic Bytecode Live Lazy Result Fallback No-Go

Date: 2026-08-18

Decision: reject and remove the live lazy integer result-fallback resolver.
Retain only the verifier-backed evidence and the preceding production-neutral
feasibility model. The restored executable is byte-for-byte equal to the
pre-trial baseline. No production runtime, test, ABI, compiler, stdlib, legacy
interpreter, selection, language, dependency, primitive carrier, nominal
special case, benchmark rule, or WASM change remains from this live tranche.

## Candidate

The trial replaced eager fallback evaluation at the existing small and wide
non-comparison integer result-kind sites with one general resolver. When
`predecoded && resultAux.known`, it returned the prepared aux without calling
`promoteIntegerAux`. Every unknown or unprepared result performed the exact
existing operand promotion and result resolution.

Comparisons still returned before result-kind selection. Static nominal
operators still dispatched before entering the primitive path. Arithmetic,
division/modulo errors, shifts, operand and result carriers, wide-integer
storage, instruction layout, semantic cells, and interpreter boundaries were
unchanged.

Baseline and final binary SHA-256:
`8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`.
Candidate SHA-256:
`de49a3c6f8ecfa3e2a014643e1c8ccb433178eca42ca0346523ef86f3754ae04`.
The candidate grew from 50,810,824 to 50,811,232 bytes (+408 bytes,
+0.000803%).

## Correctness gate

The temporary live candidate passed:

- five repeated exhaustive lazy-result and primitive-result cohorts in
  16.298 seconds;
- 10,240 result name/aux/predecode combinations with exact result-kind parity
  and zero allocation;
- the exact 44-row, 12-application small/mixed/wide inventory;
- comparison, static-dispatch, dynamic-fallback, and error-boundary guards;
- governing program parity, zero ordinary crossings, and static-call
  association in 23.870 seconds;
- the complete semantic-runtime package in 103.096 seconds; and
- `go test ./cmd/able` in 78.399 seconds.

After removal, the focused retained feasibility, primitive-result, governing,
and static-call cohort passed in 27.379 seconds. The rebuilt final executable
is byte-identical to the frozen baseline.

## Twenty-pair end-to-end gate

Each application used separate baseline/candidate semantic image caches, one
warmup per binary, and 20 alternating-order pairs. Processes were serialized
on CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, disk-backed `/var/tmp`, a
120-second timeout, source-root-only resolution, semantic selection tracing,
stable-output checks, and the canonical external Ruby verifier. Active-
workstation CPU availability was not an admission gate.

All 480 timed processes hit cache, selected semantic bytecode before
evaluation, produced one stable output hash per application, and verified.
The candidate improves only 5 of 12 application means and wins 97 of 240
pairs. Wall time regresses 0.124410% geometrically. Peak RSS improves
0.316666% geometrically, which does not override the failed CPU gate.

| Application | Baseline mean | Candidate mean | Improvement | Wins | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: |
| Array slice window | 0.695631224 s | 0.687571621 s | +1.158603% | 13/20 | +0.511407% |
| Distance field | 1.224885622 s | 1.210308963 s | +1.190043% | 12/20 | +0.201865% |
| Fixed width 128 | 18.636187517 s | 18.621549996 s | +0.078544% | 6/20 | -2.037540% |
| Future await race | 0.082911153 s | 0.083326572 s | -0.501041% | 2/20 | -0.073527% |
| Future pipeline | 0.862258542 s | 0.892526971 s | -3.510366% | 0/20 | +0.505838% |
| Mutex ledger | 0.244078703 s | 0.244500207 s | -0.172692% | 7/20 | -0.168767% |
| Audio voices | 1.413022743 s | 1.415202017 s | -0.154228% | 10/20 | -0.486135% |
| Packet codecs | 1.116375909 s | 1.118364493 s | -0.178129% | 7/20 | -0.460564% |
| Scene tiles | 0.451955243 s | 0.450013463 s | +0.429640% | 12/20 | -0.314090% |
| State machines | 0.202691090 s | 0.202847275 s | -0.077056% | 7/20 | -0.389752% |
| Stateful pipeline | 0.590434172 s | 0.588749341 s | +0.285355% | 11/20 | -0.922898% |
| Tree folds | 0.253026419 s | 0.253324762 s | -0.117910% | 10/20 | -0.139974% |

The result does not correlate with known-result reach. Distance field, with
only one avoidable promotion per run, improves 1.19%, while materially reached
audio, packet, mutex, and tree rows regress. Future pipeline, another near-
zero-reach control, regresses 3.51% with no pair wins. This is not evidence for
a general result-fallback improvement.

The raw timing table hashes to
`d10b8128d7280b6ed1b35ad1b8e95609e154c5d0ba6350b7c97497bb1a474d05`.
The 12-row summary hashes to
`508c9a72b133ffdf68fcb6e8a2a33ae0fd47e4ed1ba9a90cc7613cacd1ace711`.

## CPU and allocation causality

Three alternating simultaneous CPU/allocation profile pairs per application
added 72 verified warm-cache semantic processes. The merged baseline contains
73.80 sampled CPU seconds and the candidate 73.71 seconds.

The intended work does move: `promoteIntegerAux` falls from 0.16 flat / 0.22
cumulative seconds to 0.08 / 0.15. However, the new
`resolveIntegerResultAux` owns 0.15 flat / 0.40 cumulative seconds. The
enclosing small integer routine grows from 2.24 to 2.35 cumulative seconds,
and the wide routine grows from 0.78 to 1.02. A branch/helper executed for
every non-comparison integer operation costs more than the discarded fallback
saves on known-result operations.

Sampled allocation space changes from 15,588,635,967 to 15,880,266,899 bytes
(+1.870792%) and sampled objects from 77,440,383 to 78,769,223
(+1.715952%). Neither resolver owns direct sampled allocation, and repeated
RSS is slightly lower, so these profile differences are treated as sampling
movement rather than a candidate allocation mechanism.

The raw profile table hashes to
`36ce21add526ce0a46af645394e763f38f4c1cf086f2d887e05f1d67782f24e1`.
The two-row causal summary hashes to
`14b0c4f51dbc1e0118a0615efaaf148826efae08cfc758d2f30cee0109f472d6`.

## Equivalent implementation references

Five fresh runs of every equivalent Python and Ruby application produced
120/120 verified processes. Restored semantic bytecode remains 1.8466x-
33.2670x slower than the slower reference for each application. The compact
reference record hashes to
`4133530d973c73d1d984579fc71de9044bf47d925252bc641250164705a7e8a0`.

The external scoreboard is unchanged because the live candidate was removed.

## Decision

The live rule is rejected. The test-owned model correctly predicted cheaper
known-result resolution in isolation, and profiles prove promotion was
reduced. End-to-end execution is nevertheless slower geometrically, seven
applications regress, pair wins are 97/240, and the new resolver subtree is
larger than the removed sampled work. Local helper speed cannot override the
failed broad application gate.

Across warmups, timing, and profiles, all 576 Able processes selected semantic
bytecode and verified. No fallback, ordinary interpreter crossing, output
mismatch, timeout, or memory guard failure occurred.

## Next recommendation

Expand the exact retained-binary profile cohort with at least six unlike,
externally verified applications outside the current 12 before selecting
another live optimization.

Why: after closing eager result fallback, the 12-application shared frontier
is saturated by required work or already closed frame, member, index, mutable-
snapshot, interpreter-ballast, launch/runtime/GC, and whole-operation
predecode routes. Reprofiling only these programs cannot create a new general
owner.

What it entails: qualify applications from additional text/regex, Result/
configuration, dependency/graph, record/generic, file/byte, and collection
feature families on exact retained binary `8a2781d2…`. Require semantic
selection, stable external verification, and zero ordinary crossings; warm
isolated caches; collect five serialized simultaneous CPU/allocation profiles
per application; then intersect direct owners across the expanded and current
cohorts under all existing exclusions. Retain no code unless one exact
removable owner reaches at least three unlike applications.

Why it is important: broader feature coverage is now the safest way to find a
new representation or boundary cost that can materially close the Python/
Ruby gap without boxing primitives, crossing into the interpreter,
special-casing nominal structures, or retrying locally attractive rules that
fail whole-application performance.
