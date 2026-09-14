# Opaque-host specialization retained; three-application owner refresh closed

Date: 2026-08-02

## Decision

Retain one general compiler correctness repair and no performance
optimization.

Fresh strict profiles for TapeLang Alphabet, Sudoku Masks, and N-body found no
material exact generated-code or runtime leaf shared by all three. No
performance candidate entered an A/B cohort.

The initial strict application smoke did expose a correctness defect in two
unlike file-reading applications. Canonical `able.io.unwrap<T>` was not
specialized when `T` was the fully bound opaque primitive `IoHandle`, because
its intentional Go carrier is `runtime.Value`/`any`. Its typed match therefore
tested the unbound `T` and raised `Non-exhaustive match`.

The retained rule permits specialization for a fully bound Able type even
when its host carrier is erased. It also classifies the two opaque host
primitives, `IoHandle` and `ProcHandle`, as concrete Able types. Unresolved
polymorphism remains ineligible. This is a type-identity correction at an
explicit host ABI; it adds no interpreter fallback, named-container rule,
non-primitive nominal special case, or benchmark condition.

## Correctness discovery and repair

The starting compiler had SHA-256
`55c1f581c3c5a5ba0a08df711c4a7f05d65a65b290ddb957ed0f5eddda342695`.
With correct application working directories, its strict TapeLang Alphabet
and Sudoku Masks products both failed with `Non-exhaustive match`. N-body,
which does not open an input handle, passed.

Generated-code inspection and an unoptimized debugger build located the fault
in `main.__able_compiled_fn_unwrap`: the generic body still tested
`ast.Ty("T")` after `fs_open` returned an `IoHandle`. Existing primitive and
nullable-Array unwrap guards passed because those types already had concrete
native carriers and therefore received specializations.

The corrected compiler has SHA-256
`27fc49d35262317ee4d686bb79f74f310dc30e828132af220ed64de2fe3d6391`.
All three regenerated applications:

- pass their public verifiers;
- were built with `--no-fallbacks`;
- have 96 resolved Go dependencies; and
- omit the exact dependency `able/interpreter-go/pkg/interpreter`.

| Application | Corrected binary bytes | Corrected SHA-256 | Change from invalid/old product |
| --- | ---: | --- | ---: |
| TapeLang Alphabet | 13,445,128 | `1601ba2a...77ed` | +5,192 bytes |
| Sudoku Masks | 13,475,856 | `1644865b...d051` | +520 bytes |
| N-body | 13,950,184 | `17231402...218e` | +4,136 bytes |

No timing improvement is claimed for the repair: two baseline applications
were invalid, and the N-body code added only unreachable specialization
material.

## Repeated public-verifier timings

Serial execution used CPU 13, `GOMAXPROCS=1`, `GOGC=50`,
`GOMEMLIMIT=1GiB`, and a 55-second process bound. TapeLang and Sudoku used
five alternating Able/Go pairs. N-body used twenty because its Go reference
is near the launch floor.

| Application | Able mean | Go mean | Able / Go |
| --- | ---: | ---: | ---: |
| TapeLang Alphabet | 3.778 s | 3.074 s | 1.2290x |
| Sudoku Masks | 1.534 s | 0.682 s | 2.2493x |
| N-body | 0.219 s | 0.030 s | 7.3000x |

Every measured output passed the public verifier and reproduced one stable
output hash per application.

## Exact CPU owners

Only the registered Able main phase was profiled. Five TapeLang, ten Sudoku,
and one hundred N-body processes accumulated 18.60, 15.48, and 20.92 seconds
of samples. Five wrapped Go-reference profiles per application accumulated
15.95, 7.38, and 16.55 seconds; the wrappers repeated only the unchanged
reference main when extra work was needed.

| Application | Largest Able owners | Equivalent Go owners |
| --- | --- | --- |
| TapeLang Alphabet | generated `execute` 63.23% flat; `Tape.inc` 28.17%; `Tape.get` 6.29% | direct `execute` 59.25%; native tape get/set/inc/move |
| Sudoku Masks | `find_best_empty` 36.50%; `bit_count` 14.86%; signed divmod 14.60%; checked multiply 13.63%; `square_index` 11.05% | direct `findBestEmpty` 66.26%; `bitCount` 18.70%; `squareIndex` 8.27% |
| N-body | canonical Able `sqrt` 65.82%; generated `advance` 23.18%; `abs` 10.04% | direct native `advance` 97.82% |

The only common cumulative nodes are zero-flat launcher/registration parents.
The exact leaves differ: application-native tape operations, Sudoku search
plus already-closed checked arithmetic, and one numeric stdlib routine. There
is no exact material owner common to all three.

## Exact main allocations

Three lightweight main-phase `MemStats` deltas per Able and Go product were
bit-for-bit stable:

| Application | Able bytes / objects / frees / GC | Go bytes / objects / frees / GC |
| --- | ---: | ---: |
| TapeLang Alphabet | 18,792 / 124 / 2 / 0 | 4,456 / 13 / 0 / 0 |
| Sudoku Masks | 746,056 / 15,099 / 1,003 / 0 | 61,720 / 1,129 / 0 / 0 |
| N-body | 1,288 / 47 / 4 / 0 | 376 / 6 / 1 / 0 |

One `runtime.MemProfileRate=1` shape process per Able application also passed
its verifier. Profile serialization adds known pprof-owned objects, so the
lightweight counters determine totals and the exact profiles determine shape:

- TapeLang has no material hot-loop allocator; application leaves are small
  file/argument/parse operations.
- Sudoku allocates in `board_to_string` (7,600 objects), `parse_board` (4,700
  flat, 5,000 cumulative), `new_masks` (1,000), and `String.bytes` (300).
- N-body has no sustained kernel allocation; its small total is
  argument/output setup.

No material exact allocation leaf repeats in all three. Tiny argument and
file setup sites do not meet the breadth-and-materiality bar.

## Admission matrix

| Candidate | TapeLang | Sudoku | N-body | Disposition |
| --- | --- | --- | --- | --- |
| Generated application operations | tape dispatch/mutation | recursive search | numeric simulation | different application leaves |
| Checked integer arithmetic | absent | material | absent | breadth one; route already closed |
| Canonical `sqrt` | absent | absent | dominant | breadth one |
| Allocation/GC | measurement-level | parse/render | measurement-level | no shared exact descendant |
| Launcher/registration | zero flat | zero flat | zero flat | cumulative parent, not a candidate |

Accordingly, no generated runtime, runtime package, canonical stdlib,
interpreter, bytecode VM, language, dependency, benchmark, fixture, frozen
workspace, or WASM performance change was retained.

## Verification and evidence reconciliation

- Focused opaque-handle unwrap, native-success unwrap, nullable return,
  nullable Array typed-match, and imported/shadowed nullable alias guards
  passed.
- `go test ./cmd/ablec -count=1` passed.
- The complete `./run_all_tests.sh` gate passed in 14:54.03 at 1,833,068 KiB
  peak RSS.
- All 87 bounded compiler batches passed; the maximum was 53.086 seconds.
- The separately isolated canonical expectation test passed in 15.126
  seconds.
- Canonical stdlib passed in tree-walker mode in 20 seconds and bytecode mode
  in 15 seconds.
- The pre-reconciliation selector correctly selected 12 closures for
  `compiler-production` drift. After the full review, all 23 closures and all
  five architecture nodes are current.
- No individual test exceeded one minute.

The machine-readable companion is
`2026-08-02-opaque-host-specialization-three-application-owner-no-go.json`.

## Next

Refresh the complete 66-application strict compiled corpus under the corrected
compiler before selecting another optimization.

Why: this tranche found two current generated products whose public workloads
failed despite the last published scorecard being verifier-backed. The
correction is general, but a whole-corpus rebuild is the only sound way to
prove no other opaque host primitive or generic host-boundary path remains
invalid and to replace stale pre-fix products.

What it entails: regenerate all 66 compiled applications with
`--no-fallbacks`, resolve every final dependency graph, run every public
verifier from its authoritative working directory, and refresh repeated
compiled/Go scorecard measurements for changed products. Preserve exact
failure diagnostics and classify any remaining issue by general type/boundary
mechanism before changing code.

Why it matters: performance selection is meaningful only for correct,
interpreter-free current products. A clean corpus refresh restores that
foundation and keeps the immediate mission focused on native Go carriers and
the fewest semantically required host/runtime crossings.
