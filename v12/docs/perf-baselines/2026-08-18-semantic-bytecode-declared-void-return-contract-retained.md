# Semantic bytecode declared-void return contract retained

Date: 2026-08-18

Decision: retain one general semantic-flow lowering correction for ordinary
functions declared to return `void`. The function body and any explicit return
expression are still evaluated, including side effects, but the value carried
by every completed return is the canonical semantic `void` value.

## Language contract and retained rule

The v12 specification and both Go reference interpreters already agree:

- any expression can be coerced to `void`, with its produced value discarded;
- the final expression of a declared-`void` function is evaluated and ignored;
  and
- an explicit `return expression` in such a function evaluates the expression
  and then completes with `void`.

Semantic flow lowering was the outlier. It returned the final expression's
register, or the explicit return expression's register, without applying the
declared function return contract. The retained lowerer records the function's
alias-normalized declared return type and substitutes a semantic `void`
constant only after lowering the source expression. This preserves side
effects and fixes both implicit and explicit completion.

The rule applies to all ordinary declared-`void` functions. It contains no
application, benchmark, member, container, nominal-type, or source-file
condition and adds no semantic ABI opcode, boxing path, interpreter crossing,
or execution-context change.

## Broad evidence and executable witnesses

A frozen census covers 12 unlike applications: the complete eight-application
admission suite plus `array_slice_window`, `distance_field`,
`fixed_width_128`, and `future_await_race`. It finds 28 reachable declared-
`void` functions. Every return site now uses a register loaded from a semantic
`void` constant. The 3,769-byte inventory hashes to
`65762fef85d3ce7c70779f1337f658feaa468540e6f7b3132a4006c9be04a98c`.

Two unlike shared fixtures independently exercise the contract:

- an implicit final no-else `if` in a user-struct method preserves a field
  mutation and returns truthy `void`, producing `true` and `1`; and
- an explicit `return` of a field assignment in a free function evaluates a
  different user-struct mutation, discards the assigned value, and returns
  truthy `void`, producing `true` and `7`.

Tree-walker, legacy bytecode, and semantic execution agree on both fixtures.
The semantic executor repeats each witness three times with zero ordinary
crossings and no live host objects. A focused flow guard also covers direct
`void`, explicit return, and a type alias to `void`, while proving the discarded
non-void expression was still lowered.

## Eight-application result

Only the unsupported argument builtin is masked in test-owned program copies.
The matrix repeats three times and is 2,178 bytes at SHA-256
`a459915d1f7f0fdbe0fc224e73c58254641decd9b0104e6b602ea03353da52af`.

| Application | Preparation | Execution | Boundary |
| --- | --- | --- | --- |
| `concurrent_audio_voices` | prepared | canonical | zero ordinary crossings |
| `concurrent_graph_visitors` | rejected | not started | exact `Deque<T>.with_capacity` preflight boundary |
| `concurrent_packet_codecs` | prepared | canonical | zero ordinary crossings |
| `concurrent_scene_tiles` | prepared | canonical | zero ordinary crossings |
| `concurrent_state_machines` | prepared | canonical | zero ordinary crossings |
| `concurrent_stateful_pipeline` | prepared | canonical | zero ordinary crossings |
| `concurrent_tree_folds` | prepared | canonical | zero ordinary crossings |
| `versioned_telemetry_pipeline` | rejected | not started | `TelemetryWindow<T>.with_capacity` preflight boundary |

Packet now completes with its canonical 16,384-item result and zero ordinary
crossings. The other five canonical programs are unchanged. Graph and telemetry
continue to fail closed before execution, so no known prepared application
fails after start.

The earlier eight-application declared-void propagation inventory remains 18
rows. Its corrected return-register representation is 2,344 bytes at SHA-256
`6b143388e374430816e85b817f4ca9665302acc2502a9ff2d0f1fc0a12484a5f`.

## Verification and scope

- the full eight-application matrix passed three times in 17.407 seconds;
- semantic flow passed in 0.020 seconds and semantic ABI in 0.002 seconds;
- program lowering passed in 50.520 seconds;
- full semantic runtime passed in 78.226 seconds;
- `cmd/able` passed in 50.952 test seconds, 64.37 wall seconds, at 784,516 KiB
  peak RSS;
- the focused fixture parity guard passed in 0.165 seconds; and
- the full interpreter package passed in 151.076 seconds.

Verification used `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a disk-backed
`/var/tmp` workspace. No semantic ABI format, executor, stdlib, legacy
interpreter, language, dependency, production program-argument, selector,
named-container, benchmark-specific, non-primitive nominal, or WASM change was
made. The reference interpreters required fixtures only because their existing
behavior was already correct.

No performance A/B is due. Production semantic selection still stops at the
unsupported argument builtin, so CLI timing would measure legacy bytecode
fallback rather than this corrected semantic path.

## Next recommendation

Next refresh direct semantic program-argument admission across the complete
eight-application suite and retain production support only if all six proven
applications prepare and finish canonically while graph and telemetry remain
rejected before start.

Why: declared-void coercion removes the final known post-start correctness
failure. Program arguments are now the remaining production-selection gate
shared by all eight applications.

What it entails: supply an immutable, instance-owned argument snapshot to the
semantic `args` service; verify repeated instances, empty and non-empty
arguments, cache/lifecycle isolation, cleanup, and fallback prohibition; then
repeat the full matrix three times through the production-neutral selector
path. Retain the production selector change only if the six canonical outputs,
zero ordinary crossings, and two pre-start rejections remain exact. Honest
Go/Python/Ruby timing follows only after production selection is proven.

Why it matters: this is the narrow bridge from a correctness-proven opt-in
semantic engine to measurable production bytecode performance. It prevents
argument delivery from reintroducing boxing or compiler/interpreter crossings
and makes the next performance comparison representative of the intended
single-owner runtime.
