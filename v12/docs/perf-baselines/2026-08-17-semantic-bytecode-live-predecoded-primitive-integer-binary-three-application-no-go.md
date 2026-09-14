# Live Predecoded Primitive Integer Binary Three-Application No-Go

Date: 2026-08-17

Decision: reject and remove the live predecoded small primitive integer binary
plan. The implementation remained general, exact, fail-closed, and locally
2.536x faster, but its application effect did not remain positive across all
three unlike retained semantic-bytecode programs. Retain only the feasibility
tests and records plus this no-go evidence. No production executor, image,
ABI, compiler, stdlib, legacy interpreter/runtime, language, dependency,
selection, benchmark-specific, nominal, or WASM change remains.

## Candidate shape

The candidate attached one optional plan pointer to an already decoded binary
instruction during executor preparation. Preparation accepted only exact
direct primitive integer types through 64 bits, a supported operation, a valid
Boolean comparison result or non-narrowing integer result, and no resolved
static nominal member. It excluded integer `/` to `f64` and every heap-backed
128-bit carrier.

Execution required two immediate integer cells with auxiliary carriers exactly
equal to the prepared facts. A nil plan, wide value, wrong tag, or wrong
carrier used the unchanged general `binary` route. The planned path preserved
the current arithmetic, division/remainder errors, bit operations, shifts,
signed/unsigned comparisons, result carrier, and masking behavior. It added no
opcode, image field, box, conversion veneer, callback, legacy interpreter
crossing, or nominal/container rule.

## Correctness and local ceiling

The live plan matched the existing general executor over 203,643 boundary
combinations. Exact preparation rejection and runtime fallback guards passed
three times. Both the general and planned operations allocate zero bytes per
execution.

Five fixed-affinity one-second samples measured the actual production methods:

| Path | Samples (ns/op) | Mean | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| General integer execution | 23.81, 23.94, 23.85, 23.88, 23.96 | 23.8880 | 0 | 0 |
| Live predecoded plan | 9.455, 9.610, 9.382, 9.323, 9.334 | 9.4208 | 0 | 0 |

The local path is 2.535666x faster and removes 60.5626% of modeled operation
time. This confirms the implementation realized the feasibility model; the
no-go is an application-coverage result rather than a failed micro-
optimization.

## Fixed-binary application A/B

The unchanged CLI was built before editing and preserved at SHA-256
`5da00e421c897572a3d7339ff88e1c745ac7b5bf824f1e58b8f07e6785b1b886`.
The candidate CLI hashed to
`3b5f2c81786439b5615334f9f3f71423acb570a2830b7244387b2bfae008f326`.
Every comparison therefore used fixed binaries rather than rebuilding moving
sources.

Runs were serialized on CPU 15 with one Go worker, a 2 GiB Go memory limit,
separate semantic image caches, production semantic-selection tracing, and the
canonical external Ruby verifier. Pair order alternated baseline/candidate and
candidate/baseline. Each binary first completed a cold selected and verified
warmup; all measured samples were warm-cache hits.

The first five-pair cohort improved all three means, but await race gained only
0.23%, close to the process floor. A separate ten-pair confirmation reversed
that row:

| Application | Baseline mean | Candidate mean | Change | Candidate pair wins |
| --- | ---: | ---: | ---: | ---: |
| `future_await_race` | 0.085518 s | 0.085582 s | 0.075% slower | 3/10 |
| `future_pipeline` | 1.003529 s | 0.991888 s | 1.160% faster | 5/10 |
| `mutex_ledger` | 0.312947 s | 0.308116 s | 1.544% faster | 8/10 |

Across both independent cohorts, all 90 measured executions selected before
evaluation and passed their verifiers. Combined 15-pair means are:

| Application | Baseline mean | Candidate mean | Change | Candidate pair wins |
| --- | ---: | ---: | ---: | ---: |
| `future_await_race` | 0.085544 s | 0.085521 s | 0.027% faster | 6/15 |
| `future_pipeline` | 1.002961 s | 0.988407 s | 1.451% faster | 10/15 |
| `mutex_ledger` | 0.312278 s | 0.306281 s | 1.920% faster | 13/15 |

Await race is effectively unchanged and changes sign between cohorts. The
candidate therefore fails the authoritative requirement that all three unlike
rows improve repeatably. The 1.14% geometric application-mean gain cannot
override that gate. Ten-pair peak RSS changes were -0.40%, +9.79%, and +0.34%;
the pipeline samples show GC-phase sawtooth and do not establish a stable
memory improvement. No steady-operation allocation regression was measured.
The minified companion raw record retains every warmup and measured wall,
preparation, RSS, selection, verification, order, and stdout-hash row in
`2026-08-17-semantic-bytecode-live-predecoded-primitive-integer-binary-three-application-no-go-raw.json`.

## Removal and verification

The optional plan field, preparation, executor, and live tests were removed.
The semantic-runtime package passes in 26.000 seconds and `cmd/able` passes in
57.910 seconds. Rebuilding the restored CLI reproduces the exact preserved
baseline SHA-256, proving that no live candidate code remains. All source
files stayed below 1,000 lines and individual tests stayed below one minute.

This tranche used bounded disk-backed `/var/tmp` scratch and no more than two
Go build/test workers. The exact scratch is removed after durable results are
recorded.

## Next recommendation

Next complete production-neutral feasibility for one semantic program-
argument snapshot spanning the CLI's explicit arguments and the internal
`__able_os_args/0` service.

Why: architecture reconciliation already identifies this as the largest
qualified remaining general owner, projecting eight unlike new semantic-
bytecode selections. The local integer candidate now has a bounded no-go and
must not be retried without invalidating evidence.

What it entails: inventory exact explicit-argument and `__able_os_args/0`
shapes across the eight projected applications; define a test-owned immutable
snapshot; prove direct construction of the language-level `Array String`
graph in the semantic heap for empty and non-empty launches; establish
identity, lifetime, root, repeated-read, and malformed-input behavior; and
prove the CLI can provide the snapshot before selection without converting
through `runtime.Value` or enabling fallback after execution starts.

Why it matters: this moves the frontier from a marginal hot-loop cost to a
single general boundary that can admit eight broad programs while preserving
native semantic ownership and avoiding the legacy compiler/interpreter
boundary entirely.
