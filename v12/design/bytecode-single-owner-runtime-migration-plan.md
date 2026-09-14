# Bytecode Single-Owner Runtime Migration Dependency Plan

Date: 2026-08-03

Status: dependency plan complete; M0-M5CP retained; live M5 deferred pending
M5CR callable/closure and remaining general program-image execution coverage

Decision:
**`retain-source-current-single-owner-dependency-plan-admit-m0-foundation`**.

This plan turns the accepted interpreter-instance architecture direction into
an acyclic implementation order. It does not change production execution.
The current tree-walker, bytecode VM, compiler bridge, runtime values, extern
ABI, and scheduler remain authoritative until a later stage passes its own
whole-instance gate.

The governing machine-readable record is
`v12/docs/perf-baselines/2026-08-03-bytecode-single-owner-runtime-migration-dependency-plan.json`.
M0 and M1 completion are recorded in
`v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m0-foundation-retained.{md,json}`
and
`v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m1-single-heap-retained.{md,json}`.
The original M2 result is recorded in
`v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2-program-image-retained.{md,json}`.
Its whole-program completion claim and M3 admission are superseded by
`v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m3-program-closure-no-go.{md,json}`.
M2R repairs that closure, while the restarted live checkpoint and rollback are
recorded in
`v12/docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m3-live-checkpoint-no-go.{md,json}`.

## Immediate objective

Lower interpreted Able programs once into a validated program image, keep all
interpreter-visible identity under one semantic runtime owner, and cross into
Go only through structured host effects. Ordinary calls, returns, loops,
collection operations, closures, errors, and cleanup must not pack or unpack
`runtime.Value`.

Strict compiled applications remain different by design: primitive Able
values and static Arrays continue to use native Go carriers. This migration
must not add an interpreter dependency to fallback-free compiled programs or
move their ordinary static values into semantic cells.

## Source-current inventory

The inventory was reconciled against the current dirty worktree. Existing
changes and untracked files were preserved.

| Owner | Current source fact | Migration consequence |
|---|---|---|
| Runtime values | `pkg/runtime/values.go` defines 31 `Kind` values and the `runtime.Value` interface. | All 31 kinds require exactly one cell, heap-object, or host-registry destination. |
| Environments | `pkg/runtime/environment.go` stores inline, spill, and mapped `runtime.Value` bindings plus parent, version, and shared-state identity. | Environments and mutable binding cells migrate before closures or calls can execute. |
| Collections | Array state, HashMap entries, Hasher state, and Iterator callbacks retain values and mutable identity. | Collection storage and iterator state must live in the semantic heap; callback closures cannot remain a hidden second owner. |
| Definitions | Functions retain AST nodes, environments, method sets, and bytecode; definitions and interfaces retain AST/type metadata and method values. | Program-image IDs replace executable AST/Go pointers before live semantic execution. |
| VM state | `bytecodeVM` and its call frames store boxed stacks/slots, raw primitive sidecars, environments, definitions, cached values, loop frames, and ensure results. | A migrated VM uses cells and semantic IDs throughout one instance; no live frame conversion is permitted. |
| Tree-walker state | `Interpreter` and `evalState` own global/package environments, registries, receivers, placeholders, block/call frames, raises, caches, and services. | The tree-walker may remain the legacy parity oracle temporarily, but a migrated tree-walker must consume the same semantic instance. |
| Errors and diagnostics | raise/return/break signals and diagnostic contexts retain values, AST nodes, environments, and call stacks. | Control and cleanup become semantic continuation state; source locations become image IDs, not AST pointers. |
| Scheduler | Futures, executor payloads, await state, channels, mutexes, cancellation, and compiled yield paths retain `runtime.Value` and interpreter frames. | These become capability/host IDs retaining semantic cells as roots; concurrency is not admitted in the first live checkpoint. |
| Externs | The Go plugin/reflection ABI accepts and returns `runtime.Value`. | Identity-bearing extern signatures are unsupported for a semantic instance until an effect ABI exists; selection must fall back before evaluation. |
| Compiler boundary | Compiler bridge helpers use `runtime.Value` only at explicit dynamic, host, concurrency, polymorphic, or runtime-service boundaries. | The compiler keeps native carriers. Its current bridge must not import or own semantic-runtime state during M0-M4. |

Near-limit production files must not absorb the migration: `values.go` is 878
lines, `environment.go` 960, `interpreter.go` 978, and compiler
`bridge.go` 902. New ownership code goes in new focused files; later changes
to those files require extraction before additions would approach 1,000
lines.

## The 31 kind destinations

Every current runtime kind has one destination. A “heap” destination is a
generation-checked object referenced by a 16-byte cell. A “host” destination
is a capability/registry ID; it may retain cells as roots but may not expose
Go pointers to the semantic heap.

### Immediate cells: 7

| Kind | Destination | Required detail |
|---|---|---|
| Bool | immediate cell | Boolean payload. |
| Char | immediate cell | Unicode scalar payload and validity checks. |
| Nil | immediate cell | Singleton tag. |
| Void | immediate cell | Singleton tag distinct from Nil. |
| Integer | immediate cell or `WideScalar` object | Width/signedness in auxiliary bits; values outside the immediate payload use owned bytes. |
| Float | immediate cell | Exact f32/f64 suffix and bit pattern. |
| IteratorEnd | immediate cell | Singleton exhausted sentinel. |

### Shared semantic heap: 20

| Kind | Destination | Identity or tracing requirement |
|---|---|---|
| String | `String` | Immutable UTF-8 bytes; language equality remains content-based. |
| Array | `Array` + `SequenceStorage` | Mutable elements, element type, revision, alias identity. |
| HashMap | `HashMap` + `MapStorage` | Ordered semantic entries, hashes, revision, key/value tracing. |
| Hasher | `Hasher` | Complete mutable language-visible hash state. |
| Function | `Function` | Program declaration ID, environment ID, method-set ID. |
| FunctionOverload | `FunctionOverload` | Ordered function object IDs. |
| StructDefinition | `StructDefinition` | Program definition ID and field-name table. |
| TypeRef | `TypeRef` | Canonical image type ID and arguments. |
| StructInstance | `StructInstance` | Definition ID, mutable fields, type arguments; no Go-native bridge inside an interpreter instance. |
| InterfaceDefinition | `InterfaceDefinition` | Program definition ID, environment ID, qualified name. |
| InterfaceValue | `InterfaceValue` | Interface ID, underlying cell, methods, type arguments. |
| UnionDefinition | `UnionDefinition` | Program definition ID. |
| Package | `Package` | Package identity and mutable public binding cells. |
| DynPackage | `DynPackage` | Dynamic package identity; bindings remain owned by semantic environments. |
| DynRef | `DynRef` | Package/name symbolic late reference. |
| Error | `Error` + `ErrorContext` | Error type, payload cells, message, causes, and source IDs. |
| BoundMethod | `BoundMethod` | Receiver cell and function cell. |
| ImplementationNamespace | `ImplementationNamespace` | Definition ID and method cells. |
| Iterator | `Iterator` + `IteratorState` | Semantic driver continuation, retained cells, position, close state. |
| PartialFunction | `PartialFunction` | Target cell, bound argument cells, call-site image ID. |

### Host registry: 4

| Kind | Destination | Boundary rule |
|---|---|---|
| NativeFunction | capability ID | Invoked as a structured effect; arguments and result are cells or copied scalar/byte payloads. |
| HostHandle | host-object ID | Opaque to Able; host registry owns the Go object and retained cells are explicit roots. |
| NativeBoundMethod | capability ID | Receiver is a retained cell or host ID; no Go `runtime.Value` closure. |
| Future | scheduler/host ID | Status, cancellation, and wakeup are host state; result/error cells and continuations are explicit roots. |

`TimestampValue` is not an additional Able kind; it currently reports
`KindNativeFunction` and remains host implementation data. `RawValue` is a
current VM transport representation, not a language kind; semantic execution
uses cells and does not add it to the ABI.

## Seven ownership domains

| Domain | Current owners and escape points | Canonical destination | Stage that closes the domain |
|---|---|---|---|
| Values and identity | `runtime.Value`, pointer identity, native struct bridge, raw materialization, VM caches. | Immediate cells, object IDs, one heap, one host registry. | M1; live proof in M3. |
| Collections | Array stores/leases/revisions, HashMap index, Hasher state, iterator callbacks and retained values. | Heap objects and storage objects with deterministic tracing and revisions. | M1; mutation/alias proof in M3. |
| Environments and closures | Inline/spill/map bindings, parents, shared versions, function closures, package environments. | `Environment` and `BindingCell` objects; program function IDs. | M1-M2; closure proof in M3. |
| Definitions and types | AST pointers, type expressions, definition registries, method tables, bytecode pointers. | Validated image symbol/type/definition/call-target tables. | M2. |
| Frames and control | Boxed stacks/slots, scalar sidecars, call/loop/ensure frames, placeholders, returns/breaks/continues. | Cell registers/slots and semantic continuation records keyed by image locations. | M3 bytecode, M5 tree-walker. |
| Errors and cleanup | Raise stack, `raiseSignal`, Go errors, diagnostic AST stack, rescue/ensure, iterator finalizers. | Error/ErrorContext objects and explicit unwind/cleanup continuation state. | M3, with parity before retention. |
| Host roots and effects | Native functions, extern plugins, futures, channels, mutexes, files, clocks, processes, cancellation, compiled yield. | Capability IDs, structured request/result records, host IDs, and enumerated retained-cell roots. | Scalar effects in M3; identity externs and concurrency in M4. |

The destination is exhaustive only when an identity can be found from exactly
one of these roots:

1. active semantic instance roots;
2. semantic frames and continuations;
3. heap-to-heap references;
4. host-registry retained-cell lists; or
5. immutable program-image tables.

No Go closure, AST field, `any`, plugin symbol, channel payload, scheduler
payload, or cache may retain an unenumerated semantic cell.

## Package dependency graph

The dependency order is deliberately one-way:

```text
pkg/ast
  └── internal/semanticabi/flow       (load-time lowering only)

internal/semanticabi                  (cell, IDs, image, descriptors)
  └── internal/semanticruntime        (instance, heap, roots, effects,
                                       continuations; new)
        └── pkg/interpreter           (whole-instance engine selection)

pkg/runtime                           (legacy interpreter and compiled ABI)
  ├── pkg/interpreter                 (legacy instance only)
  └── pkg/compiler/bridge             (compiled explicit boundaries)
```

Forbidden production edges:

- `internal/semanticabi -> pkg/runtime|pkg/interpreter|pkg/compiler`;
- `internal/semanticruntime -> pkg/runtime|pkg/interpreter|pkg/compiler`;
- `pkg/runtime -> internal/semanticruntime`;
- `pkg/compiler` or `pkg/compiler/bridge -> pkg/interpreter`;
- `pkg/compiler/bridge -> internal/semanticruntime` before a separately
  reviewed compiled/dynamic ingress stage; and
- any production import of `internal/semanticabi/gobinding`.

`internal/semanticabi/gobinding` imports `pkg/runtime`; it remains a test/tool
reconciliation adapter and is never a live migration path. The retained
`heapmodel` algorithms must be promoted, not copied: M1 moves the production
implementation under `internal/semanticruntime` and makes heap-model
conformance tests consume that implementation. Two live heap algorithms are
forbidden.

## Acyclic migration order

### M0 — production-neutral instance contract

Completed and retained.

- Add `internal/semanticruntime` with AST-free instance configuration,
  ownership-domain descriptors, root categories, effect/capability kinds, and
  source-drift validation.
- Generate a 31-kind/seven-domain ownership manifest from the existing
  semantic ABI descriptors plus checked policy input.
- Add import-boundary tests prohibiting runtime, interpreter, compiler, and
  `gobinding` dependencies.
- Do not allocate a live semantic heap, dispatch an opcode, add a CLI flag, or
  modify interpreter/compiler/runtime execution.

Gate: generation is reproducible; all 31 kinds occur once; all seven domains
occur once; forbidden imports are absent; scoped tests finish below one
minute. Rollback is deletion of the new unreferenced package and generator
input/output.

### M1 — promote the single heap and root registry

Completed and retained. It remains non-executing.

- Promote the retained generation-checked heap, host registry, collection
  storage, wide scalar, tracing, cycle, stale-ID, and collection logic into
  `internal/semanticruntime`; do not duplicate it.
- Add an `Instance` that owns one heap, host registry, root table, capability
  table, and immutable validated image identity.
- Make conformance and Go-binding tests target the promoted owner. The
  Go-binding remains test-only.

Gate: exact codec/heap/binding conformance, cycle and stale-ID tests, explicit
root enumeration, zero production imports from legacy runtime, and no
execution entry point. Rollback restores the model package layout; production
behavior remains unchanged.

### M2 — complete and freeze the program image

Partially retained and production-neutral. The deterministic codec,
package-local images, and pre-allocation validation remain useful; the
whole-program completion gate did not pass.

- Lower every program function and definition before instance start.
- Replace AST/type/function pointers needed during execution with validated
  symbol, type, definition, source-location, block, and call-target IDs.
- Preflight required capabilities, extern signatures, dynamic boundaries,
  and concurrency features before allocating mutable instance roots.
- Reject an unsupported semantic instance before evaluating declarations;
  the caller may then create a fresh legacy instance.

Gate: image determinism and validation, complete feature census, no dropped
function, no execution-time AST lookup, and shadow lowering for at least Fixed
Width 128, Array Slice Window, Distance Field, and Future Await Race. No
production dispatch changes.

The 2026-08-03 M3 audit found that the report parsed only each entry file
rather than the loader's transitive `driver.Program`. M2R subsequently
repaired that invalidation: the three complete images now freeze all 829
loaded functions, executable nominal members, globals, ordered initializers,
and ordinary targets; their exact 11/1/9-function reachable closures pass
preflight. See
`../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.md`.

### M3 — opt-in whole-instance bytecode checkpoint

The first attempt completed as a no-go before implementation because all
three entry-only images failed the whole-program closure audit. M2R has closed
that blocker without adding a live selector, semantic executor, or production
execution change; the gates below are authoritative for the restarted M3
tranche.

- Add a mutually exclusive semantic bytecode instance selected before module
  evaluation.
- Move value/identity, collections, environments/closures,
  definitions/types, frames/control, errors/cleanup, and scalar/byte host
  effects together for the admitted program subset.
- Do not call legacy runtime operations from the semantic VM. An unsupported
  program is rejected by M2 preflight, never by live fallback.
- Keep legacy bytecode as the default and parity reference.

Minimum governing applications:

1. Fixed Width 128: wide integers, nominal definitions/instances, calls, and
   identity;
2. Array Slice Window: Array mutation/aliasing, iteration, match,
   raise/rescue/cleanup, and control; and
3. Distance Field: f64 arithmetic plus explicit `hypot` and print host
   effects.

Gate: verifier output and diagnostics match the tree-walker and legacy
bytecode; ordinary-boundary conversion count is exactly zero; every host
crossing has a declared capability; five balanced serialized pairs per lane
on fixed affinity; no governing application regresses; and governing-cohort
geometric target excess falls by at least 10%. A failed gate removes the live
opt-in while M0-M2 may remain if their independent structural gates pass.

The restarted M3 checkpoint completed as a measured no-go. Its disposable
executor passed parity, verifier, zero-ordinary-crossing, declared-host-effect,
five-pair, and 14.33% geometric target-excess-reduction gates. It failed the
independent no-regression gate: Fixed Width 128 regressed 144.86% and Array
Slice Window regressed 61.89%, while Distance Field improved 83.73%. The live
prototype was removed and legacy bytecode remains the sole live engine.

M3P subsequently passed as a production-neutral feasibility gate. General
predecoded instruction/function tables, per-code frame reuse, one enumerated
frame root, and generation-checked transient wide-scalar slabs removed all
three timing regressions in five balanced pairs. The model materialized four
of 13,430,598 Fixed wide values and bounded transient storage to two slabs.
M3R then retained those rules with an executor-private register
representation rather than a reserved Cell marker. Pre-start selection and
whole-instance fallback are opt-in through `semantic-bytecode`; legacy
bytecode remains default. Five final production pairs improved Fixed Width,
Distance Field, and Array Slice Window by 5.95%, 78.36%, and 2.17%, while
Fixed peak RSS fell 12.54%. M3R therefore closes the synchronous,
zero-ordinary-crossing base gate for M4. See
`../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m3r-retained.md`.

### M4 — complete host effects, dynamic boundaries, and concurrency

- Replace scalar-only native functions with the complete structured effect
  catalog.
- Give futures, channels, mutexes, await, cancellation, wakeups, files,
  clocks, processes, and extern host objects stable IDs and explicit retained
  roots.
- Admit compiled/dynamic scalar ingress only at the existing explicit
  boundary. Identity-bearing compiled graphs remain host-owned opaque IDs or
  select the legacy interpreter before start; they are never reconstructed.
- Replace the current extern `runtime.Value` callback for semantic instances.
  Until descriptor-driven borrowing/capability rules cover a signature, that
  signature is preflight-unsupported.

Add Future Await Race as the mandatory fourth governing application.

Gate: deterministic scheduler fixtures, cancellation and cleanup parity,
host-root leak checks, all four governing verifiers, five balanced pairs,
zero ordinary crossings, no row regression, and at least 25% reduction in
governing-cohort target excess relative to legacy bytecode.

The first complete M4 candidate passed correctness, leak, zero-crossing, and
aggregate-excess gates but failed the independent Future Await Race row by
10.71%; all M4 runtime code was removed. M4P subsequently authorized a
production-neutral exact-invalidated compact-image cache model. Its 30-sample
decision projects every row faster than legacy, and its 50-sample combined
Future projection is 108.093ms versus 112ms. One ten-sample cohort narrowly
missed the separate guard, so M4C must implement and measure the cache before
M4 runtime work is reconstructed. See
`../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m4p-image-preparation-authorized.md`.

M4C then retained the exact-invalidated compact image cache, and M4R
reconstructed the same general structured-effect/concurrency lineage over
that cache. Five balanced warm-cache pairs improved all four governing rows
by 6.37%-76.54%, with Future 11.71% faster than legacy and strict target
excess down 39.55%. Determinism, cleanup, leak, zero-ordinary-crossing, cold/
hit parity, verifier, and ownership gates pass. M4 is therefore retained and
closed. See
`../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m4r-structured-effects-retained.md`.

### M5 — migrate the tree-walker to the same owner

- Keep tree-walker evaluation distinct, but make it consume the same
  `Instance`, cells, image IDs, heap, roots, effects, and continuations.
- Remove semantic graph conversion from cross-engine fixture comparison.
- Preserve the legacy implementation only as a separately constructed test
  oracle until the full parity gate closes.

Gate: shared fixtures and broad stdlib suites match; no instance can contain
both legacy and semantic identity roots; every individual test stays below
one minute.

M5P mapped all seven tree-walker domains to this owner and proved the
frame/continuation root model without a production import or adapter. M5I
then retained definition-only module admission plus general AST-free
truthiness, value-returning short circuit, `elsif`, alias/nullable/union move
semantics, and canonical mutex handle typing. All 12 unlike representative
programs now typecheck and freeze, but none is wholly flow-lowered and only
3/12 pass semantic preflight. Live M5 therefore remains deferred. Callable
values and ordinary closure invocation are the next repeated gap and require
a production-neutral ABI proof before live work. See
`../docs/perf-baselines/2026-08-03-bytecode-semanticruntime-m5i-program-image-truthiness-retained.md`.

### M6 — default cutover and backend admission

- Run the complete 66-application bytecode suite and feature corpus.
- Remove the legacy bytecode default only after full parity, cleanup,
  scheduler, extern, dynamic-boundary, dependency, and performance gates.
- A faster backend may be selected only after M3-M5 prove the stable image,
  heap, effect, and continuation ABI. It must reuse that owner.

Checkpoint: before default cutover, remove at least 50% of current aggregate
bytecode target excess without a feature-family regression. Release remains
the project mission: every comparable bytecode application at or below
1.052632x the slower relevant Python/Ruby target, with broad five-run
verifier-backed cohorts. A later backend decision cannot weaken this target.

## Whole-instance selection and rollback

Selection is immutable for the lifetime of an interpreter instance:

```text
load and validate source
        |
build complete program image and capability census
        |
  +-----+------------------------------+
  | all semantic features supported?   |
  +-----+------------------------------+
       yes                            no
        |                              |
create fresh semantic instance    create fresh legacy instance
        |                              |
evaluate only on that owner       evaluate only on that owner
```

The loader must not create legacy values and then “upgrade” them. A semantic
instance failure after evaluation begins is an ordinary program/runtime
failure; it does not resume in the legacy interpreter. Rollback occurs between
processes or test runs by selecting the legacy instance from the beginning.

Until M6, the legacy implementation remains the default. Each live stage is
contained behind one pre-start opt-in and can be removed without changing
program files, caches, serialized values, the compiler ABI, or the default
runtime. No persistent semantic heap format is introduced before a separate
compatibility decision.

## Crossing classification

Every former crossing must end in one of these dispositions:

| Disposition | Allowed examples | Prohibited examples |
|---|---|---|
| Eliminated inside instance | call/return, loop, branch, match, member/index, Array/HashMap/Iterator operation, closure capture, raise/rescue/ensure. | Calling back into `runtime.Value` helpers for these operations. |
| Copied structured effect payload | integer/float/bool/char, immutable bytes/string, source IDs, explicit result status. | Serializing a live identity graph for each call. |
| Opaque host ID | file/process/clock handle, plugin object, compiled identity-bearing carrier not semantically traversed. | Giving host code a pointer into the semantic heap. |
| Retained semantic cell root | future result/error, native bound receiver, host callback continuation. | Hidden `runtime.Value`, Go closure, `any`, or channel retention. |
| Preflight unsupported | identity-bearing extern signature, dynamic compiled graph requiring semantic traversal, unimplemented concurrency capability. | Starting semantic evaluation and falling back when reached. |

## File, test, and resource budget

Planned production files under `internal/semanticruntime`:

| File | Target lines | Responsibility |
|---|---:|---|
| `instance.go` | 250 | immutable configuration, lifecycle, image identity |
| `ownership_generated.go` | 250 | generated kind/domain destinations |
| `heap.go` | 500 | promoted allocation, lookup, mutation, generation checks |
| `fields.go` | 300 | layout-checked field operations |
| `roots.go` | 250 | root categories and tracing |
| `host.go` | 350 | host objects, capabilities, retained cells |
| `effects.go` | 350 | structured requests/results |
| `continuation.go` | 400 | frame, unwind, cleanup, resume state |

No planned file approaches 1,000 lines. Tests are split by ownership domain
and each `go test -run` gate has a 60-second timeout. Large build/profile
workspaces use disk-backed `/var/tmp`, `GOMAXPROCS=2`,
`GOMEMLIMIT=2GiB`, and a 3 GiB process/cgroup memory ceiling with a 6 GiB
swap ceiling where available. Work remains serialized; this active workstation
does not use a busy-CPU preflight.

## Unresolved gates, not design ambiguity

The plan has one destination for every current owner. These capabilities are
intentionally not claimed complete:

- execution-complete program-image lowering for all Able features;
- AST-free semantic dispatch and diagnostics;
- identity-bearing Go extern signatures;
- compiled/dynamic identity-bearing ingress;
- future/channel/mutex/cancellation effect implementations; and
- whole-suite performance.

Each is placed before the first stage that depends on it. None permits a live
adapter, split heap, or mid-instance fallback.

## Admission result

The dependency plan clears the ADR’s planning gate:

- 31/31 runtime kinds have exactly one destination;
- 7/7 ownership domains have exactly one canonical owner;
- tree-walker, bytecode, runtime, compiler boundary, extern, scheduler, and
  fixture dependencies are traced;
- package imports are acyclic and protect compiled native carriers;
- unsupported crossings fail before instance creation;
- the cutover and rollback unit is one entire interpreter instance; and
- three initial unlike applications plus one concurrency application govern
  later live work.

M0-M5CP are retained. M3's first live executor was removed after its
no-regression gate failed; M3P authorized the production-safe representation
that M3R has now passed. M4's first complete runtime candidate was also
removed after its Future row failed. M4P authorized the preparation model,
M4C retained the exact image cache, and M4R passed the reconstructed runtime
gate. M5P retained the adapter-free tree-walker ownership model but rejected
live migration. M5I broadened general executable image coverage while leaving
selection unchanged. M5CP authorized the production-neutral callable/closure
ABI model while retaining no live route. M5-M6 remain separately gated. No
stage authorizes a default-engine change, mid-instance fallback, or a
legacy-runtime veneer.

## Next recommendation

Complete M5CR: implement the authorized callable/closure ABI in the frozen
program image before live tree-walker migration.

Why next: M5CP proves immutable function IDs, shared captured BindingCells,
AST-free callable records, enumerated roots, recursion, generic callbacks,
error unwind, cleanup, and zero ordinary crossings. The current live image
still has no call-by-value instruction or ordinary closure-environment record,
so the same gap blocks lambdas, mutex helpers, and the concurrency stdlib.

What it entails: version the image/codec/validator for deterministic nested
function and capture records; lower make-closure, capture load/store, and
invoke-value; execute closures through Function/Environment/BindingCell
objects; and require exact semantic output, complete roots/cleanup, zero
ordinary crossings, representative admission, and full parity before any
production selection change.

Why it is important: this live step lets higher-order code remain inside one
frozen semantic program instead of forcing a Go closure, AST callback, or
boxed legacy value into the graph.
