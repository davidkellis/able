# Semantic Bytecode Retained Profile Frontier Selects Comparable Global Key

Date: 2026-08-18

Decision: retain no production or test code and select the allocated composite
global-lookup key as the next feasibility target. The refreshed retained-binary
frontier proves that `Executor.loadGlobal` repeatedly constructs
`packageName + "\x00" + name` for a read-only two-component identity. It does
not yet prove exact lookup counts, key-parity edge cases, or an end-to-end
application gain. No executor, heap, ABI, compiler, stdlib, legacy runtime,
selection, language, dependency, nominal special case, benchmark rule, or
WASM path changed in this tranche.

## Immediate question

The retained private owned initializer removed the preceding
`Heap.Initialize -> cloneFields` owner. Profiles taken before that retention
could no longer rank the next opportunity. The question was which exact,
non-closed direct owner is now largest across at least three unlike programs.

Five simultaneous CPU/allocation profiles were collected for each of audio
voices, packet codecs, scene tiles, state machines, stateful pipeline, and tree
folds. Every one of the 30 measured processes used the exact retained binary,
hit its isolated image cache, selected semantic bytecode before evaluation,
produced its stable output hash, and passed its external verifier.

After exact-function and source-line attribution, the next eligible owner is
the line-10 lookup in `Executor.loadGlobal`. Its map operand constructs an
allocated concatenated string for two already-comparable strings on every
qualified lookup. A private comparable `{packageName, name string}` key can
represent the same general relation without a per-read concatenation. This is
a runtime metadata rule, not an Able value representation or nominal-type
special case.

## Measurement protocol

The executable SHA-256 was
`fd3d7aad8a4d7610544b6c8473c6f0f4b22d341cef7aabc918d50a120efe87f2`,
exactly matching the retained owned-initializer binary. Runs were serialized
on logical CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a 120-second timeout,
disk-backed `/var/tmp`, one isolated warm-up per application, and five fresh
profiled processes per application. CPU and allocation profiles were captured
together and merged only within one application. The active workstation's CPU
load was not used as an admission gate.

The 30 measured rows are retained in
`2026-08-18-semantic-bytecode-retained-profile-frontier-global-key-selected-raw-runs.tsv`
with SHA-256
`270a08731314d5142de939f66b359ea452ea0d8ee7c5b43150330e81fad8a1c0`.
The merged owner summary is retained in the sibling `-summary.tsv` with
SHA-256
`f63d4cddeee13900e90d2ed0c206df094a37a667f00d25419e129c1245af60ef`.

## Refreshed frontier

CPU values are inclusive `loadGlobal` work and its exact `runtime.concatstring3`
child. Allocation values are flat samples attributed to
`executor_globals.go:10`, the concatenated map-key expression. Values are
totals across the five merged profiles for each application.

| Application | CPU total | `loadGlobal` CPU | Key-concat CPU | Allocation total | Key allocation | Sampled key objects |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 6.96 s | 0.07 s | 0.02 s | 778.22 MiB | 24.00 MiB | 393,237 |
| Packet codecs | 5.47 s | 0.04 s | 0.02 s | 416.71 MiB | 16.50 MiB | 235,942 |
| Scene tiles | 2.13 s | 0.01 s | 0.01 s | 398.53 MiB | 5.00 MiB | 81,923 |
| State machines | 0.83 s | below sample floor | below sample floor | 147.00 MiB | below sample floor | below sample floor |
| Stateful pipeline | 2.75 s | 0.06 s | 0.05 s | 5,426.98 MiB | 26.00 MiB | 340,808 |
| Tree folds | 1.11 s | 0.02 s | 0.02 s | 225.49 MiB | below sample floor | below sample floor |

Across the complete merged corpus, `loadGlobal` reaches five CPU profiles and
owns 0.20 of 19.25 sampled CPU seconds (1.04%). Its exact concatenation child
owns 0.12 seconds (0.62%). Four unlike material allocation rows attribute
74,978,344 bytes (71.50 MiB) and 1,051,910 sampled objects directly to the
lookup expression. No reach claim is made for state machines, and tree folds
is below the allocation sample floor.

## Selection gates

Larger repeated samples were excluded before selection:

- legacy `pkg/interpreter` initialization is fixed package ballast and a closed
  route;
- remaining `cloneFields` samples are mutable `Heap.Resolve` snapshots and
  retain their copy contract;
- `NewFields` primarily allocates the field storage that the retained owned
  initializer now installs directly in the heap, so that storage is required;
- `runFrame`, binding/register work, member/type-name scans and their string or
  map descendants are closed frame/member/index routes;
- parser, loader, image decode/validation, and profiling setup are launch work;
- Go allocation, GC, cgo, and byte/string library mechanisms are not one exact
  removable Able owner; and
- heap slots, struct objects, and collection backing storage are semantic
  state, not redundant staging allocations.

The selected owner clears the gate because it is a private read-only index
relation shared by five unlike CPU profiles and four material allocation
profiles. Both map construction and lookup already possess the two source
strings independently. A comparable struct key removes only their temporary
joined representation; it neither interns Able strings nor changes global,
alias, package, or fallback semantics.

## Verification and scope

- all six isolated warm-ups selected and verified;
- all 30 measured processes were warm-cache hits, selected before evaluation,
  produced one stable output hash per application, and passed verification;
- the exact six-application and governing parity/crossing guards passed
  together in 25.681 seconds and retain zero ordinary crossings;
- the test command's complete wall time was 28.46 seconds with 255,020 KiB
  peak RSS;
- the complete scratch tree peaked at 298 MiB on disk-backed `/var/tmp`;
- no source or test file changed, so a broad code suite was not required for
  this selection-only tranche; and
- the exact disposable scratch tree is removed after retaining this evidence.

The external scoreboard is unchanged because its selected bytecode rows still
measure the legacy default engine, while this work concerns the opt-in
semantic-bytecode runtime.

## Next recommendation

Build a production-neutral comparable global-key feasibility model and exact
six-application reach inventory before authorizing a live A/B.

Why: the allocated `loadGlobal` composite key is the largest exact eligible
owner on the current retained binary. Profiles establish broad sampled cost,
but they do not establish exact lookup counts or prove every current map edge
case against a two-string key.

What it entails: temporarily count qualified lookup attempts and hits, remove
the observer after capturing stable per-application inventories, and retain
only a test-owned model of `globalKey{packageName, name}`. Prove parity for
qualified hits, unset globals, duplicate-key construction behavior,
unqualified ambiguity/miss fallback, and imported-alias `TypeRef` fallback.
Measure exact allocations and lookup time with real key distributions. Do not
change production until at least three unlike applications reach the same
relation and the modeled lookup is zero-allocation.

Why it is important: eliminating a temporary key on every qualified global
read attacks a measured CPU/allocation cost while keeping primitive carriers,
nominal objects, semantic cells, and the zero-crossing whole-instance boundary
unchanged. It is a small general step toward native dataflow rather than a
benchmark-specific fast path.
