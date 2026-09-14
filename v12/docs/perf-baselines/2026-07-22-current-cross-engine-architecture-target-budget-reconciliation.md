# Current cross-engine architecture target-budget reconciliation

## Decision

**no-go-current-cross-engine-local-mechanism**.

No local compiler or VM candidate is admitted by the current evidence. The
scorecard has no actionable implementation group, the compiler has no exact
mechanism material in three unlike families, and free bytecode transport is
far too small to close even the smallest modeled VM target gap.

## Current target budget

| Mode | Rows | Meets | Misses | Excess seconds | Share |
| --- | ---: | ---: | ---: | ---: | ---: |
| compiled | 66 | 9 | 57 | 3.631684 | 1.50% |
| bytecode | 66 | 4 | 62 | 238.689368 | 98.50% |

The full 132-row frontier has 119 misses and 242.321053 seconds above its aggregate target. Bytecode owns 98.50% of that gap.

## Optimistic architecture bounds

| Engine | Unlike applications | Favorable assumption | Best remaining requirement | Decision |
| --- | ---: | --- | ---: | --- |
| bytecode | 6 | all transport free (at most 1.80x) | 10.20x | `no-go-register-representation-only` |
| compiled | 5 | largest exact local owner free | 3.60x | `no-go-current-compiled-architecture-mechanism` |

These are upper-bound planning models, not timing claims. They omit replacement,
materialization, translation, code-size, and secondary costs. Failing under these
assumptions closes another small helper, cache, carrier, frame, or register-only
experiment as the next tranche.

## Largest remaining group budgets

| Group | Misses | Excess seconds | Disposition |
| --- | ---: | ---: | --- |
| `bytecode-portable-workload-admission` | 5 | 77.066737 | `closed-no-shared-leaf` |
| `bytecode-text-map` | 10 | 67.899789 | `closed-rejected-candidate` |
| `bytecode-regex` | 6 | 23.984000 | `closed-rejected-candidate` |
| `bytecode-concurrency` | 23 | 17.954105 | `closed-no-shared-leaf` |
| `bytecode-wide-numeric` | 3 | 17.914105 | `closed-rejected-candidate` |
| `bytecode-float-numeric` | 4 | 16.098105 | `closed-rejected-candidate` |
| `bytecode-iterator-control` | 8 | 12.597474 | `closed-no-shared-leaf` |
| `bytecode-byte-output` | 3 | 5.175053 | `closed-no-shared-leaf` |

## Next recommendation

Run **cross-engine-structural-strategy-reconciliation**.

Compare materially different remaining structural routes against the complete target budget before building more local candidates: typed bytecode specialization that removes dynamic semantic work, a lower-level portable VM backend, and further general compiled nominal-ABI simplification. Explicitly exclude completed Go-level region/register executors and the unadmitted native leaf tier.

Why: bytecode contributes most of the measured target deficit, while current
local-owner, register, semantic-region, native-reach, and carrier/consumer
gates admit no implementation candidate. Another isolated helper would repeat
closed work rather than select an architecture capable of changing the target.

Admission gate: Advance one route only when a concrete mechanism is applicable to at least three unlike verifier-backed applications, an optimistic end-to-end model removes at least 25% of target excess in every governing row, and the route is not equivalent to a completed rejection.

Required guards: Preserve bytecode JSON and PiDigits established target guards plus compiled Binary Trees, JSON, and QuickSort guards.

This reconciliation starts with checked target-budget arithmetic and existing
closure evidence. It adds runtime code only if the three-family and target-budget
gates pass. It does not begin WASM work or add named-container/benchmark rules.

## Reproduction

```sh
python3 v12/bench_bytecode_architecture_budget_test.py
python3 v12/bench_compiled_architecture_budget_test.py
python3 v12/bench_cross_engine_architecture_budget_test.py
v12/bench_cross_engine_architecture_budget --check
```
