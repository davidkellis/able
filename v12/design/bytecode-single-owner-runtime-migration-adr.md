# Bytecode Single-Owner Runtime Migration ADR

Date: 2026-08-03

Status: accepted architecture direction; production cutover not yet authorized

## Decision

**`authorize-single-owner-interpreter-instance-migration-planning`**.

Keep the bytecode performance target. Do not place a foreign engine over the
current Go-owned `runtime.Value` graph, and do not revise the target to match
the current interpreter. Authorize the next planning tranche for a one-way
migration of interpreter execution to one canonical semantic value/heap owner
at interpreter-instance scope.

This decision deliberately relaxes one prior planning constraint: a shared
runtime cut no longer has to be bounded below an interpreter instance. It does
not invalidate the measured closure showing that no smaller cut reaches three
unlike families. It accepts that result and selects the larger ownership
boundary because that is the only current architecture consistent with:

- lowering primitive values once into native cells or carriers;
- keeping identity-bearing values under one owner for their complete lifetime;
- crossing to Go only for explicit host effects;
- never packing and unpacking at ordinary calls, returns, loops, or collection
  operations; and
- eventually giving a faster engine a stable executable ABI without creating a
  duplicate Able runtime.

No production runtime, interpreter, compiler, stdlib, dependency, benchmark,
language, or WASM change is authorized by this ADR. Production work requires
the source-current ownership and dependency plan described below.

## Options considered

| Option | Decision | Reason |
|---|---|---|
| Keep the current target and add a foreign backend over Go-owned values | reject | Measured hot functions have primitive spans of only four to seven instructions. Values, frames, environments, collections, errors, futures, and externs remain Go object graphs, forcing dense callbacks or graph conversion. |
| Migrate interpreter instances to one canonical semantic owner | select for planning | It is the only route that can keep whole calls, loops, collections, identity graphs, and structured control on one side of the boundary. Existing codec, flow, heap, host-root, and Go-binding conformance work retires much of the foundational design risk. |
| Revise the bytecode Python/Ruby target | reject | The stated product mission remains authoritative, and no semantic or measurement defect justifies weakening it. |
| Hold indefinitely | reject as the active direction | The source-current closure correctly stops bounded experiments, but the maintainer has authorized an architecture-decision tranche. Planning the single-owner migration is reversible and does not yet change execution. |

## Relationship to completed evidence

The retained semantic-ABI work already provides:

- a pointer-free 16-byte value cell and generation-checked identities;
- a deterministic, validated, backend-neutral program image;
- execution-complete non-executing flow images for three unlike functions;
- exhaustive layouts for all 31 current runtime kinds;
- deterministic identity, mutation, cycle, root, host-lifetime, and stale-ID
  conformance models; and
- a test-only Go graph binding that exposed and then reconciled wide-Integer,
  Hasher, and Iterator ownership gaps.

The rejected live pilot is also authoritative. A call/return veneer regressed
four of six rows because it paid conversion while leaving all semantic
ownership in Go. This ADR forbids retrying that design.

The closed-region decision remains quantitatively correct: only Distance Field
has a bounded cut below the interpreter instance, while Fixed Width, Word
Frequency, Array Slice Window, and Reverse Complement require transitive
ownership of values, collections, environments, frames, dispatch, errors, and
host roots. This ADR chooses that interpreter-instance boundary instead of
pretending a smaller profitable cut exists.

## Required architecture

### One semantic owner

The v12 spec and the reference Go behavior remain authoritative. The migrated
runtime must have one canonical representation for interpreter-visible
primitive cells, identity objects, environments, closures, definitions,
collections, errors, iterators, and control state. Tree-walker and bytecode
execution may remain different engines, but they must share this owner rather
than maintain convertible object graphs.

Strict compiled applications continue using native Go primitive and static
Array carriers. They enter the semantic runtime only at already-explicit
dynamic, host, concurrency, or irreducibly polymorphic boundaries. This ADR
does not move ordinary compiled values into cells.

### One-way instance cutover

Fallback or engine selection occurs before an interpreter instance starts.
One program instance may not mix legacy and migrated identity-bearing heaps,
translate a live frame, or reconstruct values at ordinary call/return
boundaries. During development, legacy and migrated execution may coexist only
as mutually exclusive whole-instance implementations used for parity testing.

### Structured host effects

Files, clocks, processes, native functions, externs, futures, channels,
mutexes, cancellation, and other Go services use explicit capability and host
registry IDs. An engine yields a structured effect and resumes the same
continuation exactly once. Host calls must not expose or traverse the shared
heap through Go pointers.

### Backend sequencing

Do not select cgo, a JIT library, executable memory, or direct machine-code
generation yet. First make the Go reference interpreters consume the canonical
owner at whole-instance scope and prove semantic parity. A later backend must
execute the same validated program image and heap contract; it may not define
another value model or semantic operation set.

## Next tranche admission contract

Complete a **source-current single-owner migration dependency plan**, not a
production implementation.

It must:

1. inventory every production type and operation in the seven ownership
   domains: values/identity, collections, environments/closures, definitions/
   types, frames/control, errors/cleanup, and host roots/effects;
2. map each owner to the retained cell, heap, program-image, or host-registry
   contract, identifying exact unmapped fields and behaviors;
3. trace tree-walker, bytecode, runtime, compiler-dynamic-boundary, extern,
   scheduler, and fixture dependencies;
4. define an acyclic migration order that never introduces a live conversion
   veneer or two identity-bearing heaps in one interpreter instance;
5. identify the smallest whole-instance opt-in parity checkpoint and its
   complete rollback boundary;
6. select at least three unlike governing applications, including identity/
   mutation, error/control, and host-effect behavior; and
7. estimate file sizes, package boundaries, test duration, memory limits, and
   target-excess checkpoints before source work begins.

The plan may admit the first implementation stage only if every current runtime
kind and ownership domain has exactly one destination, all legacy crossings
are either eliminated or explicit host effects, compiled native-carrier
guarantees remain intact, and the stage has verifier-backed parity and rollback
gates.

## Rejected shortcuts

- no call/return cell veneer;
- no per-operation Go callback backend;
- no graph serialization at live boundaries;
- no benchmark, application, named-container, or non-primitive nominal rule;
- no duplicate language heap, scheduler, dispatch, error, or concurrency
  semantics;
- no weakening of exact identity, mutation, cleanup, diagnostics, cancellation,
  or fallback behavior;
- no compiled-mode regression or new compiled/interpreter fallback path; and
- no WASM work.

## Why this matters

The current bytecode gap is too large for transport and local opcode changes.
The native proxy says native whole-program execution is performance-capable,
but the boundary studies show that speed is unavailable while semantic state
remains a Go object graph. A single-owner interpreter-instance migration is the
only current route that pays representation and host transitions once while
preserving a single Able semantic authority.

The dependency-plan gate is important because the selected boundary is broad.
It makes the cost, ownership order, parity surface, and rollback point explicit
before any production source is changed.

## Next recommendation

Next complete the source-current single-owner migration dependency plan.

Why: the architecture direction is now selected, but the prior research is
dated and organized around feasibility stages rather than the current
production dependency graph. Beginning code without that graph could recreate
the rejected veneer or split identity ownership.

What it entails: perform the seven-domain inventory, dependency tracing,
one-way migration ordering, compiler-boundary audit, governing-application
selection, and staged parity/performance gates described above. Retain no
production code during that planning tranche.

Why it is important: this converts a broad architectural authorization into a
reviewable sequence whose first implementation step can be small, reversible,
and semantics-complete even though the final ownership boundary is an entire
interpreter instance.
