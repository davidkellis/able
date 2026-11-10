# Typed numeric union operator dispatch

Anonymous numeric unions now lower through concrete primitive alternatives
when the operator's promotion varies with the active type. This extends
[uniform projection](graalvm-region-local-versions.md) without widening an
unconstrained union's values or routing arithmetic through an interpreter.
Full v12 conformance and universal warmed 1.02 remain unmet.

## Lowering

`numericUnionDispatchType` checks all numeric alternative pairs and joins their
actual result types under the existing E1 rule. Each arithmetic leaf uses the
ordinary numeric promotion, checked overflow/division/exponent/shift helpers,
and float semantics. Comparisons return bool. `/%` instantiates its generic
kernel result through the existing nominal machinery; there is no new
container-specific translation.

Named unions retain their declared protocol behavior. The general primitive
path accepts anonymous unions whose alternatives are concrete numeric types.
A named union's custom Add still returns 99 in the independent control.
Mixed nonnumeric alternatives, invalid operator/type pairs and promotions
beyond supported built-in widths retain their existing rejection path. General
dynamic values and deferred type failures need further ABI work.

Both operands are evaluated once, left to right, in their original logical
types. Literal resolving context is fixed before dispatch: the unchanged Go
controls show that `pick():i8|i64; pick()+1` uses the default i32 literal,
yielding i32 or i64; an explicit `1_i8` yields i8 or i64. The emitter stages
those values, switches on the existing immutable union tags, unboxes into
typed locals and runs the ordinary operator. Every leaf converts only into
the exact result union required by its surrounding expression.

The initial draft allocated temporaries during emission. A loop could exit
without executing their initialization, so its exit stack map incorrectly
claimed initialized slots. `numericUnionPlan` now reserves originals,
alternative slots and result storage during function scanning. Existing
function-entry initialization gives every branch and zero-iteration exit a
valid frame. The same correction applies to the preceding uniform operator
path. No extra runtime cells, interpreter fallback or new AST nodes are used.

Operator planning skips an expression that owns deferred placeholders, like
the existing callable-argument planner. An initial full JVM run caught the
premature `@1` inference; removing that guard reproduces the failure.

## Coverage and remaining gaps

Twenty-four static and runtime-defined cases pass all three runtimes: 48 JVM
executions and 96 Go reference executions. The shared fixture has 140 output
lines and passes both strict Go modes and parity. It covers variable widths,
both union operands, default literals, floating promotion, all arithmetic
families, bitwise operations, shifts and wide counts, comparisons/NaN, checked
failures, DivMod generic identity, source preservation and evaluation order.

Three counterfactuals remove dispatch, planned storage or the deferred
placeholder guard and fail the relevant regression. Failed draft logs retain
the verifier error and the old full-suite placeholder failure. A cast of an
empty literal lacked sufficient context in one draft; the selected loop
control declares an explicit Array bool before its zero-iteration use.

A supplementary union-typed placeholder call remains unsupported by the JVM.
The Go runtimes execute the numeric result, while the JVM rejects its static
callable boundary or yields a function in the dynamic form. The exact source,
expected numeric output and observed width difference are retained separately.
It is missing callable-ABI work, not a successful negative test. Common-member
access on heterogeneous nominal results, nonnumeric unions, unresolved generic
proofs and the wider dynamic ABI still require review.

## Performance and validation

The new runtime-defined benchmark alternates i32/i64 operands, performs an
operation whose result width varies, and observes that width in a typed match.
The native Go control performs the same bounded arithmetic and width-dependent
weighting. An independent complete-cycle/tail formula verifies each invocation.
All earlier 183 input hashes are retained; this workload adds two inputs.

The first primary comparison averages 1.143748x native Go. Inspection of the
actual warmed argument-specialized body shows no union allocation in the loop,
but retains checked accumulator additions. The general reduction planner now
recognizes the resolver's ordered compound-assignment block as well as a direct
`sum=sum+term` write. It reserves guard locals during scanning and identifies
the actual operator node; it does not re-evaluate or move the RHS. A temporary
RHS is traced to a literal only when its prefix contains exactly one write.
Reassigned temporaries cannot grant a unit-step or reduction proof. Captures,
multiple writes, control-flow barriers and out-of-budget terms retain checked
arithmetic. Overflow and side-effect controls agree with both Go runtimes.

This proof reduces the primary mean to 1.043765x Go, still above 1.02. The
specialized hot body changes from eight overflow branches to zero, without
dropping checks when proof conditions fail. The full suite's old instruction
count expected compound increments to remain checked; its behavioral outputs
pass, and the count now reflects the newly proven update. Retain the failed
run rather than presenting it as an arithmetic failure.

A large supplementary arithmetic probe exposed a pre-existing compiler local
slot limit. Splitting it into smaller functions first isolated the arithmetic
tests. The original unsplit probe panics on the parent, selected reduction and
rejected multiplication compilers; those logs remain. The final compiler fixes
the underlying encoding: every local load/store uses the JVM `wide` prefix
above index 255, with category-2 carriers respecting the maximum local count.
See [JVMS §6.5 wide](https://docs.oracle.com/javase/specs/jvms/se25/html/jvms-6.html#jvms-6.5.wide).
Direct verified class execution covers indexes 255, 256, 65533 and 65534 with
int, long, float, double, object and null carriers. Two large Able programs in
both static and runtime-defined forms agree across all three runtimes. The
unsplit arithmetic program prints all 420 expected lines. General JVM method
size/resource limits still require explicit handling; this change removes the
artificial one-byte local-index limit.

An isolated small-factor multiplication trial reuses checked additions for
positive factors three and five. All 408 boundary operations and six
single-evaluation controls pass in static and runtime-defined programs on all
three runtimes. Nevertheless, its complete primary run regresses to 1.134473x
Go, with all five cohorts above the target. It is rejected; `lower_integer.go`
retains its preceding implementation. The first timing launch lacked a nested
harness class and produced no valid JVM samples. Retain that failure alongside
the rebuilt-harness trial; never describe an exited process as warming merely
because its progress file still ends with a start event.

Final broad validation and the primary warmed comparison are recorded in the
[dated evidence](../docs/perf-baselines/2026-10-31-graal-numeric-union-dispatch.md).
No parser, AST, Java runtime, Go interpreter/checker or stdlib production
changes are part of this checkpoint. Preserve earlier compiler/measurement
scope and every native-speed miss. Captured/control-flow storage, other
expression writes, callable ABI, nominal/generic proof boundaries, namespaces,
the compact-comparison parser gap, JVM resource diagnostics and the 227-heading
normative audit remain.

Copied smoke plans 2/3/4/8 retained an older compiler hash. The actual harness
recomputes the binary hash before execution and verifies every child report;
all final child hashes match the selected binary. The original plans and a
retrospective provenance correction remain. These smokes qualify correctness
only. Future derived plans must recompute and assert hashes before launching;
never silently rewrite a completed plan to suggest it was preregistered.
