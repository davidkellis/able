# Live semantic program-argument snapshot retained

Date: 2026-08-18

Decision: retain the general instance-owned semantic program-argument
snapshot and production selector support. Six unlike applications now select
the semantic executor and finish canonically with zero ordinary crossings;
graph visitors and versioned telemetry still reject before execution.

## Retained ownership rule

The CLI copies every launch's arguments before image preparation. Launch
values remain outside the reusable program-image cache key and enter the
semantic runtime through the existing preflighted instance constructor. The
instance validates and owns an immutable snapshot with a content digest.

Only after whole-executor preflight succeeds does the executor allocate each
argument directly as an immutable semantic String. Those cells live in one
pinned executor-owned root. The exact language-kernel builtin
`__able_os_args/0` returns a new mutable semantic Array on every call; only the
immutable String identities are shared. No `runtime.Value`, legacy
interpreter owner, Go closure, named-container rule, or post-start fallback is
involved.

Normal execution and explicit abandonment both close the pinned owner exactly
once. Focused guards cover copied input, empty and non-empty snapshots,
repeated instances, fresh Array identity, Array mutation isolation, shared
String identity, missing/mutated/version-invalid state, wrong tags and
layouts, closed state, root cleanup, and complete collection. A CLI guard
proves a cache miss followed by a hit with different launch values; both runs
select semantic execution and observe their own arguments.

## Production admission gate

The unmasked production-runtime matrix reproduced exactly three times in
17.276 seconds. Its 2,178-byte row encoding remains SHA-256
`a459915d1f7f0fdbe0fc224e73c58254641decd9b0104e6b602ea03353da52af`.

| Application | Preparation | Execution | Ordinary crossings |
| --- | --- | --- | ---: |
| `concurrent_audio_voices` | prepared | canonical | 0 |
| `concurrent_graph_visitors` | rejected | not started | 0 |
| `concurrent_packet_codecs` | prepared | canonical | 0 |
| `concurrent_scene_tiles` | prepared | canonical | 0 |
| `concurrent_state_machines` | prepared | canonical | 0 |
| `concurrent_stateful_pipeline` | prepared | canonical | 0 |
| `concurrent_tree_folds` | prepared | canonical | 0 |
| `versioned_telemetry_pipeline` | rejected | not started | 0 |

Every completed row has exact verifier output, no retained roots, no live host
objects, and zero live semantic objects after final collection. Graph still
fails closed at exact `Deque<T>.with_capacity`; telemetry still fails closed
at `TelemetryWindow<T>.with_capacity`. No prepared row has a known post-start
failure.

The refreshed argument-call inventory has the same eight exact reachable
`__able_os_args/0` calls at canonical `able-stdlib/src/os.able:84`. Six now
prepare, while graph and telemetry report their later preflight boundary. Its
2,442-byte encoding hashes to
`02c974f1ec38841286c3c13c6414c3087ffc2652f52bd1d8bfa686f120c885ac`.

The refreshed complete 66-application admission report has 13 current
production semantic selections, 53 pre-start rejections, and no audit errors.
It requires the performance-refresh lane and is retained as
`2026-08-18-semantic-bytecode-live-program-argument-snapshot-retained-benchmark-admission.json`
at SHA-256
`1591cfcddb7f18862eb145448b792486b0643d7ee571711e293615c1db3b448c`.

## Fresh repeated performance result

Five independent semantic-Able processes per admitted application selected
the production semantic executor and passed the external verifier. Five fresh
Python and Ruby processes per application also passed, for 30 Able and 60
interpreter-reference samples. The first Able process used an isolated cache
miss; the next four were cache hits.

| Application | Able mean | Warm Able mean | Python | Able/Python | Ruby | Able/Ruby |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `concurrent_audio_voices` | 1.6120 s | 1.5450 s | 0.1085 s | 14.86x | 0.0994 s | 16.22x |
| `concurrent_packet_codecs` | 1.2560 s | 1.1925 s | 0.0723 s | 17.37x | 0.0707 s | 17.77x |
| `concurrent_scene_tiles` | 0.5780 s | 0.5175 s | 0.0611 s | 9.46x | 0.0588 s | 9.83x |
| `concurrent_state_machines` | 0.3060 s | 0.2500 s | 0.0525 s | 5.83x | 0.0476 s | 6.43x |
| `concurrent_stateful_pipeline` | 0.7060 s | 0.6450 s | 0.0605 s | 11.67x | 0.0471 s | 14.99x |
| `concurrent_tree_folds` | 0.3780 s | 0.3175 s | 0.0562 s | 6.73x | 0.0548 s | 6.90x |

Warm ratios remain 4.76x-16.49x against Python and 5.25x-16.87x against Ruby,
so process preparation is not the primary target miss. The required 95%
threshold is an Able/reference ratio at or below 1.052632x; all six rows miss
it materially.

Five fresh equivalent Go processes per application also passed their
verifiers. Their 0.0034-0.0045 second means are retained as non-ranking
context: the Go catalog rows use the compiled/reference execution contract,
whereas semantic bytecode uses the one-logical-CPU interpreter contract.

Raw repeated evidence is retained in:

- `2026-08-18-semantic-bytecode-live-program-argument-snapshot-retained-comparison.{json,md}`;
- `2026-08-18-semantic-bytecode-live-program-argument-snapshot-retained-raw-able.tsv`;
- `2026-08-18-semantic-bytecode-live-program-argument-snapshot-retained-raw-interpreter-refs.json`; and
- `2026-08-18-semantic-bytecode-live-program-argument-snapshot-retained-raw-go-refs.json`.

The comparison JSON and Markdown hash respectively to
`8623477bbff35e503b7e12c73586442abcf00ad3c1b21e51e0540451a6449f24`
and `8bccf521b935ad0e0ca831dafa5c8e0bb625253c46493010defc224e2bbfb787`.
The raw Able, interpreter-reference, and Go-reference hashes are respectively
`f8887d19c2a7969587aafa4311080f82cc8f2f3fb9ecf422b19afa5e9dacfeec`,
`6d97a4fe90593911e63a6da7ee3fd28d955a75abcdd76a6ed224980dc5920523`,
and `f6566131cf92295c1bb1295ef27275d189c7300673214e5fb91c60009327e5a0`.

## Verification and scope

- full `internal/semanticruntime`: 75.128 test seconds, 75.88 wall seconds,
  194,952 KiB peak RSS;
- full `cmd/able`: 50.382 test seconds, 53.50 wall seconds, 759,416 KiB peak RSS;
- semantic ABI, program cache, benchmark admission, and full program lowering:
  all passed; program lowering took 51.532 seconds;
- all production and test files changed in this tranche remain below 1,000
  lines; and
- work used `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, serial application rows, and a
  disk-backed `/var/tmp` measurement workspace.

The repository-wide `run_all_tests.sh` wrapper reached its inherited compiled
static-boundary census check and stopped at the already documented frontier
content hash mismatch (`96dc…` recorded versus `c507…` current). The external
scoreboard, performance frontier, evidence ledger, coverage, and exclusion
checks before that point passed. This tranche does not rewrite closed compiled
evidence without a checked compiled-mission invalidation.

No compiler, compiled carrier, semantic ABI/image format, canonical stdlib,
legacy interpreter/runtime, language, dependency, non-primitive nominal,
benchmark-specific, or WASM change was needed.

## Next recommendation

Next refresh CPU and allocation profiles across at least three unlike newly
production-selected applications, preferably all six, and advance only the
largest exact owner repeated across the selected set.

Why: production selection has made the target miss honest. Warm execution is
still 4.76x-16.87x behind Python/Ruby, so the next work must reduce sustained
semantic execution cost rather than preparation or fallback ballast.

What it entails: collect repeated warm-cache CPU and allocation profiles under
the same verifier and selection guards; compare full invocation ancestry;
exclude the already rejected predecoded-integer experiment, broad execution-
context ABI changes, named-container cases, and one-family owners; then build
a production-neutral feasibility model for the largest shared general owner.

Why it matters: this is the first profile refresh over broad applications that
actually use the production single-owner runtime. It directs optimization at
the native semantic path that now carries complete Able programs without
boxing across the legacy interpreter boundary.
