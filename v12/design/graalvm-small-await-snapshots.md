# Small await selection snapshots

The general JVM await protocol already avoids copying compiler-owned arm arrays
and skips cursor updates for singleton choices. The new isolated experiment
instead replaces the default/readiness scratch arrays with primitive masks for
up to 64 arms. Larger selections retain the existing array path.

Every arm's default predicate still runs in source order before readiness
probing. Every non-default readiness predicate still runs, even after one arm
is ready. Selection chooses the same rotating rank in ascending index order;
only the winner commits. Snapshot identity, retry, blocking, registration,
cleanup, cancellation and exception behavior remain unchanged. This is internal
state for the language's await protocol, not a nominal-container lowering rule.

The frozen compiler pair reproduces. Focused await/native/source tests pass,
including a Java semantic oracle covering widths 1/2/63/64/65/96, default arms,
probe order, original exception identity, public snapshot ownership, registration
cleanup and cancellation. The same oracle passes on the preceding compiler. The admitted paired window
retains every 15,000 warmup and 75,000 sample checksum, but the mask candidate
is 1.036071 times the preceding runtime. It remains unselected.

A second isolated experiment specializes exactly two arms with straight-line
predicate calls and two primitive default flags. This gives the JIT separate
receiver profiles for each position. Other arities keep the general path;
blocking selections share the original registration/retry/cleanup implementation.
The extended oracle also covers two-arm blocking and first-position defaults.
Both variants pass focused await/native/source checks: the first merges the
winning commit receiver, while the second retains a separate commit call site
for each position. Their compiler hashes reproduce as `45652002...` and
`9182d22a...`. The expanded oracle also passes on the preceding runtime.

The first paired controller (`/var/tmp/able-graal-await-two-arm-diagnostic1.py`)
found no continuous 60-second idle window during its 120-second admission
period. It performed no measurements. Other projects' tests were active; those
processes were left alone. Both candidates remain unselected, and the working
Java runtime is unchanged. Retain the controller/status and rejected mask data.

The later combined controller also found no idle admission. One explicitly
unranked shared-machine comparison then checked all 20,000 await warmup and
100,000 await sample results. Merged/split variants averaged 0.979124/0.980087
times the preceding runtime, with regressions in individual cohorts. That
contended window does not establish a gain or change the verified score.
Evidence: `/var/tmp/able-graal-await-and-tail-contended-diagnostic1-*`.
Neither variant is selected.

Parent: `v12/docs/perf-baselines/2026-10-29-graal-float-result-guards.md`.
The full v12 and universal 1.02 goals remain open.
