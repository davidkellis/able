# Numeric union operators and wide JVM locals

Full v12 and universal warmed runtime within 1.02 times native Go remain unmet.
The [design note](../../design/graalvm-numeric-union-dispatch.md) explains typed
variant dispatch, compound reduction proofs, wide local encoding and remaining
callable/ABI gaps.

Final candidate: `able-graal-union-dispatch-compiler8`, SHA-256
`680f43f429d4f44b6d22d5813edd0636d946cd5e7bace874ecf412da11c79f3f`.
Its frozen-overlay rebuild is byte-identical. The spec and reference CLI remain
unchanged from the [preceding checkpoint](2026-10-31-graal-region-local-versions.md).
The selected delta has 24 source/fixture/benchmark inputs; no Java runtime,
Go interpreter/checker, parser/AST or stdlib production changed.

## Correctness evidence

Full JVM short passes in 489.090s against frozen source revision 8; scoped
vet and the byte-identical closed rebuild pass. Fresh compatibility is 416/449:
9 compile errors, 3 output mismatches, 10 diagnostic-unverified and 11 setup-
unverified cases remain. Every preceding 448 source inventory, oracle and status
is unchanged; the new numeric-union fixture passes. This corpus is not a full
227-heading spec proof. All 76 checksum smokes pass (152 warmup/760 sample
checksums), retaining 183 previous inputs and adding two (185 total).

- All 48 exact static/dynamic operator programs agree in all three runtimes.
  Four supplementary large-function programs also agree, including the unsplit
  arithmetic program with 420 output lines. Verified JVM class execution covers
  each local carrier at wide indexes, including the highest legal starts.
- The 140-line shared fixture passes both strict Go modes and parity. Full Go
  interpreter suites pass in 237.339s/260.617s wall; later backend-only changes
  leave their production and fixture inputs unchanged.
- Three independent counterfactuals fail: operator dispatch, planned storage
  and deferred placeholder ownership. A nominal-union protocol control returns
  99, preserving its declared operator implementation.
- Retain the initial verifier failure, stopped failing revision-2 JVM run,
  outdated revision-4 bytecode-count assertion, owner-stopped revision-6 run,
  missing dynamic-test compiler environment, large-function panics and failed
  typed-placeholder follow-up. The corrected assertion preserves all behavioral
  checks. The supplementary callable failure is not passing conformance.
- The root wrapper retains its historical native hot-tier spec-fingerprint
  failure; its old evidence was not refreshed to bypass the check.

## Performance

The new `dynamic_numeric_union_ops` workload defines its source at runtime,
alternates i32/i64 values, adds one with the active promotion, then weights
the result by three or five according to its width. Both implementations run
one million iterations. Count/remainder bounds make all operations
representable; the JVM retains checked semantics. An independent cycle/tail
oracle uses weighted odd-number square sums and even-number triangular sums.

| Compiler scope | JVM / native Go | Descriptive 95% interval | Decision |
| --- | ---: | --- | --- |
| Typed variant dispatch, revision 3 | 1.143748 | 1.128120–1.159533 | Correct but misses 1.02 |
| Compound reduction proof, revision 4 | 1.043765 | 1.037272–1.050305 | Selected; still misses 1.02 |
| Isolated factor-3/5 trial | 1.134473 | 1.119915–1.149212 | Rejected regression |

Each complete primary run admits 60 quiet seconds, then records five
alternating cohorts of 10,000 excluded warmups and 100 samples per
implementation/cohort. Each validates 100,000 warmup and 1,000 timed checksums.
Primary compilation logs show no JVM/Able compilation, invalidation or spanning
task in measured phases (2ms clock margin); no build/test interference is
observed. Preserve every cohort, sample variation and miss. Intervals describe
paired cohort ratios; they do not establish universal performance. JVM
allocation accounting is unavailable. The first multiplication timing attempt
missed a nested measurement-harness class and produced no valid JVM samples.

The selected reduction primary averages 1,077,912ns JVM versus 1,032,715ns Go.
Its paired ratios are 1.041205, 1.049938, 1.040168, 1.048942 and 1.038690.
Assembly of the actual argument-specialized hot body shows no union allocation;
the reduction proof removes eight overflow branches. The multiplication trial
passes 408 arithmetic boundary operations and six single-evaluation controls
in each static/dynamic program on all three runtimes, but its timing regresses.
No trial code was copied into `lower_integer.go`.

Revision 8 adds wide local encoding after those primary runs. Preserve their
compiler identities. Recompiling the exact original sources and contexts
reproduces every entry in nine retained union/compound benchmark JARs. An
ordinary fresh-directory comparison differs only in source-context metadata
and Program source locations, so it is not the equivalence proof. All 75 earlier workloads and 183 input hashes are
retained, with two inputs added for the new workload. Smokes are unranked and
no earlier workload score transfers to the candidate compiler. The preceding
interface-pattern 1.064227 mean miss and seven older unqualified native misses
remain open.

## Reproduction

Work directory: `/var/tmp/able-graal-union-dispatch1`. The source delta extends
the preceding closed overlay. Exact programs, commands, stdout/stderr, failed
drafts, source snapshots, counterfactuals, suite/corpus reports, smoke outputs,
primary compilation logs, rejected trials and assembly diagnostics are retained.
The [source manifest](2026-10-31-graal-numeric-union-dispatch-source-manifest.json)
links the preceding source layer, selected source archive, original-path artifact
archive, publication hash/CRC audit, validation and primary reviews. Final raw
smoke and primary work directories are included, excluding runtime caches.
Copied smoke-plan hashes were stale; original plans and a retrospective
correction remain. The harness recomputes the actual binary hash and validates
every child report against it; smokes are unranked correctness evidence.
