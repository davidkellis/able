# Live Static Nominal Program Index Retained

Date: 2026-08-18

Decision: retain the executor-private immutable program-image index for static
nominal owner normalization and member lookup.

Baseline binary SHA-256:
`984c68b8195fd4d431bb9394e6a8e99e563bfcc6f5ff8ca95630cd2497f1354b`.
Candidate and final binary SHA-256:
`876bc00c882ff47e0a7ee74aaf275fd64bc22df06781362ed21ac98a3d4a2c83`.

## Retained implementation

Every real `NewExecutor` now builds two immutable tables after acquiring its
frozen program image and before compiling reachable code:

- alias head to exact normalized base owner; and
- normalized `(owner, member)` to one function or an ambiguous marker.

`normalizeProgramOwner` and `staticNominalMember` use those tables throughout
preflight. Manually constructed test executors with no prepared index retain
the old exact scans, which keeps isolated semantic test scaffolds valid; real
execution never takes that path. There is no interpreter/runtime fallback,
conversion veneer, named-container rule, or post-start mutation.

The table builder is general over frozen definition and member records. It
preserves alias chains, conflicting alias targets, alias cycles, duplicate
identical members, conflicting member targets, missing-member
`(NoIndex,false)`, ambiguous-member `(0,false)`, and invalid/dynamic
`(0,false)` results.

The new production file is 66 lines. `executor.go` remains 604 lines and
`executor_dispatch.go` 628 lines.

## Correctness and construction gate

The live guards compare scan and index results across the adversarial relation
and all 235-244 real parity queries per application. They also verify the
three distinct false results and zero steady-state lookup allocation. Existing
eight-application static-association hashes remain exact; audio, packet, scene,
state machines, stateful pipeline, and tree folds execute with zero ordinary
crossings, while graph and telemetry retain their exact pre-start rejection
boundaries.

Three construction-cost passes produce these per-image means:

| Application | Construction mean | Bytes | Allocations |
| --- | ---: | ---: | ---: |
| Audio voices | 55.789 μs | 44,656 | 19 |
| Packet codecs | 53.165 μs | 44,656 | 19 |
| Scene tiles | 53.096 μs | 44,656 | 19 |
| State machines | 57.526 μs | 44,656 | 19 |
| Stateful pipeline | 53.041 μs | 44,656 | 19 |
| Tree folds | 53.981 μs | 44,656 | 19 |

The one-time construction is far below the 100-140 scans removed from every
application and is measured separately from end-to-end timing. Its output
hashes to
`785c55006acc5dd480e64987df5e8ded022f1efb46a94fc607a73488afcacbe4`.

Focused live/index/static-association tests pass in 16.821 seconds. The
complete semantic-runtime package passes in 82.601 seconds (83.12 seconds
wall, 195,384 KiB peak RSS), and `go test ./cmd/able` passes in 49.669 seconds
(52.38 seconds wall, 768,064 KiB peak RSS). Output hashes are
`ab51c52a93b650c795bbd9ecf12173cafa11c9308490c11f1c6c007dfe34cfdc`,
`3dd01bfc5845747b2d767df085ec430247965e8421decb4f37050751b15c7924`,
and
`0c4fdd5df7995d8a2c226afc3af0fe404d79ab9c8bcfcf2d71efa3ffcbbe2425`.

## Ten-pair six-application timing gate

Runs were serialized on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second timeout, isolated warm semantic-image caches,
source-root-only resolution, selection tracing, and canonical Ruby verifiers.
Variant order alternated within every pair. The active workstation was not
required to have an idle CPU.

All 120 measured processes were warm-cache hits, selected semantic bytecode
before evaluation, passed verification, and produced the six stable output
hashes.

| Application | Baseline mean | Candidate mean | Change | Wins | Baseline RSS | Candidate RSS | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.548632141 s | 1.493662336 s | -3.5496% | 10/10 | 150,145.6 KiB | 151,574.4 KiB | +0.9516% |
| Packet codecs | 1.214406656 s | 1.170317133 s | -3.6305% | 10/10 | 117,251.2 KiB | 119,383.6 KiB | +1.8187% |
| Scene tiles | 0.511146368 s | 0.490209587 s | -4.0960% | 10/10 | 116,390.0 KiB | 118,160.0 KiB | +1.5207% |
| State machines | 0.222184653 s | 0.219067930 s | -1.4028% | 8/10 | 104,693.6 KiB | 104,045.6 KiB | -0.6189% |
| Stateful pipeline | 0.640506957 s | 0.617474611 s | -3.5960% | 9/10 | 186,559.2 KiB | 195,163.2 KiB | +4.6119% |
| Tree folds | 0.298228429 s | 0.284088525 s | -4.7413% | 10/10 | 112,922.8 KiB | 114,652.8 KiB | +1.5320% |

The geometric mean candidate/baseline ratio is 0.964918856, a 3.508114%
improvement. The candidate wins 57 of 60 pairs and improves every application
mean. Mean peak RSS increases 1.624218% geometrically. The exact retained maps
are only 44,656 bytes per executor; the larger process-level RSS movement is
noisy, while all timing rows remain materially positive.

The raw timing table hashes to
`324f0b1bf53f126228172bf96c960d53752193c537117bfafbdb92eec23a48fc`.

## CPU and allocation confirmation

Three alternating CPU/allocation profiles per binary/application added 36
warm-cache verifier successes. The exact baseline region and combined CPU
samples were:

| Application | Baseline owner | Candidate owner | Baseline CPU | Candidate CPU |
| --- | ---: | ---: | ---: | ---: |
| Audio voices | 0.03 s / 0.67% | absent | 4.45 s | 4.28 s |
| Packet codecs | 0.06 s / 1.73% | absent | 3.46 s | 3.32 s |
| Scene tiles | 0.06 s / 4.48% | absent | 1.34 s | 1.32 s |
| State machines | 0.02 s / 3.92% | absent | 0.51 s | 0.50 s |
| Stateful pipeline | 0.03 s / 1.72% | absent | 1.74 s | 1.69 s |
| Tree folds | 0.05 s / 6.85% | absent | 0.73 s | 0.72 s |

The intended scan disappears in every candidate CPU profile, and total CPU
samples fall in all six rows.

Sampled total allocation changes by -3.49%, +4.24%, +13.89%, +19.83%,
-0.93%, and +0.09%, a noisy +5.2757% geometric mean. The new builder itself
appears at only 535,243 and 529,746 combined sampled bytes in two three-run
rows and below the sample floor in four; the exact measurement is 44,656
bytes once per executor. Lookup remains zero-allocation. Therefore sampled
parser, legacy-package initialization, and execution movement does not
invalidate the exact allocation contract or the broad timing win.

The 36-run profile manifest hashes to
`30557b85bee875052a8997e6db5071c2bde5fea66a7be8e1052d4d78343359d6`.
The retained path-independent run/hash table hashes to
`5be4904d657a2d8c3f1b15a774e63a632184882d7b6c2032dfc1433297ccfacd`.
The retained profile summary hashes to
`f603517f90839ccac71627b29634e77002702d37e2aec6149275c1e77d625af6`.

Across warmups, hit checks, timing, and profiles, all 170 application
processes selected semantic bytecode, passed their external verifiers, and
kept stable output hashes. Of these, 158 used warm caches. No ordinary
interpreter crossing, fallback, mismatch, timeout, or cleanup failure occurred.

No ABI/image format, compiler, stdlib, legacy interpreter/runtime, language,
dependency, primitive carrier, nominal special case, benchmark-specific rule,
or WASM change landed.

## Next recommendation

Refresh retained-binary CPU and allocation profiles across all six selected
applications and select the next largest exact general owner shared by at
least three unlike programs.

Why: the old profile frontier still contains the now-removed normalization and
member scans, so it can no longer rank the next opportunity accurately.

What it entails: collect at least five serialized warm profiles per
application with verifier and zero-crossing proof; intersect exact direct
owners after excluding closed routes; quantify reach and allocation; and
advance only a general compiler/runtime rule. If no owner clears the broad
gate, retain no code and record the no-go.

Why it is important: optimization selection must follow the current retained
binary. A fresh frontier prevents double-counting this closed scan and keeps
the work focused on lowering and crossing-free bytecode execution rather than
benchmark-specific or already-rejected mechanisms.
