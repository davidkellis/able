# Generic callable fields — 2026-10-30

Generic function values in optional/Result fields now precede colliding
methods/UFCS for common specialized signatures. Ordinary generic inference
supplies complete and partial call shapes. Private binder views preserve
explicit arguments and constraint evidence that do not occur in JVM carrier
signatures. Result payload inference and unique synthesized receiver names
have independent regressions. The separate non-callable-field policy remains
unchanged. No parser/AST, canonical stdlib or specification change.

Compiler: `1659bbd9aff43c5ae96a1aa421a5a0bd9b55a7e4df7221d4c0adcc2c55e02134`.
Reference: `aa1a15a609b0b282696f578d84d98f157e9e28426c4d674c16009db8370d248c`.
The final overlay maps 6,380 paths and retains two preceding deletions. Twelve
selected Go files are formatted and shorter than 1,000 lines. Frozen-overlay,
closed-source and workspace builds reproduce both executables.

All 21 independently specified dynamic cases and three separate regressions
pass, as does the broader callable test group. All 42 exact-source Go CLI
probes agree on the original reference. The first sixteen-case JVM baseline
fails fifteen cases; its argument-Error case already passes. Expanded and
isolated preceding-source failures retain constructor and capture evidence.
The new shared fixture combines all 21 programs in one dynamic compilation
with 67 expected output lines. Its direct Go executions and repeated JVM
audit pass. Every preceding shared source and output oracle remains unchanged.

The first full Go run times out after ten minutes in the unchanged typed-await
rendezvous fixture. That executable and runtime source still match the prior
checkpoint. Six deterministic pre-fix failures establish missing peer wakes,
the poll/register window, same-task false readiness, shared registration
state, and premature cancellation in both evaluators. Additional regressions
cover concurrent reuse and pending-operation channel/direction isolation.
The final failure guard raises a typed Error as required by §11.3.1. Those
exact final tests reproduce seven failures on the original production source;
the original six-failure draft and its String guard remain earlier evidence.

Both Go await loops now retain registrations for the woken readiness probe
and commit, refreshing them only after a missed probe. Channel registrations
are independent and task-aware, wake opposite tasks on installation, and
recheck readiness after installation. Pending checks match the operation and
channel under its lock. The original timeout and failing tests remain evidence;
the shared rendezvous fixture and its oracle are unchanged. Targeted race
checks pass ten repetitions, broader await/channel tests pass three repetitions,
and the unchanged typed-await parity fixture passes thirty repetitions.
Atomic multi-arm reservation, cancellation/error cleanup and fairness review
remain open; this correction does not establish complete scheduler conformance.

The final full strict Go suites pass: 152.756s tree-walker and 152.882s
bytecode package times. Full JVM short passes at 520.469s package. The Go-only
repair leaves the JVM executable unchanged, so its full JVM/canonical/checker
results are retained against exact inputs. Final Go suites, vet and all 1,093
Unicode cases run against the updated reference. Compatibility is 395/430,
with two executions per runnable fixture. All 429 preceding sources, oracles
and statuses remain. Eleven compile errors, ten unverified diagnostics, three
output mismatches and eleven unverified setup cases remain. None of the 227
numbered spec headings has complete normative verification.

All 67 checksum smokes pass with the current compiler. The preceding 66
workloads compare preceding/current JVM and native Go; the new row compares
current JVM and native Go. They verify 200 excluded warmup and 1,000 timed
results. All 152 preceding benchmark inputs, native controls, independent
oracles, flags and windows are unchanged. Three new files provide a generic
stored-function/method-collision workload and a concrete native Go function
control. Nil is selected every eighth iteration. Target selection precedes
arguments, with identical arithmetic and an independently derived checksum
of 500004750000 over one million iterations. The preceding compiler instead
returns 499992500000 during warmup and fails the same oracle.

The full 67-workload plan retains the earlier windows: 1,000 excluded warmups,
five cohorts and 100 timed samples per cohort (5,000 for await). A complete
window verifies 670,000 warmup and 116,000 timed results. The read-only monitor
and 60-second continuous quiet admission remain unchanged. The first timing
controller correctly stops before admission when its Go validation fails.
The final controller passes validation but fails its 120-second admission
attempt because unrelated Go build/test, service-test and migration-test jobs
remain active. No full-window measurements start and no unrelated job changes.

A separate new-row diagnostic verifies all 10,000 excluded warmup and 1,000
timed checksums across five cohorts. Raw means are 108207.682ns for Able and
2098629.416ns for native Go, approximately 0.051561 times Go. This is explicitly
unranked after failed admission. It provides no accepted complete-frontier
score and proves no universal speed limit. No score transfers from another
compiler.

The root wrapper retains its existing performance-ledger mismatch. Full v12
and universal warmed execution within 2% of native Go remain unmet. Continue
from [the design and next steps](../../design/graalvm-generic-callable-fields.md)
and the companion source manifest. Raw evidence remains under
`/var/tmp/able-graal-callable-families-*`.
