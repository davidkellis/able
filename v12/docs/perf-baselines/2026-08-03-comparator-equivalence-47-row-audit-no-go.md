# Stable strict comparator-equivalence audit: no-go

Date: 2026-08-03

## Decision

Close the 47-row comparator audit with no compiler, generated-runtime,
interpreter, bytecode VM, canonical-stdlib, language, dependency, benchmark,
frozen-workspace, or WASM production change.

The stable corpus contains ten sustained public-Go references, 26 rows jointly
dominated by the empirical process floor, and eleven short non-floor rows.
Five sustained rows miss the public 95%-of-Go target. Semantics-matched Go
controls now exist for all five:

| Application | Able / public Go | Able / semantic Go | Equivalent-Go target |
| --- | ---: | ---: | --- |
| Fib | 1.0838x | 0.9783x | pass |
| Matrix Multiply | 1.2536x | 1.0441x | pass |
| Sudoku Masks | 2.3279x | 1.0441x | pass |
| TapeLang Alphabet | 1.2130x | 0.7928x | pass |
| Versioned Telemetry Pipeline | 10.5737x | 1.9511x | miss |

Only Versioned Telemetry retains a material semantics-aligned residual. One
application cannot clear the required three-unlike-sustained-application
breadth gate, so no production candidate was admitted.

## Classification rules

The audit uses the 47 promotion-eligible rows in the corrected 2026-08-02
strict corpus. It retains every public Go implementation as a useful reference
but no longer treats successful output alone as proof of semantic equivalence.

- A row is **sustained** when the public Go mean is at least 0.200 seconds.
  This leaves enough measured application work to make a precise ratio useful.
- A non-sustained row is **empirical-floor-dominated** when Able is no more
  than twice the 0.037-second minimum Able process and Go is no more than twice
  the 0.0044-second minimum Go process.
- Every other non-sustained row is **short non-floor**. These rows can expose
  large directional gaps, but their existing inputs do not qualify a precise
  production-candidate ratio.
- The public reference is contract-different when the Able source exercises
  checked fixed-width arithmetic, Array length/capacity/bounds behavior, or
  explicit failure/control behavior and the Go source uses the corresponding
  unchecked machine arithmetic, native slice/array, or direct
  bool/error/panic/exit contract.
- A semantic control is required only for a sustained public-target miss.
  Sustained rows already meeting the stricter public comparator need no
  additional control to establish target success.

The adjacent JSON records all 47 source paths and hashes, timings, duration
classes, source features, three semantic-axis classifications, and control
dispositions.

## Complete duration ledger

The ten sustained rows are Fib, Binary Trees, Matrix Multiply, QuickSort,
Sudoku Masks, Base64, JSON, Monte Carlo Pi, TapeLang Alphabet, and Versioned
Telemetry Pipeline. Five already meet the target against public Go: Binary
Trees, QuickSort, Base64, JSON, and Monte Carlo Pi.

The 26 jointly floor-dominated rows are Word Frequency, Lexical Rollup,
Channel Rollup, Future Await Race, Mutex Ledger, Mutex Work Queue, Regex
Suffix Audit, Regex Set Audit, Log Routing Redaction, Option/Result Config,
Concurrent Text Index, Dependency Wave Validation, Concurrent Event Routing,
Concurrent Document Pipeline, Concurrent Stencil Reduction, Concurrent Signal
Dispatch, Concurrent Transform Chain, Concurrent Audio Voices, Concurrent
Packet Codecs, Concurrent Scene Tiles, Concurrent Tree Folds, Concurrent State
Machines, Concurrent Stateful Pipeline, Manifest Normalization, Transaction
Ledger Audit, and Generic Slot Buffer.

The eleven short non-floor rows are I Before E, Binary Event Log, Reverse
Complement, K-Nucleotide, N-Body, Distance Field, FASTA Generation, Unicode
Scalar Pipeline, Inventory Reconciliation, Validated Job Pipeline, and Policy
Record Dispatch.

This classification does not declare the short rows fast. It says their
current public-reference duration is too short for a precise 95% retention
decision without workload amplification and another verifier-backed protocol.

## New semantic controls

The diagnostic controls remain isolated under
`v12/tools/semantic-go-controls/`; the canonical benchmark sources, arguments,
inputs, and verifiers were not changed.

### TapeLang Alphabet

The control preserves checked `i32` instruction-pointer, tape-pointer, and
counter arithmetic; length-zero/capacity-based Array construction; default
zero reads; ignored out-of-range writes; pop behavior; explicit wrapping
integer-to-byte conversion; and filesystem/output failure propagation.

Focused tests cover overflow, kernel slot behavior, and a small program.

### Sudoku Masks

The control preserves checked `i32` addition, subtraction, multiplication,
and shifts; nested Array construction and signed bounds behavior; recursive
failure propagation; and source-shaped repeated result-string construction.

Focused tests cover arithmetic failures, bounds failures, parsing, and a known
solution.

### Versioned Telemetry Pipeline

The control preserves checked `i32` and `i64` arithmetic; one pointer allocation
per accepted nominal `Sample`; pointer identity; native Array operations;
policy and readable-window interfaces; the sample iterator boundary;
Option-like reads; Result-like calibration failures; and the complete output
contract.

Focused tests cover checked arithmetic, window behavior, and the exact short
workload output.

An uncached, serialized `go test -count=1 ./...` completed in 0.651 seconds.
All five semantic-control packages passed; the largest package test took
0.012 seconds.

## Product integrity

TapeLang, Sudoku, and Versioned Telemetry were rebuilt with
`--no-fallbacks`. All nine fresh Able/public-Go/semantic-Go artifact smokes
passed the authoritative public verifiers.

Each generated Able module resolves exactly 96 dependencies and omits
`able/interpreter-go/pkg/interpreter`. The adjacent JSON retains the binary
hashes and sizes. No measured application crossed a compiler/interpreter
boundary.

## Balanced measurement

The harness pinned every measured process to CPU 15 with `GOMAXPROCS=1`.
Before each application cohort, CPU 15 had to pass three consecutive one-second
samples with at most 5% busy time and 5% I/O wait. The workstation was
naturally busy: passing cohorts required between one and 77 preflight attempts.
No application process ran during a failed preflight.

Six Latin-square orders gave every lane every timing position twice. One
replacement cohort was added for Sudoku and two for Versioned Telemetry. All
63 timed processes completed within 55 seconds, passed their public verifier,
and produced a single stable output hash per application.

The established 15% lane-spread screen rejects whole cohorts only and requires
at least five accepted cohorts:

| Application | Accepted rounds | Rejected rounds |
| --- | --- | --- |
| TapeLang Alphabet | 1, 2, 3, 4, 5 | 6 |
| Sudoku Masks | 1, 3, 4, 6, 7 | 2, 5 |
| Versioned Telemetry Pipeline | 2, 4, 6, 7, 8 | 1, 3, 5 |

| Application / lane | Geometric mean | Spread |
| --- | ---: | ---: |
| TapeLang Able | 3.847403 s | 12.75% |
| TapeLang semantic Go | 4.852730 s | 10.54% |
| TapeLang public Go | 3.013423 s | 10.54% |
| Sudoku Able | 1.562782 s | 7.87% |
| Sudoku semantic Go | 1.496766 s | 5.95% |
| Sudoku public Go | 0.723451 s | 14.65% |
| Versioned Telemetry Able | 2.202808 s | 10.68% |
| Versioned Telemetry semantic Go | 1.129029 s | 10.23% |
| Versioned Telemetry public Go | 0.216789 s | 13.04% |

These are geometric means of same-cohort ratios:

| Application | Able / semantic Go | Able / public Go | Semantic / public Go |
| --- | ---: | ---: | ---: |
| TapeLang Alphabet | 0.792833x | 1.276755x | 1.610371x |
| Sudoku Masks | 1.044106x | 2.160178x | 2.068927x |
| Versioned Telemetry Pipeline | 1.951064x | 10.161072x | 5.207964x |

TapeLang therefore reaches 126.13% of equivalent-Go performance and Sudoku
reaches 95.78%. Versioned Telemetry reaches 51.25%.

## Breadth decision

Fib, Matrix, Sudoku, and TapeLang all satisfy the compiled target against
semantics-matched Go. Versioned Telemetry is the sole sustained equivalent-Go
miss.

Prior fresh profiles already show Telemetry's public-gap owners as checked
arithmetic and about 13.2 million required nominal `Sample` pointer
allocations. The new control preserves those properties, so the remaining
1.9511x ratio is a legitimate generated-code residual. It does not repeat as a
miss in Fib, Matrix, Sudoku, or TapeLang, and no second or third sustained
equivalent-Go miss exists. The exact required intersection therefore has
cardinality one, below the required three.

Retain the controls and audit evidence. Retain no production change.

## Host and cleanup safety

All builds were serial and used the disk-backed workspace
`/var/tmp/able-v12-comparator-audit-20260803.v6N2Xs`. Able builds ran in a
user cgroup with `MemoryHigh=4G` and `MemoryMax=6G`; Go work used
`GOMEMLIMIT=1GiB`, `GOGC=50`, and `GOMAXPROCS=1`.

Available memory at accepted cohort starts never fell below 46,127,540 KiB.
No task artifact entered RAM-backed `/tmp`, no process was killed, and no
memory warning occurred. After publishing durable evidence, the exact
213,188 KiB task-owned workspace was removed; its path no longer exists and
the deletion is not recoverable.

## Next

Profile generated Able and semantic Go Versioned Telemetry side by side, then
census the largest generated-only CPU or allocation owner across all stable
generated products before admitting any implementation.

Why: Versioned Telemetry is the only remaining sustained equivalent-Go miss,
but its 1.9511x residual is material. The semantic control now makes it
possible to subtract required checked arithmetic, nominal identity, pointer
allocation, Array, iterator, and failure/control work instead of optimizing
those guarantees away.

What it entails: collect repeated verifier-backed CPU and allocation profiles
for the two Telemetry lanes; compare emitted Go, escape decisions, SSA, and
assembly for the largest differential owner; perform a static and sampled
census of that exact general nominal/interface rule across the 47 products;
and use larger diagnostic repetitions only for unlike existing applications
that already contain the rule. Do not change production code until the same
semantics-aligned residual is sustained in three unlike applications.

Why it matters: this targets the only measured avoidable compiled deficit
while preserving the project's generality gate. It either produces broad
evidence for a shared nominal-lowering improvement or closes Telemetry as an
isolated application shape without introducing a named-type or benchmark
special case.
