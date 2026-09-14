# Semantic-runtime M4C exact image cache retained

Date: 2026-08-03

Decision: retain the exact-invalidated compact semantic image cache. It
reduces repeated semantic preparation across all four governing applications,
preserves the sole instance constructor and pre-start selection rules, and
clears the admission-cost uncertainty that blocked another M4 attempt.

This is not an M4 runtime-performance claim. M3R remains the retained
execution owner, Future Await Race still selects a fresh legacy instance
before evaluation, and no M4 scheduler/effect code is present.

## Production design

The cache lives under `$ABLE_HOME/cache/semantic-images` by default. It can be
relocated with `ABLE_SEMANTIC_IMAGE_CACHE_DIR` or disabled with
`ABLE_SEMANTIC_IMAGE_CACHE_DISABLE`. Cache failures are best-effort: the CLI
performs checked lowering directly and preserves the existing selection
semantics.

Each versioned key includes:

- the program image format, semantic manifest, executable, Go toolchain, and
  exact Go executable build identities;
- canonical entry, execution profile, program identity, include-test state,
  selected roots, root kinds, source classes, and resolver overrides;
- lowering host functions and sorted supported capabilities;
- exact parsed-source paths, byte counts, and SHA-256 hashes, reverified
  against current contents;
- loaded-directory inventories, reverified against the current filesystem;
- applicable `package.yml` and `package.lock` contents.

Records contain only the immutable `ProgramImage` and its complete coverage
map. A fixed header binds the schema, key, payload length, and payload
SHA-256. Hits reject the wrong key, malformed or oversized data, trailing
bytes, incomplete coverage, and any image that fails full
`ValidateProgram`.

Publication uses a private staging file, file sync, atomic rename, and
directory sync. Concurrent requests for one key share a single in-process
producer. Corrupt entries are removed and rebuilt. Cold publication also
removes abandoned staging files older than one hour and bounds the cache to
1,024 entries and 512 MiB. Entries and directories are owner-only.

Decoded hits still enter the existing sole `NewInstanceForProgram`
constructor. No second constructor, trusted ownership shortcut, post-start
fallback, or runtime-selection change was added.

## Correctness and lifecycle gates

Focused guards cover:

- canonical miss/hit parity and source invalidation through the CLI;
- every key dimension, ordering canonicalization, source-content,
  manifest/lock, and directory-inventory invalidation;
- deterministic records, wrong-key and trailing-data rejection, corruption
  repair, diagnostics never being cached, and write-failure fallback;
- one miss with concurrent waiters, abandoned-staging cleanup, current
  toolchain identity, complete coverage, and the sole-constructor rule;
- a dependency firewall excluding the legacy runtime, interpreter, compiler,
  and Go-binding adapter from the production cache package;
- exact loader snapshots of the bytes that were parsed.

`go test -race ./internal/semanticabi/programcache` passed in 1.079 seconds.
`just bench-semantic-runtime-m4c-check` passed the retained M3R generators,
semantic ABI/runtime suites, closure audit, focused CLI selection gates, and
all M4C cache/loader guards. All individual tests remain below one minute.

## Repeated production measurements

The measured binary SHA-256 was
`19abab743b208c6d3edbaaa07dced3afd9585b19cbc670d9cb01c6ca366ec003`.
Runs were serialized on logical CPU 2 with `GOMAXPROCS=2`,
`GOMEMLIMIT=2GiB`, a 55-second per-run timeout, and a disk-backed `/var/tmp`
workspace. The active workstation was not required to have an idle CPU.

Each application ran five times in each rotating mode:

- disabled: ordinary checked lowering with no cache;
- cold: an empty unique cache, checked lowering, and atomic publication;
- warm: an already populated cache hit.

Every one of the 60 executions passed its independent Ruby verifier. Output
was byte-identical across all three modes for each application.

| Application | Disabled prep | Cold prep | Warm prep | Warm prep change | Disabled wall | Warm wall | Warm wall change | Image |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Fixed Width 128 | 36.106 ms | 50.630 ms | 7.538 ms | -79.12% | 6.369 s | 6.330 s | -0.62% | 503,230 B |
| Distance Field | 39.966 ms | 60.307 ms | 5.123 ms | -87.18% | 1.350 s | 1.285 s | -4.76% | 621,202 B |
| Array Slice Window | 27.911 ms | 38.646 ms | 4.487 ms | -83.93% | 0.655 s | 0.640 s | -2.30% | 300,253 B |
| Future Await Race | 26.440 ms | 28.280 ms | 2.489 ms | -90.59% | 0.152 s | 0.133 s | -12.56% | 212,403 B |

Cold publication adds 6.96% to 50.90% to the preparation phase, depending on
the application, but is paid once per exact key. Whole-process cold means
were neutral to faster in this noisy cohort; that incidental result is not a
cold-start performance claim.

M4C's measured warm savings are 28.568, 34.843, 23.425, and 23.951 ms. Applied
conservatively to the historical rejected M4 means, without subtracting any
other cost, the projections are:

| Application | Historical M4 | M4C projection | Historical legacy | Projected change |
| --- | ---: | ---: | ---: | ---: |
| Fixed Width 128 | 8.224 s | 8.195 s | 8.868 s | -7.58% |
| Distance Field | 1.366 s | 1.331 s | 6.206 s | -78.55% |
| Array Slice Window | 0.690 s | 0.667 s | 0.692 s | -3.67% |
| Future Await Race | 0.124 s | 0.100 s | 0.112 s | -10.67% |

The Future saving exceeds the former 14 ms uncertainty by 9.951 ms. These
projections authorize reconstructing M4; they do not replace an actual
verifier-backed M4 measurement.

## Scope and next work

No canonical stdlib, language, compiler, legacy runtime/interpreter,
dependency, compiled-carrier, named-container/non-primitive nominal, or WASM
change was required.

The exact 50 MiB disk-backed measurement workspace was removed after this
record was made durable. No unrelated `/tmp`, `/var/tmp`, or worktree content
was removed.

Next complete M4R: reconstruct the general structured-effects and concurrency
candidate over retained M3R plus M4C, then independently gate the actual
result. This is next because exact admission no longer consumes the short
Future row's budget. It entails stable generation-checked Future/Channel/
Mutex IDs, structured effect results, enumerated retained roots,
deterministic scheduling, cancellation and cleanup, zero ordinary crossings,
and five or more warm-cache semantic/legacy pairs across all four governing
applications. Cold misses must retain identical semantics, and no row may
regress. This matters because effects and concurrency are the next major
coverage family that still forces bytecode programs back to the legacy owner.
