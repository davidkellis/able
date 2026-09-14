# Semantic Bytecode Live Interface Argument Borrow No-Go

Date: 2026-08-18

Decision: reject and remove the live interface argument-scratch borrow. Retain
only the verifier-backed evidence, this decision record, and the preceding
test-owned feasibility model. The restored executable is byte-for-byte equal
to the pre-trial baseline. No production runtime, test, ABI, compiler, stdlib,
legacy interpreter, selection, language, dependency, nominal special case,
benchmark rule, or WASM change remains from this live tranche.

## Candidate

The trial removed the defensive argument-slice copy inside
`Executor.invokeInterfaceMember` and the redundant pre-helper copy used when a
concrete receiver is first upcast. Non-builtin calls temporarily substituted
receiver slot zero in the existing caller-frame scratch and restored it after
the synchronous call. Builtin interface methods read the existing non-receiver
arguments without substitution.

The change preserved native `executionValue` carriers and did not alter frame
layout, semantic cells, heap ownership, the public ABI, or the interpreter
boundary.

Baseline binary SHA-256:
`984c68b8195fd4d431bb9394e6a8e99e563bfcc6f5ff8ca95630cd2497f1354b`.
Candidate binary SHA-256:
`31423d84518c6dd32ea1b678d0c2ccdf13d65f472de376447209df76f5d1edb5`.
After removing the candidate, the rebuilt binary again hashes to
`984c68b8195fd4d431bb9394e6a8e99e563bfcc6f5ff8ca95630cd2497f1354b`.

## Correctness gate

The temporary live candidate passed:

- the existing ten-fixture interface matrix for direct dispatch, defaults,
  overrides, generic dictionaries, stored interface values, and recursive
  `Self` behavior;
- the native primitive `Clone` dictionary guard;
- a temporary error-path guard that raised through one interface method,
  rescued in the caller, and then completed another interface dispatch;
- the test-owned success, error, nested-LIFO, missing-receiver, and allocation
  model three times in the same 3.791-second focused cohort;
- the complete semantic-runtime package in 73.447 seconds; and
- `go test ./cmd/able` in 51.866 seconds.

The temporary error guard was removed with the candidate. After removal, the
focused retained interface/model cohort passed in 1.175 seconds.

## Repeated application timing

All timing ran serially on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, separate warm image caches per binary/application, and a
120-second process timeout. The workstation was not required to be idle.

An initial 120-process alternating cohort used `/usr/bin/time` hundredth-
second wall output. Every process selected from a warm cache and verified, but
the wall values were excluded because that resolution is too coarse for the
short applications. Its run-table SHA-256 is
`2f217c8da43568508f586ddfc5c14f2a24d3e8fe4d53c590e0789fa20174abc0`.

The authoritative cohort repeated ten alternating-order pairs per application
with nanosecond wall capture. All 120 processes selected from warm caches and
passed their external Ruby verifiers. The raw table is
`2026-08-18-semantic-bytecode-live-interface-argument-borrow-no-go-raw-timing.tsv`
and hashes to
`92c836cc3be57bc7131631bc3c1d13a7807f09c29fc95a2cefe2a08b4c589bb1`.

| Application | Baseline mean | Candidate mean | Candidate delta | Candidate wins | Peak RSS delta |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.544759632 s | 1.545997754 s | +0.0801% | 4/10 | +1.7915% |
| Packet codecs | 1.199590397 s | 1.202067567 s | +0.2065% | 3/10 | -0.4369% |
| Scene tiles | 0.509005267 s | 0.509943141 s | +0.1843% | 5/10 | -0.1502% |
| State machines | 0.221314513 s | 0.220343133 s | -0.4389% | 6/10 | -0.6517% |
| Stateful pipeline | 0.636824753 s | 0.639667371 s | +0.4464% | 3/10 | -0.5938% |
| Tree folds | 0.299524964 s | 0.299841185 s | +0.1056% | 4/10 | +0.8692% |

The geometric mean candidate/baseline ratio is 1.00096966: a 0.096966%
regression. Candidate peak RSS regresses 0.134023% geometrically, and the
candidate wins only 25 of 60 pairs. The changes are small enough to describe
as neutral noise, but they do not establish a speed benefit and therefore do
not clear the retention gate.

## Repeated allocation profiles

Three alternating sampled-allocation profiles per binary/application added 36
more selected, externally verified processes. The raw run table is
`2026-08-18-semantic-bytecode-live-interface-argument-borrow-no-go-raw-allocation.tsv`
and hashes to
`f8cdcd80378169e860b7865b56e907bb15862564da1f05c6742c1877a0b10654`.
The manifest of the 12 merged profiles hashes to
`2849e4760729de354ccd8e38533073ac9bac29940e0d52411d3552efef2e88b3`.

| Application | Baseline total | Candidate total | Delta | Direct copy baseline | Direct copy candidate |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 591.25 MiB | 610.42 MiB | +3.2423% | 13.50 MiB | 0 |
| Packet codecs | 302.06 MiB | 283.97 MiB | -5.9889% | 3.00 MiB | 0 |
| Scene tiles | 259.71 MiB | 273.47 MiB | +5.2982% | 3.00 MiB | 0 |
| State machines | 88.04 MiB | 85.40 MiB | -2.9986% | below sample floor | below sample floor |
| Stateful pipeline | 3,286.11 MiB | 3,238.04 MiB | -1.4628% | 6.00 MiB | 0 |
| Tree folds | 167.40 MiB | 161.90 MiB | -3.2855% | below sample floor | below sample floor |

The exact intended flat allocation disappears in every material row. Total
sampled allocation improves 0.942385% geometrically, but audio and scene
regress as unrelated sampled `cloneFields` and package-initialization ballast
move between cohorts. The allocation evidence proves mechanism, not broad
application benefit.

## Decision

The candidate is rejected. It successfully removes one local allocation (and
two on the pre-call upcast route), but precise wall time is not non-regressive:
five applications are slower, the geometric mean is slower, and pair wins are
25/60. A sampled allocation improvement cannot override the failed live timing
gate.

Across warmups, the excluded coarse cohort, authoritative timing, and
allocation profiles, 288 application processes selected semantic bytecode and
verified. No fallback, ordinary interpreter crossing, output mismatch,
timeout, or cleanup failure occurred.

## Next recommendation

Build a production-neutral feasibility model for an immutable program-image
index serving static nominal owner/member normalization during lazy semantic
code compilation.

Why: the unchanged post-immutable-borrow CPU profiles show
`normalizeProgramOwner`/`staticNominalMember` in all six applications, with the
shared exact region reaching roughly 0.67%-6.56% cumulative CPU. Unlike the
rejected argument copy, this is direct CPU spent repeatedly scanning immutable
definitions, aliases, and members.

What it entails: inventory the actual normalized owner/member queries and
alias chains in all six program images; model a prepared immutable index that
preserves alias ambiguity and duplicate-member failure semantics; compare the
scan and indexed paths locally; and authorize a live change only if at least
three unlike applications have material reach and the model reduces direct
CPU without adding steady-state allocation.

Why it is important: this moves selection from a mechanically removable but
application-neutral allocation to a directly sampled shared CPU owner. The
feasibility-only gate also prevents reopening the broad legacy member-cache or
execution-context routes.
