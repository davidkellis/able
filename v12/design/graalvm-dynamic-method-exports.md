# Public dynamic method functions

Contracts: v12 §§7.7, 9.3–9.5 and the compiled boundary in §13.5.

The producer exports public receiver functions from methods blocks through the
same semantic request boundary as generic and overloaded free functions. Owner
parameters come from the receiver, method parameters from the call, and normal
constraint/specificity checks choose the body. Private and ambient imported
methods do not become new package declarations. Within an exported producer
family, free and method declarations use one applicability pool; declaration
category does not supply priority.

An explicit in-scope dynimport function name permits receiver syntax on an open
value. Rename bindings use their lexical canonical name. Namespace-only and
missing function-name imports do not contribute a UFCS name. Stored callable
fields retain precedence. This does not broaden the unresolved non-callable
field fallback rule or the compiled dynimport restrictions in section 13.5.

A retained receiver value binds the receiver once and keeps its imported symbol
live. Creating that binding never invokes a zero-argument method. Calls add the
saved receiver to a cold producer request, shift open-argument indices and retain
literal, explicit type, nominal and result graphs. Installed hot calls use exact
method handles; request editing, reflection and argument arrays stay on linkage.
The first production candidate took 4.542148183 times native Go's warmed
elapsed time for a retained receiver call, despite clean JIT windows. An isolated
runtime prototype reduced this to 0.217223724 times Go. The integrated change
binds the source and request shape at cold linkage and passes the receiver at each
invocation. Cache guards compare the live reference or immutable spawn target;
they never capture the receiver from a prior invocation. Changing receivers,
method symbols, source generations and result shapes has focused regression
coverage. Prototype measurements are retained separately from final qualification.

Declaration metadata also records incoming receiver method names, including private
methods, so publication invalidates an earlier public target when visibility
changes. Static methods remain type-qualified and leave a same-named free
function intact. An immutable compiler10 probe exposed that additional collision;
generic and concrete regressions cover the correction in both Go modes and the
JVM. That correction follows a retained failing cache regression; it does not
publish private methods or invalidate unrelated inherited names.

Spawn snapshots the function binding before caller arguments, then prepares
conversions after all arguments. Body work stays on virtual threads unless an
existing complete primitive-body proof applies. No new nominal pure-body proof
or container-specific rule was added.

New open member tasks accept a required Future payload, including result-only
Array factories. Result checks remain inside task work. Returned Error values,
raised failures, actual void, false, nil and nested Future handles remain distinct.

Specialized public families use a reserved JVM entry name so a concrete source
function cannot collide with its wrapper. The logical namespace name and the
physical semantic argument/result helper name are carried separately. An export
entry invokes its selected snapshot directly; ordinary producer helper calls
retain live package bindings.

Both Go modes now recognize scoped dynamic callable references in method lookup,
resolve their current public family without caching retired namespace functions,
and preserve those references in bound values. Methods and free declarations in
one dynamic definition share family publication. Spawn captures bound references
before arguments. Existing non-callable field fallback and host diagnostic
channels remain unchanged; attempted broader policy changes were restored after
the older unanswered design question was found.

Open results retain their runtime type information through local storage, including
returned records, callable values and shared arrays. Both inference and emission
preserve that marker; the earlier prototype lost it after a method call.

The new native reference uses the same pointer receiver and arithmetic. Since Go
methods cannot declare their own type parameters, generic free functions express
that portion of the reference. Its worker uses a goroutine and channel, while the
Able worker uses an ordinary virtual thread. Neither reference is slowed to match
the other's dispatch overhead. Every cohort is retained under normal host load.

A tool-daemon restart interrupted the coordinator during the fourth JVM batch.
The bounded test process survived. Recovery retained its completed log/resource
proof, rehashed all selected source inputs, and resumed only unfinished jobs
through the same guard. Completed timings and batches were not repeated.

Full JVM: 1387 roots/3488 terminal passes, 2 skips. Each strict Go mode: 3364 passes/3 skips across all 1694 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All previous IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus: 500/519, with all 518 previous sources/oracles/statuses unchanged. All 23
scoped timing rows qualify on this exact compiler, including 20 remeasured controls.
Five normal-host cohorts and all JIT phase reviews are retained. No OOM was
observed; session cleanup reclaimed 13.268 GiB; twelve prior exact seals match.
The wrapper retains three stale fingerprint failures separately.

Evidence: `../docs/graal-dynamic-method-exports-2026-11-05.json`;
[measurements](../docs/perf-baselines/2026-11-05-graal-dynamic-method-exports.md).
Full v12 conformance and the overall warmed 1.02x native Go goal remain open.
Compatibility counts are not a percentage of spec implementation. Retain the
legacy and host-specific cases while adding valid portable and required negative
controls to the normative acceptance matrix.

Remaining work includes static polymorphic function schemes transported inside
opaque producer fields: focused-tests-attempt1.go.txt retains a valid failing
case. Imported generic references in fields have separate passing controls.
The open Array len/push fallback also remains incomplete (focused-tests-attempt2.go.txt).
The benchmark consumer uses spaced comparisons; its compact index<count spelling
is rejected by the unchanged parser and needs a separate grammar review.

Complete other callable/placeholder/Apply flows, Value interchange, interface and
foreign proof graphs, repeated-eval reuse, normative acceptance and representative
concurrent/IO performance. Keep the old non-callable-field question, union-with-
void coercion, inferred/top-level propagation, nil/void Error implementations,
qualified dynamic headers and IndexError declaration widths explicit.

Process lessons: exercise nominal, callable and Array return carriers during the
first focused prototype, including qualified/unqualified name collisions, and
measure the new hot path before the complete regression cycle. A method's public-to-private transition must participate in
symbol invalidation even though it creates no new exported target. Cache guards
that allow changing receivers must bind only the stable source, and immutable
spawn snapshots require their own identity. Failed prototypes and warmed misses
remain evidence; later passing rows do not erase them. Worker compilation audits
follow compiler requests and exact emitted bytecode rather than source-like JVM
method names. Existing non-callable-field questions require a language decision;
they do not authorize changing the policy during a transport correction.
