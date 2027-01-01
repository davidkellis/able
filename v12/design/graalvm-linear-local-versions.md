# Native local versions through sequential expressions

Unannotated local compound updates now retain their promoted value type in
ordinary JVM slots. `n:=0; n+=7_i64` previously failed static compilation and
failed an i32 projection after dynamic compilation. Both strict Go modes
produce an i64. The JVM now does the same for static and runtime-defined code.

This extends [typed local storage versions](graalvm-local-slot-versions.md).
It does not complete general mutable storage or the full v12 implementation.

## Sequence planning

The resolver already expands compound updates into a block of ordered lexical
temporaries: the parts of the target, its old value, the RHS, the result
(`compound_order.go`, spec 5.3.1). Where nothing can tell the difference, the
RHS stays first. The result uses the ordinary assignment path. The old
local planner admitted only assignments directly in a function's root body.
It therefore excluded the final write of every expanded compound update.

`local_version_sequences.go` collects writes in unconditional blocks,
assignment RHS sequences, and return/raise arguments. Resolved lexical names
retain their existing scope identities. Each incompatible unannotated write
can receive a fresh native slot after its RHS has been scanned. Captures,
conditional writes, loops, deferred expressions and callable schemes keep
their existing exclusions. Indexed compound blocks are excluded because a
returned getter Error skips their remaining writes.

Numeric writes distinguish contextual literals from computed or explicitly
typed values. For example, `n:=0_i64; n=7` retains its i64 resolving context;
`n=7_i32`, `n=read_i32()` and `n=2+3` can produce i32 for an unannotated binding.
A block ending in an unsuffixed integer preserves the same context. Explicitly
typed destinations retain the required conversions and compatibility checks.

An RHS can itself replace the target binding. In
`n:=0; n=do {n=7_i64; 2_i32}`, the outer write must commit a new i32 slot even
though its type equals the binding's type before the RHS. Comparing only those
two types leaves the inner i64 current. The planner now also detects a changed
target slot while scanning the RHS.

Return inference records the local environment after scanning the argument.
Recording it beforehand omitted the resolver's compound temporaries from
`return n+=7_i64`, causing a later inference pass to report an unknown name.

There are no AST, parser, Java runtime, stdlib or Go interpreter changes.
Nominal values continue through the general nominal machinery.

## Assignment compatibility

Section 6.3.2 defines compound assignment through plain `=` and requires
assignment compatibility with its result. An unannotated local can change its
inferred value type through the existing general reassignment path. Both Go
runtimes accept an unannotated nominal local whose `Add` returns an integer.
The previous JVM test rejected that program because the earlier storage path
could not represent it. The positive test now checks both values and the old
nominal alias; the rejection test uses an explicitly annotated nominal target.
No language rule or fixture oracle was weakened to retain that old rejection.

The language decisions remain unchanged: simple assignments return the value
after required conversions; destructuring returns its original aggregate;
indexed getter failures short-circuit compound updates.

## Coverage and reference differences

The focused test has 28 cases in static and runtime-defined forms. It covers
multiple integer widths, floating promotion, division, checked overflow,
signed/unsigned promotion, nested blocks, shadowing, RHS effects, nested
rebinding, aliases, nominal operators, and inferred early returns. Independent
CLI probes execute all 56 programs in all three runtimes.

All 56 JVM programs match their expected results. Each Go mode agrees on 50.
The six dynamic differences involve contextual unsuffixed literals: direct
i64 assignment, an integer exceeding i32, a block tail, a u64 destination, an
f64 destination and a block that temporarily rebinds its destination. Checked
Go execution agrees with the JVM in those cases. Preserve the observed
dynamic default-i32 behavior as a reference gap, not an alternative oracle.

The shared fixture has 103 output lines. It checks all 28 static cases and 21
dynamic cases. The six dynamic literal-context cases are covered separately.
The combined static/dynamic nominal operator case is also separate: defining
both operator families in one process reproduces the existing Go dynamic
declaration-identity problem. The standalone nominal case passes all three
runtimes in both modes. The combined draft and its failing full-suite output
are retained, rather than being counted as selected evidence.

The explicitly typed nominal negative control remains rejected by the JVM.
The Go tree-walker reports a runtime typed-pattern mismatch; bytecode retains
the original Box when the failed compound expression is discarded. These
observations are retained separately and are not claimed as three-runtime
agreement on the error boundary.

Four counterfactual controls independently fail when removing sequence
collection, numeric width versions, the outer RHS commit, or the post-argument
return snapshot. They establish that the new tests exercise each correction.

## Performance and remaining work

The new `bench_local_compound_versions.py` defines its workload at runtime.
Each invocation performs one million i32-to-i64 local promotions, explicit
checked narrowing, and a second promotion. The native Go control represents
successive local types as separate ordinary native variables. The count and
remainder bounds make all its conversions and additions representable. An
independent cycle/tail sum checks every invocation.

The preceding 74 workloads and 181 input hashes are preserved. Their checksum
smokes pass on the selected compiler; the new smoke adds one workload and two
source inputs. Smokes are not performance qualification. The new workload's
five-cohort primary run averages 0.802930 times native Go after 10,000 excluded
warmup calls per cohort, with no observed build/test interference and no JVM
compilation/invalidation in the measured phases. The primary timed
static wrapper and all five runtime-defined JARs from the preceding
interface-pattern workload reproduce every entry byte for byte. Its 1.064227
native-Go miss remains open; this change supplies no speed improvement for it.

Captured/control-flow storage, writes nested in call arguments or other
expression forms, general callable schemes, first-use generic proofs, nominal
representation conversion, namespace publication and the 227-heading
normative audit remain open. The root runner's historical spec-fingerprint
failure is unchanged. Full v12 and universal warmed runtime at most 1.02 times
native Go remain unmet. See the
[dated evidence](../docs/perf-baselines/2026-10-31-graal-linear-local-versions.md)
for selected artifacts and final validation results.
