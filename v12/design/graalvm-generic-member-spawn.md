# Explicit generic member spawns

The JVM compiler accepts explicit generic calls through an open stored callable
field in a spawn expression, including safe navigation. The producer still owns
specialization and uses the shared semantic type graph. No container-specific
lowering, interpreter fallback, or new AST node is involved.

Full v12 conformance and the overall warmed 1.02× native Go target remain open.
The dated validation record describes the qualified compiler and workload scope.

## Calls, arguments, and task results

For `spawn holder.run<i64>(argument())`, resolve and snapshot the callable before
evaluating the argument. Both operations happen once in the caller. Arguments
run left to right, and their effects precede parameter conversion. A failed
preparation reaches the caller without starting the task. Only the selected
body and its result conversion run as task work. Argument-time mutation of the
field or imported symbol affects subsequent calls, not the captured task.

Safe navigation skips argument evaluation for a nil receiver. Stored callable
fields retain precedence. Explicit generic arguments use the ordinary producer
selection path; the old blanket member-spawn rejection was unnecessary.

An otherwise open new task can acquire a required payload from a declaration
such as `task:Future(Array i64):=spawn holder.run()`. This permits result-only
generic factory inference. The result contract is checked inside the task,
after body effects. An incompatible result fails that Future. This does not
adapt an already existing Future handle to a different payload type.

Pending nested handles, returned Error payloads, raised failures, false, nil and
actual void retain their distinct behavior. In particular, an Error returned by
a `!void` task is a resolved error-valued result; discard-to-void must not turn
it into success. General blocking task bodies continue on virtual threads.

## Contextual terminal literals

A block argument ending in an unsuffixed integer can adopt the selected numeric
parameter context after its prefix effects. For example, a producer parameter
of u128 accepts the terminal maximum-u128 literal in
`do { print("prefix"); 340282366920938463463374607431768211455 }`.
Nested blocks preserve the same provenance. This is confined to a syntactic
terminal literal, including unary minus; it is not general constant folding.
Stored values and explicitly suffixed values retain their concrete carriers.

JVM lowering shares the ordinary block emitter and its control-flow handling.
Producer metadata records the original terminal literal, so the generated unused
transport slot does not default it to i32. Prefix statements still execute in
the caller. An early return or break transfers control without submitting work.
User Value parameters retain default-literal validation.

The shared fixture exposed a Go reference-runtime gap: a dynamic call's wide
literal was evaluated as i32 before runtime parameter preparation. Both Go modes
now defer only the literal values that cannot already evaluate with their
checked/default carrier. Their internal transport never reaches a user body.
The existing block evaluator/lowerer supplies the same scopes, effects and
transfers. After argument evaluation, the selected parameter supplies the
carrier and validates bounds. Ordinary arguments retain their existing path.
Partial/native calls materialize their remaining default arguments as well.

Checked literal carriers remain available, including closed numeric unions.
Equivalent shorthand and explicit union spellings supply equivalent numeric
contexts. This does not establish a new general coercion rule for unions with
void. Bytecode preparation wraps standard overflow failures with the ordinary
runtime exception/context machinery, so caller rescue handles them as in the
tree walker. Existing raised Error payloads remain intact.

## Primitive task proof

The first typed-Future benchmark took 1.414543× native Go time. Its checked
result wrapper lost the existing PureCallable marker. The selected wrapper
preserves that marker only when the enclosed callable already has the closed,
bounded primitive-body proof and the requested result is primitive. The checked
call implementation is inherited unchanged by a marked subclass. A runtime
test of the enclosed marker selects the subclass.

Such a result projection performs bounded primitive checks/conversions. The
proved body cannot return a pending Future or invoke an unknown user conversion.
Unproved bodies and nonprimitive result contracts keep the ordinary wrapper and
virtual-thread execution. A blocking-body regression checks that adding a typed
primitive result cannot move general task work into the caller. Returned Error,
`!void`, nested-handle and wrong-result controls exercise the other paths.

Tiny proved tasks can be eliminated by Graal. Their ratios are not evidence for
general asynchronous workloads. The ordinary generic-worker row separately
requires an active Graal-compiled worker method before every timing window.

## Validation and boundaries

The new tests cover explicit/safe/bound member calls, receiver and symbol
snapshots, replacement visibility, caller argument/conversion failures, body
failures, result checks, nil skipping, wide literals and control transfer.
Shared exec fixture `13_39_generic_member_spawn` exercises all three runtimes.
Go controls also check overflow ordering, partial calls, default Value overflow,
and wide numeric result-union contexts. Failed prototypes remain separate.

The three new matched native Go workloads exercise safe field spawns, typed
field spawns and a general generic worker. Native Go uses function fields,
instantiated generics, goroutines and channels. An independent wrapping-i64
oracle checks all warmup/sample results. All five ordinary-host cohorts remain;
JIT logs establish warmup and check compilation activity during timed samples.
Earlier controls must be measured afresh on the selected compiler.

An exploratory static UFCS guard change was restored byte-for-byte after it did
not establish the proposed behavior. Invalid `Value` field-annotation probes
are not normative evidence. This checkpoint does not broaden §13.5's static
dynimport restrictions; explicit typed lambda bridges remain available.

All heavy jobs run serially through the verified 3 GiB runner with zero swap and
an 8 GiB host reserve. A mistakenly broad fixture selection hit its suite timeout
and was rerun with the intended selection; it was not an OOM. Very short scopes
with unavailable counters must be reported as unobserved, not as measured zero.
Cleanup is limited to this session's rebuildable caches and verified archives.
Frozen ancestors, v10/v11 and the archived stdlib stay untouched.

## Remaining work

Complete the normative acceptance matrix and remaining corpus cases, including
diagnostics, interface overloads and legacy concurrency/host boundaries. Extend
remaining callable/placeholder/Apply contexts, foreign constraint graphs and full
Value interchange. Qualify representative applications, concurrent workloads and
IO separately. Repeated-eval compilation reuse also remains open.

Some legacy fixtures expect runtime failures from statically invalid source or
embed a Go host target. Preserve their original evidence and establish valid
portable controls; weakening static checking to increase the compatibility count
would not establish conformance.

General union-with-void coercion, inferred/top-level propagation, possible Error
implementations for nil/void, qualified dynamic package headers and IndexError
declaration widths remain separate design questions. No wider rule was chosen.
Native Go AOT failures and root-wrapper fingerprint failures remain separate.

Evidence: `v12/docs/graal-generic-member-spawn-2026-11-05.json`.
Measurements: `v12/docs/perf-baselines/2026-11-05-graal-generic-member-spawn.md`.
Selected validation workspace: `/var/tmp/able-graal-generic-members-bonbhty5`.

Selected validation: Full JVM: 1378 roots/3446 terminal passes, 2 skips. Each strict Go mode: 3344 passes/3 skips across all 1691 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All previous IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus 499/518; fresh scoped timing 20/20. All eleven preceding exact seals match.
Session-owned cleanup reclaimed 6.318 GiB. Full completion gates remain open.
