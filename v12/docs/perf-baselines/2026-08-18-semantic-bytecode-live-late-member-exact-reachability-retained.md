# Semantic bytecode live exact late-member reachability retained

Date: 2026-08-18

Decision: retain exact receiver-scoped late-member edges in frozen program
reachability. Graph's actual `Deque<T>.with_capacity` body is now compiled and
rejected during ordinary executor preflight, before semantic execution starts.
The rule is general, name-independent outside the already-proven receiver
definition, and fails closed.

## Retained production rule

The AST-free frozen reachability walk now examines dynamic-owner member
invocations and derives receiver identity only from facts already encoded in
the frozen function image:

- a concrete register type;
- a field type reached through `GetMemberValue`;
- the caller method's exact `Self` owner; or
- an unshadowed direct type reference loaded with `LoadGlobal`.

An edge is added only when those origins resolve to exactly one struct or union
definition and that definition has exactly one receiver-scoped,
arity-compatible method function. The method lookup is constrained by the
nominal definition's package and target type. The member name is therefore
used only inside an already-unique receiver identity; it never fans out across
unrelated owners.

Missing or ambiguous definitions, a real global shadowing a type spelling,
wrong arity, multiple receiver members, unrelated same-name owners, interface
receivers, and dynamic receivers without a concrete origin all add no edge.
Nested closures and callable images use the same rule under their owning
program function.

Production code contains no application, benchmark, source-file, named
container, or non-primitive nominal special case. In particular, it does not
mention `Deque`, `HashMap`, or `with_capacity`.

## Live eight-application result

Only the unsupported argument builtin was masked in test-owned program copies.
The eight-row matrix is 2,078 bytes at SHA-256
`c42ad8d6a2d79700e67c2b1df198ac6599caf393b640f35481c919623637d2e8`.

| Application | Preparation | Execution | Boundary |
| --- | --- | --- | --- |
| `concurrent_audio_voices` | prepared | canonical | zero ordinary crossings |
| `concurrent_graph_visitors` | rejected | not started | exact `Deque<T>.with_capacity` body |
| `concurrent_packet_codecs` | prepared | runtime error | unchanged nominal-struct return-contract path |
| `concurrent_scene_tiles` | prepared | canonical | zero ordinary crossings |
| `concurrent_state_machines` | prepared | canonical | zero ordinary crossings |
| `concurrent_stateful_pipeline` | prepared | canonical | zero ordinary crossings |
| `concurrent_tree_folds` | prepared | canonical | zero ordinary crossings |
| `versioned_telemetry_pipeline` | rejected | not started | unchanged `TelemetryWindow<T>.with_capacity` body |

Graph now fails before execution with:

```text
semanticruntime: executor preflight: function Deque<T>.with_capacity: unresolved call target with_capacity/1
```

This is the exact function identified by the authorized feasibility model, not
the unrelated `HashMap.with_capacity` body reached by the rejected method-name
fanout experiment. Five applications remain byte-for-byte canonical and
crossing-free. Packet remains the only program that prepares and then fails.

## Frozen evidence

- the expanded late-member identity inventory is 30 rows and 11,554 bytes at
  SHA-256 `983942cfa5fa99c441e87fb9ae88f5885155f908c2cc540ea37c0a011e756bd8`;
- the five-row live preflight result is 901 bytes at SHA-256
  `a464600daa4f16e052867af53e20ff8e7ffda3f3c24f498e606387e8533eba01`;
- the runtime-member inventory is 57 rows and 17,457 bytes at SHA-256
  `4f9f489e83797a21cf9fac7c7841e0a32797fee6a65425d40155e5b6d75b90be`;
- the live static-call census now contains 23 sites: 20 exact functions, one
  dynamic member, and two unresolved preflight boundaries. Its 8,600 bytes
  hash to `af15569fc0940399cb1938b90ebfa50dfcd29ab196e6aa5cb275ba7c0f7e4f98`;
  and
- its preparation census has six prepared and two rejected applications, 813
  bytes at SHA-256
  `698f17ed017c31524a0ceb91fd9c82f8b1606f58684fb6bbc41e593b0f9b30f2`.

Synthetic production-rule guards cover type-reference, concrete-register,
`Self`, and field origins. They also prove fail-closed behavior for global
shadowing, duplicate definitions, wrong arity, multiple receiver members,
unrelated owners, missing origins, and interface receivers.

## Verification and retained scope

- the complete focused reachability/runtime cohort passed three times in
  56.506 seconds;
- `go test ./internal/semanticabi ./internal/semanticabi/programlower -count=1`
  passed in 0.002 and 52.022 seconds;
- full `internal/semanticruntime` passed in 70.18 seconds at 190,068 KiB peak
  RSS; and
- `go test ./cmd/able -count=1` passed in 63.76 seconds at 780,280 KiB peak
  RSS.

Verification used `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a disk-backed
`/var/tmp` workspace. No compiler, semantic ABI format, executor, stdlib,
legacy interpreter, language, dependency, production program-argument,
selector, named-container, benchmark-specific, or WASM change was made.

No performance A/B is due in this tranche. Production semantic selection still
stops at the unsupported argument builtin, so CLI timing would measure legacy
bytecode fallback rather than the retained semantic path.

## Next recommendation

Next inventory declared-void ordinary-function return behavior across a broad
set of unlike semantic programs, retaining no runtime correction unless at
least two independent programs corroborate the same language-level defect.

Why: packet is now the sole application that passes preflight and fails after
execution begins. A previous general declared-void coercion made packet exactly
canonical and crossing-free, but one program did not satisfy the broad
retention gate.

What it entails: freeze all reachable declared-`void` functions whose return
register or propagation flow can carry `nil` or another value; find at least
two unlike executable witnesses; compare semantic, tree-walker, bytecode, and
spec behavior; then trial one general declared-return contract correction and
repeat the complete eight-application matrix three times. If no second
independent witness exists, retain no code and record the bounded no-go.

Why it matters: this is the remaining known post-start safety boundary. Closing
it generally would make packet the sixth canonical, crossing-free application
and remove the final correctness obstacle before production program arguments
and honest Go/Python/Ruby performance measurement can be reconsidered.
