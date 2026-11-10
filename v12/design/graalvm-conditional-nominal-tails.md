# Conditional nominal tail consumption

Date: 2026-10-27
Status: retained; full v12 and universal native parity remain open

## Mechanism and eligibility

A nominal object that meets another concrete nominal at a control-flow join can
remain allocated even when Graal inlines its consumer. The preceding open-field
JFR diagnostic recorded thousands of Left/Right allocation events, while the
native timed control reports zero allocated bytes.

The lowerer now emits an already resolved tail consumer in each original
conditional arm, after the original arm-to-join coercion and typed-declaration
conversion. It preserves scanning, inferred joins and dictionary selection.
There is no AST rewriting, nominal-name case, reflection or interpreter fallback.
The JVM sees each concrete allocation before the common merge and can optimize
its consumption without merging the objects first.

The deliberately narrow entry shape is exactly two function-body statements:
an explicitly typed nominal declaration initialized by an if/elsif/else, then
a direct one-argument tail call consuming that local. The static callee's exact
parameter and result types must match. Locals cannot be parameter slots, captured
cells or used anywhere else. Overloaded/generic callees, local/captured callable
values, placeholders and future views/results retain ordinary lowering. Other
function shapes also retain ordinary emission.

The continuation executes after each arm's cleanup and original join coercion,
with restored enclosing flow facts, source locations and expected-type context.
It applies the original declaration conversion, stores the same local reference,
invalidates facts for the declaration's writes and emits the original call/return.
An early return bypasses the consumer. A consumer may retain the object: normal
reference identity and subsequent aliases remain observable. No manual object
recycling, cloning or scalar-carrier substitution is introduced.

## Semantic verification

Final compiler d8d857ad420e786c4a2ef978a654d5e77682317b53444551937801d7fa832b23
has direct, staged and frozen-source matching rebuilds. JVM short/vet and both
full strict Go interpreter packages pass. Short mode still omits six native Go
parity groups. Canonical conformance is 325/384: all 383 preceding inputs and
324 preceding passes remain, with no compiler panic. Thirty-three compile errors,
ten diagnostic-unverified, eleven setup-unverified and five output-mismatch cases
remain. All 227 numbered headings still require complete normative verification.
The root wrapper retains its known performance-ledger failure after validating
384 seeded fixtures and 385 directories; do not weaken that ledger to make it green.

New shared fixture 08_12_conditional_nominal_tail checks condition effects,
cleanup order, early return and escaping alias mutation. Dedicated JVM checks
cover union methods/coercions, captured private implementation dictionaries,
conditional chains, future-result fallback and original exception call sites.
Every individual added test completes in under one minute.

The shared fixture exposed a reference bytecode fast-path bug: a concrete named
struct pattern misses an interface view. Exact-definition and both cached/uncached
generic matching now inspect the underlying payload, while interface/identifier
captures retain their dictionaries. Unit tests reject mismatched generic arguments
and cover value/pointer interface carriers. Before/after CLI probes preserve the
tree walker's correct result and fix the bytecode output; both strict full packages
provide the checked fixture gate independently of those diagnostic probes.

A separate typed declaration with unlike Future alternatives remains a language
gap: both archived/current compilers leave the binding undefined. Its before/after
source, JARs and errors remain retained. Section 12.3 value-view conversion needs
work across that union without blocking handle contexts. It is not enabled by
this optimization. Printing a handle still produces [future]; the positive
future-result fallback test requests the value through an explicit typed binding.
No normative spec, parser/AST, typechecker, kernel or canonical stdlib source changed.
Indexed-write result policy is still awaiting the maintainer's decision.

## Performance and reproducibility

Prototype 17074906 handles interface/struct tails; 2a1be134 adds nominal unions.
The latter's separate paired open/closed trials improve every one of five
alternating cohorts. Open takes 0.796225x native Go and 0.401708x preceding Able
time; closed takes 0.801529x Go and 0.443538x preceding Able time. Each trial
checks all 3,000 excluded warmup and 1,500 timed results. Preserve their original
sources/binaries and matching frozen reproductions, alongside guarded intermediate
c4154679 and the final source-aware/fact-preserving compiler. These prototype
measurements do not replace the final complete window.

The final unchanged 48-workload warmed window passes 27, with 21 misses and
no benchmark failure. All 104,000 excluded warmup and 97,000 timed checksums match.
Closed/open pilots take 0.811909x / 0.801309x native Go;
mixed scalars take 1.486060x and source-backed calls 1.459211x.
The driver runs correctness/builds first, then the full benchmark window without
concurrent agent checks, builds or capture/hash walks. CPU affinity, JVM flags,
cohorts, native references, launch/compile costs, excluded warmup and timed samples
remain recorded. Keep every miss/cohort and all preceding reports. Ordinary timing
variation on other workloads is not attributed to this optimization.


Three preceding passes become misses in this final window: arithmetic 1.077909x,
qualified composites 1.051205x and await 1.028735x. Arithmetic/await retain exact
static and dynamic class contents, and all three retain exact native control
binaries. Qualified composites' Program disassembly is identical after explicit
source-origin/view-name renaming; its class files are not byte-identical. Fresh
directories also change source metadata. No causal lowering regression or speedup
is inferred for these rows. Keep the fresh 27/48 result and every earlier miss.

A separate final JFR diagnostic uses the same virtual-thread entry path, verifies
200 excluded plus 100 recorded calls and observes no allocation events. That is
consistent with scalar replacement and the paired speedup, but sampled/TLAB event
absence does not establish an exact zero allocation count. Diagnostic execution
overlaps verification and provides no primary timing result. The earlier thousands
of allocation events remain retained through the preceding checkpoint.

The separate Go reference CLI needs its own dependency closure: the Graal
compiler's frozen overlay is insufficient for packages used only by that CLI.
The first reference rebuild mismatched; preserve that failed attempt and its
snapshot. A separately frozen 949-file reference input set now reproduces the
actual diagnostic CLI, including unrelated pre-existing Go compiler edits. These
are reference inputs only; they do not change the measured Graal compiler source
or reset any unrelated worktree changes. Capture each artifact's full dependency
closure before claiming a matching rebuild.

Complete source/evidence and matching binary inventory:
`../docs/perf-baselines/2026-10-27-graal-conditional-nominal-tails-source-manifest.json`.
The parent manifest is c6ffcd444dc17eeaf5942d1b7d84e420d5e251a00fc8ad396d48440175097162.

Next complete open values/nominal proof transport, Error projections, synchronization
handles, host IO/extern and remaining canonical failures. Investigate checked
arithmetic, dynamic scalar boundaries, source-backed dispatch and actual task
handoff with profiles. Full v12 and the universal 1.02 limit remain unmet.
