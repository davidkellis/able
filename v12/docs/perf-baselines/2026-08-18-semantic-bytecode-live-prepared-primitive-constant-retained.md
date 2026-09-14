# Live Semantic-Bytecode Prepared Primitive Constants Retained

Date: 2026-08-18

Decision: retain one runtime-private prepared immediate table per executable
code image.

Baseline binary SHA-256:
`9821ba56b74c5da516b6c1922a0d4593259dbd4d72559e78ff91371d38d019a6`.
Candidate and final binary SHA-256:
`8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`.

## Retained rule

Private executable-code construction now decodes valid immediate bool, nil,
void, char, float, and at-most-64-bit integer constants once. `OpLoadConst`
copies that native semantic cell directly from a table parallel to the
immutable constant image. A zero cell is an explicit unprepared marker.

Strings, wide integers, malformed records, and unsupported tags retain the
existing `Executor.loadConstant` path. This preserves heap-backed string and
wide-integer identity, lifetime, rooting, allocation, and error behavior.
The semantic ABI and executable-instruction layout are unchanged. Each
`executableCode` grows by one slice header; the 50,810,096-byte baseline grows
by 728 bytes (0.001433%) to 50,810,824 bytes.

The rule is primitive-only and applies uniformly to every executable image.
It introduces no application, operator-family, container, or non-primitive
nominal special case. It neither adds boxing nor crosses an ordinary
compiled/interpreted boundary.

The retained oracle and live guards cover exact values and errors, malformed
and unsupported fallback, source-byte independence, repeatability, zero-
allocation table reads, roots, heap/GC neutrality, unchanged instruction
size, and all 12 application images. Static coverage remains 402 images, 744
constants, and 1,142 load sites; 645 constants and 906 sites are eligible.

## Twenty-pair end-to-end gate

The baseline was frozen before production edits. Both binaries then remained
fixed. Each application used an isolated semantic image cache, one warmup per
binary, and 20 alternating baseline/candidate pairs. Processes were serialized
on CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, disk-backed `/var/tmp`, a
120-second timeout, source-root-only resolution, semantic selection tracing,
stable-output checks, and the canonical external Ruby verifier. The active
workstation was not required to have an idle CPU.

All 480 timed processes hit their caches, selected semantic bytecode before
evaluation, produced stable application output, and verified. The candidate
improves every application, wins 218 of 240 pair comparisons, and improves
wall time by 2.095920% geometrically. Peak RSS changes by +0.247339%
geometrically, which is neutral for this workstation. Preparation time
improves by 2.509472% geometrically rather than exposing a table-construction
penalty.

| Application | Baseline mean | Candidate mean | Improvement | Wins | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: |
| Array slice window | 0.652630602 s | 0.633068300 s | 2.997454% | 20/20 | -0.097768% |
| Audio voices | 1.417703344 s | 1.407744967 s | 0.702430% | 19/20 | +0.284782% |
| Packet codecs | 1.124680292 s | 1.116935919 s | 0.688584% | 19/20 | +0.383390% |
| Scene tiles | 0.456421332 s | 0.452383614 s | 0.884647% | 16/20 | +0.973442% |
| State machines | 0.202558101 s | 0.199523630 s | 1.498074% | 19/20 | -0.850484% |
| Stateful pipeline | 0.590334637 s | 0.587019082 s | 0.561640% | 14/20 | +0.650026% |
| Tree folds | 0.255711125 s | 0.252429205 s | 1.283448% | 16/20 | +1.109477% |
| Distance field | 1.213310801 s | 1.145314390 s | 5.604204% | 20/20 | -0.148518% |
| Fixed width 128 | 18.244789930 s | 18.179829078 s | 0.356052% | 18/20 | -1.068072% |
| Future await race | 0.082992549 s | 0.081890996 s | 1.327292% | 17/20 | +0.045822% |
| Future pipeline | 0.896114217 s | 0.850615839 s | 5.077297% | 20/20 | +1.394242% |
| Mutex ledger | 0.251688804 s | 0.241686362 s | 3.974130% | 20/20 | +0.321817% |

The raw timing table hashes to
`eea11b8755d1f260c3438a71a1e11fdce6320d02a2b74e326099b0f3666fa792`.

## CPU and allocation causality

Three simultaneous CPU/allocation profiles per binary/application added 72
verified warm-cache semantic processes. The merged baseline contains 74.10
sampled CPU seconds and the candidate 73.53 seconds. The old
`Executor.loadConstant` subtree falls from 1.54 to 1.06 cumulative seconds.
Its `integerConstant` child falls from 0.34 seconds to no candidate samples,
while string fallback remains available and visible. This is the intended
causal signature: eligible primitive reconstruction disappears while
heap-backed constants keep the existing decoder.

Merged allocation space changes from 14,938.67 to 14,992.02 MiB (+0.357127%)
and objects from 78,847,159 to 78,029,571 (-1.036928%). No direct preparation
allocation site is sampled. Those mixed near-floor changes agree with exact
zero-allocation table-read guards and the neutral repeated RSS result.

The raw profile table hashes to
`5795274ed0061d4f80c4a7172f335b19c16b3c88b2e7ff02dced534c86b1901c`.
The 12-row summary hashes to
`adc0c61fbcfe7417443a4c90ba3b1d38f1324ed75344b7680c361c56e7e631f9`.

## Equivalent implementation references

Five fresh verifier-backed runs were collected for each equivalent Python and
Ruby application: 120/120 processes succeeded. Against the slower reference
for each application, retained semantic bytecode remains 1.8444x-32.4235x
slower. The competitiveness mission therefore remains open; this tranche is a
broad improvement, not threshold closure. The reference JSON hashes to
`910ab72ff505bcba4b13eef2a7ba9560bdd4f66ea0935d0fe4042fa4c7618c59`.

## Verification and scope

- the feasibility/live constant guards pass three times in 10.546 seconds;
- governing program parity, static call association, and zero-crossing guards
  pass in 26.156 seconds;
- the complete semantic-runtime package passes in 97.857 seconds (98.44
  seconds wall, 211,824 KiB peak RSS);
- `go test ./cmd/able` passes in 71.189 seconds (73.58 seconds wall, 731,540
  KiB peak RSS);
- all 576 accepted Able warmup/timing/profile processes selected and verified;
- all 120 fresh equivalent interpreter processes verified;
- the rebuilt final CLI exactly matches the measured candidate;
- touched source files are 620, 860, 36, and 532 lines; and
- no compiler, stdlib, legacy interpreter/runtime, language, dependency,
  primitive carrier, nominal special case, benchmark-specific rule, or WASM
  path changed.

## Next recommendation

Refresh the exact retained-binary CPU/allocation frontier across all 12
applications and select only the largest eligible direct owner repeated in at
least three unlike programs.

Why: this tranche removed the selected primitive-decoding path. Its candidate
profiles contain only three samples per application and were collected for
differential causality, so neither the earlier baseline frontier nor this
smaller candidate half is authoritative for ranking the next cost.

What it entails: rebuild and hash exact retained binary `8a2781d2…`, warm 12
isolated caches, collect at least five serialized simultaneous CPU/allocation
profiles per application, verify every output and semantic selection, and
intersect direct owners per application. Exclude closed frame/member/index,
mutable-snapshot, interpreter-ballast, launch/runtime/GC, one-family,
non-primitive nominal, and previously rejected predecode routes. Retain no
code if no shared owner clears the broad evidence gate.

Why it is important: bytecode is still materially slower than Python and Ruby.
Selecting from the new crossing-free retained binary keeps the next change
aimed at a measured general native-owner cost without introducing boxing,
duplicated ownership, or avoidable compiler/interpreter crossings.
