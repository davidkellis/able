# Late-bound results through inferred value joins

Date: 2026-11-05
Status: scoped implementation and validation complete; full v12/target remain open

## Contract

Dynamic imports bind late-bound values (§6.10, §13.4). An expression with no
required result type cannot impose an invented integer result on its producer.
Rescue and ordinary flow joins retain the actual successful value (§8.1,
§11.3.2). A returned Error remains a value; rescue catches raised exceptions.
Explicit consumer contracts still require their ordinary checked conversion.

The preceding compiler printed an incompatible-shape diagnostic instead of
`true` for an uncontextualized dynamic boolean call in a mixed rescue expression.
Its inferred result defaulted to i64. A loop catching that mismatch could silently
take its false fallback on every iteration. Static code also rejected safe
callable-field access on a value returned by a runtime-imported optional factory.

## Implementation

An uncontextualized imported call now requests the existing producer-owned
semantic result encoder. Inference and emission retain the open value carrier
instead of inventing a scalar contract. Explicitly typed consumers retain the
existing scalar/native ABI and its result checks. Locally declared functions
with known native result plans retain those plans.

Unannotated bindings retain the open-result marker. A flow join containing that
open value keeps the same semantic carrier: the producer can already supply
every other alternative. Known branch values are packed with their real type,
width and payload. Ordinary closed joins and explicitly declared nominal unions
retain their existing rules. No void alternative discards another branch's value.
This does not resolve general coercion into unions containing void.

Safe member planning retains the marker on its temporary receiver and result.
The runtime checks nil before lookup and argument effects, then uses ordinary
producer-owned callable-field preparation. Returned Future handles remain
handles until a consumer requires their value. This extends existing machinery;
there is no container-specific branch, new runtime wrapper or interpreter fallback.

A required `Future T` context now constrains a new spawn block whose inferred
result is otherwise open. The child body receives a T return contract and checks
the producer's result there. This creates no conversion of an existing Future.
Known block payloads retain their inferred types and Future invariance. A pending
task remains a handle during declaration, and a bad result fails asynchronously.
The context is applied to fresh and cached block plans, including typed function
results and arguments. A full-suite regression exposed this missing context;
its failed candidate and diagnostics remain separate from the corrected run.

The Java runtime, scheduler, parser, AST, Go interpreter/checker/AOT production,
full spec and canonical stdlib are unchanged. General tasks retain virtual
threads. Frozen workspaces and the archived stdlib remain untouched.

## Checks and performance

Focused JVM checks cover bool/false, integer widths, f32 and char; block, if,
match, rescue and ensure results; real void and nil; returned and raised errors;
Future handles; explicit type mismatches; safe receiver skipping; and replacement
between result shapes. A !void completion check retains a returned Error and
its diagnostic payload, while successful void and a handled raise remain void.

Shared fixture `exec/13_35_late_result_values` passes the strict tree-walker and
bytecode fixture/parity harnesses. It covers replacement, scalar identity,
void/nil, safe callable-field argument skipping, a Future handle, and a typed
spawn block with a late-bound result. Its twelve stdout lines agree in both modes.

The runtime-defined `uncontextualized_results` workload uses a late-imported
boolean predicate through a rescue join. Both true and false paths occur.
Equivalent native Go uses a direct predicate, with no artificial boxing or
indirection. Both sum the odd indices with signed-i64 wrapping semantics; an
independent Python square-sum oracle checks every warmup and sample.

The initial scoped predicate window measured 0.208530x native Go time. That
producer is also declared in the consumer's package and may supply declaration
information; both the preceding compiler and the first candidate produce the
correct checksum. A separate private probe puts the producer in another package,
so its result is unconstrained in the consumer. Its first window measured
0.198880x. Both windows were JIT-clean but belong to the candidate later rejected
for the Future-context regression. They do not qualify the revised compiler.
The selected compiler receives fresh windows for both scopes and the three preceding workload controls; results follow below.
All cohorts, source/harness hashes and raw checksums remain evidence.

Builds, tests and measurements use `../graal/run_bounded.py`, with serialized
3 GiB hard/2 GiB high cgroup limits, no swap, and an 8 GiB host reserve.
Compact warmup reporting retains all raw records and checks every checksum.
Individual regression cases must remain below one minute.

Workspace: `/var/tmp/able-graal-late-results-nkmjtanr`.
Selected candidate: compiler4; Source3 has 5642 inputs and 16 changed/new inputs.
Earlier syntax drafts remain separate evidence. Full v12, the 227-section
normative review and the all-workload warmed 1.02x target remain unfinished.
General union-with-void coercion, inferred/top-level propagation, nil/void Error
implementations and qualified dynamic headers remain explicit design questions.

## Selected validation

Source3/Compiler4 has 5642 live/frozen inputs and 16 changed/new inputs. Cold rebuild
is byte-identical. Full JVM: 3265 terminal passes/two skips; each strict Go mode: 3266/
three skips; frontends: 835 passes/one skip. Every terminal case <60s, all prior test IDs and
statuses remain, all 1339 JVM/1687 Go roots and 16 fixture batches per mode are covered.
Corpus: 494/513 preserves all 512 earlier source/oracle/status entries. Nine compile
failures, ten diagnostic qualifications and 227-section normative review remain open.

Fresh scoped JVM/native windows: scoped_predicate 0.205824x (qualified); eager_operator_returns 0.079730x (qualified); call_operand_returns 0.079415x (qualified); open_callable_spawn 0.055978x (qualified); foreign_predicate 0.204747x (qualified); foreign_mixed_format 0.174884x (qualified). The mixed-result formatting probe
changes the preceding incorrect 0 checksum to 25 at count 10; native Go also returns 25.
Simple scoped and foreign predicate rows are separate controls that were correct
on both compilers. Raw/JIT review and profile/source hashes remain verifiable.
The failed earlier Future-comparison run and its compiler3 profiles are unselected.

An additional focused probe passes Future void/bool/i8/String/!void contexts,
preserving actual void and Error payload/status. It uses the same selected binary.

Peak sampled scope memory: 1.306 GiB, no observed OOM. All six earlier seals
match. Auxiliary native AOT rejects the new fixture with `empty block requires
void return`; the wrapper retains three historical spec-fingerprint failures.
Validation: `../docs/graal-late-result-joins-2026-11-05.json`.
Measurements: `../docs/perf-baselines/2026-11-05-graal-late-result-joins.md`.
