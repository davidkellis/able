# Semantic Bytecode Static Nominal Program Index Feasibility

Date: 2026-08-18

Decision: authorize a live trial of one executor-private immutable program-image
index for static nominal owner normalization and member lookup. Retain the
test-owned model and this evidence. Production execution remains unchanged in
this tranche; the temporary query observer was removed after measurement.

## Candidate relation

`normalizeProgramOwner` currently scans every program definition at each alias
step. `staticNominalMember` then scans every definition, normalizes each target
owner, and scans matching member ranges. The program image is immutable for an
executor, so the result is also immutable.

The model prepares two general tables:

- a base owner to exact normalized owner table for every alias head; and
- an `(owner, member)` table whose value is either one exact function or the
  existing ambiguous result.

The model is independent of application names and non-primitive nominal type
names. It preserves package/generic base-name normalization, alias chains,
conflicting alias targets, alias cycles, repeated identical method targets,
conflicting method targets, missing members, `dynamic`, and empty inputs. An
adversarial fixture proves the distinct existing results for invalid input,
missing lookup, and ambiguous lookup.

## Real reach

A temporary observer at the entrance to `staticNominalMember` measured exact
queries issued while `NewExecutor` prepared each production-selected program.
The observer and its temporary test were then removed. All six programs have
real reach:

| Application | Executed queries | Unique pairs | Successful queries |
| --- | ---: | ---: | ---: |
| Audio voices | 104 | 13 | 2 |
| Packet codecs | 138 | 19 | 6 |
| Scene tiles | 102 | 13 | 4 |
| State machines | 113 | 11 | 3 |
| Stateful pipeline | 100 | 13 | 11 |
| Tree folds | 140 | 17 | 11 |

The independent program-image inventory finds 20-62 potential bytecode sites
and 9-15 unique image pairs per application. Each image has 18 alias edges and
18 alias heads. Across 262-267 method rows, the prepared relation has 229-234
keys and preserves 31 ambiguous keys. The parity cohort covers 235-244 unique
owner/member pairs per application, including every prepared member key.

The temporary observation output hashes to
`28ab9a2da011353ffc38c3e4fafc017e118721c60e8af8bd7318a0ce50167d02`.

## Repeated local measurements

Five cohorts ran with `GOMAXPROCS=2`, `GOMEMLIMIT=4GiB`, and disk-backed
`TMPDIR`/`GOCACHE`. Each cohort used seven samples per path and selected the
median; the table averages the five cohort medians. The active workstation was
not required to have idle CPUs.

| Application | Scan mean | Index mean | Index/scan | Direct reduction |
| --- | ---: | ---: | ---: | ---: |
| Audio voices | 246,391.786 ns | 32.572 ns | 0.0001322 | 99.986780% |
| Packet codecs | 243,121.306 ns | 32.386 ns | 0.0001334 | 99.986660% |
| Scene tiles | 243,119.716 ns | 32.524 ns | 0.0001340 | 99.986600% |
| State machines | 244,462.512 ns | 33.040 ns | 0.0001352 | 99.986480% |
| Stateful pipeline | 244,112.538 ns | 33.230 ns | 0.0001362 | 99.986380% |
| Tree folds | 250,793.076 ns | 33.088 ns | 0.0001318 | 99.986820% |

Indexed lookup allocates zero objects per query in every program. The large
ratio is plausible because one scan query repeatedly walks and normalizes a
roughly 230-key nominal relation; it is not an application wall-time claim.
Only verifier-backed live A/B measurements may decide retention.

The four pre-final measurement outputs hash to
`19c56182cf6d9540fd3cede52935c1bcb7f6ac058a93b81fd3e894ed3561ee61`
and
`f938b7d8d67903bfa3df968c1c80941a5632ab8635e1c432a7f06eb6e02bf96d`.
The final model output hashes to
`6204f80b7a0d3d0d6f199eee77d2bc02eca8373efed00b8fa7509f22683570dc`.

## Verification

- The adversarial semantic parity guard passes.
- Every real image query and every prepared member key matches the scan result.
- Indexed lookup remains zero-allocation across all six images.
- The focused model/static-association cohort passes three times in 49.543
  seconds.
- The complete semantic-runtime package passes in 80.672 seconds.

The focused and full outputs hash to
`b3e4d75d0e975411d777c41f2d9379680a7d964a7b06a6527acf0cb74868702d`
and
`3b31bda8006a0b439253610923f3e9eadad69da81153eb4e6e6b1efc197bd19e`.

No production runtime, ABI/image format, compiler, stdlib, legacy interpreter,
selection, language, dependency, primitive carrier, nominal special case,
benchmark-specific rule, or WASM change landed.

## Next recommendation

Implement the executor-private immutable index and run a live A/B gate across
all six applications.

Why: exact preparation observation proves 100-140 real queries in every
application, and the model removes essentially all direct scan cost without a
steady-state allocation.

What it entails: build the two tables once before lazy code compilation; route
owner normalization and nominal member lookup through them; add production
guards for alias conflicts/cycles, duplicate member ambiguity, misses, and
construction lifecycle; then run at least ten interleaved verifier-backed
baseline/candidate pairs plus CPU/allocation profiles across all six programs.
Measure preparation separately so one-time index construction cannot hide in
end-to-end noise. Remove the candidate if any governing semantic or broad
performance gate fails.

Why it is important: this is a general immutable-program optimization at the
bytecode compiler/runtime boundary, and it directly reduces repeated work
needed to keep calls compiled and crossing-free. Application A/B evidence is
still required because the local relation lookup is only one part of total
execution.
