# Semantic-Bytecode Three-Application Performance Refresh Retained

Date: 2026-08-17

Decision: retain the trace-guarded benchmark support and the measured
performance/profile evidence. Retain no semantic runtime change. All three
applications miss the 1.052632x Python/Ruby target, and the broad invocation
ancestry separates into different dominant leaf costs. The only exact bounded
CPU owner repeated in all three profiles is primitive integer binary execution.

## Measurement integrity

`bench_perf` and `bench_compare_external` now accept an explicit
`semantic-bytecode` mode. Every successful sample must contain the production
pre-start selection trace; a process that silently completes through legacy
bytecode fallback is a failed sample and contributes no timing. Each row uses
an isolated semantic image cache and retains selection, hit/miss, and
preparation nanoseconds with the end-to-end process sample.

The catalog gives semantic bytecode the same interpreter workload arguments,
one-logical-CPU budget, and executor policy as ordinary bytecode. JSON output
remains backward compatible with the previous 11-column sample stream while
retaining the three new semantic fields.

Two direct guards prove both sides of the contract:

- `future_pipeline` selected, passed its external verifier twice, and recorded
  a miss followed by a hit;
- a deliberately non-selected `fib` process completed through the CLI fallback,
  but the harness recorded `selection_failed`, zero successful runs, and no
  timing.

## Five-run fixed-affinity comparison

Python 3.14.5, Ruby 4.0.5, and Able used CPU 15. Interpreter rows used the
catalog's one-logical-CPU contract and goroutine executor policy. Every one of
the 15 Able processes explicitly selected semantic bytecode and passed the
canonical external verifier. All 30 reference processes also passed it.

| Application | Able end-to-end | Python | Able/Python | Ruby | Able/Ruby |
| --- | ---: | ---: | ---: | ---: | ---: |
| `future_await_race` | 0.1540 s | 0.0370 s | 4.16x | 0.0518 s | 2.97x |
| `future_pipeline` | 1.1320 s | 0.0576 s | 19.65x | 0.0693 s | 16.33x |
| `mutex_ledger` | 0.3760 s | 0.0316 s | 11.90x | 0.0512 s | 7.34x |

The Able samples were:

- `future_await_race`: 0.29, 0.12, 0.12, 0.12, 0.12 seconds;
- `future_pipeline`: 1.20, 1.10, 1.10, 1.11, 1.15 seconds;
- `mutex_ledger`: 0.47, 0.35, 0.35, 0.36, 0.35 seconds.

The first process in each row was the isolated-cache miss. The remaining four
cache-hit means were 0.1200, 1.1150, and 0.3525 seconds. Against the same
references, the warm ratios remain 3.24x/2.32x, 19.36x/16.09x, and
11.16x/6.88x for Python/Ruby. The target miss is therefore sustained execution,
not merely one-time preparation.

## Preparation and cache evidence

| Application | Cold preparation | Warm preparation mean |
| --- | ---: | ---: |
| `future_await_race` | 111.482 ms | 1.837 ms |
| `future_pipeline` | 115.721 ms | 2.136 ms |
| `mutex_ledger` | 119.743 ms | 2.280 ms |

Preparation remains part of the reported end-to-end five-run averages. The
separate cache evidence only prevents a cold lowering/serialization cost from
being mistaken for the steady executor owner.

## Shared-owner profile

Five CPU and allocation profiles per application were collected from warm
cache-selected, verifier-passing processes and merged per application. The
whole semantic execution ancestry is large but not a bounded optimization:

| Owner | Await race | Future pipeline | Mutex ledger |
| --- | ---: | ---: | ---: |
| `Executor.runFrame` cumulative CPU | 19.05% | 90.89% | 68.22% |
| `Executor.invoke` cumulative CPU | 14.29% | 74.19% | 68.22% |
| `Executor.integerBinary` cumulative CPU | 4.76% | 9.11% | 12.40% |

Below invocation the dominant costs diverge. `future_pipeline` spends 65.29%
cumulatively and 97.88% of sampled allocation space in
`HostRegistry.Update` and its allocation/GC descendants because channel root
snapshots repeatedly mirror a growing queue. `mutex_ledger` instead spends
19.38% cumulative CPU and 38.88% of sampled allocation space in general object
field cloning. `future_await_race` is too short for either leaf to dominate and
contains substantial process/profiler floor.

The CLI process also exposes the already-closed legacy interpreter
initialization allocation. It was not selected: these samples prove semantic
execution, the route is excluded by the current handoff, and removing CLI
ballast would not address the sustained `future_pipeline` or `mutex_ledger`
execution costs.

No broad invocation ABI, named-container rule, benchmark-specific concurrency
path, or one-family host-root optimization is authorized by these three
profiles. Primitive integer binary execution is the only exact bounded local
owner with measurable CPU in every application. It remains a candidate, not a
retained optimization.

## Verification and scope

Passed:

- shell syntax for all three changed benchmark scripts;
- two semantic-mode contract tests, eight execution-contract tests, two timing
  stream tests, and Python byte-compilation of the report generator;
- a positive selected/cache miss/cache hit smoke and the negative legacy
  fallback rejection guard;
- five verified reference runs per language/application;
- five selected and verified Able runs per application; and
- five selected and verified CPU/allocation profile runs per application.

All changed benchmark/source files and both new dated records remain below
1,000 lines; the pre-existing append-only project logs remain the known
exception. Work used disk-backed `/var/tmp`, at most two Go build workers, a
2 GiB Go memory limit, fixed CPU affinity, and serial application rows. No
semantic executor, program image, compiler, legacy interpreter/runtime,
canonical stdlib, language, dependency, nominal lowering, benchmark behavior,
or WASM change was made.

## Next recommendation

Next complete production-neutral feasibility for predecoded primitive integer
binary execution in the semantic executor.

Why: `integerBinary` is the only exact bounded CPU owner repeated across all
three unlike selected applications. Today each execution reinterprets operator
and result-type strings and resolves integer carrier metadata that is already
known when `executableInstruction` is prepared.

What it entails: inventory the exact operator, operand carrier, result carrier,
comparison, shift, division, and wide-integer shapes across the three programs
and the broader semantic corpus; build a test-owned predecoded operation model;
prove that it fails closed for nominal/dynamic dispatch and malformed carrier
facts; and establish an allocation/CPU bound before touching the live executor.
Only a general primitive rule that then improves all three verifier-backed A/B
rows may advance.

Why it matters: this is the first profile-selected semantic runtime operation
shared by all three applications. Resolving it at executor preparation can keep
native primitive carriers on the fast path without crossing into the legacy
interpreter, broadening the ABI, or adding a non-primitive nominal special case.
