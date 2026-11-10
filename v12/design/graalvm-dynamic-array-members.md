# Open native Array member values

The full v12 and warmed native-Go application gates remain unfinished. This
increment fixes native kernel Array member calls through open values, typed
native bound values and exact closed receiver alternatives in scoped UFCS. It
does not complete imported generic-owner method dispatch on open values.

The producer's semantic Array view supplies native method factories through
`fallbackMember`. These are not stored fields: stored callbacks and the visible
callable pool retain their established resolution. The factories use the
existing typed Array operations and ordinary callable conversion/preparation
bridges. The kernel Array kind is the existing language/runtime boundary;
user-defined nominal types with the short name Array retain ordinary lowering.
Existing local native receiver plans keep ownership, including String methods;
the open pool must not intercept a receiver already handled by native lowering.
Stdlib-only first/last/push_all/get/set/slice are not exposed by native fallback.

Native calls retain shared storage. Bound methods retain the evaluated receiver
rather than re-reading its variable or running their body at binding. Argument
conversion keeps literal widths, void/nil/Error and Future-handle distinctions.
A source `Array.set` completion remains !void; indexed assignment still yields
the assigned value. This increment changes neither API nor the surrounding
propagation and exception policies.

Closed receiver alternatives come from the caller's actual callable pool. Each
uses the ordinary matcher under an exact receiver guard, including its inherent,
interface and free-function specificity rules. Stored fields remain first.
An ambiguous alternative raises only for that receiver, after argument effects;
spawn reports this caller-side preparation failure before submitting a task.
Unrelated receivers and stored callbacks remain accepted. Alternate bytecode
branches must finish their labels after an argument raises or returns; propagate
the private operand-transfer notification only when every branch transfers.

The first clean retained-method loop measured 4.649358x native Go. Cached member
factory and packing prototypes did not remove the miss and remain unselected.
The final approach keeps a local member binding's evaluated receiver snapshot.
Compiler-created native closures advertise only their captured receiver and
operation. Invocation can reconstruct a pure native binding after proving the
current callable still denotes that operation on that receiver. Replacement
callbacks, other methods/receivers, scoped functions and captured calls use the
ordinary path. The source expression and user method body are not repeated.
Graal can then see the shared receiver and eliminate temporary closure/transport
allocations. There are no workload names, iteration thresholds, special nominal
container branches or new pure-task proofs in this optimization. General tasks
continue to use virtual threads.

Regression coverage includes direct/bound/partial/safe calls, receiver aliasing
and clone independence, widths, nil/false/Error storage, retained Future handles,
caller-side spawn checks, mutable callable guards and exact scoped ambiguity.
Shared exec/13_41 preserves an independent expected output in both Go harnesses.
All final validation counts, timing cohorts, JIT review, frozen source hashes,
resource proofs, cleanup and independent seal audit belong in the dated evidence.

Remaining work includes imported generic-owner methods on open values, general
polymorphic schemes in opaque fields, native generic/UFCS scope alignment,
additional foreign proof graphs and the complete normative/application matrix.
The generic `size<T>` probe differs between the typed JVM and both Go modes;
the JVM's open path currently follows its typed path. Go also has retained u8
Array and user-defined Array-name discrepancies. Do not erase these controls or
interpret this native API correction as resolving all method-resolution rules.
The broader union-with-void, inferred propagation, nil/void Error, non-callable
field, qualified dynamic-header and IndexError-width questions stay explicit.

The first repository wrapper stopped before tests because the new fixture was
missing from the coverage index. The source5 amendment adds only that entry;
all 519 previous entries and all compiler/runtime/test/fixture inputs stay
identical. Source4, the original wrapper failure and the exact metadata delta
remain available. The rerun passes coverage and reaches the three retained fingerprint failures.

The first final worker row ran below the time limit at 0.360036x Go, but one
cohort overlapped ForkJoinPool.runWorker compilation. All five cohorts of that run remain
unqualified in qualification6/dynamic_method_worker. The complete row was repeated
with 800000 warmup iterations rather than 400000 in qualification7; no timed cohort
was discarded.
qualification-selection7.json binds each selected row to its full raw run.

## Selected verification

Full JVM: 1396 roots/3530 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3378 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All preceding IDs and statuses remain; every terminal case stays below one minute.
Both scoped vet checks and a byte-identical cold compiler pass. Compatibility is
501/520: nine compile and ten diagnostic comparisons remain. This is a corpus
comparison, not complete normative acceptance.

All 25 fresh warmed rows qualify at <=1.02x Go, with five cohorts and 1000 measured
samples per implementation/cohort, checked results, all cohorts retained and clean
JIT windows. Initial warmup is separately recorded. Other applications remain
unqualified. Limits stayed at 3 GiB/zero swap with an 8 GiB host reserve; no OOM was
observed. Verified session cleanup reclaimed 9.430 GiB logical data;
thirteen prior frozen workspaces remain unchanged. The three old wrapper
fingerprint failures and native Go AOT evidence remain separate.

Evidence: [`graal-dynamic-array-members-2026-11-06.json`](../docs/graal-dynamic-array-members-2026-11-06.json) and [measurements](../docs/perf-baselines/2026-11-06-graal-dynamic-array-members.md).
Selected compiler SHA256: `4953dd89f5c25ad9e4c4e26af63124cf8f217d2144913a7f0be5993178709d97`.
Source: `/var/tmp/able-graal-array-members-84nddiqy/source5.json`; raw archive/compression mappings: `/var/tmp/able-graal-array-members-84nddiqy/cleanup6.json`.
