# Checked interface patterns over erased values

Date: 2026-10-31. Verified increment; full v12 and universal warmed execution
within 1.02 of matched native Go remain incomplete.

The preceding JVM rejects a conforming erased Cell with “open field interface
dictionary conversion is not lowered yet.” Both strict Go references match it
as Reader and return 7. Checked typed patterns now use the existing interface
adapter and foreign bridge machinery. A missing implementation misses the arm;
ambiguity and dictionary-construction failures retain their ordinary errors.
Captured views retain their implementation, defaults, Self and mutable payload
identity. The same path supports generic interfaces, generic methods, nullable
and union patterns, and erased payloads inside Future results.

Required interface results use that checked conversion as well. Projector cache
identity includes the consumer package/import scope. A counterfactual removing
only that scope returns `a:first` and `a:second` from two private consumers; the
selected implementation returns `a:first` and `b:second`. The generated adapter
helper is shared with dyn.as_interface. Primitive projections retain their
preceding identities. No interpreter fallback, nominal-name branch, parser/AST
change, specification change or stdlib edit is introduced.

## Verification

Compiler SHA-256:
`29deba30bcfa9b687170f1f5e0c640a96257afce8322187217b02784cb0ec84c`.
A frozen source overlay rebuilds it byte for byte. The source delta references
the complete preceding assignment-conversion closure, preserving its source,
dependency and runtime-input snapshots.

Full JVM short passes in 450.483s. Both full strict Go interpreter suites pass
in 169.230s and 200.977s. Scoped vet passes. The new shared fixture has 28 output
lines covering static and runtime-defined source; individual JVM tests also
cover failure before a second receive, invalid receivers after repeated reads,
private views, foreign proofs and ambiguity. Four exact generic/union/Future
programs pass all three runtimes. The scope counterfactual fails as expected.

Fresh compatibility is 413/446: nine compile errors, three output mismatches,
ten unverified diagnostic cases and eleven unverified setup cases remain.
Every one of the preceding 445 source inventories, output oracles and statuses
is unchanged; the new fixture passes. This matrix does not establish the complete
227-heading normative review. The root wrapper still fails the historical
native hot-tier spec fingerprint; the current specification remains
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

All 74 checksum smokes pass: 148 excluded warmup checks and 740 sample checks.
All preceding 179 benchmark inputs remain unchanged; two new workload/control
inputs exercise interface patterns with the same algorithm as the existing
interface-adaptation control. The supplemental row adds no compiler special case.
These short smokes do not establish steady execution or native-speed parity.
A copied controller omitted tuning flags for its final row; the initial failure,
73 completed reports, independent supplemental invocation and final aggregation
are retained. No workload result or oracle is discarded.

## Reference gaps retained

The first shared draft exposes two pre-existing Go gaps. A required interface
return that receives bool escapes as a fatal evaluator diagnostic through rescue;
the JVM raises a catchable Able Error. Defining same-named Reader/Cell types in
both the static package and an unrelated dynamic package also creates spurious
Go implementation ambiguity. The drafts and failures remain. The shared fixture
uses distinct declaration names and keeps failed typed guards; the independent
JVM tests retain the required-return failure case.

The first repeated-receiver draft also exposes unannotated mixed-width compound
storage. Both Go modes evaluate `n:=0; n+=7_i64` to i64. The JVM rejects its static
form and raises an i32 projection error for an equivalent dynamic read. Explicit
i64 storage and ordinary reassignment controls pass all three runtimes. Exact
sources and diagnostics remain under the nullable-profile evidence. Continue the
general shared storage/flow planner; do not narrow the RHS to force it into the
initial inferred slot.

## Performance and continuation

The [nullable-field investigation](graalvm-nullable-field-profiling.md) rejects
three speed trials. The production Java runtime is restored byte for byte.
A receiver-capability cache consistently regresses and introduces sampled Long
allocations. Both 1,000 and 5,000 fixed warmup counts leave Able helper compilation
in subsequent diagnostics. Fewer branches and fewer wrappers do not prove a gain.

The new interface-pattern comparison uses five alternating cohorts, 10,000
excluded calls and 100 samples. A supplemental harness retains the existing
sample start timer and an excluded epoch/nanotime pair, allowing primary JVM
compilation logs to be aligned with the actual sample phase. Workload execution
and the native control are unchanged. The mean is 1.064227x native Go
(4.010358ms versus 3.768328ms), so the 1.02 mean target is missed. Paired cohort
ratios range from 0.978998 to 1.109208; a descriptive 95% t interval from their
five means is 1.001244–1.130063. Keep that uncertainty and every sample.

Quiet admission and whole-window monitoring observe no build/test interference.
All 100,000 excluded warmup and 1,000 timed checksums pass. Primary JVM logs
contain no compilation, publication, deoptimization or reviewed invalidation
event/spanning task during any timed phase, including a 2ms clock margin.
Within-cohort timed half-mean ratios range from 0.99301 to 1.00249. This provides
phase-verified measurement of the supplemental row; it does not establish the
requested speed or transfer the preceding 73 workload scores.

Published source, replay instructions and raw evidence:
[checkpoint](../docs/perf-baselines/2026-10-31-graal-open-interface-patterns.md).

Continue general captured/control-flow and compound storage, first-use generic
proofs, distinct nominal representations, namespace publication/lifetime and the
normative audit. The earlier seven native misses remain unresolved. Preserve the
new supplemental row and the complete preceding workload/input set.

## Arrays of types the program never named (2027-01-01)

An open value can hold an array whose type no class of the converting program
knows, and array classes carry no proof inventory: loaded code that took
`[1_u32]` as a `Display` failed. `open_array_interface.go` now asks, when the
first array of such a type arrives, for a scoped specialization (the mechanism
of open generic member calls) whose entry is `value match { case view: I =>
view, case _ => nil }` for the array's type, in the scope of the conversion.
Its result is cached at the call site. Only code that runs beside run-time
compilation contains the request; closed programs are unchanged.
