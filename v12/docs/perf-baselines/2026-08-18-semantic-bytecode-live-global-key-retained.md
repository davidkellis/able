# Live Semantic-Bytecode Comparable Global Key Retained

Date: 2026-08-18

Decision: retain one private comparable two-string key for the semantic
executor's global index.

Baseline binary SHA-256:
`fd3d7aad8a4d7610544b6c8473c6f0f4b22d341cef7aabc918d50a120efe87f2`.
Candidate and final binary SHA-256:
`ceb4a48d00f5b94ea81abbe82beac32efc78b53563fc225194dcc3c94b2795a2`.

## Retained rule

`Executor.globalByKey` now uses an unexported
`globalLookupKey{packageName, name string}` instead of allocating
`packageName + "\x00" + name` for every qualified lookup. Construction in
`indexProgram` and lookup in `loadGlobal` are the only production changes.
The program image, global cells, fallback scan, ambiguity diagnostic, unset-
duplicate behavior, and imported-alias `TypeRef` fallback remain unchanged.

The promoted live guard verifies last-declaration duplicate construction,
indexed hits, an unset duplicate falling through to an earlier set global,
unqualified ambiguity, a wrong-package name scan, a materialized `TypeRef`
fallback, and zero allocations in the actual production indexed lookup over
10,000 repetitions. The retained feasibility model continues to cover all
six exact lookup distributions and the old/new result equivalence.

The rule is private metadata representation. It does not change Able values,
primitive carriers, static Arrays, user nominal encoding, the semantic ABI,
or any compiler/interpreter boundary.

## Expanded twenty-pair timing gate

The initial ten pairs had a positive but marginal 0.287% geometric result, so
the cohort was expanded before deciding retention. Twenty pairs per
application were serialized on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second process timeout, isolated warm semantic-image
caches, source-root-only resolution, selection tracing, stable-output checks,
and independent Ruby verifiers. Variant order alternated inside each pair.
The active workstation was not required to have an idle CPU.

All 240 measured processes hit their caches, selected semantic bytecode before
evaluation, produced one stable output hash per application, and verified.

| Application | Baseline mean | Candidate mean | Change | Wins | Baseline RSS | Candidate RSS | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.442422292 s | 1.443362514 s | +0.065184% | 7/20 | 146,106.6 KiB | 145,812.2 KiB | -0.201497% |
| Packet codecs | 1.136139722 s | 1.136915825 s | +0.068311% | 6/20 | 116,478.2 KiB | 116,975.6 KiB | +0.427033% |
| Scene tiles | 0.468086973 s | 0.468163883 s | +0.016431% | 10/20 | 119,006.2 KiB | 118,202.0 KiB | -0.675763% |
| State machines | 0.210694412 s | 0.209425740 s | -0.602139% | 12/20 | 98,284.2 KiB | 96,906.2 KiB | -1.402056% |
| Stateful pipeline | 0.602039586 s | 0.594842858 s | -1.195391% | 15/20 | 194,444.6 KiB | 193,213.4 KiB | -0.633188% |
| Tree folds | 0.266237270 s | 0.265728670 s | -0.191033% | 14/20 | 112,591.0 KiB | 109,242.4 KiB | -2.974128% |

The geometric candidate/baseline ratio is 0.996924923, a 0.307508%
wall-time improvement. The candidate wins 64/120 pairs. Three unlike
applications improve by 0.191%-1.195%; the other three means are neutral
within 0.069%. Peak RSS improves 0.915792% geometrically. The raw timing table
hashes to
`d86ff2b933bfb5d588805cfc4428114e070be9c61ef068a31065e21e1753a042`.

## Allocation causality

Three alternating allocation profiles per binary/application added 36 warm-
cache verifier successes. Merged `alloc_space` and `alloc_objects` results
are:

| Application | Baseline bytes | Candidate bytes | Change | Baseline direct key bytes | Baseline direct objects |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 524,797,255 | 489,911,804 | -6.647415% | 19,924,160 | 311,313 |
| Packet codecs | 297,634,100 | 267,080,997 | -10.265323% | 13,108,128 | 178,595 |
| Scene tiles | 175,375,746 | 158,969,062 | -9.355161% | below sample floor | below sample floor |
| State machines | 91,560,334 | 91,036,086 | -0.572571% | below sample floor | below sample floor |
| Stateful pipeline | 3,548,699,926 | 3,335,602,391 | -6.004947% | 19,924,464 | 249,052 |
| Tree folds | 115,910,360 | 135,046,364 | +16.509313% | below sample floor | below sample floor |

The direct `Executor.loadGlobal` flat allocation is absent from every
candidate profile. It is sampled in three baseline rows and falls below the
sampling floor in the three shortest/materially different distributions; the
exact live guard proves zero production allocations independently of profile
sampling. Total sampled bytes improve 3.120119% geometrically and 5.812628%
by summed bytes. Sampled objects improve 3.247673% geometrically. Five byte
rows improve; tree folds' sampled increase accompanies a 0.191% timing win
and does not restore the removed owner.

The raw allocation table hashes to
`e672eba037249dd0293c4174ecda72db9e00f1b086482f833eaa70c5ec0bb85a`.
The merged summary hashes to
`96f3d4088b5ec9c2910b07a107223b0c5c43a1bba822a43e92ea3eb09c827146`.

## Verification and scope

- the focused feasibility/live-key tests pass three times in 6.706 seconds;
- the six-application execution and governing zero-crossing gates pass in
  25.322 seconds;
- the complete semantic-runtime package passes in 84.568 seconds (86.83
  seconds wall, 267,888 KiB peak RSS);
- `go test ./cmd/able` passes in 50.655 seconds (52.70 seconds wall, 771,400
  KiB peak RSS);
- all 288 warmup, timing, and allocation-profile processes selected semantic
  bytecode and verified; all 276 measured timing/profile processes were cache
  hits; and
- the six canonical applications retain zero ordinary crossings.

`executor.go` is 607 lines, `executor_globals.go` is 55, and the combined
model/live guard is 410. No compiler, stdlib, legacy interpreter/runtime,
language, dependency, primitive carrier, nominal special case, benchmark-
specific rule, or WASM path changed. The external scoreboard remains
unchanged because its selected bytecode rows measure the legacy default mode.

## Next recommendation

Refresh simultaneous CPU and allocation profiles on the retained `ceb4a48d…`
binary across all six selected applications, then choose the largest exact
eligible owner shared by at least three unlike programs.

Why: the comparable key removes the owner selected by the previous frontier,
so those profiles are now stale and cannot rank the next opportunity.

What it entails: collect at least five serialized warm CPU/allocation
profiles per application with selection, stable output, external verification,
and zero-crossing proof; merge only like binaries; intersect exact direct
owners; and exclude closed frame/member/index, mutable-snapshot, interpreter-
ballast, runtime/GC, launch, nominal-special-case, and one-family routes. If
no shared owner clears the broad evidence bar, retain no production change
and record the no-go.

Why it is important: semantic bytecode remains the sole unmet performance
mission. Selecting from the current crossing-free binary keeps the next
tranche focused on real native-owner cost that can improve unlike programs
without boxing or importing interpreter ownership.
