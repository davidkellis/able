# Shared Future, interface and callable bindings

Full v12 and universal warmed execution within 1.02 times native Go remain
unmet. This extends [shared pattern storage](graalvm-shared-pattern-storage.md).
The [dated evidence](../docs/perf-baselines/2026-10-31-graal-shared-handle-storage.md)
links frozen sources, checks, mutations, primary timing and remaining differences.

## Language behavior and lowering

Sections 5.3 and 7.2.3 require one mutable captured location; reassignment must
remain visible through closures. Future handle patterns and typed destinations
preserve the handle (§12.4). Ordinary value use keeps its existing join behavior.
The shared planner now admits initial Future, interface and monomorphic function
values through the existing union and nominal conversion machinery. Explicit
annotations retain their contracts; views and function objects retain aliases.
This does not establish every joined proof or callable-family context.

A union of monomorphic functions with the same parameter contract can be called
through each actual JVM function signature. The result type retains all return
alternatives. Parameters also require compatible captured evidence; no opaque
proof is silently specialized. No general object dispatcher, interpreter bridge
or per-nominal fast path is added.

Emission saves the evaluated callee, stages arguments once in order, and performs
the selected typed call. An argument that replaces the captured binding cannot
change the already selected callee. Dynamic nullable/result callable checking
occurs after argument evaluation and before argument conversions. Each return
uses ordinary conversion to the inferred result union. Nullable omission,
contextual callback arguments, unit/Error values, numeric widths and surrounding
wide operand prefixes retain normal semantics. Prescan supplies the common
parameter context; later contextual inference also handles the tested callback.

Pattern emission uses its planned subject type as the Future value context.
Without that context a typed assertion could accidentally join a Future while
the scanner had reserved a handle union. The ordinary pattern scanner, staging
and atomic binding publication remain authoritative.

## Cross-runtime evidence and reference scope

Twenty-one main programs each run as static and runtime-defined source, with
one dynamic wrapped-call program and two additional indirect-callee probes.
All 45 JVM results meet independent expectations. Treewalker/bytecode agree on
41/39 respectively. Both select Future/function typed patterns without
separating their type arguments/return shapes in four probes. Bytecode also
reloads a callee after an indirect argument call changes it; JVM/treewalker
retain the original function. Other direct calls and handle aliases agree.
The shared fixture contains the agreeing 38 programs and prints 106 lines.
The separate wrapped-call control also agrees across all runtimes.

A bytecode call-name lane looked up a captured callee after arguments. Arguments
that visibly write that identifier now save the original function first. The
first broader change regressed cache-statistics expectations and union/ensure
unwind fixtures. It is unselected; those exact regressions pass in final full Go
runs. Two additional probes confirm that indirect callee writes through argument
calls remain incorrect in bytecode; JVM/treewalker preserve the selected value.
General unwind contexts still need proof. This narrow reference correction
does not establish complete bytecode call-order coverage.

Seven mutations remove carrier admissions, typed union calls, callee staging,
Future staging or the reference snapshot. Each fails without a Go build failure.
Removing the prescan callback context alone still passes through later inference;
preserve that result without causal credit. The original inline raised-argument
form remains unsupported by JVM transfer lowering; the selected error control
uses a raising function and checks that the callee body never runs.

Invalid host_error usage outside extern bodies was corrected to a normal Error
implementation. An ignored environment mode was replaced with the Go test
-exec-mode flag. A separate wrapped probe needed ABLEGRAAL for dynamic compilation.
The first parallel corpus recorded five regex compile timeouts; the final complete
matrix independently passes those fixtures. The first primary coordinator failed
on a copied parent report path before measurement. Validate exact parent paths
separately when adapting runners; broad string replacement changed that path.

## Measurement and continuation

The new dynamic benchmark alternates functions returning i32/i64 through a
captured callable binding. Calls preserve the active return width; a reader
weights it by three or five. Matched Go uses a tagged pair of typed function
values, tagged numeric returns, the same capture/update/reduction and checked
narrowing. Both bound the count to one million. An independent arithmetic-series
oracle validates every call.

The clean primary averages 0.553878x Go and meets 1.02 on the mean and upper interval. It proves only this
workload on this compiler. All 81 checksum smokes validate results; other timing
rows keep their original compiler scopes. No new allocation claim is made.

Continue remaining carrier kinds, named union/protocol identity, growing cycles,
unsuffixed mixed-width literals, heterogeneous callable inputs/partials, captured
proofs, generic/nominal boundaries, namespace publication, JVM limits and the
227-heading normative review. Preserve the Go pattern/checker/namespace gaps,
historical root failures, unsupported transfer forms and every earlier speed miss.
