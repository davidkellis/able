# Guarded integer reductions

The JVM lowerer now guards plain i64 additions in structurally bounded while
loops. The change follows the preceding pinned diagnostic: stable dynamic
transport disappeared from the hot loop, while checked accumulation remained.
It uses ordinary source/storage facts and runtime value guards. No container,
function name, benchmark input or expected result selects the optimization.

## Prefix-safety proof

The candidate is a direct body statement `sum = sum + term` with private i64
storage. A private i64 counter advances by exactly one under a strict bound
that is constant or a private, invariant i64 local. Each selected accumulator
has exactly one write per iteration. The compiler rejects captured/global
storage, bound changes, extra counter/accumulator writes, nested loops,
continue paths and closure/generator/spawn creation within the body.

Before the loop, a private flag records whether:

- the counter starts at or above zero;
- the bound is at most 2^30;
- the initial sum lies in [-2^62, 2^62-1].

The counter proof permits at most 2^30 accumulator updates. If every term lies
in [-2^32, 2^32-1], every mathematical prefix sum lies in i64:

`-2^62 + 2^30 * (-2^32) = -2^63`

`(2^62-1) + 2^30 * (2^32-1) = 2^63-2^30-1`

These constants follow the signed range proof. They do not encode observed
arguments or a workload's expected result. Early exits only reduce the number
of updates. The existing unit-counter proof remains separate; the reduction
proof additionally requires an invariant bound and excludes continue paths.

## Exact fallback and evaluation order

Both operands evaluate once in source order. The already-produced term is
saved in a compiler local. When the flag is true and the term fits its range,
ordinary JVM addition is exact by the prefix proof. Otherwise the flag becomes
false and that same addition executes `Math.addExact`; all remaining additions
in this invocation retain checked arithmetic. Failed initial guards use the
checked path immediately.

This preserves the original overflow point, earlier term effects, skipped
later effects on error, and successful assignment results. Calls retain their
side effects and redefinition behavior: the guard observes each actual return
value. Captured storage is excluded so another callback cannot invalidate a
private accumulator/counter/bound proof. Existing cancellation/scheduler
instrumentation remains in place.

Flag/term locals are allocated during scanning, before scratch and frame
layout is fixed. The active proof map is scoped to the loop and reset on a
new function scan. Operand-stack prefixes survive both arithmetic paths.
The JVM may fold these guards and optimize the ordinary reduction when its
own inlined graph proves the ranges; the language safety proof does not rely
on profiling, purity of a called function, or speculative target stability.

## Verification

Proof-boundary tests cover changed/captured/global bindings, extra and nested
writes, destructuring, nested loops, continue, direction/step and closure
barriers. Independent big-integer calculations check extreme prefix bounds.
Runtime checks cover both overflow directions, first-invalid-term fallback,
initial-range rejection, effects, captures, empty loops, independent
accumulators and loops, valued loops and an existing operand-stack prefix.

A dynamic test warms a reduction, replaces its target, then redefines it again
from inside the first call. The next out-of-range return must take the checked
path and raise before the later body effect. Restoring a normal target recovers.

All three checked CLIs agree on identical sources for these examples. Reference
checking exposed an existing Go checker gap: an empty OverflowError struct
pattern is rejected against Error even with canonical imports, while the
equivalent `_:OverflowError` pattern succeeds. The examples retain the concrete
error-type check with that typed form. Early source-construction, parser and
standalone-import-helper test failures are retained; final checks use valid
source and the source-package compiler where imports are required.

Final focused checks pass in 6.877s and the full JVM short suite passes in
188.849s. Vet passes. Conformance stays 349/394 ported and 341/394 compiler-only,
with every preceding input/pass preserved and no compiler panic. Reference and
canonical library sources remain unchanged. The fresh root wrapper retains
its performance-ledger failure; it is not a successful repository-wide gate.

## Performance and remaining work

Initial separate warmed probes take 0.130776x Go for typed u32 transport and
0.141104x for u128 transport. Those diagnostic probes use the pre-reset compiler
build and replace no primary result. The complete fresh window retains all
55 previous workloads, comparison inputs, flags, oracles and budgets.

Nominal/erased dynamic values, nil/unit, general inference/contextual arguments,
overloads, untyped rebinding, concurrency observables, conformance failures and
the 227-heading normative review remain open. The indexed-write result decision
is pending. Full v12 and universal warmed 1.02x native Go remain unmet.

Final ratios, raw records and the frozen source/artifact manifest:
`../docs/perf-baselines/2026-10-28-graal-guarded-integer-reductions.md`.

## Decoded final JIT diagnostic

A separate pinned diagnostic on the accepted compiler extracts every byte of
the final specialized method: 477 bytes, decoded with objdump. Its main
accumulation uses AVX-512 packed i64 additions (`vpaddq`) with a scalar
remainder. The vector backedge has no dynamic call, carrier allocation or
per-addition overflow branch. Safepoint polling remains between bounded
chunks. This explains what Graal generated for this concrete pilot on this
machine; the emitted JVM bytecode contains no CPU-specific instructions.

All 200 diagnostic warmup and five timed checksums match. Installation has
its own phase and remains separate. The first decoder assertion mistakenly
included that phase; filtering was corrected against the same raw run, with
no timing rerun. This instrumented diagnostic replaces no acceptance sample
and establishes neither general application parity nor portable speed.
The command, raw JIT print, contiguous bytes, decoded instructions and
observations are retained under `able-graal-checked-reductions-jit-*`.

## Final checkpoint

Compiler SHA-256: `a6ffd5d01166f8763f17b5aeb816f20cc3de655ff7ed3913562bef9de8911578`. The quiet window passes 46/55 means,
with 9 misses, no benchmark failure and all 118,000 warmup / 104,000 timed
checksums valid. Every preceding comparison input is unchanged; 13
pass/miss classifications change. Typed u32 and u128 pilots average
0.130697x and 0.145351x Go. Identity-work
elimination is allowed by these concrete sources; this does not establish
general application parity or wide-arithmetic throughput. Raw records,
matching compiler/reference rebuilds and immutable source/dependency snapshots
are bound by the linked source manifest. Full v12 and universal 1.02 remain unmet.
