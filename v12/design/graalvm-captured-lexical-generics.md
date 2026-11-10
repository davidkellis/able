# Captured lexical generics on runtime receivers

Checkpoint: 2026-11-06. Full v12 conformance and representative application
execution within 1.02 times equivalent native Go remain unfinished.

The JVM lost a local generic callable when using method syntax on a value from
runtime-defined code. For example, an `Array i64` returned through `dynimport`
could not call a captured `fn<U>(array: Array i64, value: U) -> U`, even though
the callable's receiver shape was statically known. The sealed preceding
compiler reproduces the failure on the new shared fixture.

The closed-receiver inventory now includes lexical polymorphic declarations.
It reuses ordinary call inference on the remaining arguments, explicit type
arguments and result context, then resolves the first parameter. A known
receiver shape enters the existing checked projection and unified callable
pool. Failure to match the initial open carrier no longer prevents those
closed alternatives from being considered. Constraints, invariant signatures,
stored-field priority, callee snapshots and capture cells retain their existing
lowering. No nominal type or benchmark name receives a special path.

Ten new JVM roots cover fixed and explicit receiver shapes, argument/result
inference, nested captures, live rebinding, partial application, stored fields,
constraint rejection, invariant receiver rejection and caller-prepared tasks.
The broader selected suite passes 155 test events across 76 roots (148 leaves),
with a maximum individual/root duration of 13.37 seconds. The new shared fixture
passes both exec and parity harnesses in both Go modes, and two independent JVM
executions. Vet and a byte-identical build from an empty Go cache pass. This
increment does not repeat the previous full 1,469-root JVM suite; the current
inventory has 1,479 roots. The repository wrapper retains the same three
pre-existing bytecode-budget fingerprint failures.

The first new fixture accidentally named its local helper `size` while its
body called `array.size()`. The Go parity run recursed through lexical lookup
and overflowed its stack. That rejected source and log are
retained. The corrected fixture uses `measure`; this change chooses no broader
method-collision rule and changes no preceding fixture oracle.

The new `lexical_generic_member` benchmark invokes a captured generic closure
on a runtime-provided Array in a million-iteration loop. Its independently
authored native Go reference invokes a captured closure on an equivalent slice;
it is built directly with native `go build`, with no Able compiler/runtime
dependency. Both accumulate `index + length` using wrapping i64 arithmetic.
The independent checksum is `n*(n-1)/2 + 2*n`, modulo 2^64.

Five fresh process cohorts retain all samples and normal host activity. Each
JVM process has 20,000 excluded warmup calls and 1,000 timed calls; each Go
process has 100 excluded warmup calls and 1,000 timed calls. All 110,500 results
match their checksums. The warmed ratio of means is **0.126298895 times Go**
(57,007 ns versus 451,368 ns); paired cohort ratios are 0.123873–0.128538.
The descriptive paired 95% interval is 0.124202–0.128415. Every timed window
has no overlapping JIT compilation/deoptimization event or compilation span,
and all cohort ratios and the upper interval meet 1.02.

The earlier 32 qualifying rows remain evidence for the preceding compiler.
They are not relabeled as measurements of this compiler. A finite kernel result
does not establish the full application performance target.

All build/test/timing jobs use the shared serial runner with a verified 3 GiB
hard limit, 2 GiB high limit, zero swap, 128-task limit and 8 GiB host reserve.
No OOM event occurs. The specification, AST, parser, Go checker/runtimes,
runtime Java, canonical external stdlib and frozen predecessors are unchanged.
The coverage index preserves every preceding record while using one entry per
line to remain below 1,000 lines.

Next work remains substantial: polymorphic function schemes stored in opaque
producer fields, captured callables whose receiver specialization depends only
on runtime types, foreign executable/constructor graphs, normative acceptance
and representative concurrent/IO applications. Two valid opaque-field controls,
including a closure with mutable captures, still fail and are retained in this
workspace. Do not replace them with monomorphic examples or weaken their
oracles. Existing void-union, inferred/top-level propagation, nil/void Error,
non-callable-field and qualified dynamic-header questions remain open.

Evidence workspace: `/var/tmp/able-graal-lexical-generics-wohumn2z`.
Source closure: `source1.json`; compiler: `compiler1`.
Public validation: `../docs/graal-captured-lexical-generics-2026-11-06.json`.
Timing: `../docs/perf-baselines/2026-11-06-graal-captured-lexical-generics.md`.
