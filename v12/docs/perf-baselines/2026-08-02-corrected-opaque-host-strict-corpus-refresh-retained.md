# Corrected opaque-host strict corpus refresh retained

Date: 2026-08-02

## Decision

Accept the corrected compiler's complete strict compiled corpus as current for
correctness and interpreter exclusion. Retain no additional compiler, runtime,
interpreter, bytecode VM, canonical-stdlib, benchmark, dependency, language,
or WASM change from this tranche.

All 66 coverage applications built with `--no-fallbacks`. The exact preserved
binaries completed two independently ordered five-run cohorts: 660/660 Able
processes passed their public verifiers with zero failures and zero timeouts.
Fresh Go references completed another 330/330 verifier-backed processes.

The refreshed performance data is descriptive rather than a candidate gate.
Forty-seven rows stayed within the preserved lane's 15% forward/reverse cohort
spread limit. Nineteen noisy rows were rejected, as designed. No optimization
was selected from either set.

## Protocol

- Corrected compiler SHA-256:
  `27fc49d35262317ee4d686bb79f74f310dc30e828132af220ed64de2fe3d6391`.
- Go toolchain: `go1.26.5`.
- CPU pool: `12-15`, resolved through each catalog row's serial or goroutine
  execution contract.
- Memory guard: `GOMEMLIMIT=1GiB`, `GOGC=50`.
- Timed process bound: 55 seconds.
- Build preparation bound: 90 seconds.
- Able samples: two five-run preserved-binary cohorts, forward then reverse.
- Go samples: five fresh processes per application.
- All large build products, Go caches, and transient Go work directories used
  disk-backed `/var/tmp`.

The first two build attempts stopped at Regex Suffix Audit's generated-Go link
under 55- and 60-second preparation bounds. An isolated retry succeeded, and
the coherent final corpus passed under the harness's standard 90-second
untimed build bound. No test or measured application process exceeded one
minute.

During the run, a desktop memory warning came from a separate MarketLab
DuckDB publication refresh. Able remained serial and bounded; its observed
compiler child was about 760 MiB RSS at the checked high-water point, while
the machine retained roughly 41 GiB available memory. No Able process was
OOM-killed, and no Able build artifact used RAM-backed `/tmp`.

## Correctness and dependency result

The two applications that exposed the original opaque-host specialization
defect are now corpus-wide controls:

- Sudoku Masks passed 10/10 preserved-binary runs.
- TapeLang Alphabet passed 10/10 preserved-binary runs.

Every other application also passed 10/10 runs. The exact dependency audit
ran `go list -mod=mod -deps .` against all 66 preserved generated modules:

- 66/66 graphs resolved;
- 65 graphs contained 96 packages;
- Base64 contained 119 packages because of its additional host compression
  dependencies; and
- zero graphs contained the exact package
  `able/interpreter-go/pkg/interpreter`.

The 66 generated trees total 1,877,717,344 bytes. Their executable products
total 882,141,456 bytes and range from 8,500,264 to 22,501,536 bytes.

## Repeated compiled/Go result

The preserved lane accepted 47 rows under its 15% cohort-spread gate and
rejected 19 rows rather than disguising order-sensitive workstation noise.
Among accepted rows, six meet the project target of at least 95% of equivalent
Go performance and five exceed Go:

| Application | Able mean | Go mean | Able / Go | Cohort spread |
| --- | ---: | ---: | ---: | ---: |
| JSON | 0.716 s | 1.6067 s | 0.446x | 5.75% |
| QuickSort | 1.943 s | 2.7157 s | 0.715x | 0.31% |
| Monte Carlo Pi | 0.179 s | 0.2173 s | 0.824x | 5.75% |
| Base64 | 2.467 s | 2.6798 s | 0.921x | 6.27% |
| I Before E | 0.061 s | 0.0626 s | 0.974x | 10.34% |
| Binary Trees | 11.166 s | 11.1497 s | 1.001x | 6.32% |

Monte Carlo Pi's five reference outputs were intentionally nondeterministic
and all passed its authoritative verifier.

Material accepted misses include Fib at 1.084x Go, TapeLang Alphabet at
1.213x, Matrix Multiply at 1.254x, N-body at 2.182x, Sudoku Masks at 2.328x,
Versioned Telemetry Pipeline at 10.574x, and K-Nucleotide at 25.279x. Timing
alone does not establish a shared lowering owner, and the already-closed
three-application profile routes remain closed.

The nineteen rejected rows are Backup Dedup, Pi Digits, Mandelbrot, RMS Norm,
Fixed Width 128, Rational Series, Wide Integer Records, Document Audit, Future
Pipeline, Await Channel Mux, Mutex Await Journal, Regex Stream Audit, Config
Validation Extraction, Array Slice Window, Dependency Plan, Discrete Event
Simulation, Concurrent Policy Callbacks, Concurrent Graph Visitors, and
Sensor Calibration.

The checked-in combined external scoreboard was not overwritten. Its bytecode
rows remain valid, while the dated products below are the current compiled
correctness and repeated-measurement authority. Rejected timing rows remain
unranked rather than being promoted from a contended cohort.

## Verification and evidence

- `bash -n` passed for the preserved compiled, benchmark, and Go-reference
  runners.
- Six focused preserved-report and benchmark phase/stream tests passed.
- Machine checks confirmed 66 complete, verified compiled rows with ten
  samples each.
- Machine checks confirmed 66 complete Go rows with five accepted samples
  each, zero timeouts, and zero failures.
- Removed the exact 14,629,264 KiB task-owned `/var/tmp` workspace after
  publication, including both interrupted build cohorts, the final artifacts,
  and shared cache. Removed the validation-created `v12/__pycache__` as well.
  No task directory remains under `/tmp` or `/var/tmp`.

Evidence products:

- `2026-08-02-corrected-opaque-host-strict-corpus-go-reference.{json,md}`
- `2026-08-02-corrected-opaque-host-strict-corpus-preserved-compiled.{json,md}`
- `2026-08-02-corrected-opaque-host-strict-corpus-refresh-retained.json`

## Next

Revalidate the apparent drift in the established compiled target guards with
a quiet, alternating paired cohort across Binary Trees, Fib, Matrix Multiply,
and Pi Digits before selecting another optimization.

Why: the first three were established native-performance guards and Pi Digits
previously met the target, but this refresh overlapped a separate DuckDB
production workload. Binary Trees still meets; Fib and Matrix Multiply now
miss; Pi Digits was rejected for 25.11% cohort spread. The compiler correction
should not materially alter their hot primitive kernels, so the discrepancy
must be separated into host contention versus a real generated-product
regression.

What it entails: wait for a quiet host preflight, rebuild the four strict
products on disk-backed storage, audit their exact dependencies, and run at
least ten alternating Able/Go verifier pairs using the catalog CPU contracts.
Compare exact generated-tree and binary fingerprints with this record. Only
if a regression repeats should CPU/allocation profiles select one exact
generated-code or runtime owner shared by at least three unlike applications.

Why it matters: these applications are the clearest evidence that primitive
Able computation can remain on native Go carriers. Protecting their target
status prevents a noisy cohort from driving unnecessary compiler work and
prevents a real regression from being hidden before the next native-lowering
optimization.
