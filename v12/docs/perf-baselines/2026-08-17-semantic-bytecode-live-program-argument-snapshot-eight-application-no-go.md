# Live semantic program-argument snapshot: eight-application no-go

Date: 2026-08-17

Decision: reject and remove the live candidate. The authorized ownership model
was correct, but the candidate admitted none of the eight projected
applications and therefore failed the tranche's broad acceptance gate.

## Candidate result

The live implementation copied arguments before image preparation without
putting them in the image-cache key. After executor preflight it allocated
semantic Strings directly into one pinned executor-owned root.
`__able_os_args/0` returned a fresh semantic Array per call over the immutable
String cells. Executor cleanup released the root exactly once. No
`runtime.Value`, legacy interpreter/runtime owner, nominal special case, or
post-start fallback was introduced.

Three live lifecycle runs passed fresh-Array identity, String sharing, Array
mutation isolation, empty and non-empty snapshots, missing/malformed state,
root transfer, and complete collection. Three CLI runs selected a direct
kernel-argument program with explicit arguments, demonstrated a cache miss
then hit with different launch values, and kept a deliberate post-start error
inside semantic execution. The focused runtime and CLI lanes took 8.907 and
4.765 seconds.

## Broad gate failure

Removing the first `__able_os_args/0` error did not prepare any projected
application. Three identical inventories produced zero of eight prepared
executors. The candidate row encoding was 2,212 bytes at SHA-256
`0bd2a1f50977179f576ea93d704dbf7e274f8c955e8304442466636977415488`.

The next first error was:

| Application | First executor error after the candidate |
| --- | --- |
| `concurrent_audio_voices` | `main: unresolved call target args/0` |
| `concurrent_graph_visitors` | `build_graph: unresolved call target with_capacity/1` |
| `concurrent_packet_codecs` | `build_delta_stream: unresolved call target with_capacity/1` |
| `concurrent_scene_tiles` | `main: unresolved call target args/0` |
| `concurrent_state_machines` | `main: unresolved call target args/0` |
| `concurrent_stateful_pipeline` | `main: unresolved call target args/0` |
| `concurrent_tree_folds` | `build_tree: unresolved call target with_capacity/1` |
| `versioned_telemetry_pipeline` | `TelemetryWindow<T>.with_capacity: unresolved call target with_capacity/1` |

Because no application selected, verifier-backed application execution and
performance A/B were not due. Retaining the dormant feature would not satisfy
the project rule that a live change help unlike applications.

This invalidates the prior eight-application admission projection. The
architecture report observed only the first executor error per application;
it could not prove that removing that error left no later blocker. Its exact
argument-boundary inventory remains valid, but its admission projection does
not.

## Restored state

All live snapshot, builtin, lifecycle, and CLI changes were removed. The
production-neutral feasibility tests remain. The restored focused snapshot
and CLI lanes pass in 3.055 and 3.204 seconds, and full semantic runtime passes
in 28.142 seconds. The rebuilt restored CLI has SHA-256
`5da00e421c897572a3d7339ff88e1c745ac7b5bf824f1e58b8f07e6785b1b886`,
exactly matching the preserved pre-candidate binary.

No production runtime, image/ABI, CLI, compiler, stdlib, legacy owner,
language, dependency, nominal, benchmark-specific, or WASM change remains.

## Next tranche

Complete production-neutral feasibility for general program-image static call
association across the newly exposed `args/0` and `with_capacity/1` shapes.
Inventory every corresponding image target and whole-program call record in
the eight applications, distinguish imported functions from generic/static
Array methods, and model a deterministic resolver using only package, owner,
arity, source, and callable identity. It must fail closed for dynamic,
ambiguous, nominal-specialized, and source-mismatched calls and must enumerate
later blockers rather than stopping at one first error.

This is important because both observed failures are in the same general call
association pipeline. A verifier-backed structural rule may clear the true
shared frontier without adding `args`, `with_capacity`, Array-container, or
application-specific branches; only after that proof should live argument
support be reconsidered as part of a complete eight-application admission.
