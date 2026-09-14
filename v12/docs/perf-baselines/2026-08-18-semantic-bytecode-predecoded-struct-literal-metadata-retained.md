# Semantic Bytecode Predecoded Struct-Literal Metadata Retained

Date: 2026-08-18

Decision: retain one immutable struct-literal metadata plan per distinct
semantic-bytecode builtin descriptor. Plans are decoded while call targets are
prepared and indexed by descriptor on the executor. Execution consumes the
prepared mode, update count, and field-name slice without splitting or parsing
the descriptor again. No compiler, bytecode image/ABI, stdlib, legacy
interpreter/runtime, language, selection, dependency, application, named
container, non-primitive nominal special case, or WASM path changed.

## Immediate question

The retained frame-pattern candidate profiles selected repeated decoding of
immutable `struct_literal|...` builtin names as the largest exact redundant
allocation owner shared by Channel Rollup, Concurrent Document Pipeline, and
Sensor Calibration. The question was whether the runtime could decode this
metadata once without changing late malformed-descriptor errors, ordered
updates, positional fields, static Array carriers, cache reloads, concurrency,
or semantic-heap roots.

The answer is yes. `structLiteralPlan` contains only its descriptor, a string
slice, an integer, a Boolean, and deferred diagnostic text. It contains no
execution value, semantic cell, object identity, interface, pointer field, or
map. `resolveCallTarget` prepares a plan only after recognizing the existing
general struct-literal builtin prefix. The builtin wrapper uses the index and
retains a decoding fallback for direct/internal calls. Malformed metadata is
stored rather than rejected during preparation, so the old error remains
observable only if execution reaches that call.

## Governing inventory

Temporary observation covered three complete full-input, externally verified
semantic-bytecode runs. Each selected before evaluation and used an isolated
cache miss. The observer was removed before candidate construction.

| Application | Executions | Unique descriptors | Widths | Named | Updates |
| --- | ---: | ---: | --- | --- | --- |
| Channel Rollup | 442,447 | 1 | 2 | all | none |
| Concurrent Document Pipeline | 414,660 | 3 | 2, 3 | all | none |
| Sensor Calibration | 348,929 | 4 | 1, 2, 3, 6 | all | none |

The combined reach is 1,206,036 executions over seven distinct descriptors.
The retained inventory is the sibling `-inventory.tsv`, SHA-256
`7d4f2f192cf5f8375a77431f3b99bfc09a27997c1ed686821f7224fbc75648d0`.
Production witnesses cover general field widths and Sensor's static Array
carrier; the model covers positional and update modes that are not exercised
by this input cohort.

## Production-neutral model

The model compares the old exact `SplitN`/`ParseBool`/`Atoi`/`Split` sequence
with the immutable production plan. It guards:

- exact valid and malformed decode diagnostics, including late argument-count
  validation;
- named, positional, and implicit `#` field addressing;
- ordered functional updates followed by explicit overrides, duplicate
  explicit fields, and unknown fields;
- static Array storage-handle behavior plus generic and package-qualified
  return types;
- absence of runtime identities/roots in the plan;
- independent cache reloads and immutable concurrent reads; and
- actual dispatch preparation and executor indexing.

The final allocation guard repeats 2.00 allocations per old decode and zero
per prepared lookup. Five local CPU samples are 215, 224, 227, 222, and 222
ns/op for decoding versus 18, 20, 21, 19, and 19 ns/op for prepared validation.
Each benchmark is run inside one 15.2-second test, below the one-minute
individual-test limit. These figures establish feasibility only; complete
applications remain the retention authority.

## Rejected broad-dispatch implementation

The first live shape put a plan pointer in every `callDispatch` and tested it
at the head of every invocation. It was discarded even though Channel and
Document improved, because the larger dispatch record and universal branch
taxed calls unrelated to struct literals. Five-pair means regressed Stencil
1.99%, Signal 4.15%, and Transform 2.01%; Signal and Transform lost all five
pairs. Channel's apparent 19.19% win was distorted by one 4.42-second baseline
outlier. The rejected 50,870,856-byte binary hashes to `7e150321...`.

The full rejected cohort is retained in the sibling
`-rejected-wide-dispatch-raw-runs.tsv`. This evidence is important: future
work must not reopen a plan field or branch on the general invocation ABI
without a new checked invalidation.

## Retained implementation and A/B

The retained shape adds no dispatch field or universal invocation branch.
The existing struct-literal branch in call-target resolution prepares and
deduplicates plans in an executor-owned index; only the already-recognized
struct-literal builtin wrapper consults it.

The baseline binary is 50,865,552 bytes with SHA-256 `639c7502...`. The
retained candidate is 50,875,824 bytes (+10,272) with SHA-256 `f5a8a001...`.
Five alternating warm-cache pairs per application ran serially on logical CPU
2 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a 180-second timeout, isolated
baseline/candidate caches, one untimed miss warm-up per mode, and external
verification. All 70 timed processes selected semantic bytecode before
evaluation, hit the cache, produced the stable application hash, and verified.

| Application | Baseline samples (s) | Candidate samples (s) | Means (s) | Change | Pair wins |
| --- | --- | --- | --- | ---: | ---: |
| Channel Rollup | 2.01, 2.01, 2.04, 1.98, 2.07 | 1.91, 1.95, 1.98, 1.94, 1.98 | 2.022 -> 1.952 | -3.46% | 5/5 |
| Document Pipeline | 1.96, 1.98, 1.95, 1.99, 2.02 | 1.89, 1.93, 1.94, 1.87, 1.95 | 1.980 -> 1.916 | -3.23% | 5/5 |
| Stencil Reduction | 0.70, 0.69, 0.69, 0.69, 0.68 | 0.68, 0.69, 0.68, 0.69, 0.68 | 0.690 -> 0.684 | -0.87% | 2/5 |
| Signal Dispatch | 0.59, 0.58, 0.57, 0.61, 0.56 | 0.57, 0.59, 0.57, 0.57, 0.57 | 0.582 -> 0.574 | -1.37% | 2/5 |
| Transform Chain | 1.26, 1.19, 1.18, 1.22, 1.19 | 1.28, 1.23, 1.19, 1.20, 1.20 | 1.208 -> 1.220 | +0.99% | 1/5 |
| Policy Callbacks | 0.30, 0.30, 0.29, 0.30, 0.30 | 0.30, 0.30, 0.29, 0.30, 0.30 | 0.298 -> 0.298 | 0.00% | 0/5 |
| Sensor Calibration | 2.55, 2.84, 2.60, 2.49, 2.51 | 2.46, 2.48, 2.45, 2.46, 2.48 | 2.598 -> 2.466 | -5.08% | 5/5 |

The seven-row geometric ratio is 0.981190, a 1.881% improvement. The candidate
wins 20, loses 6, and ties 9 of 35 pairs; all 15 high-volume Channel,
Document, and Sensor comparisons favor it. Transform's +0.99% mean is 12 ms
at the 10 ms timer resolution, with one win and a mixed cohort, while the
unrelated Policy witness is exactly neutral. The combined broad evidence
therefore accepts the narrow implementation. Raw timings are retained in the
sibling `-raw-runs.tsv`.

Against the prior verified reference cohort, retained means remain far from
the bytecode mission: Channel is 54.53x Python and 42.62x Ruby, Document
104.70x and 49.51x, Stencil 9.81x and 7.86x, Signal 10.12x and 7.97x,
Transform 11.06x and 11.11x, Policy 6.65x and 6.95x, and Sensor 103.61x and
40.16x. No 95%-of-Python-and-Ruby status changes.

## Refreshed profile evidence

One current candidate CPU/allocation profile per application selected, hit its
warm cache, and verified. In the three governing allocation profiles,
`structLiteral` has zero flat metadata-decoding allocation. Channel retains a
0.64 MiB `strings.genSplit` sample only under the unrelated `splitLines` input
path; Document and Sensor show none. Thus the selected allocation was removed
rather than renamed or shifted inside struct-literal execution.

The next exact shared redundant owner is now
`newStruct -> SetCells -> cloneCells`: 6.50 MiB in Channel, 6.00 MiB in
Document, and 5.00 MiB in Sensor. `newStruct` constructs that carrier privately
and does not use it after the setter, while public `SetCells` correctly keeps
its defensive-copy contract. This is a recommendation for a separate
feasibility tranche, not authorization silently bundled into this change.

## Verification and scope

- the complete model passed three times in 41.524 seconds; its final isolated
  allocation/CPU subtest passed in 15.260 seconds;
- `go test ./internal/semanticabi` and
  `go test ./internal/semanticabi/programlower` pass;
- `go test ./cmd/able` passes in 79.808 seconds;
- the full semantic-runtime package passes in 239.749 seconds;
- all seven A/B outputs and all seven profile outputs verify, and the semantic
  runtime dependency graph contains neither `pkg/interpreter` nor
  `pkg/runtime`;
- changed source/test files are 158 and 422 lines, and all touched files remain
  below 1,000 lines; and
- all large work was serialized, memory-capped, disk-backed under an exact
  `/var/tmp` tree, and that tree is removed after retaining the evidence.

No able-stdlib update was needed.

## Next recommendation

Build a production-neutral ownership model for the fresh cell carrier created
by general `newStruct`, then authorize a live change only if its contracts and
the same seven-application A/B gate clear.

Why: refreshed profiles attribute the exact `SetCells -> cloneCells` copy to
all three unlike high-volume applications after struct-literal parsing is
removed. The carrier is freshly constructed and apparently relinquished, but
that ownership must be proved rather than inferred from one call site.

What it entails: inventory widths and counts in Channel, Document, and Sensor;
model zero/one/many fields, capacity, materialization failure, validation
failure, collection and roots, and public `SetCells` isolation; route only the
private `newStruct` carrier through the existing unexported owned setter if the
model clears; then run repeated verifier-backed seven-application A/B and
allocation profiles.

Why it is important: this is the next general single-owner reduction on the
actual runtime frontier. It can remove one allocation and cell copy from every
ordinary nominal struct construction without boxing native values, changing
the semantic ABI, recognizing a named nominal type, or crossing into the
legacy interpreter.
