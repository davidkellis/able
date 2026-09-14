# Bytecode semantic-runtime M1 single heap retained

Date: 2026-08-03

## Decision

Retain M1’s production-neutral single heap/root promotion and admit M2,
execution-complete program-image lowering and validation without live
semantic dispatch.

M1 changes no interpreter, VM, runtime, compiler, CLI, stdlib, language,
benchmark, dependency, fixture, compiled-carrier, or WASM execution.

## Retained ownership cut

The generation-checked heap model was moved, not copied, from
`internal/semanticabi/heapmodel` into `internal/semanticruntime`. The legacy
package has no remaining files or references. The promoted owner includes:

- two-phase allocation for cyclic graphs, layout-checked fields, mutation
  revisions, generation-checked IDs, and defensive snapshots;
- shared collection storage and indirect wide-scalar tracing;
- deterministic tracing and cycle collection;
- a generation-checked host registry with explicit retained-cell roots;
- an explicit root registry for globals, frames, continuations, pinned cells,
  and host-retained cells; and
- a non-executing `Instance` owning one heap, root registry, host registry,
  immutable contract, and capability table.

Host-retained roots can be created only by the host registry. Root snapshots
are deterministic and defensive. Heap collection consumes the unified root
enumeration rather than private frame and host scans.

The existing heap conformance report and test-only Go-binding adapter now
import the promoted owner directly. Their checked JSON outputs did not change.
No compatibility wrapper or second heap remains.

## Dependency and execution boundary

`internal/semanticruntime` still depends directly only on
`internal/semanticabi`. Its transitive dependency guard excludes AST, legacy
runtime, interpreter, compiler, compiler bridge, and the Go binding.

The only direct reverse importers admitted in M1 are:

- `internal/semanticabi/gobinding`, the test/tool reconciliation adapter; and
- `internal/semanticabi/cmd/heapreport`, the deterministic conformance tool.

The module-wide reverse-import test rejects every other importer. `Instance`
has no `Run`, `Eval`, `Execute`, or `Dispatch` method, and no production
execution package imports it.

## Verification

The new focused gate passes:

```text
just bench-semantic-runtime-m1-check

ok able/interpreter-go/internal/semanticruntime                  0.178s
ok able/interpreter-go/internal/semanticruntime/cmd/ownershipgen 0.002s
ok able/interpreter-go/internal/semanticabi/gobinding            0.041s
```

It also checks semantic and ownership generation plus byte-identical heap and
binding reports.

The complete `just bench-architecture-budget-check` passes:

- 10 Go packages across semantic ABI and semantic runtime;
- 70 focused Python tests;
- all generated manifest, flow, heap, and binding checks;
- the rejected live-pilot guard;
- the five-node architecture evidence chain; and
- 23/23 current evidence closures with zero invalidations.

The repository-wide `./run_all_tests.sh` wrapper was also attempted. It
stopped before Go tests at the pre-existing compiled static-boundary census
content-address check: the tracked
`2026-07-20-cross-mode-performance-frontier.json` is already modified in the
dirty worktree and hashes to
`c5077f06e2af55bf5d6ef1d4ae9bec2064048844299a0e9480e4268229291be0`,
while the untouched July 31 census records
`96dcfc3a443b0f5de892b229a9e2a40789087c6558dbac3f58da46ce9245c25e`.
M1 changes neither input. The historical census was not relabeled without
rerunning its 66-row evidence collection.

Every Go file is below 367 lines and every test finishes well below one
minute. Work used a serialized disk-backed `/var/tmp` cache with
`GOMAXPROCS=2` and `GOMEMLIMIT=2GiB`.

The 170,036 KiB main cache, zero-byte aborted wrapper workspace, and
141,200 KiB cold final-check cache were removed. No direct `/tmp/able-*`
directory remains.

## Source identities

| File | Lines | SHA-256 |
|---|---:|---|
| `contract.go` | 247 | `fc6dd9dbfcf72dae60016aef85cc9f37e4d14c5941b1c7f4ca9d83f3e23de769` |
| `heap.go` | 293 | `a5b493c92de3b41b0370b34854bc865c0d214a3e4b3bd7b15d8b341e1a50cbce` |
| `fields.go` | 111 | `3f4f2d45f6567b631aedba4de619e6328b6518e463d2f0564bccec26895915d6` |
| `collect.go` | 111 | `172842c86db3e30141140acc9766add34a827404ff8fe0f4d111fd85ac1952ec` |
| `host.go` | 164 | `d6e3901c3923849c217abc04eb16ec3817cab8d9dd5de515b2ba76d642b5de29` |
| `roots.go` | 107 | `7d16b5e3530802a501a0685b94b573ff492e3bed285bb7ad6f8f1db21f30db85` |
| `instance.go` | 60 | `0ca9676ad6bf7a2d109cf40a67296a7a91c8607feceaf132078697c70d97a677` |
| `conformance.go` | 366 | `e6b7761552efb0165810c9611727032cfd89046dca206e07c59c4efc487db068` |

## Next recommendation

Complete M2: freeze a validated, execution-complete program image before an
instance can start.

Why next: M1 provides one state owner, but current function, definition, type,
source, and call metadata still depend on legacy AST and Go pointers. A live
semantic engine cannot eliminate ordinary boxing/crossings until those
dependencies become stable image IDs.

What it entails: inventory the existing semantic-ABI image/flow lowering,
lower every required function and definition into deterministic symbol, type,
definition, source-location, block, and call-target tables, and validate the
capability/extern/dynamic/concurrency census before mutable roots are
allocated. Add shadow lowering for Fixed Width 128, Array Slice Window,
Distance Field, and Future Await Race. Do not add interpreter dispatch or
change the default engine.

Why it is important: M2 makes unsupported programs reject before evaluation
and gives M3 an AST-free program representation. That is the prerequisite for
one semantic bytecode instance with zero ordinary compiled/interpreted
crossings.
