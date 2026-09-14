# Concurrent Tree Folds semantic control and third helper witness: admitted

Date: 2026-08-03

## Decision

Concurrent Tree Folds is the third unlike, semantics-aligned application with
a material generated checked-arithmetic residual. Admit a general
primitive checked signed-arithmetic lowering experiment.

This admission is not a retained production optimization. This tranche makes
no compiler, generated-runtime, interpreter, bytecode VM, canonical-stdlib,
language, dependency, benchmark, frozen-workspace, or WASM production change.
The retained additions are the isolated semantic control, its focused tests,
and this evidence.

The three-witness state is:

| Application | Generated checked-helper CPU | Generated/semantic residual |
| --- | ---: | ---: |
| Versioned Telemetry Pipeline | 53.87% | 1.9511x accepted wall time |
| Binary Event Log | 31.49% | 2.1633x accepted wall time |
| Concurrent Tree Folds | 41.64% | 2.5660x geometric CPU-sample ratio |

Concurrent Event Routing remains the negative control at 2.13% helper CPU.
That contrast is why the admitted direction is a general primitive rule to be
tested across the three positive witnesses, not a concurrency, Future,
nominal, or named-structure rule.

## Semantic control

The isolated control under
`v12/tools/semantic-go-controls/concurrent_tree_folds/` preserves:

- checked `i32` and `i64` addition, subtraction, multiplication, overflow
  control, and Euclidean remainder;
- native Go slice Array carriers with Able capacity and signed-bounds
  behavior;
- pointer-backed `TreeNode`, `FoldState`, `FoldStep`, `FoldReport`, and
  algebra nominals;
- fresh nominal identity at source construction points;
- `FoldAlgebra` interface dispatch and captured weight/prune callables;
- four goroutine-backed Future computations with close-based publication and
  memoized `value()` reads;
- deterministic post-Future aggregation and exact default/profile argument
  behavior.

Focused tests cover fixed-width overflow, Euclidean remainder, Array bounds,
fresh fold-state identity, Future publication/memoization, exact default
output, and inert/active profiler behavior. The package completes in 0.003
seconds. The public verifier accepts the strict Able, semantic Go, and public
Go binaries.

Go reports every semantic checked arithmetic body as inlineable and confirms
inlining at application call sites. The control deliberately allocates fresh
fold-state nominals. Generated Able already applies its general ownership
optimization and reuses an unaliased state allocation; this makes the
semantic CPU comparison conservative.

## Strict artifact and boundary integrity

The strict product was rebuilt with `--no-fallbacks` under serialized memory
caps. It resolves 96 packages and does not depend on
`able/interpreter-go/pkg/interpreter`.

| Artifact | SHA-256 | Bytes |
| --- | --- | ---: |
| Strict generated binary | `ea03d5610e8147c5c709d225c2ccf6dca00281927ef343465307dd5a89a164b5` | 12,788,912 |
| Generated `compiled.go` | `0c39b58140490faafe9a3a97ec97dd92345b9b172c04fba8ac9c387c62d982b9` | 4,234,652 |
| Semantic Go binary | `caaee74884fa8ac528e298bf4d44ce4beb9357377fb77135146358a4f819b6f7` | 3,565,841 |
| Public Go binary | `3d59910a9ba2a35296eb4f72d8161a27d7cff81217e6a0e27c3e4982c76b7358` | 2,452,669 |

All three lanes produce output hash
`ea4c3694c769a63e64e13afa98ee33a5a2edcd8d1ec0cd821c01bb257b2166d7`.
The Able and semantic `--profile` lanes also match exactly, with output hash
`774d282b0e482560db859c2324bf349ddba54f1480f61661194336275d2352e1`.
The Able source hash is
`521a80923670cdbf78d12110adb8e7b8fc4aa540ac1aea39133f029aa6b2e321`;
the public Go source hash is
`d3529a8d32b897661b0246b2d3a4c200efea2a4b9938e958e6cf3761d1b07cbe`.

The generated product uses native `[]*TreeNode` and `[]int64` carriers,
pointer-backed static nominals, direct concrete `FoldAlgebra` adapters, and
compiled Future tasks. No interpreter or `runtime.Value` boundary is in the
hot fold.

## Repeated aggregate CPU profiles

The default verifier workload is too short for defensible single-process wall
timing. No benchmark argument or work count was changed, and no launch-floor
timing result is claimed.

Instead, 1,500 alternating generated/semantic pairs were pinned to CPU 15
with `GOMAXPROCS=1`. Every one of the 3,000 profiled executions passed the
public verifier. Profiles cover only the generated main phase and the
equivalent semantic calculation.

Three independent 500-pair cohorts repeat the residual:

| Cohort | Generated samples | Semantic samples | Generated/semantic |
| --- | ---: | ---: | ---: |
| 1 | 1.15 s | 0.36 s | 3.1944x |
| 2 | 1.02 s | 0.40 s | 2.5500x |
| 3 | 1.12 s | 0.54 s | 2.0741x |
| Geometric mean | — | — | **2.5660x** |
| Merged | 3.29 s | 1.30 s | **2.5308x** |

The merged generated checked-helper owners are:

| Owner | Flat CPU | Generated share |
| --- | ---: | ---: |
| Checked multiply | 0.83 s | 25.23% |
| Checked add | 0.35 s | 10.64% |
| Signed divmod | 0.17 s | 5.17% |
| Checked subtract | 0.02 s | 0.61% |
| Combined | **1.37 s** | **41.64%** |

The semantic helper frames total 0.45 sampled seconds: checked multiply 0.19
seconds, Euclidean remainder 0.20 seconds, and checked add 0.06 seconds. The
generated helper family therefore costs about three times as much in
absolute samples. Its 0.92-second excess explains a material part of the
1.99-second generated/semantic gap.

Merged profile hashes are:

- generated:
  `944e084bbc8e5ab9937221115d8b0b0d9b6ae29e45b2fc0999a1d30251450350`;
- semantic:
  `b6eaf7019fdd86380fc6d99e69644328e3b936fb020dd80c844be84d6594c55f`.

## Allocation differential

Five alternating lightweight main-phase allocation measurements per lane are
stable:

| Measure | Generated Able mean | Semantic Go mean | Generated/semantic |
| --- | ---: | ---: | ---: |
| Allocated bytes | 538,888.0 | 922,344.0 | 0.5843x |
| Allocations | 16,598.4 | 24,648.0 | 0.6734x |
| GC count | 0.0 | 0.0 | — |

Generated Able's lower allocation counts reflect the already-retained general
owned-state reuse. The generated CPU miss therefore cannot be attributed to
extra nominal allocation, GC, boxing, or an interpreter transition.

## Safety and cleanup

All build, profile, and merge artifacts stayed under the disk-backed workspace
`/var/tmp/able-v12-tree-fold-semantic-20260803.Cx5h2M`; none entered the
RAM-backed `/tmp`. Builds were serialized with `GOMEMLIMIT=1GiB` and
`GOMAXPROCS=1`; the strict compiler build also used `GOGC=50`. Build cgroups
were capped at 3 or 6 GiB, and profile collection and merging were capped at
4 GiB. No task process was killed and no memory warning occurred.

After validating this record, the logs, and the plan, the exact 278,848 KiB
task workspace was removed. Its path no longer exists and the deletion is not
recoverable.

## Next

Prototype a general compiler lowering for statically typed checked signed
primitive addition and multiplication that exposes an inlineable success path
and moves overflow/control construction to a cold path.

Why: Telemetry, Binary Event, and Tree Folds are three unlike,
semantics-aligned applications with material cost in the same out-of-line
checked helper family. This is the first evidence set broad enough to reopen
the route.

What it entails: preserve every signed width's overflow behavior, exact source
control metadata, Euclidean arithmetic, and existing dynamic fallbacks; add
focused overflow and generated-shape guards; then run at least five balanced
baseline/candidate/reference verifier pairs for all three applications.
Measure CPU, allocation, compile time, generated size, and binary size. Revert
the candidate if the cross-program bar is not met.

Why it matters: this targets native primitive lowering without weakening Able
semantics or introducing application, benchmark, container, nominal, or
compiler/interpreter-boundary special cases. It is the clearest current path
toward matching native Go execution.
