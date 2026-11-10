# Interpreting remaining fixture failures

This review records the original inputs at the typed-local checkpoint. The later
lexical-pipe correction repairs the positive pipe example; its old comparison
remains archived. This audit does not change the canonical
specification, fixture sources, expected output or compatibility scores. The
selected compatibility matrix remains an executable comparison with the existing
corpus, not a count of verified normative requirements. The complete review of
227 specification headings remains open.

## Language-invalid and host-specific inputs

The following findings come from inspecting the original inputs against
`spec/full_spec_v12.md` (SHA-256
`6c9e40e3fabd3f5e6fdc568039c8e8c7dada99f7551792645c6765f6451dbe41`).
They are review findings, not replacement successful conformance runs.

| Fixture | Relevant rule and unresolved comparison |
| --- | --- |
| `06_01_compiler_pipe` | §7.6.1 binds `#member` to an enclosing function's first parameter and rejects functions without one. Go binds a pipe subject here. The maintainer confirmed the existing lexical rule. Both Go modes and the positive example have since been corrected; see `graalvm-lexical-pipe-receivers.md`. The original comparison is retained and the pipe-subject prototype remains unselected. |
| `07_07_overload_resolution_runtime` | §7.7 requires a compile-time ambiguity error for the statically ambiguous `collide` call. Preserving output before a runtime diagnostic is an interpreter oracle, not a requirement that a compiler execute an invalid program. |
| `09_05_method_set_generics_where` | §9.5 requires satisfying the method-set constraints. The input intentionally calls a method with an unsatisfied `Show<bool>` obligation. The compiler rejects that obligation. |
| `10_17_interface_overload_dispatch` | §§7.7 and 10.2 expressly prohibit overloaded interface methods; the fixture declares two `Formatter.format` signatures. Do not enable interface overloading just to make this fixture pass. |
| `11_01_return_statement_type_enforcement` | The non-void function contains a bare `return`. The fixture expects a runtime diagnostic after earlier output; that does not establish that a compiler must accept the invalid function. |
| `12_05_concurrency_channel_ping_pong` | §9.2 spells an instance receiver `self: Self` or inserts it with `fn #`. This input uses untyped `self`, which the compiler classifies as a type-qualified function. Audit receiver inference and Go's extension separately from channel scheduling. |
| `12_06_await_fairness_cancellation` | Its custom channel stores a kernel handle in `i32`, while the kernel constructor produces `i64`. The constructor fails before reaching await. Audit the kernel signature and §4.1 narrowing rules before changing either lowering or the fixture. |
| `12_08_blocking_io_concurrency`, `16_01_host_interop_inline_extern` | Inputs supply Go/TypeScript extern bodies. JVM extern selection needs JVM host implementations; compiling another host's source requires a separate translation facility. Verify the portable host contract independently. |
| `14_02_hash_eq_float` | §6.2 requires floating division by zero to raise `DivisionByZeroError`; the first expression uses `0.0 / 0.0` to construct NaN. The later unconstrained `HashMap.new()` also needs its own generic-inference review. Neither issue is evidence for accepting unchecked division. |

Some rows may contain additional defects after the first failure. The audit does
not establish that the compiler implements every valid variant of these inputs.
Portable positive tests and explicit negative tests are still required.

## Scheduler-dependent output

The `12_02` async/fairness and `12_04` cancellation comparisons retain their
original output mismatches. §12.2.4 permits a preemptive goroutine-style scheduler;
yielding is advisory and provides no particular interleaving. Deterministic test
executors are outside the core language contract.

Consequently an expected `A1B2` trace versus an observed `AB12` trace is not by
itself a language defect. Likewise, cancelling a task after it has already
resolved cannot establish the cancellation behavior of an unfinished task.
Printing an earlier captured `Pending` status after child output does not prove
that the status was read after completion.

Portable tests must arrange the relevant happens-before edges with channels,
mutexes or explicit task completion before asserting cancellation or visibility.
Keep executor-specific fixtures unchanged until their intended executor contract
is selected. Do not replace them with weaker output or count a scheduler review
as a passing executable test.

## Follow-up

Retain all compatibility nonpasses in the scorecard. Add independently expected
portable tests for the valid underlying operations, preserve deliberate static
errors, and resolve the pipe conflict explicitly. Full spec acceptance requires
mapping executable evidence to the normative rules, beyond making the historical
fixture matrix green.

## Portable cancellation supplement

`12_04_future_cancel_barriers` now checks cancellation through explicit channel
ordering and ensure cleanup. It preserves the older scheduler-specific oracles
and accepts consistent terminal outcomes allowed by best-effort cancellation.
Both complete strict Go suites, both modes/executors, a targeted race run and
repeated JVM executions pass. See
[the supplement](graalvm-future-cancellation-barriers.md). This does not establish
all fairness or cancellation behavior, nor make cancellation a join.
