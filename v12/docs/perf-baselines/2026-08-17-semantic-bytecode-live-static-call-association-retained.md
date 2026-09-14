# Live semantic-bytecode static-call association retained

Date: 2026-08-17

Decision: retain the guarded live structural association. It replaces
qualified-owner substring inference only for exact-source, flag-free
local/imported/member calls with a frozen selected function. It fixes the 18
authorized rejections across all eight applications without resolving either
deferred builtin disposition or changing production selection.

## Retained rule

The live resolver now treats exact whole-program records as semantic identity:

- the image and whole-program source spans must be present and exactly equal;
- image and program call kinds must agree and must be local, imported, or
  member;
- dynamic calls and flagged index/range sites do not enter the new path;
- local/imported package identity must agree across the image target, program
  call, and selected function;
- concrete image and selected owners must agree after the existing general
  alias normalization;
- target and selected arity must agree, including the existing member receiver
  relationship; and
- the frozen function index must name a function with the exact call name and
  parameter count.

Ownership is no longer inferred from a selected function's display-oriented
qualified-name text. No call name, application, named container, or
non-primitive nominal type appears in production logic. Missing-source,
unsupported-flag, builtin, or otherwise ineligible sites retain the prior
resolver path.

## Eight-application live inventory

The actual resolver was run over the same transitive function, closure, and
callable-image inventory used for authorization. All function bodies were
marked precompiled only inside the test probe so each site could be classified
without first-error recursion.

The stable result is:

- 22 exact sites;
- 20 direct selected-function dispositions across all eight applications;
- all 18 previously rejected owner-text cases now associate structurally;
- one unchanged dynamic-member disposition inside
  `Queue<T>.with_capacity`; and
- one unchanged unresolved builtin/no-callable disposition inside
  `TelemetryWindow<T>.with_capacity`.

The 8,217-byte live inventory has SHA-256
`f5e93f7b546f9cb4ebd11244a5971ac51907479aff412338b6146b0e8c0c30fb`.

## Preparation and execution frontier

A test-only probe replaced the unsupported `__able_os_args/0` image target
with the already-supported zero-argument Array constructor and updated only
the copied function's code identity. No program call record, source, or
production path changed. This represents the empty argument value used by the
seven applications without explicit arguments and exposes later boundaries.

Seven applications then prepare. `versioned_telemetry_pipeline` alone remains
at its previously enumerated `TelemetryWindow<T>.with_capacity` builtin/no-
callable error. The 694-byte preparation inventory has SHA-256
`884dffa5e191ec12a94361bc61404e972cd7d09f92477e10299d3a1288ed1577`.

Execution produces four distinct downstream dispositions:

- `concurrent_state_machines`, `concurrent_stateful_pipeline`, and
  `concurrent_tree_folds` reproduce their independently recorded canonical
  outputs with zero ordinary crossings and complete cleanup;
- `concurrent_audio_voices` and `concurrent_scene_tiles` execute with zero
  ordinary crossings but reproducibly fail their canonical output verifiers;
- `concurrent_graph_visitors` advances through Queue construction and then
  stops at `Deque<T>.with_capacity: unresolved call target with_capacity/1`;
  and
- `concurrent_packet_codecs` advances into `decode_stream` and stops with
  `semanticruntime: value is not a nominal struct`.

These are checked downstream boundaries, not reasons to broaden the retained
association rule. In particular, the earlier argument-snapshot authorization
must not be restored across all eight applications until these correctness
failures are understood.

## Verification

- All static-association model, live resolver, preparation, execution, and
  fail-closed tests pass three times in 31.115 seconds.
- Full `internal/semanticruntime` passes in 49.864 seconds.
- Full `cmd/able` passes in 52.489 seconds.
- `internal/semanticabi` passes in 0.002 seconds.
- `internal/semanticabi/programlower` passes in 51.850 seconds.
- The modified production file is 595 lines; new test files are 200 and 479
  lines. Every individual test and package gate remains below one minute.

Production still stops all eight applications at `__able_os_args/0`, so this
tranche changes no selection or timed application execution. A performance A/B
would measure no admitted behavior and is not due. No compiler, CLI behavior,
program/image format, stdlib, legacy runtime/interpreter, language, dependency,
application-specific, named-container, non-primitive nominal, benchmark-
specific, or WASM change was made.

## Next tranche

Complete production-neutral divergence feasibility across
`concurrent_audio_voices`, `concurrent_scene_tiles`, and
`concurrent_packet_codecs`. Compare semantic-runtime values and control flow
against the canonical bytecode/tree-walker results at the earliest differing
interface/callable/nominal boundary. Determine whether one general semantic
owner explains the two verifier mismatches and the packet nominal-value error.
Fail closed and retain no code unless one rule covers all three unlike
applications.

This is important because correctness precedes performance and selection. A
shared fix could make the already associated, native-carrier path safe for
three or more applications; without it, restoring program arguments would
silently select incorrect executions.
