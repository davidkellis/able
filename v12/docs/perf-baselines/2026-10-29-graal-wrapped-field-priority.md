# Wrapped callable-field priority — 2026-10-29

Runtime-defined wrapped function fields now precede colliding methods/UFCS,
using ordinary capture, outcome handling and partial invocation. Receiver and
callee selection happen before arguments. Two matching bytecode reference
corrections preserve selection across field mutation and restore lexical UFCS
fallback. Existing canonical method fast paths remain enabled. The general JVM
handler frame correction also fixes bound method values inside ordinary `or`.

Compiler: `b2d69ef70e0603f971f96a674ab706fb4b866b06456464d5a2a55c533e694376`.
Reference: `81639704842b08cfee578c7f7fe36affe4237c79a72aef832df830b19023d8ba`.
Frozen-overlay, closed-source and workspace builds reproduce these hashes.
The overlay maps 6,373 paths, including two preceding deletions. Twelve selected
Go files are formatted and shorter than 1,000 lines. The v12 spec, canonical
stdlib and parser/AST sources are unchanged.

The eighteen new scenarios pass thirty-six Go CLI executions. One legacy JVM
wrong-output oracle migrates from `99, 99` to `7, 99` with unchanged program
text and four exact-source reference runs. The new shared fixture has sixty-one
expected output lines. Preserve the initial combined fixture's duplicate Error
implementation setup failure and the first bytecode fast-path regression. The
preceding shared fixture sources and output oracles are unchanged.

Fresh full JVM short passes (403.053s package, 404.5s wall), both full strict Go
interpreter suites pass, and checker/vet plus all 1,093 Unicode cases pass. The
full repeated compatibility audit is 393/428, preserving all 427 preceding
sources/oracles/statuses. Eleven compile errors, ten unverified diagnostics,
three output mismatches and eleven unverified setup cases remain. The
227-heading normative inventory remains unverified; compatibility results alone
do not establish full v12 coverage.

All sixty-five checksum smokes pass: the preceding sixty-four workloads compare
preceding/current JVM and native Go, and the new selection workload compares
current JVM and native Go. Together they check 194 excluded warmup and 970 timed
checksums. All 146 preceding benchmark inputs, native controls, independent
oracles, flags and windows remain unchanged. Three new input files are appended.
The new million-iteration oracle is 500004750000, independently summing n+7
for present callbacks and n-7 every eighth iteration. These short runs do not
establish the 1.02 performance target.

The full warmed plan retains every preceding workload and appends the selection
workload: 1,000 excluded warmups, five cohorts and 100 timed samples per cohort
(5,000 for await). A completed window would check 650,000 warmup and 114,000
timed results. The read-only activity monitor retains its preceding source
hash and sixty-second continuous idle admission. A controller now publishes the
first interference observation immediately and interrupts only its own active
benchmark process group. Unrelated jobs are never changed. An invalidated or
incomplete window has no accepted score.

This full window fails quiet admission within its 120-second admission limit
because an unrelated Go test job remains active. No full-window timing starts,
no unrelated process is changed, and no performance score is accepted. The
monitor's three retained stopped-process tests pass. Earlier build measurements
remain historical evidence and do not transfer to this compiler.

A separate new-workload diagnostic retains five cohorts, 1,000 warmups and 100
timed samples per cohort. All 10,000 excluded warmup and 1,000 timed checksums
match. Raw mean execution is 107433ns for Able and 2750094ns for native Go,
or 0.039065 times Go. This diagnostic explicitly runs after failed quiet
admission and is unranked. No full-frontier result or accepted performance gain
is inferred from it. The preceding compiler fails the same new workload's
checksum (499992500000 instead of 500004750000), independently exposing the
method-always-selected bug.

The root wrapper retains the dated performance-ledger mismatch. The literal
Array checker probes remain separate: annotation hides failed lookup as
Unknown rather than proving method resolution. Broader callable/Apply/union
dispatch, nominal dynamic ABI, the remaining compatibility gaps and normative
coverage remain open. Full v12 and universal warmed execution within 2% of
native Go are not established. See
[design and next steps](../../design/graalvm-wrapped-field-priority.md), the
companion evidence directory and source manifest. Raw records remain under
`/var/tmp/able-graal-field-priority-*`.
