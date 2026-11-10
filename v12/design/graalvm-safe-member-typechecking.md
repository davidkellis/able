# Safe member value and call types

Section 6.3.4 distinguishes `receiver?.member` from an immediate safe call.
If the ordinary member is a function F, capturing the member produces ?F.
Calling it immediately produces the nullable ordinary call result. A partial
call produces a nullable residual function. Existing nullable results flatten.
Redundant safe access on a non-nullable receiver retains ordinary access types.

The whole-program checker instead changed a captured function's return type
to nullable. That made `callback := receiver?.method or { fallback }` retain
incompatible function types, and made safe partial calls nullable in the wrong
place. It also nested nullable returns instead of flattening them. The JVM and
both Go evaluators already implement the intended runtime behavior; static
checking rejected valid programs before evaluation.

Member finalization now records the nullable member value, including functions.
While checking an immediate call, a scoped member identity selects the present
receiver's ordinary callable signature. The completed call then receives its
nil alternative. All exit paths use the same finalization, including partials,
overloads and Apply calls. Expected nullable result contexts supply their
payload context to ordinary inference. Nested checks restore the enclosing
member identity. A field that is itself a nullable callable still requires
explicit handling; guarding its receiver does not make that field callable.

Nine direct type checks cover capture, existing nullable functions/returns,
redundant access, calls, partials, flattened results and invalid nullable field
invocation. Four parsed programs exercise bound methods, partial fallback and
chaining. The old frozen overlay fails the new regression group; the corrected
checker suite passes. Three checker production files change. Parser/AST, Go
evaluator, JVM lowering and canonical stdlib sources remain unchanged.

Replay the exact preceding sources and output oracles against the new Go CLI.
All twenty-eight bound-member static executions now pass, versus twelve before;
all twenty-eight runtime-defined counterparts remain passing. The earlier safe
call static probes improve from twenty-two to twenty-six of twenty-eight, and
all twenty-eight earlier runtime-defined call probes still pass. Together this
is 54/56 static and 56/56 runtime-defined executions. The remaining static pair
still rejects a direct array literal's size method; retain that source and
diagnostic for tracing syntax/kernel method registration. No language decision
or oracle change is used to make these cases pass.

The new shared static fixture exercises deferred receiver capture, later
mutation, void callables, partials, callable fields, nil argument skipping and
flattened method/field chains, with twelve independently authored output lines.
Its dynamic counterparts remain covered by the preceding shared fixture.

The checker changes affect both CLI builds through their frontend dependency.
Compiler:
`f1edaf14570407845372f88765364e474b0d0136b1114cde86ffee9168865dc9`.
Reference:
`fbdfaf05849317233bb12ac82b471a5cd68b4a39860e863aa1b9d3804669820c`.
Frozen-overlay, closed-source and workspace builds reproduce these hashes.
The source overlay maps 6,370 paths, retaining the preceding two deletions.
All four selected Go files are formatted and shorter than 1,000 lines.

Fresh full JVM short passes (479.701s package, 484.474s wall), as do both strict
Go interpreter packages (239.210s/239.519s), checker/vet and all 1,093 Unicode
cases. The full repeated compatibility audit is 392/427, preserving all 426
preceding sources, oracles and statuses. The remaining eleven compile errors,
ten unverified diagnostics, three output mismatches and eleven unverified setup
cases are unchanged. All 227 spec headings remain unverified by the normative
review inventory. All sixty-four fresh checksum smokes pass with 192 excluded
warmup and 960 timed checksums across preceding/current JVM and native Go.
The root wrapper retains its dated performance-ledger mismatch.

Performance results belong in
[the dated record](../docs/perf-baselines/2026-10-29-graal-safe-member-typechecking.md)
and its companion source manifest. The preceding
compiler's performance claims do not transfer merely because lowering source
is unchanged. All sixty-four workload sources, native controls, independent
oracles, flags and windows remain unchanged, retaining all 146 input hashes.

The full warmed window records 640,000 excluded warmup and 113,000 timed
checksums without failure, but unrelated builds/tests after admission reject
qualification. Its raw 57/64 means within 1.02 remain diagnostic, with seven
misses retained. Three isolated loop variants pass focused checks after that
window. Their separate five-cohort paired pilot also lacks quiet admission,
checks 25,000 warmup / 2,500 timed results and shows conflicting cohort effects.
All remain unselected. Neither diagnostic establishes the performance target.

Next, trace direct array literal method visibility/registration under ordinary
access and safe access. Complete runtime selection where wrapped callable
fields collide with methods and general dynamic value/nominal/arity interchange.
Preserve the remaining compatibility failures and the 227-heading normative
review. Full v12 conformance and universal warmed execution within 2% of native
Go remain open.

Process lesson: member capture and immediate invocation must share ordinary
resolution while wrapping different resulting values. Do not repair capture
by permitting calls to arbitrary nullable functions: that would hide a separate
nil case in callable fields. Retain exact positive and negative type checks and
both static/runtime-defined CLI probes.
