# Semantic bytecode late-member exact identity feasibility authorized

Date: 2026-08-18

Decision: authorize a live implementation of exact receiver-scoped late-member
reachability. The production-neutral model rejects graph through the actual
`Deque<T>.with_capacity` function identity, preserves three unlike canonical
controls, and fails closed without global method-name fanout.

## Frozen identity inventory

The inventory covers graph visitors, telemetry, audio voices, scene tiles, and
state machines. Its 28 rows encode to 10,854 bytes at SHA-256
`3eff803812ce322a2f53cafb6f890670e43505b92192a61362853a67e3116a4d`.

For every non-interface late member site, the test model follows only frozen
flow-image facts:

- a concrete register type;
- a field type reached through `GetMemberValue` and its owning struct record;
- `Self` reached through the caller function's exact definition-member record;
  or
- a `LoadGlobal` type reference.

Those facts must resolve to exactly one `ProgramDefinition`. The requested
member is then considered only inside method definitions for that receiver's
exact package and target type, with arity validation, and must yield exactly
one frozen `ProgramFunction` ID. Missing, ambiguous, wrong-arity, and
multi-function cases produce no candidate.

Graph's failing site resolves as follows:

| Fact | Frozen value |
| --- | --- |
| Source | `able-stdlib/src/collections/queue.able:17` |
| Receiver producer | `LoadGlobal Deque` |
| Nominal definition | ID 335, package `able.collections.deque`, `Deque` |
| Method record | `with_capacity`, matching receiver and arity |
| Function | ID 164, `Deque<T>.with_capacity` |

The prior rejected name-fanout model reached unrelated
`HashMap<K,V>.with_capacity`. The exact model never admits that function:
`HashMap` has a different nominal definition identity. Member text is used
only to select a member within the already-unique receiver definition; it is
never used to search unrelated owners.

## Preflight model result

The five-row result is 870 bytes at SHA-256
`98eb52901519b17fa01e4e1d519e7bf7cec521032affb75ec40b68b96caf17ee`:

| Application | Exact candidates | Attempted | Result |
| --- | ---: | ---: | --- |
| `concurrent_audio_voices` | 3 | 3 | canonical, zero crossings |
| `concurrent_graph_visitors` | 5 | 2 | rejected on exact `Deque<T>.with_capacity` body |
| `concurrent_scene_tiles` | 2 | 2 | canonical, zero crossings |
| `concurrent_state_machines` | 1 | 1 | canonical, zero crossings |
| `versioned_telemetry_pipeline` | 0 | 0 | unchanged existing preflight rejection |

Graph is rejected before execution with:

```text
function Deque<T>.with_capacity: unresolved call target with_capacity/1
```

The controls reproduce exact canonical verifier output. Telemetry continues to
reject `TelemetryWindow<T>.with_capacity` during ordinary executor preflight;
the model does not need to weaken or replace that boundary.

## Fail-closed guards

The test-owned rule rejects:

- a missing receiver definition;
- two receiver definitions with the same visible nominal spelling;
- a member with the wrong arity; and
- the unrelated same-name `HashMap.with_capacity` function.

It performs no execution, allocation, heap inspection, application-name
lookup, container-name branch, or source-specific decision. The selected
function IDs come from general nominal definition/member metadata already in
the frozen program image.

## Verification and retained scope

- inventory, exact preflight, and fail-closed guards passed three times in
  16.674 seconds;
- full `internal/semanticruntime` passed in 71.957 seconds; each individual
  test remains below one minute;
- `go test ./cmd/able` passed in 53.101 seconds; and
- no production reachability, executor, semantic ABI/image, compiler, stdlib,
  language, dependency, legacy interpreter, selection, named-container rule,
  benchmark-specific rule, or WASM path changed.

No performance A/B is due because production selection and execution are
unchanged.

## Next recommendation

Next implement this exact receiver-scoped edge in frozen program reachability,
then repeat the full eight-application pre-start admission matrix.

Why: the feasibility model proves current program metadata can identify
graph's actual late body without the invalid method-name approximation, but
production still compiles it only after execution starts.

What it entails: extend the AST-free frozen reachability walk to follow
concrete register, field, `Self`, and direct type-reference origins only when
they resolve to one definition and one arity-compatible function. Mark those
functions reachable so ordinary executor preflight compiles them. Add missing,
ambiguous, arity, unrelated-owner, and unchanged dynamic/interface guards;
then require graph and telemetry to reject before start while all five
canonical masked programs remain exact across three runs. Keep packet's
separate return-contract failure and program arguments out of this tranche.

Why it matters: this turns the checked identity proof into the general
no-late-compilation invariant needed for no fallback after semantic execution
starts. It closes graph's safety hole without nominal special cases and is the
last structural prerequisite before packet and live program arguments can be
reconsidered.
