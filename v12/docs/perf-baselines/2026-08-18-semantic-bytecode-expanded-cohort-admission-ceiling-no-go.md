# Semantic Bytecode Expanded-Cohort Admission Ceiling Is a No-Go

Date: 2026-08-18

Decision: retain no production or test code and do not collect a misleading
one-application profile frontier. The retained semantic runtime admits only
one of the 54 external applications outside the current 12, so the required
six-application expanded cohort does not exist yet.

The exact executable is the retained 50,810,824-byte binary with SHA-256
`8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`.
This tranche changed no executor, semantic ABI, compiler, runtime, stdlib,
legacy interpreter, language, dependency, primitive carrier, nominal
translation rule, benchmark rule, or WASM path.

## Admission census

The external catalog contains 66 applications. The existing profile frontier
already covers 12, so this census executed every other catalog application
through explicit `semantic-bytecode` mode with its canonical source,
arguments, run directory, executor policy, and external Ruby verifier.

Only `monte_carlo_pi` selected semantic bytecode and verified. It selected and
verified on the initial cache miss and on three subsequent isolated cache hits;
all four outputs had SHA-256
`dab6ddc0a42f6644dd620c574b8b552697477be92433e886b7116ec8723123d2`.
The three repeated hit measurements were 6.11, 6.10, and 6.12 seconds.

The other 53 applications rejected semantic bytecode before program
evaluation and selected a fresh legacy bytecode instance. Fifty-two then
completed and verified through that fallback. `versioned_telemetry_pipeline`
also rejected before start, then exposed an independent legacy typechecker
failure; it is not counted as a semantic execution or a verified fallback.

| Census result | Applications |
| --- | ---: |
| Outside current frontier | 54 |
| Semantic selected and verified | 1 |
| Rejected before semantic evaluation | 53 |
| Verified after fresh legacy fallback | 52 |
| Failed after fresh legacy fallback | 1 |

The full qualification table hashes to
`e67eaa935d254d44e1c59a8914d49220481c6d25bc9274c15a631f70d1e842f4`.
It records 51 cache misses and three hits, 39 serial and 15 goroutine
contracts, 221.46 aggregate wall seconds, exact selection traces, output
hashes, verifier results, and rejection reasons. Active workstation CPU load
was deliberately not an admission gate.

## Shared admission owners

The 53 pre-start rejection reasons group into the following overlapping
general owners:

| Owner | Rejected reach | Exclusive current reach |
| --- | ---: | ---: |
| Structured filesystem effects | 30 | 14 |
| Residual flow lowering | 20 | 1 |
| Residual dynamic-call lowering | 19 | 0 |
| Static/generic/kernel call resolution | 14 | 14 |
| Regex services | 6 | 0 |
| Structured stream I/O effects | 4 | 2 |
| Bigint host effects | 1 | 1 |

“Exclusive current reach” means the application reports no other blocker in
this exact preflight trace; it is an upper-bound admission opportunity, not a
claim that execution will necessarily succeed after that one owner lands.
Every rejected application is classified by at least one owner.

Structured filesystem effects are the broadest exact boundary. The current
service-name reach is:

- `fs_read_lines_prefix_text_fast` and `fs_split_lines_fast`: 19 applications
  each;
- `fs_read_bytes_fast`: five applications;
- `fs_read_lines_fast`: five applications; and
- `fs_read_text_fast`: one application.

Fourteen applications report only the filesystem boundary, including text,
byte, record, numeric-collection, and concurrent pipeline programs. This is
enough potential coverage to create the missing six-application frontier
without adding any container, nominal-type, or benchmark-specific rule.

The complete overlapping-owner table hashes to
`2a6bbd59c51f652b5dddded2b9db4797814e32888793858aadf3aefc4ed40218`.

## Why no profiles were collected

The tranche required at least six unlike, externally verified semantic
applications before selecting another live optimization. Profiling
`monte_carlo_pi` alone would fail that gate and would weight a numeric loop as
if it represented the absent text, Result/configuration, graph, generic,
file/byte, and collection families. Profiling any rejected row would measure
the fresh legacy interpreter, not the retained zero-crossing semantic runtime.

No production candidate can therefore meet the three-unlike-application owner
gate from this expansion. Retaining no code and stopping before profile
collection is the required no-go outcome.

## Verification and resource controls

- Direct `semanticrun` execution of `monte_carlo_pi` verified after
  417,449,119 instructions with zero ordinary crossings, five host crossings,
  zero collections, and ten live non-nominal/non-array objects.
- The governing parity/zero-crossing and projected program-argument inventory
  tests passed in 23.061 seconds; command wall time was 23.64 seconds at
  192,280 KiB peak RSS.
- Focused CLI selection/typecheck guards passed in 1.592 seconds; command wall
  time was 2.61 seconds at 350,520 KiB peak RSS.
- Every process was serialized on CPU 15 with `GOMAXPROCS=1`,
  `GOMEMLIMIT=2GiB`, a 120-second timeout, and disk-backed `/var/tmp`.
- The largest observed process was the rejected `base64` legacy fallback at
  2,018,476 KiB RSS; it remained inside the configured memory guard.
- The complete scratch tree peaked at 89 MiB and is removed after evidence
  retention.

## Next recommendation

Build a production-neutral semantic structured-filesystem-effect feasibility
model, starting with the paired `fs_read_lines_prefix_text_fast` and
`fs_split_lines_fast` services, before implementing a live host boundary.

Why: these services block 19 outside applications, and structured filesystem
effects are the sole reported blocker for 14 programs. They are the only
current owner with enough independent reach to unlock the required broad
profile cohort in one general tranche.

What it entails: inventory exact call signatures, result/error variants,
path and prefix semantics, line endings, empty/final lines, byte-to-text
validation, ownership, aliasing, and host error mapping. Build a test-owned
model that performs native Go file reads and constructs semantic strings and
Arrays directly in the semantic heap. Prove cache independence, fresh-value
identity, deterministic errors, cancellation behavior where applicable, zero
ordinary interpreter crossings, and parity against tree-walker and legacy
bytecode fixtures. Remove observers and advance a live implementation only if
at least six unlike external applications select and verify.

Why it is important: the bytecode performance mission cannot broaden beyond
its current 13-application semantic island until real applications can obtain
input without falling back to the interpreter. A direct semantic host service
preserves native primitive carriers and the no-boxing/no-interpreter boundary
while unlocking the feature coverage needed to find the next general runtime
owner.

