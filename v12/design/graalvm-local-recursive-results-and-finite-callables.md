# Local recursive results and finite callable dispatch

Compatibility is 375/415 with the current frozen canonical library and 362/415
with the older library; all 414 immediate preceding fixture inputs, expected
outputs and passes are preserved. The fresh monitored window passes 49/59 warmed
means at <=1.02 times native Go; 10 miss. All 126,000 excluded warmup and
108,000 sample checksums are valid. Full v12 and universal warmed execution
within 1.02 times native Go remain unmet.

Sections 7.1, 7.2 and 7.4 permit inferred results, lexical named functions and
escaped callable values. Inferred local recursion previously created a new
signature on every probe, preventing the return solver from recognizing its
recursive component. Local declarations now have stable signature metadata in
their enclosing function specialization. Nested callbacks and generic closures
retain that lexical context. The existing component solver owns convergence,
base-case seeding and transactional rollback.

This metadata does not initialize or hoist a runtime function value. Existing
typed closure cells retain declaration order, mutable captures, aliases and
fresh cells on each loop iteration. A forward peer's captured declaration is
inferred in a separate scanner frame using the ordinary pattern and nominal
rules; it is not allocated early in the real frame. Cyclic capture inference
without an independent anchor still requires a type annotation.

Return seeds scan their prefix before inspecting a callback-valued tail. A
failed scan removes its incomplete memo entry so later component passes can
retry it. Inferred self/mutual recursion, nested callbacks, forward nominal
captures, escaped factories, numeric/optional/void results and dynamic
redefinition have focused coverage. Failed and growing components restore
every dependent signature before retrying.

Argument expressions establish their own expected numeric context. An outer
f64 result must not turn an integer recursive argument such as `n - 1` into an
f64. Both named and local recursive functions cover this correction.

The Go checker now publishes an anchored local declaration's body result to
its lexical signature. An escaped recursive closure consequently retains a
concrete result instead of `Unknown`. This is a refinement after checking the
body, combining the tail and explicit returns while excluding nested callable
returns. Publishing the tail alone lost early return alternatives; that rejected
candidate and its negative check remain preserved. This refinement is not a
complete recursive constraint solver for the checker. The new
shared fixture explicitly requires an empty diagnostic list, rather than
relying on the interpreter harness's permissive diagnostic mode.

The performance change replaces a private, finite callable selection with an
internal integer tag. Capture/undefined-cell analysis runs first. Every write
must be a discarded assignment of a stateless named declaration in the same
invariant generic callable family; every read must be an immediate, complete
call. Decline the optimization for observed assignment results, aliases,
identity uses, capture, partial calls, dynamic lookup, eval and syntax that
emits separately resolved trees. The ordinary object representation remains
available for these cases.

Read the selected tag before evaluating arguments. Evaluate arguments exactly
once, left to right, using ordinary call contexts and conversions. Branch to
ordinary typed static specializations, including the shared nominal method
translation. There are no container, nominal-name or benchmark-specific
lowering rules. Compiler-created reads can still materialize the selected
stateless reference; source escapes never enter this representation.

Bytecode assertions verify that eligible examples contain neither callable
allocation nor interface invocation. Behavior tests cover three targets,
generic method receivers, all primitive JVM carriers, optional arguments,
evaluation order and object fallback. This is evidence about generated calls;
it does not establish the native Go performance target.

Direct calls alone leave a conditional-move dependency in a small integer
reduction. A paired form exposes the unit counter's alternating low bits to the
JIT while retaining its real value, both source scheduler polls, term evaluation
order and checked arithmetic. Only small private reductions qualify. Large
methods retain ordinary lowering; unrestricted duplication reproduced a short
branch overflow on a valid 2,000-element array expression.

Pairing every eligible loop regressed other workloads. The selected runtime
therefore compares ordinary and paired executable variants during cold calls.
After 32 stable argument calls, each variant receives 32 warmup calls and 16
timed samples; the lower median is selected after 128 calls. Each invocation
executes exactly one body in the caller's thread. No call is replayed and no
result is cached. A changed argument restores the ordinary body. User code runs
outside the profiling lock, including exceptions, suspension and recursion.
Dynamic redefinition continues through existing relinkable calls. The unchanged
benchmark warmup contains 200 calls. This mechanism has no benchmark names,
expected results or source identities. Its cold-call choice is not a guarantee
against later workload or JIT behavior changes.

Preserve all seven frozen candidates and six isolated experiments. Candidate 1
predates the checker refinement and finite dispatch; its checked CLI failure
exposed the checker gap despite passing runtime fixtures. Candidate 2 adds both
changes; candidate 3 corrects explicit returns. Candidate 4's unrestricted pairing
hits the branch limit; its interrupted timing window is disqualified. Candidate
5 adds the code budget, but its valid monitored window passes only 48/59 timings.
Candidate 6 adds adaptive selection. Its full JVM suite exposed a test expecting
the old shorter warmup; candidate 7 extends that test's cold calls and reruns the
suite. Compiler, reference and language fixtures are byte-identical in 6 and 7.
Every selection has unique outputs. Rebuild overlays explicitly exclude Go files
introduced by later candidates.

Use discovered file names and bounded reads when inspecting this large tree.
Keep build outputs unique, keep Go overlays closed against later-added files,
and distinguish runtime fixture success from a checked CLI success. The
existing oversized project logs are left intact; this dated record, PLAN and
the baseline carry the session handoff.

Remaining work includes local overload declarations, general overloaded values,
mutable callable alias identity, dynamic/nominal ABI, erased evidence, eval and
host/async gaps, the public String iterator API decision and the full normative
spec review. The known cancellation fixture remains a failure after repeated
runs. The initial typed-binding probe was misclassified: compilation accepts a
runtime typed assertion. A follow-up verifies that all three runtimes return an
Error on mismatch and preserve an existing binding. The spec's recommendation
for static assignability diagnostics and the Go checker's deliberate support for
runtime assertions remain distinct from this successful runtime check. Preserve
the initial probe and every existing fixture and benchmark control.

[Exact selection and verification](../docs/perf-baselines/2026-10-29-graal-recursive-results.md).
