# Shared mutable storage for computed writes

The compiler now plans shared binding storage for computed RHS values, not
only literal assignments. Sections 5.3 and 5.3.1 require a closure and its
creator to observe one mutable binding. Conditional and loop writes use the
same location (§7.2.3). Section 6.10 uses the same lowering for runtime-defined source.
Full v12 and universal warmed native-Go parity remain open.

## Type planning

The lexical resolver already gives declarations, parameters and temporaries
unique identifiers. Shared planning indexes those identities and collects
ordinary writes in reachable statement sequences, including deferred bodies.
Annotated declarations keep their declared conversions. Noncaptured sequential
locals retain the preceding native-version path.

For an unannotated binding requiring shared storage, the planner infers computed
writes using existing expression, nominal and primitive typing. Dependencies
can include later declarations, typed closure parameters and the ordered
compound-assignment temporaries. A declaration's explicit annotation is honored
before considering its writes. Numeric alternatives retain their exact widths;
ordinary annotated targets still convert before storage and the assignment
result. Shared cells and general sum-type conversion preserve aliases.

Inference runs in independent frames with copies of the owner's type bindings.
It supplies no values, does not execute or hoist initialization, and allocates
no real owner-frame slots. Fresh lexical block versions are available when
inferring a computed RHS. Capture-cell allocation/publication remains in the
normal emitter. Only an actual storage widening disables the whole-body
analyses which require one storage type per name; a temporary dependency union
does not disable those analyses by itself.

Recursive dependency seeds prevent unbounded inference recursion. Unresolved
contexts retain ordinary diagnostics. This is not a complete fixed-point flow
solver: type-growing cycles, pattern declarations, unannotated closure parameter
contexts, initial carrier kinds outside the admitted set and shared numeric
literal adoption across differing widths remain open. No AST/parser, Java
runtime, Go interpreter/checker or stdlib production changes are selected.

## Evidence

The original eight computed/captured/conditional/numeric programs pass both Go
runtimes and fail the preceding JVM compiler. Expanded independent cases cover
lexical scope, aliases, forward dependencies, typed parameters, call-argument
assignment values, single effects, declaration order, RHS block versions,
repeated promotion and required assignment conversions. Static and dynamic
source have independent expected outputs.

The shared fixture prints 82 expected lines. Go static checking rejects two
separate exact probes that pass dynamic execution and the JVM: an assigned
value passed as a call argument, and a later narrower numeric source. Retain
those actual diagnostics. The fixture exercises those two forms dynamically.
Its distinct static/dynamic Error names avoid a known Go namespace identity
gap. The original same-name fixture passes the JVM but has seven differing Go
truthiness results; retain that source and output rather than rewriting its
expected values.

Five counterfactuals remove computed-write collection, closure parameter types,
forward declaration types, RHS block versions or handler-state initialization.
Each fails semantically or with the original missing-map panic; none is a Go
build failure. Full-suite, corpus,
checksum, closed-source and primary timing results are in the dated record.

The first broad run exposed a missing-map panic while inferring an `or`
dependency in the existing packed-integer-array fixture. Canonical scan-state
initialization now owns handler, channel, dynamic-import and capture maps, and
receiver planning. Probe frames reuse that complete setup and copy visible
dynamic imports. The original failed suite and negative counterfactual remain.
Failure/atomicity controls also cover nil transitions, raised RHS values,
overflow before storage and multiple deferred writers. Future inference frames
should reuse the common initialization rather than reconstructing part of it.

## Performance and continuation

The new dynamic workload writes computed i32/i64 values into a binding observed
by a captured callback. The callback uses the active width to weight the value
by three or five. Its matched native Go control uses a tagged numeric value
and the same closure/update/reduction. Both reject counts outside zero through
one million; an independent pair of arithmetic-series sums checks every call.

A separate diagnostic inspects the warmed argument-specialized body, not only
the exported wrapper. Record primary warmup, interference, compilation phases,
cohort variability and every miss before making a speed claim. Existing rows
keep their original compiler scopes; the new workload transfers no scores.

Continue general captured/conditional flow, remaining numeric literal contexts,
callable/generic/nominal proofs, namespace publication, JVM resources and the
227-heading normative review. Preserve historical root fingerprint failures
and all earlier native-speed misses.
