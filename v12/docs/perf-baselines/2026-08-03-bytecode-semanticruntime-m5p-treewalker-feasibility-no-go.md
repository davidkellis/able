# Semantic-runtime M5P tree-walker feasibility: live migration no-go

Date: 2026-08-03

Decision:
**`defer-live-m5-close-general-program-image-coverage-first`**.

The production-neutral ownership model is general and adapter-free, but the
current frozen program image is not broad enough to carry the tree-walker.
No live M5 migration, production import, engine-selection change, or
conversion veneer is retained.

The machine-readable authority is
`2026-08-03-bytecode-semanticruntime-m5p-treewalker-feasibility-no-go.json`.

## What was retained

- A deterministic tree-walker source, owner, fixture, and representative
  image-admission report.
- A test-only model in `internal/semanticruntime` that represents a
  tree-walker continuation with program/function/source/control IDs and
  semantic cells only.
- A consolidated `just bench-semantic-runtime-m5p-check` gate.

The model builds an Array, binding cell, environment, and function closure
graph in the semantic heap. Enumerated frame and continuation roots preserve
the exact reachable graph; closing the frame collects the closure graph while
the continuation retains the Array, and closing the continuation collects the
last object. No `runtime.Value`, legacy environment, AST pointer, `any`, or
Go-binding adapter participates.

## Source and ownership census

The defined tree-walker surface is every non-test `pkg/interpreter` Go file
whose basename does not contain `bytecode`:

- 160 files and 42,533 source lines;
- 105 files / 1,257 direct `runtime.Value` references;
- 55 files / 299 direct `runtime.Environment` references;
- 102 files / 1,151 direct AST pointer references;
- zero production imports of `internal/semanticruntime`;
- zero production imports of `internal/semanticabi/gobinding`.

All seven ownership domains have an adapter-free destination:

1. values and identity use cells/ObjectIDs in one instance heap;
2. collections use shared heap collection/storage layouts;
3. environments and closures use Environment/BindingCell layouts plus
   program function IDs;
4. definitions and types use immutable program-image IDs;
5. frames and control use cells plus image-ID continuation records;
6. errors and cleanup use Error/ErrorContext objects plus unwind
   continuation cells; and
7. host roots and effects use capability IDs, generation-checked host IDs,
   structured effects, and enumerated roots.

An instance may use either the legacy graph or the semantic graph, never
both. M5P did not add the future production dependency edge.

## Fixture and image evidence

The complete fixture inventory contains 284/284 source-backed fixtures:

- 274 executable fixtures;
- 10 fixtures expecting non-empty typecheck diagnostics;
- 11 fixtures with setup modules; and
- one fixture with an environment search-path override.

Twelve unlike executable fixtures sampled primitives, Arrays, closures,
errors, iterators, interfaces, packages, dynamic import, Futures, channels,
mutexes, and the canonical concurrency stdlib. All 12 loaded, but:

- 11 typechecked without diagnostics under semantic admission;
- 10 froze into whole-program images;
- zero had every function and initializer flow-lowered;
- 2 passed current semantic preflight;
- 100 of 1,403 frozen functions remained preflight-only.

The definition-only `iface_defs` package failed freezing because
`LowerModule` currently requires at least one function. Eight otherwise
frozen programs failed execution preflight through repeated general gaps:
preflight-only entry/control functions, closure features, or unresolved
ordinary/dynamic calls. The mutex fixture also exposes a diagnostic under the
semantic path's mandatory whole-program check even though the current legacy
fixture path executes it without requesting typechecking.

These are program-image coverage failures. Adding a tree-walker import or
boxing adapter would conceal rather than solve them, so live M5 is not
authorized.

## M5I dependent refresh

M5I intentionally changed the image-admission inputs after this decision.
The checked machine-readable report now reflects the retained post-M5I state:
12/12 programs typecheck and freeze, 0/12 are wholly flow-lowered, 3/12 pass
semantic preflight, and 81 of 1,669 admitted functions remain preflight-only.
The original 11/10/0/2 and 100/1,403 values above remain the historical M5P
baseline.

The ownership result is unchanged: live M5 remains deferred because nine
representative programs still cannot execute from the semantic image. See
`2026-08-03-bytecode-semanticruntime-m5i-program-image-truthiness-retained.md`.

## M5CR dependent refresh

M5CR intentionally advanced the semantic image and program formats to v4 and
implemented live callable/capture execution. The checked machine-readable
report now reflects 12/12 programs loaded, typechecked, and frozen; 5/12 with
all functions flow-lowered; 6/12 passing semantic preflight; and 11 of 1,669
functions remaining preflight-only.

The original M5P no-go remains historically authoritative, while the current
ownership conclusion remains unchanged: six representative programs still
cannot execute from the semantic image, so live tree-walker migration and
default-engine selection remain deferred. See
`2026-08-03-bytecode-semanticruntime-m5cr-live-callable-image-retained.md`.

## Verification

- All 284 tree-walker/bytecode parity fixtures passed in 16 deterministic
  batches. Individual batches took 1.866-8.169 seconds.
- Broad channel/mutex, LinkedList enumerable/iterable/for-loop, Result, and
  imported-error stdlib tests passed in 0.585 seconds.
- The semantic-only frame/continuation/root/collection model passed in
  0.002 seconds.
- The deterministic report generated in approximately 0.5 seconds.

Every individual test remained below one minute. Work was serialized with
`GOMAXPROCS=2` and `GOMEMLIMIT=2GiB`; no busy-CPU preflight was used.

No language, stdlib, compiler, runtime, legacy interpreter, dependency,
compiled-carrier, named-container/non-primitive-nominal, benchmark-specific,
or WASM behavior changed.

## Next recommendation

Complete M5I, a production-neutral general program-image execution-coverage
tranche.

Why next: the ownership destination is now proven, but live tree-walker
migration cannot begin while unlike valid programs cannot be represented as
executable semantic images.

What it entails: admit definition-only modules; classify flow/preflight
feature gaps across the 12 unlike fixtures; select the largest general gap
repeated across at least three unlike programs; implement only AST-free,
image-ID-based lowering/execution support; and rerun image admission, all
fixture parity batches, and broad stdlib gates. The semantic path's mandatory
typecheck discrepancy must be resolved according to canonical semantics, not
silently bypassed.

Why it is important: image completeness is the prerequisite for lowering Able
once. Closing it before state migration prevents AST callbacks,
`runtime.Value` boxing, mixed roots, and mid-instance fallback from becoming
architectural dependencies.
