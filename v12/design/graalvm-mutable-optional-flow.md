# GraalVM mutable optional flow and alias inference

Date: 2026-10-27
Status: retained implementation; full v12 and universal native parity remain open

## Binding facts

Sections 4.6.2, 5.3, 8.1 and 8.2 allow ordinary optional values, mutation,
guarded branches, matches and loops. Section 11.2.2 preserves early nil/Error
returns from postfix `!`; it does not authorize converting them into raised
exceptions when a function has an incompatible return type.

The previous proof refused to refine any binding assigned anywhere in its
function. That prevented guarded mutable cursors from compiling. Replace it
with local non-nil facts that expire at writes and structured joins. Plain
self-assignment can read the guarded old value on its RHS before its own
store. Nested argument, receiver, index and condition writes conservatively
remove facts for the surrounding expression. Field/index stores do not rebind
their receiver; assignments evaluated inside their operands still count.

At loop entry, remove incoming facts for every binding the loop may write.
Otherwise an earlier iteration could invalidate a proof used at the next
header. A fresh guard, or a true while condition, establishes a fact inside
that iteration. Loop/branch facts stay within their statement sequence.

Globals and incoming captures remain excluded. Local captures without explicit
reassignment retain guard refinement. Declaration writes still expire facts
through the immediate-flow walk; explicit writes anywhere in the function,
including deferred bodies, keep local captures conservative. Discovery covers
lambdas, partial functions, generators, spawn bodies and separate resolved
nil-handler trees. Deferred bodies do not execute as immediate local writes.
Effect walks use emitted handler branches where plans exist and inspect both
resolved trees before planning, so source and nil-handler bindings cannot be
confused.

## Match snapshots

An unguarded `case nil` removes nil from later residual alternatives. Those
later guards/bodies can refine the original optional local as well as a new
pattern binder. The proof requires a direct local subject and no write to
that subject anywhere in the match: the saved subject is a snapshot and a
guard could otherwise change the original binding. Captured/global exclusions
still apply. A guarded nil pattern does not remove nil, and the proof cannot
escape the arm. Scan, result inference and both statement/value emission use
the same facts.

## Optional generic evidence

When matching `?T`, nil is a fixed alternative and supplies no evidence for T.
Present values constrain the inner type; optional values constrain it through
their present alternative. This rule also applies inside generic aliases,
whose declaration parameters use a separate inference scope. Completed
signatures still validate all parameters and reject conflicting evidence or
an unbound T. No nominal name receives special lowering.

The recursive-list fixture needed both the mutable cursor proof and this
alias correction: removing its first error exposed the second. Keep that
intermediate result as evidence rather than counting a changed error as a pass.

## Verification and remaining work

Focused tests cover primitive/nominal optionals, fresh per-iteration guards,
plain RHS reads, field mutation, match guards and statement/value matches.
Negative controls cover operand writes, branch joins, destructuring,
while/loop/for backedges, rescue/ensure, resolved nil-handler writes/captures,
match mutation, guarded nil, snapshot subjects and facts leaking after a match.
Every negative source parses and is rejected for the relevant optional use.

Shared fixture `08_14_mutable_optional_flow` adds 22 output checks. Existing
recursive-list and Error-cause fixtures remain unchanged. No normative spec,
Go interpreter production, parser/AST or canonical stdlib changes are needed.
Indexed-write results remain an unresolved language decision.

Review exposed an overbroad capture exclusion in candidate 9430c938. An exact
read-only closure probe passes the preceding Array checkpoint, fails that
candidate with an Add diagnostic and passes corrected compiler e3008aab.
The first candidate's frozen source, matching rebuild, diagnostics and whole
timing window remain retained. It is not an accepted checkpoint, and its
performance results cannot replace the corrected candidate's window.

Corrected compiler `/var/tmp/ablegraal-v12-flow-readonly` has SHA
`e3008aab341c617ea6c09c8697d04c44b91cc54e7246d18704c33ad0770845ba`.
Its frozen-source rebuild matches. JVM short passes in 119.869s, vet passes,
and both full strict Go packages pass in 120.159s / 119.011s. The root wrapper
retains its performance-ledger failure after 380 seeded fixtures. All changed
code files remain below 1,000 lines.

Canonical conformance is 317/380: all 379 preceding inputs and all 314 preceding
passes are preserved. Two old compile errors and the new shared fixture pass;
37 compile errors, 10 diagnostic-unverified, 11 setup-unverified and five output
mismatches remain, with no compiler panic. The 227-heading normative review
remains unfinished. Full v12, general dynamic/host ABI and universal 1.02 are
not established.

## Measurement and provenance

The unchanged 44-row frontier passes 27, with seventeen misses and no failed
benchmarks. The two scalar variants also miss: 27/46 overall, nineteen misses.
String takes 0.830444x native Go, await 0.991517x and handoff 1.244497x. The
mixed-scalar and source-backed variants take 1.462419x and 1.419825x. No speedup
is attributed to this semantic change or variation between measurement windows.

Every 100,000 excluded warmup and 95,000 timed checksum matches. Programs,
native controls, adapters and oracles remain unchanged. Ordinary rows use
200 warmups / 100 timed samples / five alternating cohorts; await retains its
1000 / 5000 window. Execution and GC remain timed. No verification tests,
builds or broad copies overlap primary timing. Raw controls, source views,
parent/dynamic JARs and first-definition costs remain retained.

The first capture candidate's whole timing window remains separate and
rejected for its supported-source regression. Its 26/46 result does not
replace this corrected candidate's primary result.

Complete source/dependency inventories and byte-identical accepted, preceding
and rejected rebuilds are recorded in
`../docs/perf-baselines/2026-10-27-graal-mutable-optional-flow-source-manifest.json`.

Next: complete general optional/union/pattern contexts, kernel handles and
host/extern ABI, channels/mutexes and remaining dynamic boundaries. Preserve
all reference findings and performance misses; finish diagnostics/setup checks,
the remaining compile failures and normative review before claiming full v12.
