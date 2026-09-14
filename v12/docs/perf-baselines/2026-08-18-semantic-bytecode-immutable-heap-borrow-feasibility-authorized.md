# Semantic Bytecode Immutable Heap Borrow Feasibility Authorized

Date: 2026-08-18

Decision: authorize one live, fail-closed A/B tranche for executor-private
borrows of fully initialized immutable semantic-heap objects. Retain the
test-owned model, the six-application profile summary, and this record. No
production executor, heap API, ABI, compiler, stdlib, legacy runtime,
selection, language, dependency, nominal special case, benchmark rule, or
WASM path changed in this feasibility tranche.

## Immediate question

Five warm CPU and allocation profiles were collected from each of the six
newly production-selected applications. Every process selected semantic
bytecode from a warm image cache, passed its external verifier, completed with
zero ordinary crossings, and used the same production binary.

`Executor.invokeInterfaceMember` is the largest exact ancestry present in all
six profiles, at 15.87%-35.68% cumulative CPU. It is not itself a bounded
optimization: most of that ancestry is the invoked Able method. The exact
repeated local work is the pair of defensive `Heap.Resolve` snapshots used to
read the immutable `InterfaceValue` and non-builtin `Function` records.

The question was whether those reads can use the executor's existing
generation-checked slot-borrow discipline without weakening the public
snapshot boundary or permitting mutable objects to escape. The production-
neutral answer is yes. The modeled read pair falls from seven allocations and
664 bytes to zero allocations, with an 18.14x local speedup. Application-scale
benefit remains unproven and requires a live repeated A/B.

## Six-application profile refresh

Profiles were serialized on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second process timeout, one warm-up, and five fresh
profiled processes per application. CPU and allocation profiles were captured
together and merged per application. The workstation was not required to be
idle. The disk-backed workspace was
`/var/tmp/able-v12-production-semantic-profiles-20260818`.

The production binary SHA-256 was
`97ead465048ad6ddbd61ac0a3acd76ea55b54c9c0162986a2d050c58a6e3c388`.
The 30-row run table SHA-256 was
`cf60c19b54bfde62e73a4cc32b9c8ab2476883b8a059ea723d9a2a1ae56f04a0`.

| Application | CPU total | Interface ancestry | Direct immutable resolves | CPU share | Direct sampled allocation | Allocation share |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 7.56s | 15.87% | 0.07s | 0.93% | 69.52 MiB | 6.50% |
| Packet codecs | 5.83s | 35.68% | 0.01s | 0.17% | 25.01 MiB | 4.13% |
| Scene tiles | 2.31s | 20.78% | 0.02s | 0.87% | 14.00 MiB | 3.37% |
| State machines | 0.95s | 34.74% | 0.02s | 2.11% | below sample floor | below sample floor |
| Stateful pipeline | 3.02s | 19.54% | 0.06s | 1.99% | 40.01 MiB | 0.70% |
| Tree folds | 1.30s | 33.08% | 0.03s | 2.31% | 0.50 MiB | 0.16% |

The table reports only `Heap.Resolve` edges called directly by
`interfaceValueRecord` and `invokeInterfaceMember`; it does not attribute
method-body descendants to the candidate. Allocation sampling did not catch a
direct edge in the shortest state-machine profile, while its CPU samples did.
This row remains evidence of repeated execution, not a claimed allocation
gain.

Other large ancestry was rejected or excluded:

- method bodies below interface invocation are real Able work, not interface
  overhead;
- `resolveMember` is large in audio, packet, and scene but absent from the
  other three profiles;
- `HostRegistry.Update` is a stateful-pipeline-only root-snapshot owner;
- primitive integer binary execution repeats, but its live predecoded plan
  already failed the broad application A/B gate; and
- legacy interpreter initialization remains accidental CLI ballast and is not
  part of selected semantic execution.

The new six-program evidence is a checked invalidation of the 2026-08-17
three-program decision that field cloning was only a one-family owner. It does
not reopen frame/register ABI, GC, general invocation, named-container, or
non-primitive nominal routes.

## Ownership-safe model

`Heap.Resolve` remains the external snapshot API: it validates identity and
readiness, then deep-copies every field and nested byte/cell/object slice. The
model confirms that mutating a returned snapshot cannot change the heap.

Executor code already uses unexported `resolveSlot` borrows for synchronous
internal reads and mutations. The authorized rule is narrower than that
existing mechanism:

1. validate generation and initialization through `resolveSlot`;
2. borrow only objects whose manifest descriptor is immutable;
3. expose no new public heap API and let no borrowed mutable slice cross an
   executor, host, root, or semantic ABI boundary; and
4. keep `Heap.Resolve` snapshots for mutable `BindingCell`, `Environment`,
   `Iterator`, `IteratorState`, and every external or mutation-preparation
   path.

The model covers immutable String, Function, InterfaceValue, and Error layouts
and explicitly freezes the four mutable exclusions above. The interface
fixture reads the exact InterfaceValue/Function pair used by non-builtin
interface invocation. Copied and borrowed checksums agree, stale/readiness
checks remain owned by `resolveSlot`, and the copied-snapshot mutation guard
passes.

## Local feasibility ceiling

Five one-second repetitions ran serially on CPU 15 with one Go worker and a
2 GiB Go memory limit:

| Path | Samples (ns/op) | Mean | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| Copied `Heap.Resolve` pair | 479.5, 480.0, 480.1, 492.7, 480.6 | 482.58 | 664 | 7 |
| Borrowed immutable pair | 26.52, 26.61, 26.65, 26.62, 26.60 | 26.60 | 0 | 0 |

The model is 18.142x faster locally and removes all modeled allocation. This
is only a local upper bound. Direct sampled CPU share is 0.17%-2.31% across the
applications, so fixed-affinity repeated application measurements—not this
microbenchmark—decide retention.

## Verification and scope

- all 30 selected profile runs passed their external verifiers and retained
  zero ordinary crossings;
- the snapshot-isolation, immutable/mutable classification, checksum parity,
  and allocation guards pass three times in 0.059 seconds;
- the feasibility allocation result repeats at 7.00 copied versus 0.00
  borrowed allocations per read pair;
- the complete semantic-runtime package passes with the test-owned model;
- the five-pair benchmark completes in 15.146 seconds;
- the new test file is below 1,000 lines and each test is below one minute;
- all large work used disk-backed `/var/tmp` with bounded Go concurrency and
  memory; and
- production behavior is unchanged, so no application A/B was due in this
  tranche.

## Next recommendation

Implement the live executor-private immutable-borrow rule and run a repeated,
verifier-backed baseline/candidate A/B across all six production-selected
applications.

Why: this is the largest exact eligible local owner repeated by the new broad
profiles after excluding the already rejected integer plan and unbounded
invocation ancestry. The ownership model removes seven allocations from the
common interface read pair without changing value carriers or crossing into
the legacy interpreter.

What it entails: add one unexported immutable borrow helper; convert only the
audited synchronous read sites for immutable layouts; retain copied snapshots
for mutable and external paths; add stale, uninitialized, collection,
snapshot-isolation, and mutable-rejection guards; then collect at least five
interleaved verified baseline/candidate pairs per application with selection,
crossing, cleanup, CPU, allocation, and peak-RSS evidence.

Why it is important: the semantic runtime cannot approach Python/Ruby while
ordinary immutable record reads repeatedly deep-copy nominal fields. The live
gate will show whether removing that ownership tax survives at application
scale; if it does not, the candidate must be removed and recorded as a no-go.
