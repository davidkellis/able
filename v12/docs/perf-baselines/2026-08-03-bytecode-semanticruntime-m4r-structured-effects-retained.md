# Semantic-runtime M4R structured effects retained

Date: 2026-08-03

## Decision

Retain M4R. The semantic-bytecode whole-instance path now owns structured
effects and cooperative Future, Channel, and Mutex execution without an
ordinary conversion veneer. The formal balanced five-pair gate improved all
four governing applications and reduced their strict interpreter-target
excess by 39.55%.

`semantic-bytecode` remains opt-in and legacy bytecode remains the default.
Unsupported extern or identity-bearing dynamic signatures still select a
fresh legacy instance before evaluation. A failure after semantic selection
does not fall back.

No Able language, canonical stdlib, compiler, legacy interpreter/runtime,
dependency, compiled carrier, named nominal/container, benchmark-specific, or
WASM path changed.

## Retained runtime rules

M4R adds general semantic ABI and runtime machinery:

- pointer-free structured effect request/result records;
- stable generation-checked Future, Channel, and Mutex IDs;
- explicit enumerated roots for host-retained semantic cells;
- deterministic cooperative scheduling, including nested spawn captures;
- await, yield, cancellation, status, value, flush, and pending-task
  operations;
- buffered and rendezvous Channel operations plus Mutex ownership/wakeup;
- deterministic scheduler cleanup with no live host or retained-root leak;
  and
- declared host effects without ordinary semantic/legacy crossings.

Decoded M4C cache hits still enter the sole
`NewInstanceForProgram` constructor and its full preflight. The semantic
program image is frozen once for the instance, and unsupported capability
sets are rejected before mutable semantic state exists.

## Correctness and ownership gates

The consolidated `just bench-semantic-runtime-m4r-check` passed:

- semantic ABI and semantic runtime suites;
- semantic and ownership manifest generators;
- the frozen complete-program closure audit;
- cache key, invalidation, corruption, concurrency, and loader guards;
- CLI pre-start selection and fresh-legacy fallback guards;
- deterministic Future, Mutex, structured-effect, and governing-program
  tests; and
- cold-miss/warm-hit Future CLI parity.

Future Await Race produced `96:96412966:1` on three fresh semantic instances.
Each execution recorded 780 declared host crossings, zero ordinary
crossings, zero live host objects after cleanup, and no host-retained root.
The focused structured-effect/concurrency race test passed in 1.439 seconds.
All relevant files remain below 1,000 lines.

An additional full `go test ./cmd/able` attempt was bounded at 58 seconds. It
was waiting in
`TestTestCommandCompiledDryRunJSONUsesSharedDiscoveryPath` on an unrelated
live Git dependency download. The focused M4R CLI suites passed in
0.9-2.3 seconds; no M4R test timed out.

The semantic identity change correctly invalidated the frozen M2R closure
record. Regenerating and inspecting that record showed two additional
lowered flow functions in Fixed Width and Distance Field and substantially
smaller encoded images; the refreshed record now matches the generator
exactly.

## Cache miss/hit parity

An exact-binary Future check used a fresh disk-backed cache:

| Run | Cache | Preparation | Output |
| --- | --- | ---: | --- |
| cold | miss | 38.707 ms | `96:96412966:1` |
| warm | hit | 2.447 ms | `96:96412966:1` |

Both runs selected semantic bytecode before program evaluation, passed the
external verifier, and matched byte-for-byte.

## Balanced five-pair gate

The exact candidate binary had SHA-256
`d4178c06b8f443782aa54f7c3f7782924c240fb923aca552fdf116c93c744826`.
Runs were serialized on logical CPU 2 with `GOMAXPROCS=2`,
`GOMEMLIMIT=2GiB`, 55-second process timeouts, warm exact-key cache hits, and
a disk-backed `/var/tmp` workspace. The active workstation was not required
to be idle.

Application order rotated, and mode order alternated independently within
each application. Every process passed its external Ruby verifier, and paired
semantic/legacy output matched byte-for-byte.

| Application | Semantic samples | Legacy samples | Semantic mean | Legacy mean | Change |
| --- | --- | --- | ---: | ---: | ---: |
| Fixed Width 128 | 7.142, 6.890, 6.333, 7.216, 7.059 | 8.001, 7.735, 7.418, 7.808, 7.662 | 6.928s | 7.725s | -10.32% |
| Distance Field | 2.178, 1.236, 1.329, 1.326, 1.202 | 5.874, 6.239, 7.021, 6.016, 5.841 | 1.454s | 6.198s | -76.54% |
| Array Slice Window | 1.363, 0.671, 0.644, 0.798, 0.663 | 1.489, 0.694, 0.669, 0.822, 0.747 | 0.828s | 0.884s | -6.37% |
| Future Await Race | 0.163, 0.112, 0.095, 0.108, 0.107 | 0.200, 0.116, 0.105, 0.121, 0.122 | 0.117s | 0.133s | -11.71% |

The geometric semantic/legacy ratio is 0.645782. Against the stricter
95%-of-both Python/Ruby target, summed positive excess fell from 14.1912
seconds to 8.5784 seconds, a 39.55% reduction that clears the 25% M4 gate.
No individual row regressed.

An earlier independent five-pair cohort rotated application order but
accidentally kept one fixed mode order per application. It is not the formal
gate, but all four means also improved by 3.42%-77.68%. Across all ten pairs,
the changes were -10.35%, -77.12%, -5.02%, and -15.84%, so the retention
decision does not depend on one run sequence.

## Next recommendation

Begin M5 with a production-neutral shared-owner tree-walker feasibility
tranche.

Why next: M4R closes the structured-effects and concurrency coverage gate.
The tree-walker is now the next interpreter that still owns a distinct
semantic graph.

What it entails: trace tree-walker values, image IDs, roots, effects, and
continuations against the retained `semanticruntime.Instance`; design a
one-owner adapter-free path; prove that no instance can contain both legacy
and semantic identity roots; and run shared fixture plus broad stdlib parity
before selecting a live path.

Why it matters: eliminating cross-engine graph conversion is required for one
canonical semantic owner and for safe M6 default cutover or later backend
admission. It also advances the immediate goal directly: lower Able semantics
once and avoid boxing or conversion at interpreter boundaries.
