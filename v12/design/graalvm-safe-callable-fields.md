# Safe callable fields

Section 6.3.4 requires safe calls to evaluate the receiver once, skip lookup
and arguments on nil, and otherwise use ordinary field/call resolution.
The preceding selected compiler rejects both static function fields and
runtime-defined wrapped function fields in safe calls.

A cached derived ordinary call now owns inference, contextual arguments,
partial/generic families and Apply invocation after the receiver guard. The
nil branch returns nil; present branches preserve void and nested Result
values. Redundant safe navigation on non-optional callable-field receivers is
permitted. Existing static optional/Result handling requirements remain.

Keep the JVM operand prefix through the join, and discard call staging locals
that exist only on the present branch. The first draft failed verification by
publishing those locals on the nil edge; its reconstructed helper is explicitly
labelled as reconstructed and the original failed log remains. Both Go
references catch raised errors inside or expressions, whereas the JVM retains
them as raises. The shared fixture evaluates its call before the separate or
handler, preserving the original intended oracle. The maintainer selected
returned-value-only handling on 2026-10-29; aligning the Go references is the
next change. Failed drafts remain evidence, not accepted parity.

The new benchmark retains all four runtime-selected callable targets, with a
nil receiver every eighth iteration. Its native-Go control uses the same
callables, pointer check, loop and checksum. The independent eight-step oracle
matches direct summation for counts 0 through 64. All preceding 140 benchmark
input hashes remain unchanged. All 63 compilation/checksum smokes pass with
188 warmup and 940 timed checksums. The separate warmed safe-field diagnostic
validates all 10,000 warmup and 1,000 timed checksums, averaging 0.173480483x
native Go time; its five cohort ratios range from 0.089441996 to 0.264483821.
It remains explicitly unranked shared-machine evidence.

Full JVM short passes (624.553s wall), both full strict Go interpreter suites
pass (300.489s/300.490s wall), as do checker/vet and all 1,093 Unicode cases.
Twenty additional checked Go CLI probes match the focused JVM expectations.
Their first collection incorrectly put ten entry modules in one source root;
preserve that failed setup and the corrected isolated-root results.

The initial 423-case canonical audit records 386 passes and two compile
timeouts at its existing 20-second limit. Both cases pass two independent
executions on targeted retries at the same deadline (compilation 7.737s/7.459s).
The composite report preserves every raw component and reaches 388/423. All
422 preceding source/oracle/status records are preserved after those retries,
with one added safe-field pass. Eleven compile failures, ten unverified
diagnostic cases, three output mismatches and eleven unverified setup cases
remain. This is composite compatibility evidence, not a clean full-corpus run
or proof of the full 227-heading normative contract.

Compiler fe18e096ee3b13a1a0a5165a349554fa7d87e5312ab12e3e6d0fa269a0750b87
reproduces from the frozen overlay and ordinary working tree. The reference
remains 8b53729863c311b9eeb8e2264e5204df16857f9dafc927b7164f406781a555c1.
All 62 preceding benchmark entry class payload maps are identical. Forty-four
retained dynamic payload maps also match exactly; sixteen retain differences
including source-qualified dictionary identities, and two have no dynamic
artifact. Keep all raw comparisons; they do not transfer performance results.
The initial qualification controller stopped before timing when its canonical
collector rejected the two timeouts. A separate attempt uses the explicitly
composite evidence and failed continuous idle admission without starting timing.
The planned 630,000 warmup/112,000 timed checks were not executed. Unrelated
processes were left untouched. The root wrapper retains its dated ledger failure.

This change does not complete other safe method categories, runtime selection
for wrapped field/method collisions, dynamic union/arity dispatch or cross-loader
nominal interchange. Full v12 and the universal warmed 1.02 limit remain unmet.
Evidence: `../docs/perf-baselines/2026-10-29-graal-safe-callable-fields.md` and
its `-source-manifest.json` companion.
