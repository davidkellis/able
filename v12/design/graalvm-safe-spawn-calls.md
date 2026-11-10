# Safe spawned calls

Sections 6.3.4 and 12.2.2 compose: a safe spawned invocation evaluates its
receiver once in the caller, skips lookup and arguments for nil, and otherwise
prepares the selected callable and its arguments in the caller. The task runs
the selected body. Its result preserves the safe call's nullable type, including
void, returned Errors, existing nullable results and callable results.

The preceding compiler rejected safe spawned methods and callable fields as
non-callable. The new plan reuses the ordinary safe member's derived call and
receiver scope, then delegates its present branch to ordinary spawn preparation.
The nil branch returns a completed Future containing nil. The present branch
wraps the selected body's result inside the task; an already nullable result
retains its existing representation. A void body materializes Unit before
wrapping. The selected native receiver, implementation dictionary, function
field and converted arguments retain their existing calling convention.

Owned placeholders require a separate ordering rule. `spawn box?.work(@, 5)`
constructs a function, so receiver lookup belongs to that function's eventual
invocation. Constructing or observing its Future does not evaluate the receiver.
The implementation derives parameter contexts through ordinary placeholder
planning, then retains the original safe access in the constructed function's
body. Captures keep their ordinary live bindings. A smaller shorthand in a
callable parameter, such as `spawn box?.work(5, @ + 7)`, first uses the ordinary
target matcher to obtain that parameter context. It does not gain whole-call
ownership merely because the receiver uses safe navigation.

The optional receiver's storage is reserved during scanning. Allocating it
while emitting a loop made the zero-iteration edge disagree with a later JVM
stack-map frame. A retained failing candidate and independent zero, one and
multiple iteration controls cover this failure. Another retained candidate
lost a synthetic receiver when constructing a placeholder closure; preserving
the original deferred safe expression fixes that lifetime and evaluation-order
error. No nominal type or program name selects a lowering rule.

Focused tests run both static and runtime-defined source. They cover methods,
generic callbacks, interface values, UFCS, callable fields, Apply fields,
overloads, partial results, placeholder scope, nullable tails, returned Errors,
void, nil, memoization, live operands, receiver/callback aliases and caller/body
failures. Negative controls use function result contracts, since a failed typed
binding assertion is itself a legal Error-valued expression under section 5.2.7.
Result observation uses `or` or matching when nil/Error must remain inspectable;
postfix `!` unwraps both failure alternatives.

The current source-backed Go comparison runs 22 programs in both modes with
the goroutine executor. Channel programs explicitly import the kernel's Channel.
The serial executor's retained unbuffered-main probe reports that its send would
block outside asynchronous context; the same source passes with goroutines and
JVM virtual threads. The smaller callback-placeholder case remains a JVM/spec
control because the Go placeholder builder still gives the entire call ownership.
No Go production source, shared fixture, AST or language rule changes here.

This is partial spawn coverage. Fully open targets, generic Apply contexts,
remaining method/placeholder combinations and unannotated block propagation
remain open. Additional probes retain failures for spawned Array and String
helpers, while a Future method and a wrapped callable success case execute.
Success of the wrapped-field probe does not establish every dynamic preparation
failure or conversion-order case. General tasks continue to use virtual threads.

The final four complete JVM batches pass or skip all 1224 roots, with 2625
passing leaves, six skips and a maximum leaf of 22.38s. The 493-fixture corpus
retains all preceding inputs, oracles and statuses: 474 pass, nine compile errors
and ten unverified diagnostics. Scoped vet and an independent cold rebuild pass.
Normative review remains seventeen partial, 210 unverified, none complete.

Validation and compiler identities are recorded in
`../docs/graal-safe-spawn-2026-11-03.json`; raw candidates, failing attempts,
frozen source overlays and test output are under
`/var/tmp/able-graal-spawn-safe1`. No fresh warmed performance qualification is
claimed for this compiler. The preceding private-loop measurements retain their
own compiler identity. Full v12 and the universal warmed 1.02x native-Go target
remain unestablished.
