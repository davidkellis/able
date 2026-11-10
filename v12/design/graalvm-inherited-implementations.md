# Inherited implementation dictionaries

Date: 2026-10-25 (local session date)
Status: partial v12; full conformance and native Go speed requirements remain open.

## Registration and proof construction

Concrete and generic implementation declarations now register through the same
template mechanism before concrete evidence is forced. A child can demand a
parent declared later in its package. Function collection still receives the
materialized functions for ordinary specialization and emission; no interpreter
or runtime method-name dispatcher was introduced.

Carrier construction is separate from implementation demand. Previously, asking
for a struct's carrier while building its parent could recursively demand the
unfinished child and fail. A closed-target recursion guard also prevents a union
implementation from being collected twice through different member views. The
existing union/interface-member regression remains covered.

Missing inherited slots select their parent evidence before publishing any of
the child's slots. The selected dictionary must have the same declared carrier.
Its typed function is reused, preserving its lexical body and captured default
context. Generic delegation retains the original source dictionary while binding
the slot to the child. Required methods, inherited defaults, generic methods,
Self copies, safe views and qualified calls use ordinary nominal/view lowering.

A required inherited slot can demand applicable evidence. An optional default
first demands only an exact parent override: forcing unrelated derived children
while the current child supplies its own required methods would create a false
proof cycle. Tests cover both declaration orders and parent-default overrides.
Missing, ambiguous and excluded named evidence remain errors. No container-name
or application-specific lowering was added.

This establishes the tested common-carrier cases. Mixed-carrier inheritance,
interface-valued composition, explicit inherited overrides, constructor/HKT
targets and all coherence/proof cases remain incomplete or unverified. The
preliminary Go override-selection probe is retained as a diagnostic, not a
shared conformance pass.

## Captured bases in the Go references

Converting a producer's private Child view to Parent previously repeated
implementation lookup in the consumer and could leave the annotated binding
undefined. Both Go modes now recognize base obligations in the captured view.
The existing base-argument substitution binds Self and interface parameters in
the definition's environment. Conversion preserves the original dictionary and
payload. A focused test rejects wrong generic arguments and same-spelled
interfaces from a different namespace without requiring visible implementations.

The shared 10_27 fixture covers private parents in two producers, forward child
declarations, a generic nominal receiver, generic method body scope, captured
base conversion, qualified calls, Self copies and mutation through an alias.
The existing 10_10 inheritance/default fixture now passes on the JVM.

## Verification

Repeated JVM conformance passes **191/323**, with three independent executions
per compiled fixture. All preceding 322 inputs and 189 passes are preserved.
Remaining: 110 compile failures, four output mismatches, ten diagnostics and
eight setup cases unverified. All 227 numbered spec headings still require
normative review. The full v12 spec, parser and canonical AST are unchanged.

JVM short checks pass in 38.547s; the disabled-remainder control passes in
38.227s. Full Go interpreter commands pass in 95.688s and 77.669s. Explicit
strict fixture checks in both modes, the captured-base unit test and vet pass.
The repository wrapper validates 323 seeded entries then stops at its existing
evidence-ledger assertion. The preceding broad-package admission-count failure
remains recorded; it was not weakened or rerun without a new reason.

Compiler: `/var/tmp/ablegraal-v12-inheritance-final`.
SHA-256: `b4254ebd83734aefd72fe658e348b932e766ade45c77b6793b4f79c1442b70b2`.
Snapshot: `/var/tmp/able-graal-inheritance-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-inheritance-`.

## Warmed comparison

All 28 preceding rows retain their frozen native Go controls. The new
inherited_implementations row dynamically defines a concrete child before its
parent, inherits required and generic methods, copies Self through a captured
view, mutates the shared carrier and invokes inherited/default/qualified slots.
The independent checksum is 3*n*(n-1)/2 + 3*n. The native control preserves the
alias and mutation and permits all concrete/generic calls to inline; Go's build
diagnostics confirm those inlines. Native checks include counts 0, 1, 2, 17, 128
and 1,000,000.

An initial generic benchmark compiled on the preceding compiler but failed at
runtime with an uninitialized binding. Before measuring the new row, the first
primary attempt was interrupted and preserved. The revised row isolates the
concrete forward-declaration barrier, which that compiler rejects at compilation.
Both preflights finished before the restarted primary gate. The interrupted
logs and five-warmup diagnostic are separate from the final scorecard; they are
not ranked or claimed as adequately warmed performance results.

Five alternating cohorts use fifty warmups and ten samples. All **28,750 warmup
and 5,750 timed checksums** match. Required validation markers precede the gate;
no build, test suite, corpus run or competing benchmark overlaps primary timing.
No samples are filtered. The checked control disables only the existing positive
constant-remainder optimization. Ten diagnostic traces show no Able compilation
or inlining events during timed samples; no first sample exceeds three times its
later median.

**15/29** rows meet 1.02 native Go time. Fourteen miss: array 1.627667,
text_array 1.156044, wide_array 1.567659, float_arithmetic 1.401091,
wide_text_array 1.324425, spawn_handoff 1.196438, ufcs_pattern 1.485314,
union_payload 1.063363, function_overloads 1.721722, generator_linear 1.312229,
union_interfaces 1.486751, named_implementations 1.880333,
operator_protocols 1.182652 and inherited_implementations **1.815144**.
No old row exceeds 1.02 against the preceding JVM in this run; 15/28 preceding
Program images are identical. The inherited/default/generic calls inline after
warmup, but that does not meet the native speed requirement.

## Rejected typed-field experiment

A general struct-literal experiment staged resolved fields in typed JVM locals
instead of temporary Object slots. Unresolved contexts retained the old route;
field source order, coercion and nominal layout were preserved. The exact Go
overlay, source hashes, compiler and matching rebuild are archived. Its JVM
suite passes in 33.662s. Bytecode inspection confirms one Long.valueOf in the
production inherited step and none in the experiment.

The preselected four-row pilot retains all 3,000 warmup and 600 timed checksums.
Experiment/production ratios are inherited 1.002484, operators 1.005931,
UFCS/pattern 1.006377 and float arithmetic 1.016000. None improves. The experiment
is absent from production. Eliminating source-level boxing did not establish a
warmed speed gain; allocation elimination or residual-cost attribution is not
claimed without machine-code/allocation evidence.

## Next work

Finish Index/IndexMut and the remaining inherited/carrier/override/coherence
cases. Continue dynamic namespace/value ABI, general callables, kernel/stdlib,
concurrency and normative spec coverage. Profile the residual checked arithmetic,
allocation and loop costs using generated machine code; neither inlining nor
the typed-field experiment closed the native gap. Full v12, representative
application parity and the universal 1.02 requirement remain unachieved.
