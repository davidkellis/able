# GraalVM explicit generic closure values

Date: 2026-10-26 (America/Chicago)

Full v12 conformance and the universal warmed 1.02 native-Go target remain
incomplete. This checkpoint implements tested explicit generic anonymous
functions, their lexical cells and typed projections. It also supplies the
kernel's primitive Display capability and corrects two Go reference gaps.

## Typed specialization and lexical ownership

An explicitly generic lambda creates a closure containing references to the
ordinary typed capture cells. Its generic parameters remain unbound until a
call or complete monomorphic callable context supplies concrete types. Calls
use the existing generic argument/result inference, constraint dictionaries,
return inference and function body lowerer. Primitive parameters and results
retain primitive JVM descriptors. There is no erased argument vector,
reflection or interpreter on the call path.

A plan is identified by its lexical declaration, defining package, complete
outer substitution and Self, and captured types, proofs and undefined-binding
state. Temporary inference functions and emitted functions reuse that plan.
Different outer specializations retain their own metadata and dictionaries.
Explicit inner generic binders shadow outer binders with the same name.
Self-dependent constraint arguments remain unsupported and reject explicitly;
they cannot resolve through an outer substitution or same-named module alias.

Each runtime closure instance owns its own references to lexical cells. An
escaping factory preserves those cells after the factory returns, while
multiple calls and aliases share mutations. Module globals remain module
storage rather than being mistaken for local capture cells. Failed typed
assertions retain undefined-binding checks; cleanup and source diagnostics
continue through the ordinary function lowerer.

Direct calls evaluate the closure before their arguments and invoke its typed
specialization with the captured cells. A monomorphic projection stores that
already evaluated closure in a typed adapter. Later calls preserve its cells
and the implementation proofs chosen when the projection was constructed.
Partial application snapshots the closure value and supplied arguments while
retaining normal shared-cell behavior. Spawn reuses the typed callable task
boundary, including normal argument evaluation and Future semantics.

Section 4.1.7 requires equivalent complete function signatures. A projection
therefore checks every specialized parameter and result for type equivalence;
ordinary argument coercions do not authorize parameter contravariance, result
covariance, numeric result widening or discarding a result through a different
function signature. Rejection tests cover those cases. Untyped local lambdas
remain monomorphic; explicit generic syntax is required for polymorphism.

Generic-call discovery examines stored callable fields without constructing
bound method values for ordinary direct method calls. The first comparison
candidate exposed unused callable interfaces from speculative receiver lookup;
that correction has a JAR-content regression test. Two existing qualified
interface workloads still gain unused definition wrapper classes. Their
complete preceding entries and Program images are unchanged; that compiler
footprint cleanup remains open.

## Kernel Display and reference corrections

Section 14.1.7 makes Display implicit for bool, char, String, every integer
width, and both float widths. The JVM now supplies these implementations at
the kernel boundary using ordinary interface lowering and existing primitive
formatting. Canonical aliases refer to that capability; a user-defined
same-named interface does not acquire it. Private and ordinary redefinitions
of the canonical primitive capability are rejected. Nil is excluded. Opaque
IO/process handles remain part of the unimplemented host boundary.

The Go bootstrap previously supplied Display for only String, i32, bool,
char and f64. It now supplies every specified supported primitive width.
The kernel export reuses the actual bootstrap capability and dictionary,
including existential views, instead of creating a second nominal interface
without those implementations. User interfaces retain their own identities.
Both Go execution modes use these shared definitions.

The width fixture also reproduced the Go references' signed-minimum literal
failure. Both paths now recognize an explicitly suffixed unary-minus literal
whose complete value is the signed minimum, without first constructing its
unrepresentable positive magnitude. Other expressions retain their existing
range and negation checks. The shared fixture checks all five signed minima,
all unsigned maxima, floating and Unicode formatting, interface views, and
overflow when negating a signed minimum again.

No normative spec, parser/AST contract, kernel source or stdlib source changed.
Indexed-assignment and dynamic-definition success-result decisions remain
pending; this work does not resolve either question.

## Verification and remaining surfaces

The existing verbose anonymous-function fixture now passes, including inline
and where-clause Display constraints. New shared fixtures cover typed
callbacks, generic and nominal results, aliases, mutable captures, escaping
factories, partials, spawn, primitive Display and signed-minimum behavior.
JVM tests also exercise imported definitions with caller-private proofs,
generic callbacks inside generic functions, nested factories, optional
arguments, result-only contexts, undefined captures, cleanup, arity errors,
constraint failures and invariant signature rejection.

The final compiler and its matching local rebuild both hash to
`908ff67c15af126ff8b71d01de5ceb092aa993883b0243a3ed39c69b6ef3330d`.
Selected-cache conformance passes 257/369; both canonical roots pass 293/369.
Every one of the 367 preceding fixture inputs and previous passes is preserved.
The existing verbose anonymous-function fixture changes from compile error to
pass, and the two new fixtures pass three executions per dependency root.
All 227 numbered spec headings remain inventory-unverified.

Both complete strict Go interpreter suites passed after the reference changes.
Their logs are reused at the subsequent JVM-only corrections after verifying
the recorded runtime and fixture inputs are unchanged. JVM short checks and
vet are rerun on the final backend. Every preceding fixture input and pass
must remain intact in all three dependency matrices.

The native Go AOT compiler still rejects the generic-closure fixture's callback
context, reporting fn(T) -> T against fn(T) -> T. It also rejects/overflows the
positive magnitude in the signed-minimum Display fixture. These failures are
retained rather than adding skip targets or weakening the fixtures. The root
wrapper validates the expanded seeded inventory, then retains the historical
performance-ledger failure before its Go suites.

Both Go modes execute the retained equivalent-generic-closure reassignment
probe and print 7; the JVM rejects its second closure class. General
polymorphic binding reassignment/joins, dependent constraints, higher-level callable contexts,
remaining recursive pattern/handler seeds, and general dynamic value/namespace
ABI need further work. The existing parser can attach a verbose lambda after
a literal initializer as a trailing call; escaping factory tests use an
explicit return and that parser gap remains open. Complete kernel/host/IO,
concurrency/protocol and application coverage before claiming full v12.

## Performance protocol

All earlier forty Able/module/native inputs remain frozen. Complete static and
raw dynamically installed JAR entry comparisons are retained. Three earlier
Program images change with the kernel capability; thirty-seven do not. Five
cohorts freshly compare the three changed programs against the preceding
compiler and native Go. Previous timings for the other programs remain
historical, with their misses intact; there is no newly timed aggregate
forty-one-workload score.

The new generic-closure pilot invokes one closure directly and through integer
and String projections, sharing three cell updates. The native Go control
performs the same selections and updates with concrete closures. An independent
closed-form checksum checks the bounded input sequence. The preceding compiler
cannot compile this explicit generic closure, so it has no preceding timing.
This is a kernel pilot, not evidence of representative application parity.

The existing dynamic-call harness records compilation, definition, launch and
warmup separately. Primary timing excludes 200 warmups, retains 100 samples in
each of five alternating process cohorts, and retains ordinary GC costs. The
one-warmup preflight is unranked. All sources, commands, raw measurements,
comparison JARs, compiler versions and intermediate failures are retained under
the `2026-10-26-graal-generic-closures` evidence prefix.

All 11,000 warmup and 5,500 measured checksums match. No external Go tests
were detected during either primary timing command. Fresh final means are:

| Workload | Native Go | JVM | JVM/native Go |
| --- | ---: | ---: | ---: |
| Primitive String | 0.671854ms | 1.322942ms | 1.969090x |
| Hash kernel | 0.757479ms | 0.164858ms | 0.217640x |
| Map literal | 0.149952ms | 0.059284ms | 0.395357x |
| Generic closures | 1.630002ms | 1.879614ms | 1.153136x |

String and the new generic-closure pilot miss 1.02. This correctness tranche
establishes no speed improvement on earlier programs. Earlier passes and misses
remain historical rather than becoming a fresh aggregate score.

A separate, unranked platform-thread diagnostic reports zero allocated bytes
per generic-closure step in all ten samples after 200 warmups. Only the JAR's
entry-executor metadata differs from the primary artifact. Primary virtual
thread allocation counters remain unavailable; exact platform counts are not
attributed to those primary timing samples. Checked arithmetic, loop bounds
and scheduling checks remain profiling targets; allocation was eliminated in
this diagnostic but the native timing gap remains.

Further performance work needs profiles of checked arithmetic, loop bounds,
allocation and general dispatch. Preserve overflow, aliases, identity,
reentrancy, errors, cancellation and cleanup when applying any optimization.


## Process notes

Finish negative type/constraint checks and defining-scope probes before broad
measurement. Callable invariance and shadowed binders need explicit tests even
when positive specialization tests pass. Candidate binaries and intermediate
measurements stay immutable; a later correction needs a new compiler identity.
Compare complete JAR entries as well as Program.class: speculative type queries
can silently add unused classes. Keep raw failures, historical timing and native
AOT discrepancies separate from current successful checks.
