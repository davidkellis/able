# Compiled performance mission closure retained

Date: 2026-08-03

## Decision

Close the compiled 95%-of-equivalent-Go performance mission and advance all
eleven compiled performance closures plus the shared cross-family architecture
closure. Move the active performance lane to bytecode Python/Ruby work.

Retain no additional compiler, generated-runtime, runtime, interpreter,
bytecode VM, parser, canonical-stdlib, language, benchmark, dependency,
frozen-workspace, or WASM source change in this tranche. The retained signed
divmod lowering is the compiler under test.

## Broad compiled refresh

The refresh used all 66 portable strict applications, not a sampled subset:

- Go 1.26.5 references: 330/330 verified processes;
- preserved Able cohorts: 660/660 verified processes;
- one complete stencil replacement row: 10/10 verified processes;
- 66/66 strict Able products built before timing;
- zero application timeout or verifier failure; and
- every retained row passed the 15% two-cohort spread ceiling.

The initial Concurrent Stencil Reduction row measured 0.026 and 0.030 seconds,
or 15.38% spread, one 10 ms timer quantum above the fixed 15% ceiling. The
identical complete protocol rerun measured 0.028 seconds in both cohorts. The
reconciled scorecard replaces that entire row; it does not remove individual
samples or relax the threshold.

The current public scorecard uses one complete five-run Able cohort, as
required by the checked publication contract, and remains 9 target meets and
57 misses, with a 3.6292x geometric mean Able/Go ratio. The separate preserved
report retains both cohorts. Eight of eleven rows whose Go reference is at
least 200 ms meet the public target:

| Application | Able (s) | public Go (s) | Able / Go |
| --- | ---: | ---: | ---: |
| Fib | 3.122 | 3.1444 | 0.9929x |
| Binary Trees | 11.080 | 12.7663 | 0.8679x |
| Matrix Multiply | 0.988 | 0.9757 | 1.0126x |
| QuickSort | 1.508 | 2.4865 | 0.6065x |
| Base64 | 2.092 | 2.5653 | 0.8155x |
| JSON | 0.588 | 1.6114 | 0.3649x |
| Monte Carlo Pi | 0.118 | 0.2262 | 0.5217x |
| Pi Digits | 1.068 | 1.2558 | 0.8505x |

Public Sudoku, TapeLang, and Versioned Telemetry remain contract-different
misses. The public scorecard is retained because it is useful comparative
evidence; it is not substituted for the semantics-matched release gate.

## Complete equivalent-Go gate

The isolated Go controls preserve the Able contracts exercised by Fib, Matrix
Multiply, TapeLang Alphabet, Sudoku Masks, Monte Carlo Pi, and Versioned
Telemetry Pipeline. All eight semantic-control packages passed an uncached,
serialized focused test run.

Each application ran six alternating Able/semantic-Go pairs pinned to CPU 11.
Every pair required three consecutive one-second samples at no more than 5%
busy time and 5% I/O wait. No timed application ran during a rejected
preflight. All 72 primary processes passed the authoritative public verifier,
and each application/lane produced one stable output hash.

Five applications retained all six pairs. Telemetry pair 6 was rejected as a
whole because its Able lane extended the six-pair spread to 20.69%. Pairs 1-5
retain 12.27% Able and 12.86% semantic-Go spread and a 0.8423x paired
geometric ratio. A separately quiet replacement pair also passed the target at
0.9522x, so the decision does not depend on removing a failing ratio.

| Application | Accepted pairs | Able geometric mean (s) | semantic Go geometric mean (s) | Able / semantic Go |
| --- | ---: | ---: | ---: | ---: |
| Fib | 6 | 3.4249 | 3.4654 | 0.9883x |
| Matrix Multiply | 6 | 0.9862 | 0.9773 | 1.0091x |
| TapeLang Alphabet | 6 | 3.4818 | 4.3711 | 0.7965x |
| Sudoku Masks | 6 | 0.9353 | 1.3398 | 0.6981x |
| Monte Carlo Pi | 6 | 0.0952 | 0.1642 | 0.5795x |
| Versioned Telemetry Pipeline | 5 | 0.8413 | 0.9989 | 0.8423x |

All six ratios are at or below the required 1.052632x maximum. Compiled Able
therefore reaches at least 95% of equivalent Go performance in every current
sustained semantics-matched row and exceeds equivalent Go in five of six.

## Native/static boundary integrity

`go list -mod=mod -deps .` resolved all 66 preserved generated modules under
Go 1.26.5:

- 66/66 dependency graphs succeeded;
- 65 graphs contain 96 packages and Base64 contains 119; and
- zero graphs contain `able/interpreter-go/pkg/interpreter`.

This verifies the architectural premise directly: these strict applications
do not cross the compiler/interpreter boundary. Their statically typed
primitive and Array hot paths remain native Go carriers; explicit runtime
services and shared nominal encoding remain visible in the public misses.

## Current ownership/profile reconciliation

No new profile collection was required after timing because the retained
signed-divmod tranche already supplied post-change current profiles:

- 252 verifier-backed CPU profiles across Sudoku, Monte Carlo, Telemetry, and
  the Binary Event/Tree Folds negative controls;
- five exact allocation runs per lane with neutral allocation results;
- removal of `__able_divmod_signed` from all three target application bodies;
  and
- non-material Binary Event and Tree Folds effects of 1.92% and 4.30%.

The candidate profiles expose no remaining exact avoidable generated or
runtime owner material in all three unlike target applications. The broader
47-product owner census and this 66-row refresh continue to split residual
cost among runtime-backed maps, required nominal allocation/identity,
host/kernel work, concurrency services, regex, wide arithmetic, and process
floor. Aggregate allocation/GC is not an exact lowering rule.

The prior closure decisions therefore remain valid. No named-container,
non-primitive nominal, application-specific, source-family, measured-count,
execution-context ABI, interpreter-ballast, or WASM route is reopened.

## Evidence reconciliation

The checked ledger selected exactly these compiler-production closures:

- `compiled-architecture-target-budget`;
- `compiled-byte-output`;
- `compiled-concurrency`;
- `compiled-current-control`;
- `compiled-float-numeric`;
- `compiled-iterator-control`;
- `compiled-regex`;
- `compiled-sudoku-quotient`;
- `compiled-target-guards`;
- `compiled-text-map`;
- `compiled-wide-numeric`; and
- `cross-family-architecture-ownership`.

This record and its adjacent products refresh the shared compiler-production
identity for every selected closure. The cross-family closure is reconciled
last: the compiler-only primitive divmod rule has no corresponding bytecode
execution leaf, so it remains `closed-no-shared-leaf`. The ledger advances
atomically only after the scorecard, semantic gate, dependency audit, current
profiles, frontier, and scoreboard all validate.

## Resource safety

All large artifacts lived under the exact disk-backed workspace
`/var/tmp/able-v12-compiled-closure-refresh-20260803.5pC0zR`.
Builds were serialized. Broad builds/timing ran under a user cgroup with
`MemoryMax=6G` and `MemorySwapMax=6G`; semantic controls and dependency checks
used 2 GiB limits. Go work used explicit `GOMEMLIMIT`, `GOGC=50`, and bounded
`GOMAXPROCS`.

Available memory remained about 46 GiB after the measurements. No task process
was killed and no genuine OOM or memory-pressure warning occurred. No
task-owned artifact entered RAM-backed `/tmp`; transient `v12/tmp/perf.*`
directories were removed by their harness. The exact 4,224,632 KiB workspace
is removed after durable publication and verification.

## Next recommendation

Refresh the current bytecode frontier against fresh Python and Ruby references,
then profile at least three unlike sustained bytecode misses and select only
one exact VM/runtime owner material in all three.

Why: compiled Able now satisfies the release-quality equivalent-Go gate, while
the bytecode 95%-of-Python/Ruby mission remains open and its checked public
cohort predates the latest compiler-only work.

What it entails: rebuild verifier-backed bytecode products, take at least five
repeated Python/Ruby and Able measurements with bounded workspaces, separate
process-floor rows from sustained misses, collect repeated VM CPU/allocation
profiles for three unlike sustained applications, and admit a prototype only
for one shared exact VM/runtime mechanism. Preserve tree-walker/bytecode
parity, retain no benchmark-specific rule, and continue to defer WASM.

Why it matters: this moves effort to the remaining unmet project goal and uses
the same broad evidence discipline that made the compiled closure trustworthy.
