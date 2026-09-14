# Bytecode semantic-runtime M4 no-go

Date: 2026-08-03

## Decision

Do not retain M4. The structured-effect and concurrency candidate passed its
correctness, ownership, leak, crossing, aggregate-excess, and three
synchronous timing rows, but Future Await Race regressed 10.71%. The M4 gate
requires no governing row regression.

All M4 implementation and its later admission/scheduler optimizations were
removed. M0-M3R remain retained, `semantic-bytecode` remains opt-in and
synchronous, and legacy bytecode remains the default and the pre-start choice
for concurrency or identity-bearing effects.

No Able language, canonical stdlib, compiler, legacy interpreter/runtime,
dependency, compiled carrier, or WASM path changed.

## Candidate scope

The rejected implementation provided:

- pointer-free structured effect request/result records;
- stable generation-checked host IDs and enumerated retained roots;
- deterministic cooperative Future, Channel, and Mutex scheduling;
- nested spawn-flow images with explicit captured registers;
- Future await/status/value/cancel/yield/flush operations;
- zero ordinary semantic/legacy crossings; and
- deterministic cleanup with no live host or retained-root leak.

The general follow-up candidates were lazy scheduler construction, a
monotonic ready-queue cursor, a defensive in-memory frozen program clone,
single-pass call/feature census, and consolidated validation. A proposed
second ownership-transfer instance constructor was rejected immediately by
the sole-constructor architectural guard.

## Correctness gate

The candidate passed:

- deterministic Future Await Race output across repeated executors;
- cancellation, status, await, mutex, host-ID, cleanup, and leak guards;
- the original three governing executors unchanged;
- exact `96:96412966:1` Future Await Race output;
- all four external application verifiers;
- byte-identical paired semantic/legacy output;
- zero ordinary crossings; and
- the focused and complete semantic ABI/runtime suites below one minute.

Future Await Race recorded 780 declared host crossings and zero live hosts
after each execution. Unsupported higher-order mutex/channel programs still
rejected before instance start rather than crossing into legacy execution.

## Final five-pair production gate

The exact candidate binary had SHA-256
`18b2947b392e5fd905c6c439f941caadec69a6d21b45ab9fdad42ac91578b8ce`.
Runs were serialized with alternating order on logical CPU 2,
`GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, 55-second per-process timeouts, and a
disk-backed `/var/tmp` workspace. The active workstation was not required to
be idle.

| Application | Semantic samples | Legacy samples | Semantic mean | Legacy mean | Change |
|---|---|---|---:|---:|---:|
| Fixed Width 128 | 9.41, 7.36, 8.00, 8.69, 7.66 | 8.58, 8.40, 9.64, 9.55, 8.17 | 8.224s | 8.868s | -7.26% |
| Distance Field | 1.45, 1.26, 1.45, 1.41, 1.26 | 6.55, 6.50, 6.30, 6.05, 5.63 | 1.366s | 6.206s | -77.99% |
| Array Slice Window | 0.68, 0.72, 0.66, 0.68, 0.71 | 0.68, 0.68, 0.71, 0.71, 0.68 | 0.690s | 0.692s | -0.29% |
| Future Await Race | 0.12, 0.11, 0.16, 0.11, 0.12 | 0.11, 0.10, 0.11, 0.12, 0.12 | 0.124s | 0.112s | **+10.71%** |

The geometric semantic/legacy ratio was 0.688987. Against the stricter
95%-of-both-interpreters target, additive governing-cohort excess fell
36.18%, clearing the 25% aggregate gate. The independent Future row still
failed.

An additional ten-pair confirmation on the same exact candidate averaged
0.111s semantic versus 0.107s legacy. Earlier intermediate candidates also
failed a 20-pair confirmation. The regression is therefore not dismissed as
one five-pair workstation fluctuation.

## Profile decision

Merged profiles showed that semantic Future execution was competitive; the
remaining short-row deficit came from production admission:

- whole-program lowering and repeated AST coverage work;
- program validation and canonical encoding; and
- instance/executor image preparation.

Removing JSON decode, duplicate AST census, duplicate validation, eager
scheduler allocation, and repeated completed-task scans narrowed intermediate
gaps but did not clear the final row. A bypass constructor would have weakened
the single preflight authority and was rejected.

## Restored state

The M4 patch sequence was reversed from its transaction-local session record,
M4-only files were removed, and generated manifests were rebuilt from M3R
sources. `just bench-semantic-runtime-m3r-check` passes, including:

- generator and ownership checks;
- semantic ABI/runtime suites;
- focused CLI selection/typecheck/fresh-fallback guards; and
- the frozen M2R whole-program closure audit.

The rebuilt M3R binary has SHA-256
`0420a4285e99cf26f6cb03390280c229dc0f74d2b03bb990486d8e4d85f7d084`,
not the historical performance binary hash. The rollback/gofmt cycle changed
source formatting and therefore Go line tables; semantic identities, closure
artifacts, generated manifests, and all retained guards match. No performance
claim is based on the rebuilt hash.

## Next recommendation

Complete a production-neutral M4P image-preparation feasibility tranche.

Why next: the M4 execution owner was broadly faster and correct, but the
mandatory short concurrency row exposed semantic admission as the remaining
cost. Re-adding scheduler opcodes before solving that placement cost would
repeat the failed gate.

What it entails: measure loader, typecheck, lowering, validation, freeze, and
executor-preparation phases across at least Fixed Width 128, Distance Field,
Array Slice Window, and Future Await Race; design one immutable prevalidated
image handoff or cache that preserves the sole instance constructor and exact
source/dependency invalidation; and model five-pair production results without
selecting M4 at runtime.

Why it is important: M4 cannot expand zero-crossing coverage unless admission
cost is low enough for both sustained and process-floor applications.
Production-neutral evidence prevents another live implementation from
weakening ownership or failing the same Future row.
