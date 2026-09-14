# Live Semantic-Bytecode Primitive Result Aux Retained

Date: 2026-08-18

Decision: retain one runtime-private primitive integer result-aux fact on
prepared executable instructions.

Baseline binary SHA-256:
`ceb4a48d00f5b94ea81abbe82beac32efc78b53563fc225194dcc3c94b2795a2`.
Candidate and final binary SHA-256:
`9821ba56b74c5da516b6c1922a0d4593259dbd4d72559e78ff91371d38d019a6`.

## Retained rule

Unary and eligible direct binary instructions normalize their stable result
type once during private executable-code construction. They store one
primitive aux and one known bit. Integer execution uses the stored aux when
known and otherwise preserves the existing operand-derived fallback with the
indirect bit removed.

The known bit is placed next to the existing one-byte effect kind, with the aux
placed in existing tail padding. A live size guard proves the metadata does not
increase `executableInstruction`. The baseline and candidate executable sizes
are 50,793,544 and 50,810,096 bytes; the 16,552-byte code increase is 0.0326%
and is not instruction-image data growth.

Comparisons, explicit casts, static nominal operator dispatch, operand
carriers, small and wide arithmetic, result masking, errors, semantic cells,
the program image, and every interpreter boundary remain unchanged. The rule
has no application, operator-family, container, or non-primitive nominal
special case. The rejected whole-operation predecode design remains closed.

The retained guards promote the feasibility matrix to production facts:
signed/unsigned widths, `isize`/`usize`/`ArrayHandle`, qualified and generic
spellings, empty/dynamic/nominal names, indirect fallback bits, comparisons,
static dispatch, casts, wide integers, exact six-application instruction
inventories, zero allocation, and unchanged instruction size.

## Twenty-pair end-to-end gate

The baseline was built before editing and both binaries remained fixed. Each
application used isolated semantic image caches. One warmup per binary and
application preceded 20 alternating pairs. Processes were serialized on CPU
15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a 120-second timeout, source-root-
only resolution, semantic selection tracing, stable-output checks, and the
canonical external Ruby verifier. The active workstation was not required to
have an idle CPU.

All 240 timed processes hit their caches, selected semantic bytecode before
evaluation, produced the canonical application hash, and verified.

| Application | Baseline mean | Candidate mean | Improvement | Wins | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.449784132 s | 1.410482009 s | 2.710895% | 20/20 | +1.119968% |
| Packet codecs | 1.146840897 s | 1.128197599 s | 1.625622% | 20/20 | -0.174960% |
| Scene tiles | 0.468303824 s | 0.453619057 s | 3.135735% | 20/20 | -0.201687% |
| State machines | 0.209223995 s | 0.201792055 s | 3.552145% | 19/20 | +0.820583% |
| Stateful pipeline | 0.593936605 s | 0.585450218 s | 1.428837% | 14/20 | -1.076408% |
| Tree folds | 0.266567523 s | 0.257108520 s | 3.548446% | 17/20 | +0.380235% |

The candidate wins 110 of 120 pairs. Its geometric wall-time improvement is
2.670704%; geometric peak RSS changes by +0.141975%, which is neutral on this
workstation. The raw timing table hashes to
`e5a08fcbd26e3f09e4acebca7832f773945c8d2963f6dd5bf7acf445f2f6d01c`.

An earlier nested-struct representation produced a positive diagnostic gate
but expanded each instruction. Those measurements were discarded, the layout
was corrected, and all reported timing/profile evidence was recollected on the
final packed binary.

## CPU and allocation causality

Three alternating simultaneous CPU/allocation profiles per binary/application
added 36 verified warm-cache processes. The merged baseline has 11.41 sampled
CPU seconds and the candidate 11.22 seconds. The exact selected baseline
`auxForType -> integerAuxForName` execution subtree owns 0.07 seconds (0.61%)
and is absent from the candidate. The enclosing integer-binary cumulative
sample falls from 0.32 to 0.26 seconds. `baseTypeName` remains because unrelated
member/type routes still require it.

Allocation profiles show no new direct result-aux owner. Across application
rows, sampled bytes change +0.449420% geometrically and +1.448621% by summed
bytes; sampled objects change -0.758478% geometrically and +0.269117% by
summed objects. These near-floor mixed samples accompany exact zero-allocation
operation guards, unchanged instruction size, and neutral peak RSS.

The raw profile table hashes to
`0c166b9c1c2d6391d25cc1fa253f6de83e2c5112f08af568888db50bbcc4f131`.
The retained six-row summary hashes to
`79a646ad62088d7be38edeb6beb95701d034e154bc48d2f04b3e8a4a1b8523e0`.

## Equivalent implementation references

Five fresh verifier-backed runs were collected for each equivalent Go,
Python, and Ruby implementation: 30 Go and 60 interpreter processes, all
successful. The reference JSON hashes are
`69c53f64a74241deb394445be77f67a1ebd16522537c7a7038e70691098691b5`
and
`0dbc718b024a2027a23a957b1ef2b79b0c707b9c5a8c74ccfc14a2447eed5709`.

The retained semantic-bytecode means remain 3.23x-13.66x slower than the
corresponding Python/Ruby means. The bytecode competitiveness mission is
therefore still open; this tranche is a broad improvement, not threshold
closure. The external scoreboard remains unchanged because its published
bytecode rows measure the legacy default engine rather than opt-in semantic
bytecode.

## Verification and scope

- the feasibility and live metadata guards pass three times;
- the six-application and governing parity/crossing gates pass three times
  before measurement, with zero ordinary crossings;
- the complete semantic-runtime package passes in 94.404 seconds (94.99
  seconds wall, 275,048 KiB peak RSS);
- `go test ./cmd/able` passes in 77.463 seconds (79.97 seconds wall, 803,368
  KiB peak RSS);
- all 288 accepted Able warmup/timing/profile processes selected and verified;
- all 90 fresh equivalent implementation processes verified;
- `executor.go`, `executor_values.go`, and the feasibility/live test remain at
  618, 868, and 462 lines; and
- no semantic ABI, compiler, stdlib, legacy interpreter/runtime, language,
  dependency, primitive carrier, nominal special case, benchmark-specific
  rule, or WASM path changed.

## Next recommendation

Refresh the retained-binary CPU/allocation frontier across all six applications
and select only the largest exact general owner shared by at least three unlike
programs.

Why: this tranche removed the previously selected normalization subtree, so
the old frontier and the baseline half of this causal profile set no longer
rank current costs. The candidate half contains only three samples per
application and was collected for differential proof, not frontier selection.

What it entails: rebuild and hash the exact retained `9821ba56…` binary, warm
six isolated caches, collect at least five serialized simultaneous CPU and
allocation profiles per application, verify every output and semantic
selection, merge only that binary's samples, and intersect direct owners across
unlike programs. Exclude closed frame/member/index, mutable-snapshot,
interpreter-ballast, launch, runtime/GC, one-family, nominal-special-case, and
previously rejected predecode routes. Retain no code if no shared owner clears
the evidence bar.

Why it is important: semantic bytecode is still several times slower than
Python and Ruby. Selecting from the new crossing-free binary keeps subsequent
work aimed at measured native-owner costs while avoiding boxing, duplicated
runtime ownership, and compiler/interpreter crossings.
