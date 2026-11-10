# Generic Apply shares ordinary method specialization

Date: 2026-11-04
Status: implemented for covered contexts; full v12 and universal warmed 1.02x open

The call operator skipped generic Apply methods even when the same object's dot
method worked. A spawned generic callable therefore failed with “spawn target
is not callable”. §§7.1.4, 7.4.4, 7.5, 12.2.2 and 14.1.3 require ordinary generic
call inference, partial application and caller-prepared spawning to compose.

```able
interface Apply { fn apply<T>(self: Self, item: T) -> T }
struct Identity
impl Apply for Identity { fn apply<T>(self: Self, item: T) -> T { item } }
fn main() -> void {
  identity := Identity
  print(identity(7_i64))
  task := spawn identity<String>("ok")
  print(task.value() or { err => raise err })
}
```

## Implementation and contracts

Value-call resolution now gathers only Apply protocol templates and materializes
them through the shared ordinary method inference/specialization path. Other
interfaces with a method named apply supply neither callable behavior nor
callback context. Cached specializations from earlier calls cannot bypass a
new call's explicit generic arguments. Selection keeps generic pattern shapes
for the ordinary specificity comparison.

Generic partials reuse the existing partial parameter matcher and synthetic
type evidence for missing arguments. They do not evaluate absent operands.
Callback forwarding examines the raw generic formal contract together with other
argument evidence. Already closed slots retain their previous fallback when no
raw template is available. Declaration homes, captured dictionaries, method
bounds and substitutions remain owned by the ordinary specialization machinery.

Static-only Self methods are valid with concrete receivers, as §9.6 permits.
They remain rejected through interface-typed values whose Self is hidden.
Result-only inference, nullable defaults, callbacks and bounded generic methods
are covered without introducing a new nominal representation or type-name rule.
Apply is the language call-syntax boundary; the implementation is not an Identity
fast path. It adds no Java runtime specialization or benchmark-dependent branch.

Spawn reuses the existing prepared call plan. The callee/receiver and arguments
run in the caller before submission; a raised argument reaches caller rescue.
Nested Future arguments retain their pending handle when that is the required
parameter type. General JVM tasks still use virtual threads; this change adds
no scheduler behavior or narrower concurrency contract.

Five new JVM roots contribute 32 terminal cases. Tests cover static and dynamic
sources, concrete and captured views, default bodies, unrelated same-name methods,
Self safety, callback forwarding, partial/default/result contexts, bounds, spawn
order and exceptions, and nested Future handles. Six negative sources reject
wrong explicit types/arity, stale specializations, non-Apply methods and hidden
Self. The four-line shared fixture passes both strict Go harnesses and the JVM.

An existing common binder gap remains: both the previous and selected compilers
reject identity<i64>(13_i32), dot generic apply and callable Apply forms. The
retained explicit-widen-controls1.json records all three forms on both compilers.
This correction does not choose broader generic inference/coercion rules.

## Validation and performance

Compiler `a1f3eb86133d834ce298ed2dc8458847f9b288e2a36d182d9ef4b422b8da51c6`.

All 1300 JVM roots pass: 2993 terminal passes and two skips,
maximum 31.50s, with no setup replay. Both complete strict Go modes pass
3248 terminal tests each, three skips, maxima 45.20/45.52s.
Frontend/driver/dynamic-package suites pass 835 terminal tests, including 473
checker checks, one skip. Fifty affected native compiler tests and scoped vet
pass. Terminal counts exclude every ancestor of nested tests; each selected
terminal test is below a minute. Earlier draft failures remain separately.

Corpus 485/504 preserves all 503 prior sources/oracles/statuses. Nine compile
errors and ten diagnostic cases remain; legacy invalid examples and host-target
requirements must not be accepted merely to improve this count. No claim of
complete review of 227 numbered normative sections follows from the corpus.
All 129 short checksum rows pass. All preceding 341 benchmark inputs match;
three new inputs add generic Apply. All 5580 live/frozen source hashes match,
and the cold rebuild matches every byte. No Go runtime/checker, parser, AST,
spec, canonical/archived stdlib or frozen v10/v11 source changed.

The repository wrapper passes the fixture coverage/target checks, then stops
before its Go phase on three existing bytecode hot-tier spec-fingerprint failures.
It expects 2dbcd789... while the unchanged current spec is 085e97b2.... The full
strict Go harnesses above pass separately; no artifact fingerprints were rebased.
The full native compiler audit was not rerun; its four historical failures remain
in their original record, while the 50 affected native compiler tests pass.

5/8 fresh timing windows qualify. Generic Apply averages
0.149764x native Go with all five cohorts and its interval passing;
its independent Go reference is allowed to inline/devirtualize normally. This
wrapping-accumulator workload measures its stated dispatch shape only.
Propagation 0.916061x misses cohort/interval gates.
Wrapped await 0.985575x also misses cohort/interval gates.
The indexed raw mean 1.385307x misses and its window contains
PrintStream JIT activity, so it stays unqualified. All windows and matching
payloads remain. Paired intervals cross 1; no compiler speed change is established.
Normal host activity is allowed. Diagnostic JFR/inlining evidence narrows future
investigation toward Program.known transport and surviving allocations; it does
not establish a production optimization or replace native qualification.

## Remaining work

Complete fully open spawned targets, remaining callback/method/placeholder and
propagation contexts, dynamic generic exports, late captured generic slots and
repeated-eval reuse. Review the shared explicit-generic widening gap separately.
Continue operator/union/context/declaration work and all normative review.

Profile indexed transport and propagation against equivalent native callers,
then optimize demonstrated surviving costs. Requalify wrapped await independently.
Keep returned Error identity, actual void versus nil, assignment conversions/results, operand order, caller-prepared
spawn, Future handle/value distinctions and cancellation/fairness intact. Qualify
remaining representative concurrent/IO/host applications on the selected compiler.
General union-with-void coercion, inferred/top-level propagation, nil/void
implementing Error and qualified dynamic package headers remain explicit questions.

Removed inactive private cache/scratch files totaling 2.50GiB apparent
(2.57GiB allocated). Filesystem free space rose 0.80GiB during
cleanup; normal host activity continued. The hashed inventory, frozen sources,
compilers, testmains, failures, runtime classes, diagnostic recordings and every timing window remain. Use fresh
scratch next time and leave this checkpoint sealed.

[Validation](../docs/graal-generic-apply-2026-11-04.json).
[Measurements](../docs/perf-baselines/2026-11-04-graal-generic-apply.md).
Raw evidence: `/var/tmp/able-graal-open-spawn-jsmere6d`.
