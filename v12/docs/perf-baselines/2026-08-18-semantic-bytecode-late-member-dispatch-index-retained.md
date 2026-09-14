# Semantic Bytecode Late-Member Dispatch Index Retained

Date: 2026-08-18

Decision: retain the general immutable executable late-member index.

Every semantic `Executor` now freezes the exact executable owner/member
relation once, before execution. Late primitive, static-Array, struct, and
type-reference receivers use one allocation-free comparable-key lookup instead
of rebuilding an alias set and scanning every program function for every call.

The index is deliberately separate from the existing definition-member index.
The seven live programs all prove that `Array.get` has one executable function
while definition-member metadata reports no unique static member. Reusing that
older index would therefore have changed valid execution.

The retained rule has no application, member-name, String-heavy, record,
container, or user-nominal branch. It preserves the scan's direct alias
direction, package/generic owner normalization, dotted suffix behavior,
distinct missing and ambiguous results, and the existing non-nominal receiver
failure. No compiler, semantic ABI format, canonical stdlib, legacy
interpreter/runtime, language, dependency, benchmark, or WASM change was made.

## Live inventory and feasibility

An opt-in observer was added only to a diagnostic binary, run once against all
seven canonical filesystem applications, and removed before the baseline was
rebuilt. All seven selected semantic bytecode before evaluation, produced the
canonical output hash, and passed the external Ruby verifier. The inventory
contains 26 unique owner/member rows and 2,835,254 executed calls; its SHA-256
is `b65abf19…`.

| Application | Executed late-member calls | Dominant observed pair |
| --- | ---: | --- |
| Channel rollup | 777,703 | `Array.get` (777,702) |
| Document pipeline | 958,563 | `Array.get` (956,481) |
| Stencil reduction | 2,374 | `WindowScore.checksum` (2,048) |
| Signal dispatch | 2,378 | `SignalScore.checksum` (2,048) |
| Transform chain | 2,374 | `TransformScore.checksum` (2,048) |
| Policy callbacks | 30,740 | `Array.get` (24,045) |
| Sensor calibration | 1,061,122 | `Array.get` (847,361) |

A production-neutral model then compared the exact old scan with the proposed
frozen relation. Each image covered every indexed result plus missing owners,
missing members, live pairs, aliases, ambiguities, and package-qualified
owners. The production index was implemented only after the model cleared.

| Application | Parity queries | Index keys | Scan ns/query | Index ns/query | Index/scan |
| --- | ---: | ---: | ---: | ---: | ---: |
| Channel rollup | 473 | 257 | 14,097.45 | 16.35 | 0.001160 |
| Document pipeline | 476 | 258 | 14,277.14 | 16.23 | 0.001137 |
| Stencil reduction | 476 | 258 | 13,721.93 | 15.96 | 0.001163 |
| Signal dispatch | 481 | 260 | 13,816.85 | 15.98 | 0.001157 |
| Transform chain | 476 | 258 | 15,078.31 | 19.39 | 0.001286 |
| Policy callbacks | 481 | 260 | 14,278.48 | 16.14 | 0.001131 |
| Sensor calibration | 487 | 264 | 15,870.91 | 17.87 | 0.001126 |

Every indexed lookup allocated zero times. Explicit adversarial guards cover
direct aliases, alias direction, duplicate-function ambiguity, missing
members, generic and package-qualified owners, dotted suffixes, and
interface/dynamic/non-nominal failure. The canonical String receiver and the
unchanged struct/TypeRef owner extraction paths remain covered by the semantic
runtime suite. The final model output hashes to `e77a2b0b…`.

## Repeated verifier-backed A/B

The retained baseline rebuilt byte-for-byte at SHA-256 `d76cee9d…`. The
candidate is 50,865,392 bytes at SHA-256 `798005d1…`, an increase of 1,600
bytes. Each binary received an isolated warm image cache. Five alternating
pairs per application were serialized on CPU 2 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 180-second timeout, canonical source-root policy, and
disk-backed `/var/tmp`. Busy workstation CPU was not an admission gate.

All 70 timed processes were cache hits, selected before evaluation, produced
the expected output hash, and verified.

| Application | Baseline | Candidate | Change | Pair wins |
| --- | ---: | ---: | ---: | ---: |
| Channel rollup | 12.986 s | 1.988 s | -84.69% | 5/5 |
| Document pipeline | 15.596 s | 1.952 s | -87.48% | 5/5 |
| Stencil reduction | 0.692 s | 0.668 s | -3.47% | 5/5 |
| Signal dispatch | 0.590 s | 0.550 s | -6.78% | 5/5 |
| Transform chain | 1.208 s | 1.164 s | -3.64% | 5/5 |
| Policy callbacks | 0.748 s | 0.288 s | -61.50% | 5/5 |
| Sensor calibration | 18.094 s | 2.506 s | -86.15% | 5/5 |

The seven-row candidate/baseline geometric mean is `0.366366710`, a 63.36%
improvement. All 35 paired comparisons favor the candidate. The three
low-call-count rows provide the broad neutrality check; their smaller but
consistent gains scale with the observed dispatch volume.

## Attribution and remaining mission gap

One separately verified simultaneous CPU/allocation profile per candidate
application confirmed that the intended owner was removed. Candidate
`resolveMember` alloc-space is below the sampling floor in every row.

| Application | Baseline cumulative CPU | Candidate cumulative CPU |
| --- | ---: | ---: |
| Channel rollup | 34.19 s (76.92%) | 0.03 s (1.55%) |
| Document pipeline | 42.34 s (87.17%) | 0.01 s (0.54%) |
| Stencil reduction | 0.11 s (5.02%) | below sample floor |
| Signal dispatch | 0.08 s (4.28%) | below sample floor |
| Transform chain | 0.11 s (2.91%) | below sample floor |
| Policy callbacks | 1.46 s (60.83%) | 0.01 s (4.00%) |
| Sensor calibration | 47.86 s (86.19%) | 0.04 s (1.64%) |

The bytecode mission remains open. Reusing the prior verified Python/Ruby
reference cohort, the retained candidate is still 6.43x-106.67x Python and
6.71x-50.44x Ruby across these applications. The published external
scoreboard remains unchanged because semantic bytecode is still opt-in and
legacy bytecode remains the default.

## Verification

- The feasibility guard completes in 21.181 test seconds and stays below the
  one-minute individual-test limit; the recorded run used 21.79 wall seconds
  and 197,792 KiB peak RSS.
- Three focused repetitions pass in 1.481 test seconds and 2.11 wall seconds
  at 196,712 KiB peak RSS.
- Full `internal/semanticruntime` passes in 206.741 test seconds and 207.30
  wall seconds at 608,892 KiB peak RSS.
- `internal/semanticabi` passes in 0.003 seconds and `programlower` in 51.898
  test seconds; their command used 52.78 wall seconds and 116,852 KiB peak RSS.
- Full `cmd/able` passes in 60.403 test seconds and 63.19 wall seconds at
  783,716 KiB peak RSS.
- All changed files remain below 1,000 lines. The semantic runtime imports
  neither `pkg/interpreter` nor `pkg/runtime`.

The machine-readable companion contains all 70 samples, source/output hashes,
binary identities, model measurements, protocol, attribution, reference
ratios, verification footprint, and scope:

`2026-08-18-semantic-bytecode-late-member-dispatch-index-retained.json`

## Next recommendation

Build a production-neutral frame-owned tentative pattern-binding buffer model
across channel rollup, document pipeline, and sensor calibration before
changing match execution.

Why: after dispatch indexing, `matchClausePattern` allocates 32.50 MiB, 26.00
MiB, and 31.00 MiB respectively in those three unlike high-volume programs.
It constructs a fresh binding slice for each clause and then copies successful
bindings into `executionFrame.patternValues`, whose capacity is already pooled
with the frame. `NewFields` is larger but creates required live semantic object
state; this pattern slice is the largest exact repeated redundant copy.

What it entails: inventory clause binding widths and success/failure counts;
model matching directly into reusable frame-owned tentative storage; prove
failed patterns and guards discard values, nested struct/Array/rest patterns
preserve order and identity, recursive calls cannot alias a caller frame,
tentative cells remain rooted across collection, and frame release clears all
references. Measure allocation and CPU before any production change, then use
the same seven-application repeated A/B gate if the model clears.

Why it is important: this is the next shared semantic bookkeeping owner that
can be removed without changing carriers, specializing a nominal type,
crossing into the legacy interpreter, or reopening the closed broad frame ABI.
