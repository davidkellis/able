# Bytecode semantic-runtime M3 live checkpoint no-go

Date: 2026-08-03

## Decision

Complete the restarted M3 checkpoint as a measured no-go. Remove the semantic
executor prototype and disposable measurement command. Do not add a CLI
selector or production dispatch edge. Legacy bytecode remains the only live
bytecode engine and its default behavior is unchanged.

M0, M1, M2, and M2R remain retained under their independent structural gates.
No compiler, legacy runtime, interpreter, stdlib, language, fixture,
dependency, compiled carrier, or WASM behavior changed.

## What the prototype proved

The disposable executor selected one validated semantic instance before
evaluation and ran the complete M2R closure directly over semantic cells,
generation-checked object IDs, and the single semantic heap. It implemented
the admitted scalar, wide-integer, nominal struct, Array kernel-boundary,
initializer, call/frame, control, match, raise, string-interpolation, print,
and scalar-math surfaces without importing or calling `pkg/runtime` or
`pkg/interpreter`.

All 15 semantic measurements passed their external verifier. Each semantic
output was byte-for-byte identical to its paired legacy-bytecode output.
Ordinary conversion crossings were exactly zero. The only host crossings were
the declared print and scalar math capabilities.

This proves the M2R image can drive whole-program execution without a live
compiler/interpreter-style boxing boundary. It does not prove that the current
cell/heap execution representation is competitive.

## Five-pair gate

Measurements were serialized on logical CPU 2. Pair order alternated,
`GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and all build/run artifacts lived under the
disk-backed `/var/tmp/able-v12-semanticruntime-m3-20260803` workspace.

| Application | Semantic mean | Legacy mean | Runtime change | Decision |
|---|---:|---:|---:|---|
| Fixed Width 128 | 17.782s | 7.262s | +144.86% | regress |
| Distance Field | 0.914s | 5.616s | -83.73% | improve |
| Array Slice Window | 0.994s | 0.614s | +61.89% | regress |

Against the faster verified Python/Ruby reference and the 95% performance
target, the governing geometric target ratio moved from 19.4208x to 16.7811x.
Geometric target excess therefore fell 14.33%, clearing the aggregate 10%
bar. Retention still fails because the separate no-governing-regression gate
is mandatory.

The result is not attributable to a live conversion veneer: none existed.
Fixed Width 128 executed 129,668,726 semantic instructions and 11,325,787
semantic calls, performed 33 semantic collections, ended with 151,588 live
objects, and peaked at 485,248 KiB RSS versus 232,424 KiB for legacy bytecode.
Its immutable wide scalars, nominal objects, and general call frames therefore
amplified work inside the new owner. Array Slice Window shows that the current
general nominal/Array call path also does not yet repay its execution cost.
Distance Field demonstrates the opposite boundary: predecoded scalar f64
execution and an explicit scalar host effect can remove most legacy overhead.

## Rollback

The prototype consisted of split `internal/semanticruntime/executor*.go`
files, a governing live-execution test, a disposable `semanticrun` command,
and a reachable-surface audit command. Their hashes are preserved in the
machine-readable record. All were removed after the gate failed.

No semantic executor, `Run`/`Eval`/`Execute`/`Dispatch` method, CLI flag,
selector, reverse production import, or alternate live heap remains. The M1
non-executing-instance and reverse-import guards continue to describe the
retained tree.

## Verification

Passed before rollback:

- complete output parity for Fixed Width 128, Distance Field, and Array Slice
  Window;
- all 15 external semantic verifier runs;
- exactly zero ordinary crossings;
- only declared print/math host crossings; and
- five fixed-affinity serialized pairs per application.

The final retained-tree checks are recorded in the handoff logs. Raw
measurements were removed with the disk-backed workspace after the checked
JSON captured every timing, output identity, gate, and diagnostic count.

## Next recommendation

Complete M3P, a production-neutral predecoded-call/frame and wide-scalar
placement feasibility gate, before attempting another live M3 executor.

Why next: this checkpoint proves that closure and boundary ownership are no
longer the blocker. The remaining regressions occur entirely inside semantic
execution, especially across 11.3 million general calls and heap-backed
wide/nominal values.

What it entails: profile a reconstructed disposable executor on all three
governing programs; quantify predecoded dispatch/frame cost separately from
wide-scalar and escaping nominal allocation; model a general inline-or-arena
wide-scalar placement rule with materialization only at semantic heap escape;
and admit implementation only if the model removes both Fixed Width 128 and
Array Slice Window regressions without weakening Cell identity, tracing,
pre-start fallback, or the nominal-lowering guardrail.

Why it is important: M4 would broaden an executor that has already failed its
first retention gate. M3P instead addresses the measured internal ownership
cost while preserving the central goal—whole Able programs running without
ordinary boxing or legacy-boundary crossings.
