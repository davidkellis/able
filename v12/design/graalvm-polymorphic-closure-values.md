# GraalVM polymorphic closure values

Date: 2026-10-26 (America/Chicago)

This checkpoint extends the [generic closure implementation](graalvm-generic-closures.md)
to equivalent rank-1 callable values across reassignment, branch joins, arrays
and generic callbacks. Full v12 conformance and the universal warmed 1.02
native-Go target remain incomplete.

## Callable schemes and typed entries

Each generic lambda has a concrete storage class containing its capture-cell
references. Alpha-equivalent callable schemes share a separate JVM interface.
The canonical key preserves binder positions, parameter/result constructors,
nominal identities, aliases, ambient substitutions and constraint identities.
Constraint order and duplicate identical constraints do not change the scheme.
Optional and result types remain distinct even when they share a JVM carrier.
Ordinary function signature invariance still applies.

Calls demand ordinary specializations using concrete type arguments and caller
implementation proofs. Every possible storage class supplies a typed bridge
for each demanded interface entry. That bridge reads its own cells and invokes
its own specialized body. Primitive parameters/results retain primitive JVM
descriptors. Calls use `invokeinterface`; no erased argument vector, reflection
or interpreter is introduced. The same lowering handles statically loaded and
runtime-defined source.

Demanded methods are closed to a fixed point before interfaces and storage
classes are serialized. A later-discovered equivalent lambda receives earlier
entries, and newly emitted bodies can demand additional generic functions,
implementations, closures and generators. Bodies discovered during queued
implementation generation also join this worklist.

Each runtime instance retains its own capture cells. An alias or monomorphic
projection snapshots the current callable object while sharing that object's
cells. Reassigning the original variable does not retarget an existing adapter.
Defining-package ownership survives nested anonymous factories, including
private helper lookup; implementation proofs still come from the caller.
JVM void and the Unit value carrier are normalized only at typed bridge and
projection boundaries.

Inferred identity and simple direct-tail result schemes are canonicalized.
More complex unresolved inferred schemes retain declaration-local identities;
they are not guessed equivalent. Contradictory inferred results are rejected
again when a concrete entry is generated. General inferred scheme equivalence,
dependent closure constraints and broader definition-value contexts remain open.

## Reference capture correction

The new shared fixture exposed a bytecode free-variable analysis bug. An
assignment target such as `count += 1` was marked as a newly bound local,
allowing the enclosing frame to discard the environment needed by the closure.
Only `:=` now introduces a definitely local binding in this analysis. Updates
to unbound names conservatively retain an environment, including `=` because
it may mutate an enclosing binding under section 5.3. Regressions compare both
plain and compound captured assignments with the tree interpreter.

This changes reference frame eligibility, not language semantics. The canonical
spec, parser/AST, kernel source and external stdlib are unchanged. The pending
indexed-assignment and dynamic-definition result decisions remain unresolved.

## Verification and performance

The JVM short suite (70.052s), vet, and fresh full strict Go interpreter
packages pass in both tree (96.451s) and bytecode (94.400s) modes. Focused tests
cover reassignment, branch joins, aliases, arrays, generic callbacks, imported
nested factories with private helpers/caller proofs, void projections,
transitive function/generator demands and rejection of different signatures.
The new shared fixture passes all three implementations. An attempted broad
`go test ./...` run was stopped and retained as incomplete; the full interpreter
package suites were then run separately. No repository-wide pass is claimed.

Three repeated-run matrices pass 258/370 with the selected stdlib and 294/370
with each frozen canonical root. All 369 preceding fixture inputs and passes
remain unchanged, and the new fixture passes three executions per root. The
canonical remainder is 50 compile errors, six output mismatches, ten unverified
diagnostics and ten unverified setups. All 227 numbered spec headings remain
inventory-unverified; fixture counts do not establish full spec coverage.
Native AOT rejects the new fixture's generic callback return context with
`fallback not allowed`. Its earlier callback and signed-minimum failures remain
recorded. The root wrapper validates 370 seeded fixtures and target exclusions,
then fails the historical performance-ledger check before the Go suites.

The same dynamic-installation harness uses 200 excluded warmups, 100 samples
and five alternating process cohorts. The native reference selects equivalent
typed closure instances, shares the same capture mutations and snapshots the
callback before reassignment. An independent arithmetic formula checks every
warmup and timed result. The primary measurements include normal GC costs;
no Go tests ran concurrently.

| Workload | Native Go mean | Current JVM mean | JVM / Go | Gate |
| --- | ---: | ---: | ---: | --- |
| Simple generic closures | 1,614,003.984 ns | 1,852,799.636 ns | 1.147952 | Miss |
| Runtime-selected closure values | 6,790,685.752 ns | 1,832,916.662 ns | 0.269916 | Pass |

All 5,000 warmup and 2,500 timed checksums match. The preceding JVM's paired
simple-closure mean is 1,833,895.930 ns: the new representation takes 1.010308x
that time. This is semantic coverage, with no claimed speedup for that workload.
Both separate platform-thread diagnostics report zero bytes per step across
ten samples after 200 warmups. Virtual-thread allocation counters are
unavailable in the primary measurements.

All 41 preceding benchmark sources are frozen. Complete JAR entry contents
match for 40 workloads in both static and raw dynamic compilation. Only the
simple generic-closure workload changes and is freshly retimed. Other earlier
timings remain historical, including String at 1.969090x native Go. No fresh
aggregate 42-workload score or universal speed claim is made.

Compiler SHA-256:
`c12d4c28ad232fb130c9b6c234f712accf13466c0aab771ec242bd5c062eb244`.
Independent local builds match. Source snapshot and retained raw evidence are
indexed by
[`2026-10-26-graal-polymorphic-closure-values-source-manifest.json`](../docs/perf-baselines/2026-10-26-graal-polymorphic-closure-values-source-manifest.json).
The corresponding dated matrices, deltas, entry proof, measurements and final
audit preserve the preceding checkpoint and its immutable evidence.

## Next work

Complete dependent constraints, general inferred callable schemes and remaining
definition contexts. Continue the general dynamic value/namespace ABI and the
unimplemented host, IO and concurrency surfaces recorded in the conformance
matrix. Profile checked arithmetic, loop bounds, scheduling and String costs
without relaxing errors, nominal identity or native benchmark inputs.

Keep the full set of preceding workloads frozen. A changed representation can
be JIT-friendly without improving execution time; compare emitted artifacts
before deciding which timing evidence remains applicable. Full spec coverage
and every warmed native-Go gate must be established before claiming completion.
