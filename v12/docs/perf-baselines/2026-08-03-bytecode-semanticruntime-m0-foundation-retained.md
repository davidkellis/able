# Bytecode semantic-runtime M0 foundation retained

Date: 2026-08-03

## Decision

Retain the production-neutral `internal/semanticruntime` M0 ownership contract
and admit M1, the non-executing promotion of the retained heap and root model.

M0 changes no production execution. No interpreter, VM, runtime, compiler,
stdlib, language, benchmark, dependency, fixture, or WASM behavior imports or
calls the new package.

## Retained implementation

The new package contains:

- an immutable program/semantic-ABI/ownership-ABI `Contract`;
- a capability census that rejects zero IDs, empty names, invalid kinds, and
  duplicate IDs;
- enumerations for the seven ownership domains, three value destinations,
  five root categories, nine structured host-effect categories, and five
  capability categories;
- a checked JSON policy assigning every current runtime kind one destination;
- a generator that joins that policy to the retained semantic-ABI manifest;
- a generated 31-kind/seven-domain ownership manifest with pinned semantic and
  ownership identities; and
- focused contract, drift, malformed-policy, dependency, and reverse-import
  tests.

The package deliberately has no heap, object allocation, mutable root table,
continuation, scheduler, opcode dispatch, interpreter selection, CLI flag, or
compiler bridge.

## Generated ownership result

The generated manifest contains exactly:

| Class/destination | Kinds |
|---|---:|
| immediate cell | 7 |
| shared semantic heap | 20 |
| host registry | 4 |
| total | 31 |

All seven internal domains occur once:

1. values/identity;
2. collections;
3. environments/closures;
4. definitions/types;
5. frames/control;
6. errors/cleanup; and
7. host roots/effects.

The ownership manifest identity is
`6cc63a9f1dfb484b274f8abb4c3c8b0cc093f32f8f735fc88b801cd5e0d574b8`.
It hashes the canonical ownership policy together with the current semantic
ABI identity. A runtime kind, class, domain, destination, layout, or semantic
ABI change therefore makes generation or validation fail until explicitly
reconciled.

## Dependency boundary

Current direct imports:

```text
able/interpreter-go/internal/semanticruntime
  -> able/interpreter-go/internal/semanticabi

able/interpreter-go/internal/semanticruntime/cmd/ownershipgen
  -> able/interpreter-go/internal/semanticabi
```

The test checks the complete transitive graph and rejects:

- `pkg/ast`;
- `pkg/runtime`;
- `pkg/interpreter`;
- `pkg/compiler`;
- `pkg/compiler/bridge`; and
- `internal/semanticabi/gobinding`.

A module-wide reverse-import test also proves that no production package
imports `internal/semanticruntime` in M0. The architecture gate now includes
both ownership generation and the M0 package tests.

## Verification

The focused M0 gate checks the runtime-kind manifest first, then ownership
generation, then both M0 packages:

```text
just bench-semantic-runtime-m0-check

ok able/interpreter-go/internal/semanticruntime                  0.162s
ok able/interpreter-go/internal/semanticruntime/cmd/ownershipgen 0.002s
```

The complete `just bench-architecture-budget-check` passes with M0 included.
It covers the nine retained semantic-ABI packages, both M0 packages, every
generated ABI/flow/heap/binding artifact, the rejected live-pilot guard, the
23-closure ledger, and the architecture evidence chain.

Every new Go source or test file is below 300 lines:

| File | Lines |
|---|---:|
| `contract.go` | 248 |
| `contract_test.go` | 126 |
| `imports_test.go` | 76 |
| `ownership_generated.go` | 53 |
| `cmd/ownershipgen/main.go` | 281 |
| `cmd/ownershipgen/main_test.go` | 109 |

All individual tests finish far below one minute. Work used a serialized,
disk-backed `/var/tmp` cache with `GOMAXPROCS=2` and `GOMEMLIMIT=2GiB`.

## Source identities

| File | SHA-256 |
|---|---|
| `contract.go` | `186d9aa19e2d3d4c5ba14ff33bb6566552ad89a2d64e95dcee19af3cb0bd73ae` |
| `ownership_policy.json` | `54f13b9e0ed296513c7f17bb2d88e105a839413f29eecc6d9bc6e341f59f5786` |
| `ownership_generated.go` | `c6d43231cfbca89381611a5e76c66eb8bf4c86c0ad9315533d0da7808e1cdc55` |
| `contract_test.go` | `e9c36813892b855a9956e4720f41ef36c26deeee745a063b8e8eda1652cb3b01` |
| `imports_test.go` | `299b44a67566579f617d37bdf75b8b310f77c3916cc99fddd1dbb0eeaf8adfde` |
| `cmd/ownershipgen/main.go` | `2eb30c48683c57b8ebd707ecb55d84cc613e355af941b4e6035d4596092a2dc8` |
| `cmd/ownershipgen/main_test.go` | `c167ad0c3c30c0e53f39355de89bf221984cb7096757baf2282fb9d23ee0a189` |

## Next recommendation

Complete M1: promote the retained generation-checked heap and host-root model
into `internal/semanticruntime` without copying it and without adding an
execution entry point.

Why next: M0 now pins every owner and prevents forbidden imports. The next
dependency in the acyclic plan is the single state owner that future image and
engine work will consume.

What it entails: move/promote the retained heap allocation, field validation,
generation checks, collection storage, wide scalar, host registry, tracing,
cycle collection, and root enumeration into focused semantic-runtime files.
Make the existing heap and Go-binding conformance suites test that promoted
implementation, while keeping the Go binding test-only. Add an `Instance`
that composes immutable image identity with heap, host, root, and capability
ownership, but exposes no interpreter dispatch.

Why it is important: promoting rather than copying the model establishes one
real heap implementation before values, frames, or effects become live. It
prevents M2/M3 from building on a test-only model or creating a duplicate Able
runtime.
