# Bytecode semantic-runtime M3P placement feasibility authorized

Date: 2026-08-03

## Decision

M3P passes as a production-neutral feasibility gate. Authorize M3R to
implement and re-gate the general predecoded call/frame and transient
wide-scalar placement rules. Retain no executor, selector, CLI flag, or live
dispatch from this tranche.

This is authorization to implement a production-safe version, not
authorization to cut over the default bytecode engine. Legacy bytecode remains
the sole live/default engine. M0-M2R remain retained.

## Exact reconstruction and profile

The removed M3 executor was recovered from the local session record into a
disk-backed workspace. All ten recovered source files matched the hashes in
the M3 no-go record. A Go overlay made those files visible to disposable
builds without adding them to the repository.

The baseline profiles separated two general costs:

- Fixed Width 128 allocated 11.26 GiB. `NewFields` plus field cloning owned
  5.57 GiB, per-frame root opening owned 1.43 GiB, `runCode` owned 1.98 GiB,
  and argument gathering owned 0.35 GiB.
- Array Slice Window allocated 588.62 MiB. `runCode`, per-frame root opening,
  and argument gathering owned 240.54, 174.03, and 113.50 MiB respectively.
- Distance Field remained the scalar-control case: it made one Able call,
  allocated about 44.55 MiB including load/lowering, and had no repeated frame
  or nominal allocation owner.

The frame-only model used per-code frame pools, reusable argument slots, and
one enumerated execution root refreshed before semantic collection. The quick
Array replay fell from about 0.99s to 0.66s. Fixed fell from the profiled
21.54s to 16.51s but still retained its wide-value cost.

## General placement model

The combined disposable model added:

1. predecoded operator, type, package, capability, and call-dispatch metadata;
2. direct function-code indexing and per-code reusable frames;
3. one collection-visible root covering every active frame;
4. generation-checked 65,536-value wide-scalar slabs reused only when no
   active register references the slab; and
5. semantic-heap materialization only when a wide primitive escapes into a
   nominal object, Array, global, or host-visible representation.

The model is primitive-general. It has no application, benchmark, Array,
stdlib-container, or other non-primitive nominal lowering rule. Nominal
objects continue through the shared semantic heap and retain their ordinary
identity and tracing.

The disposable model used a private reserved cell marker to exercise the
placement upper bound. That marker is not a retained ABI proposal. M3R must
use an explicit executor-private register representation or separately
reviewed canonical cell encoding, prove stale-generation rejection, and
materialize before every semantic heap/root/host escape.

Fixed Width 128 created 13,430,598 transient wide values, materialized only
four, performed 204 cheap slab rotations, and never needed more than two
slabs (131,072 slots). It still allocated 2,220,968 nominal objects and
1,000,009 other semantic objects. Array created no wide values and continued
through the general nominal/Array heap path. Distance created three wide
values and materialized two.

## Five-pair gate

Measurements were serialized on logical CPU 2 with alternating pair order,
`GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a disk-backed
`/var/tmp/able-v12-semanticruntime-m3p-20260803` workspace. Every candidate
output passed its external verifier and was byte-identical to its paired
legacy-bytecode output.

| Application | Candidate samples | Legacy samples | Candidate mean | Legacy mean | Change |
|---|---|---|---:|---:|---:|
| Fixed Width 128 | 7.15, 6.41, 6.60, 6.22, 6.60 | 11.62, 7.62, 7.64, 8.28, 7.66 | 6.596s | 8.564s | -22.98% |
| Distance Field | 1.08, 1.04, 1.05, 1.02, 1.69 | 5.78, 5.93, 6.75, 5.89, 8.74 | 1.176s | 6.618s | -82.23% |
| Array Slice Window | 0.57, 0.59, 0.61, 0.57, 0.58 | 0.67, 0.63, 0.99, 0.74, 0.79 | 0.584s | 0.764s | -23.56% |

The paired geometric candidate/legacy ratios are 0.7804, 0.1764, and 0.7739.
The candidate also beats the quieter M3 legacy means of 7.262s, 5.616s, and
0.614s by 9.17%, 79.06%, and 4.89%. The result therefore does not depend on
the high contemporaneous legacy samples.

Final allocation profiles measured 2,006.10 MiB for Fixed, 41.27 MiB for
Distance, and 65.27 MiB for Array. Relative to the exact M3 reconstructed
profiles, these changes are -82.60%, -7.37%, and -88.91%.

The remaining resource caveat is explicit: the unprofiled Fixed probe peaked
at 300,332 KiB, 29.22% above the M3 legacy peak of 232,424 KiB, although it is
well below the failed semantic executor's 485,248 KiB. M3R must close this
memory gap while retaining the timing and allocation improvements.

## Retained state and rollback

No production source was changed by the model. The overlay, reconstructed
executor, profiling command, binaries, profiles, outputs, and raw timing files
were disposable. The checked JSON preserves timings, counters, hashes, gates,
and limitations before workspace removal.

The retained repository still has no semantic `Execute`, `Run`, `Eval`, or
`Dispatch` entry point; no production import of the legacy runtime or
interpreter; and no semantic selector. The existing M1 non-executing-instance
and reverse-import guards remain authoritative.

## Next recommendation

Complete M3R, the retained predecoded-frame and transient-wide-register
checkpoint.

Why next: M3P is the first general model that removes both M3 governing
regressions while preserving zero ordinary crossings. It also identifies
exactly where the production model must be stricter: canonical register
encoding, enumerated roots, escape materialization, and Fixed memory parity.

What it entails: implement the predecoded instruction/function tables,
per-code frame reuse, consolidated frame-root refresh, and an
executor-private generation-checked wide register arena; add stale-handle,
escape, collection, identity, and pre-start-fallback tests; keep legacy
bytecode default; then repeat all five verifier-backed pairs and require no
timing regression plus Fixed peak RSS at or below legacy.

Why it is important: M4 adds effects, dynamic boundaries, and concurrency.
Those features must build on a retained execution owner that is both
zero-crossing and resource-competitive, not on a disposable representation or
an ABI shortcut.
