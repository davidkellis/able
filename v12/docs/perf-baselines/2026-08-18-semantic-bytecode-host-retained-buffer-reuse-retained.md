# Semantic Bytecode Host-Retained Buffer Reuse Retained

Date: 2026-08-18

Decision: retain the general `HostRegistry.Update` owned-buffer reuse rule.

Mutable host objects still defensively copy every retained semantic cell from
caller memory, but the registry now reuses its own existing slice capacity
instead of allocating a fresh slice for every update. This preserves one
enumerated host-root owner and caller isolation while eliminating repeated
root-snapshot allocation.

No semantic ABI, compiler, canonical stdlib, legacy interpreter/runtime,
language, dependency, benchmark, named-container, non-primitive nominal, or
WASM change was made. Semantic bytecode remains opt-in and the default
external scoreboard remains unchanged.

## Profile selection

Three cache-hit CPU and alloc-space profiles were collected for each of seven
unlike live-input applications. All 21 processes selected semantic bytecode
before evaluation, produced the canonical output hash, and passed the external
Ruby verifier. Runs were serialized on CPU 2 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 180-second timeout, canonical source-root policy, isolated
image caches, and disk-backed `/var/tmp`. Busy workstation CPU was not an
admission gate.

`HostRegistry.Update` was the largest allocation owner in five applications
and appeared in six, including all three applications already faster than
legacy bytecode:

| Application | Merged `HostRegistry.Update` alloc-space | Share |
| --- | ---: | ---: |
| Channel rollup | 12.78 GiB | 91.88% |
| Document pipeline | 50.60 MiB | 7.81% |
| Stencil reduction | 245.01 MiB | 56.87% |
| Signal dispatch | 239.86 MiB | 53.06% |
| Transform chain | 266.51 MiB | 30.48% |
| Policy callbacks | 245.52 MiB | 51.07% |
| Sensor calibration | below sample floor | 0% |

The complete ancestry was semantic execution through future/channel host-root
refresh. It was not loader/typechecker work or a named Able container rule.
Each update copied the retained cells into a newly allocated registry slice,
even when the registry already owned sufficient capacity.

## Feasibility and retained rule

A production-neutral model compared fresh-copy and owned-capacity reuse. The
reuse model preserved source isolation and reduced a fixed-width steady update
from one allocation to zero across 1,000 repetitions. Only after that model
passed was the production rule changed from a fresh slice to
`append(object.Retained[:0], retained...)`.

The live guard proves:

- steady same-width updates allocate zero times;
- mutating caller input after an update cannot change the registry copy;
- clearing retained roots exposes an empty logical root set; and
- the existing mutable-tag, cancellation, stale-ID, root ownership, scheduler,
  and leak contracts remain intact.

This is a general owned-storage rule for all mutable host-registry layouts.
It contains no application, Future, Channel, method, record, String, or
container name.

## Repeated application A/B

The unchanged baseline binary and candidate binary were warmed in isolated
caches, then measured in five alternating pairs per application. All 70 timed
processes traced cache-hit semantic selection, verified, and produced the
expected output hash.

| Application | Baseline | Candidate | Change | Pair wins |
| --- | ---: | ---: | ---: | ---: |
| Channel rollup | 15.138 s | 13.710 s | -9.43% | 5/5 |
| Document pipeline | 16.698 s | 16.442 s | -1.53% | 4/5 |
| Stencil reduction | 0.838 s | 0.768 s | -8.35% | 4/5 |
| Signal dispatch | 0.734 s | 0.626 s | -14.71% | 5/5 |
| Transform chain | 1.374 s | 1.294 s | -5.82% | 4/5 |
| Policy callbacks | 0.882 s | 0.796 s | -9.75% | 5/5 |
| Sensor calibration | 19.280 s | 18.978 s | -1.57% | 3/5 |

The seven-row candidate/baseline geometric mean is `0.925852`, a 7.41%
improvement. Every row mean improved. Sensor is the expected neutrality
witness because its baseline profile did not reach the selected allocation
owner.

The baseline binary is 50,863,776 bytes at SHA-256 `41a1bbea…`; the retained
binary is 50,863,792 bytes at SHA-256 `d76cee9d…`.

## Post-change attribution

One separately verified candidate profile per application confirmed the
intended owner shift. The table compares the same first baseline process with
the candidate confirmation; zero means below the sampling floor.

| Application | Baseline owner | Candidate owner |
| --- | ---: | ---: |
| Channel rollup | 4.29 GiB | 0.57 MiB |
| Document pipeline | 14.18 MiB | 0.51 MiB |
| Stencil reduction | 85.22 MiB | 0 |
| Signal dispatch | 70.99 MiB | 0 |
| Transform chain | 89.87 MiB | 0 |
| Policy callbacks | 75.11 MiB | 0 |
| Sensor calibration | 0 | 0 |

The machine-readable record contains all 70 timed samples, exact allocation
bytes, source/output hashes, binary identities, protocol, aggregate result,
and verification footprint:

`2026-08-18-semantic-bytecode-host-retained-buffer-reuse-retained.json`

## Verification

- The feasibility/live host, root, mutex, Future, and scheduler guards passed
  three times in 0.546 test seconds and 1.24 wall seconds at 198,500 KiB peak
  RSS.
- A first combined three-repeat command also included the deliberately long
  whole governing-program test and hit the command's 60-second aggregate
  timeout during Fixed Width 128. The short guards were separated, and the
  complete package subsequently passed; this was test-command scope, not a
  candidate failure.
- Full `internal/semanticruntime` passed in 226.191 test seconds and 226.80
  wall seconds at 723,228 KiB peak RSS.
- `internal/semanticabi` passed in 0.002 seconds and `programlower` in 61.006
  test seconds; their serial command used 62.95 wall seconds and 118,520 KiB
  peak RSS.
- Full `cmd/able` passed in 85.865 test seconds and 92.14 wall seconds at
  755,616 KiB peak RSS.
- All source files remain below 1,000 lines. The semantic runtime continues to
  import neither `pkg/interpreter` nor `pkg/runtime`.

The bytecode performance mission remains open. Reusing the prior same-day
Python/Ruby reference cohort, candidate semantic execution is still roughly
8.69x-898.47x the equivalent reference time.

## Next recommendation

Build a production-neutral exact late-member dispatch-index feasibility model
across the seven live-input applications before changing execution.

Why: after closing host-root allocation, `Executor.resolveMember` is the exact
dominant CPU subtree in all four slow String/record applications: 60.83%-87.17%
cumulative CPU. It is also reached in all three current winners at 2.91%-5.02%.
This new live-input profile is a checked invalidation of the older member-route
closure, whose six-application cohort attributed only 8.08 cumulative seconds
and did not include these full filesystem programs.

What it entails: inventory every executed receiver-owner/member pair; compare
the current full function/alias scan with the existing frozen nominal member
index; prove exact equality for primitive String/Array, StructInstance,
TypeRef, aliases, missing and ambiguous members, and package-qualified owners;
and fail closed for dynamic/interface cases. Measure lookup allocations and
CPU in a test-owned model before any production cache or dispatch change. Do
not add member-name, record, String-heavy, application, or nominal-type special
cases.

Why it is important: the retained allocation rule removes GC pressure, but the
four largest gaps now spend most execution time reconstructing the same
nominal lookup from strings. A sound frozen-identity lookup is the next chance
to reduce native semantic work without boxing, interpreter crossings, or a
second owner.
