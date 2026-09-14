# Semantic Bytecode Lazy Result Fallback Feasibility Authorized

Date: 2026-08-18

Decision: authorize a live A/B that makes operand-derived integer result
promotion lazy only when a runtime-private executable instruction already has
a known prepared primitive result aux. Retain the production-neutral model,
its exact 12-application inventory, and no executor change in this tranche.
The temporary observer is gone, and the rebuilt executable exactly matches the
retained `8a2781d2…` binary.

## Immediate question

The retained profile frontier found that both small and wide non-comparison
integer operations evaluate `promoteIntegerAux(left.aux(), right.aux())`
before `resolvePrimitiveResultAux` can choose a known aux already stored on the
instruction. Unknown and unprepared results still require promotion. This
tranche had to separate those populations exactly and prove the narrow lazy
rule before changing production execution.

## Stable 12-application inventory

A temporary observer recorded application, prepared-known state, result aux,
left/right aux, carrier class, and fallback aux without changing the selected
result. Three complete runs of every application produced 36 verified warm-
cache semantic selections, 12 stable output hashes, and one stable inventory
hash per application. The observer was then removed.

One complete 12-application run performs 29,586,153 eligible
non-comparison integer binary operations. Known prepared results account for
5,987,955 operations (20.239046%) and may avoid promotion. The remaining
23,598,198 operations retain the exact operand-derived fallback. Seven unlike
applications have at least 100,000 known-result operations.

| Application | Eligible operations | Known prepared | Required fallback |
| --- | ---: | ---: | ---: |
| Array slice window | 1,849,294 | 924,003 | 925,291 |
| Distance field | 2,000,002 | 1 | 2,000,001 |
| Fixed width 128 | 15,546,741 | 3,220,963 | 12,325,778 |
| Future await race | 111,360 | 288 | 111,072 |
| Future pipeline | 3,186,695 | 8,195 | 3,178,500 |
| Mutex ledger | 1,269,763 | 237,571 | 1,032,192 |
| Audio voices | 2,128,318 | 563,227 | 1,565,091 |
| Packet codecs | 1,020,002 | 340,031 | 679,971 |
| Scene tiles | 798,954 | 374,802 | 424,152 |
| State machines | 484,365 | 24,613 | 459,752 |
| Stateful pipeline | 540,676 | 81,920 | 458,756 |
| Tree folds | 649,983 | 212,341 | 437,642 |

Carrier coverage is 21,039,412 small, 3,662,889 mixed-width, and
4,883,852 wide operations. Fixed width supplies material known-result 128-bit
reach; therefore the gate does not infer wide behavior from small carriers.
The 44-row canonical test inventory hashes to
`9536e18a25066014749781d4f3bfc6a69d3a554aeba6a5e4556b4790fe54d0ad`.
The three-run raw inventory and summary tables hash to `39073abd…` and
`cd6274c8…` respectively.

This exact accounting corrects what profiles alone could not establish. For
example, distance field samples promotion but has only one prepared-known
operation; nearly all promotion there is required and must remain.

## Retained test-owned model

The retained 386-line feasibility test implements this rule:

1. If execution is predecoded and its prepared result aux is known, return
   that aux without evaluating operand promotion.
2. Otherwise evaluate `promoteIntegerAux` and pass it through the existing
   resolver unchanged.

The exhaustive matrix covers 10,240 combinations across signed and unsigned
8/16/32/64/128-bit kinds, aliases, qualified/generic primitive spellings,
dynamic and nominal names, every current aux, indirect bits, and maximum
`uint32`. Every lazy result and resulting integer kind equals the eager path.
Exactly 3,840 prepared-known cases skip promotion and all 6,400 other cases
retain it. Known and fallback paths both allocate zero.

Additional guards pin all 44 observed rows and exact totals, comparison and
static-dispatch exclusions, division/modulo result-kind parity, small/mixed/
wide coverage, and the inventory digest. The existing primitive-result guard
continues to prove that result metadata does not grow `executableInstruction`.
The candidate changes no arithmetic, error construction, operand carrier,
wide-integer arena behavior, semantic ABI, or interpreter boundary.

## Repeated direct measurement

Five fixed-affinity cohorts measured every materially reached application.
Each cohort alternated eager and lazy evaluation and used the median of nine
internal samples over the captured distribution. All 35 application/cohort
comparisons improved.

| Application | Eager mean | Lazy mean | Direct speedup |
| --- | ---: | ---: | ---: |
| Array slice window | 5.951400 ns/op | 4.438400 ns/op | 1.340889x |
| Fixed width 128 | 5.961800 ns/op | 5.434200 ns/op | 1.097089x |
| Mutex ledger | 5.966200 ns/op | 5.574200 ns/op | 1.070324x |
| Audio voices | 5.975600 ns/op | 5.334600 ns/op | 1.120159x |
| Packet codecs | 6.020400 ns/op | 5.068600 ns/op | 1.187784x |
| Scene tiles | 5.982400 ns/op | 4.584200 ns/op | 1.305004x |
| Tree folds | 6.021800 ns/op | 5.110400 ns/op | 1.178342x |

The unweighted 35-sample mean falls from 5.982800 to 5.077800 ns/op,
a 1.178227x direct speedup. The raw measurement table hashes to `4a4293f9…`;
the seven-row summary hashes to `5c2d4f85…`. This is a local feasibility
result, not an end-to-end application claim.

## Verification and scope

- focused lazy-result guards pass five times in 2.679 seconds;
- combined primitive-result and lazy-result guards pass in 3.209 seconds;
- the full semantic-runtime package passes in 98.031 seconds and `cmd/able`
  passes in 74.052 seconds; the new measurement test takes about 0.53 seconds;
- all work used CPU 15, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`, without waiting for an idle workstation;
- no observer identifiers or production diffs remain in semantic runtime;
- retained and post-removal binaries are both 50,810,824 bytes and hash to
  `8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`;
  and
- no compiler, stdlib, legacy interpreter, language, dependency, primitive
  carrier, nominal special case, benchmark rule, or WASM path changed.

The external scoreboard is unchanged because production execution is
unchanged.

## Next recommendation

Implement only lazy fallback evaluation at the two existing small/wide
integer result-kind sites and run a live 12-application A/B before deciding
whether to retain it.

Why: exact observation proves material avoidable work in seven unlike
applications, including mixed and wide carriers, while the exhaustive model
preserves every unknown fallback. The live effect remains uncertain because
promotion is a small sampled CPU owner and branch/code-layout effects can
outweigh the local saving.

What it entails: introduce one general resolver that accepts left/right aux,
returns the prepared aux immediately only when `predecoded && known`, and
otherwise performs the current promotion and resolution. Use it in both small
and wide non-comparison integer paths. Promote the model cases into live
guards, rebuild distinct baseline/candidate executables, and require at least
20 interleaved warm-cache verified pairs per application plus repeated causal
CPU/allocation profiles. Preserve comparison ordering, static dispatch,
errors, dynamic fallback, instruction size, zero ordinary crossings, and
equivalent Python/Ruby references. Remove the live change unless broad
end-to-end evidence is positive.

Why it is important: this is a narrow step toward native typed bytecode
execution. It stops recomputing an answer already carried across the
interpreter-free semantic instruction boundary without boxing primitives,
special-casing nominal types, or reviving rejected whole-operation predecode.
