# Retained imported callable values

Imported native, generic and concrete-overload functions can now flow through
dynamic values, closures, returns and arrays. A retained value continues to
resolve the public package symbol after replacement. The implementation uses
native JVM methods and producer-owned specialization; it adds no interpreter
fallback or nominal-container special cases.

Full v12 conformance and the overall warmed 1.02× native Go goal remain open.
This record describes one compiler checkpoint, not a universal performance claim.

## Call and task contracts

An imported callable value carries a live symbol reference, distinct from a
monomorphic native function signature. Its ordinary call evaluates all arguments
before checking the current public target, matching the existing open-call
and Go-interpreter order. An argument may replace that symbol; the ordinary call
then sees the replacement. This change does not broaden evaluation-order rules.

Spawn resolves and snapshots the selected declaration before evaluating argument
expressions. Preparation, specialization, argument conversion and preparation
failures stay in the caller. Only the selected body executes as the task.
Replacement during an argument affects later calls, not the captured task.
General tasks retain virtual threads and existing cancellation/fairness behavior.
Already proved pure tasks use the existing proof and completion path.

`DynReferences` joins the existing bounded open-call and prepared-task caches.
The imported symbol's capture site supplies an immutable versioned target;
publication updates that site. Generic requests retain complete semantic
argument/type/result graphs and acquire their source symbol name at the producer
boundary. No reflection or argument-array dispatcher is added to a warmed call.

Prepared bodies mark their returned transport as an outcome. Ordinary calls
remove that marker without observing a Future payload. Nil, false, void,
returned Errors, original raised exceptions and pending handles keep their
existing distinctions. Error payloads remain inspectable in their producer.

## Literal transport correction

Producer-generated specialization entries substitute an original unsuffixed
integer literal directly into the selected source call. Their unused transport
parameter must not default that literal to i32 first. Skipping adoption only for
these unused generated parameters lets the selected declaration supply its
ordinary context, including u128. User-declared Value parameters still perform
their existing literal validation; explicit-width values retain their type.

## Boundaries and rejected experiments

The parent compiler already passed the initial generic wrong-result/body-order
controls. Its reproduced failure was retaining an imported function as a value
(`saved := work`), which referred to a missing compiler-local name.

An experiment adapting these dynamic references directly to static function
types was removed. Both Go runtimes reject the typed-local examples; §13.5
prohibits direct use of imported dynamic values in static API positions without
the specified adaptation. The existing semantic function projection files were
restored byte-for-byte. This checkpoint does not invent monomorphic semantic
types for polymorphic imported references or change function-pattern matching.

A typed lambda remains a valid explicit bridge, for example
`invoke(fn(v:i64)->i64{saved(v)})` where `invoke` accepts `(i64)->i64`.
Supplemental native, generic and overloaded producer probes pass on the selected
compiler; their sources and exact outputs are retained in `typed-wrapper2.json`.
The lambda owns its ordinary argument/result contract and its body calls the
retained function dynamically.

Ordinary local generic functions retain their existing native plans. Remaining
generic/member/placeholder contexts, additional foreign proofs, repeated-eval
reuse and full Value interchange still need independent coverage. General
union-with-void coercion, inferred/top-level propagation and possible Error
implementations for nil/void remain unresolved. Qualified dynamic package
headers and IndexError declaration-width alignment remain separate questions.

## Validation and performance

The focused rules are late-bound/public imported names (§§6.10, 13.4–13.5),
callable value invocation (§7.4.4), and caller-side spawn preparation (§12.2.2).
`dynamic_function_references_test.go` covers value flow, replacement, failures
and spawn; `dynamic_function_contracts_test.go` covers open forwarding, ordinary
argument replacement and producer-owned Error payloads. Both Go modes share
`dynamic_callable_values_test.go` and exec fixture `13_38_dynamic_callable_values`.
These controls do not certify every requirement in the cited sections.

The selected source inventory, compiler hash, fresh-process suites, repeated
corpus runs and matched native Go timing evidence are recorded in the dated
validation and performance records. Each terminal test must finish below one
minute. All heavy jobs run serially through the verified 3 GiB cgroup runner
with zero swap and an 8 GiB host reserve.

Three new workloads retain a generic function, retain an overloaded function
with open arguments, and spawn a retained function. Native Go uses typed
function values and goroutines/channels. The independent wrapping-i64 checksum
oracle, all five cohorts, excluded warmups and compilation-phase reviews are
retained. Existing timing rows must be measured afresh on this compiler.

Failed prototypes remain separate from selected validation. Fast reporting jobs
can finish before a resource sample; their unavailable counters must be reported
as unobserved rather than as measured zero. Cleanup is confined to this session's
rebuildable caches and individually verified archived/compressed evidence.

## Next steps

Audit remaining corpus cases against normative requirements and build a complete
spec acceptance matrix. Extend dynamic callable and foreign proof coverage only
where the language requires it. Broaden matched application, concurrent and IO
measurements. Preserve the separate native Go AOT failures and root-wrapper
fingerprint failures; they cannot be used to imply a JVM regression or a pass.

Selected validation: Full JVM: 1373 roots/3413 terminal passes, 2 skips. Each strict Go mode: 3306 passes/3 skips across all 1690 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All preceding IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus 498/517; fresh timing 17/17. All ten preceding exact seals match.
Session-owned cleanup reclaimed 4.649 GiB.

Evidence: `v12/docs/graal-retained-imported-callables-2026-11-05.json`. Measurements: `v12/docs/perf-baselines/2026-11-05-graal-retained-imported-callables.md`.
Raw selected workspace: `/var/tmp/able-graal-retained-calls-rpesvzva`.
