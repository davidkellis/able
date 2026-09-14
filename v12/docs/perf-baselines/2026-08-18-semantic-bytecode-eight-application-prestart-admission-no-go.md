# Semantic bytecode eight-application pre-start admission: no-go

Date: 2026-08-18

Decision: retain the production-neutral admission guards, but retain no live
program-argument, selector, runtime, or image change. The current program image
does not contain a general static fact that rejects both post-start failures
while preserving all five canonical controls.

## Refreshed admission matrix

With only `__able_os_args/0` replaced in test-owned program copies, the frozen
eight-row JSON is 2,230 bytes at SHA-256
`73d09cc8a4ba8e4533345aae0e7498e35c8be4a041fc4ffbd5ad5007a77b6211`.
It reproduced exactly in three runs:

| Application | Preparation | Execution | Ordinary crossings |
| --- | --- | --- | ---: |
| `concurrent_audio_voices` | prepared | canonical | 0 |
| `concurrent_graph_visitors` | prepared | runtime error | 0 |
| `concurrent_packet_codecs` | prepared | runtime error | 0 |
| `concurrent_scene_tiles` | prepared | canonical | 0 |
| `concurrent_state_machines` | prepared | canonical | 0 |
| `concurrent_stateful_pipeline` | prepared | canonical | 0 |
| `concurrent_tree_folds` | prepared | canonical | 0 |
| `versioned_telemetry_pipeline` | rejected | not started | 0 |

The five canonical rows reproduce their exact verifier output. Graph begins
execution and later compiles `Deque<T>.with_capacity`, which fails at its
unresolved `with_capacity/1` call. Packet begins execution and later gives
`decode_stream` a `nil` value where a nominal struct is required. Telemetry is
already safe: preflight rejects `TelemetryWindow<T>.with_capacity` before the
executor starts.

## Static facts tested

The 54-row runtime-member inventory is 16,592 bytes at SHA-256
`c787371f6c6da9b571277e5cf79b01856dbc64a2a8e7c0c7aacd99d1938ca58a`.
Every canonical application contains runtime-resolved members, including
dynamic and interface receivers. Rejecting their presence would discard all
five safe controls and is therefore not a valid admission rule.

A conservative test model collected member names from the reachable image and
compiled every program function with a matching qualified suffix. It left all
five controls and packet unchanged and rejected graph, but for the wrong
reason: the first failing candidate was unrelated
`HashMap<K,V>.with_capacity`, not the runtime-selected
`Deque<T>.with_capacity`. This model depends on call names, fans out across
unrelated nominal definitions, and violates the project's general lowering
and admission constraints. It was not advanced into production.

Packet's previously isolated declared-return defect also lacks a safe current
image predicate. The 18-row declared-`void` inventory is 2,343 bytes at
SHA-256
`e9c463586b1fcb9ce498d04b85e9394896eed88c57c9c336e5061e8377d1b3a5`.
Every canonical control has declared-`void` functions containing propagation.
Packet additionally has `push_word`, but the decisive member calls and their
propagation registers are typed `dynamic` in the flow image. Rejecting the
broad shape loses correct programs; rejecting the extra source shape would be
benchmark-specific rather than a semantic safety proof.

Graph and packet therefore remain different failure owners. Preparation is
not yet equivalent to safe start, and no name-independent pre-start rule in
the present image proves both programs unsafe.

## Verification and retained scope

- the matrix, runtime-member inventory, latent compilation rejection, and
  declared-`void` overlap guards passed three times in 40.420 seconds;
- full `internal/semanticruntime` passed in 66.298 seconds; each individual
  test remains below one minute;
- `go test ./cmd/able` passed in 52.606 seconds; and
- no production runtime, selector, semantic ABI/image, compiler, stdlib,
  language, dependency, legacy interpreter, nominal special case,
  benchmark-specific rule, or WASM path changed.

No performance A/B is due. Production selection still stops at
`__able_os_args/0`; timing the CLI would measure legacy bytecode fallback, not
the five correct semantic executions.

## Next recommendation

Next complete production-neutral exact receiver-to-definition identity
feasibility for late runtime member calls across graph visitors, telemetry,
and at least three unlike canonical controls.

Why: graph escapes preflight because the executor does not compile the actual
runtime-selected member body until after execution starts. The rejected
method-name fanout proves that names cannot safely approximate that identity.

What it entails: inventory the concrete definition and implementation records
that can satisfy each late member site; derive candidate sets only from frozen
program identities, receiver types, arity, and implementation metadata; then
compile exactly those candidates in a test-owned preflight model. Require
graph and telemetry to reject before start while audio, scene, and an unlike
canonical control continue to prepare and execute exactly in three runs.

Why it matters: exact late-body closure is the general prerequisite for the
no-fallback-after-start invariant. It can close graph's real safety hole
without named-container rules and provides the structural foundation needed
before packet's separate return-contract blocker or live program arguments can
be reconsidered.
