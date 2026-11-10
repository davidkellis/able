# Kernel slot and nullable-argument performance

Date: 2026-11-06. Compiler: `f63c51565e4d6d57787175938ae338a1be535c40be3b6f041c90f401f33d2f6c`.

All six selected warmed rows qualify at <=1.02x equivalent native Go.
This is a focused refreshed subset, not a complete performance gate. The
preceding compiler's 29-row window remains historical; 24 of those rows have
not been requalified for this compiler. Broader concurrent/IO applications and
full v12 acceptance remain incomplete.

| Workload | Warmed JVM / Go | Paired 95% interval |
| --- | ---: | ---: |
| scoped_generic_bound | 0.678383 | 0.620516–0.737580 |
| scoped_generic_call | 0.643235 | 0.603212–0.683609 |
| dynamic_array_bound | 0.785998 | 0.763659–0.808794 |
| dynamic_array_call | 0.815673 | 0.771955–0.859449 |
| canonical_array_completion | 0.090321 | 0.049675–0.137316 |
| nullable_tail_call | 0.140298 | 0.119007–0.162673 |

Each row retains five alternating cohorts and all samples. Native Go receives
100 excluded warmups per cohort; JVM warmups are 20,000 except 400,000 for
canonical_array_completion. There are 1,000 timed samples per implementation
and cohort except dynamic_array_bound, which has 10,000. All body checksums
match. The independent audit streams all 60 raw cohort files, verifies
2,653,000 checksummed values, and recomputes means and paired intervals.
Every maximum cohort ratio and paired interval upper bound is <=1.02.
Every timed JIT window is clean. Normal host activity remains permitted.

The new nullable_tail_call workload supplies an omitted !nil argument on every
stable dynamic call. Native Go passes nil explicitly and performs the same
wrapping triangular sum. A compact-comparison source initially fails parsing;
that exact input, failure and source view remain retained. The spaced control
is a separate qualified input. Neither it nor the other rows establishes
universal native-Go parity.

Source compilation, installation, first use and excluded warmup retain their
separate records. Timings use the retained 512 MiB/one-CPU Java wrapper and
pinned Graal JDK; every bounded job has a verified 3 GiB cgroup/zero-swap limit
and 8 GiB host reserve. JVM tests use the separate 384 MiB wrapper.

Evidence: `/var/tmp/able-graal-slot-bounds-__ehwykq/audit1.json` and
`v12/docs/graal-slot-bounds-nullable-arguments-2026-11-06.json`.
The cleanup map preserves original hashes and gzip locations for raw records,
primary reports and JIT logs. The selected compiler, native reference sources,
JARs, failed controls and frozen inputs remain available.
