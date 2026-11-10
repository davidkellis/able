# Eager expression operands without a normal result

Date: 2026-11-05
Status: scoped implementation and validation complete; full v12/target remain open

## Contract and implementation

An expression operand can return from its enclosing function, break an enclosing
loop or breakpoint, continue a loop, or raise. The containing eager operation then
has no normal result. Earlier operand effects happen once; later operands and the
operator implementation do not run. Blocks, operators, casts, lexical transfers,
and exception/cleanup behavior follow §§3, 6.2–6.3, 7.3, 8 and 11. Spawn-call
arguments retain caller execution under §12.2.2.

The preceding compiler rejected `7_i64 + do { raise error }` while selecting an
Add implementation. The call-operand correction already preserved transfers at
emission boundaries, but operator planning still required an ordinary value type.

Shared eager-operation handling now recognizes non-returning operands in arithmetic,
comparisons, unary operations and casts. Inference retains internal `kindNever`.
Emission evaluates the ordinary operand prefix and forwards the compiler's private
transfer notification. It emits no operator call, conversion result, fake nil/void,
runtime wrapper or interpreter dispatch on the terminated path. Operand exceptions
and future observation still use ordinary expression emission.

Some loop/handler plans become available only during operand inference. Protocol
selection checks for a completed no-value plan before requiring a target. A loop
with a local break still produces its real value. Conditional logical and safe-call
paths keep their existing plans; only their selected eager operands transfer.

Placeholder construction runs before eager transfer handling. A placeholder-owned
operation belongs to the generated callable body. Constructing it must not execute
a raising operand. This ordering has an explicit regression test.

## Static checking and dynamic code

Removing an unreachable invocation must not discard source diagnostics. The operand
scan and type-inference scan temporarily require known static calls to satisfy
their selected parameter contracts, including nested blocks with their own bindings.
Inference applies the same mode before cached statement scans can hide a later
invalid call. Cast targets and lexical return contracts remain validated.

A known operator receiver must still have an available operation. Primitive
integer-only rules and opaque-handle ordering remain enforced. Nominal receivers
use the shared scoped protocol matcher, including ambiguity, object safety and
comparison result contracts. Named unions retain their declared protocols;
transparent joined domains validate each alternative. An inherent method or a
named implementation alone cannot enable an operator. These checks do not invoke
the selected implementation or synthesize a value for the missing operand.

Explicit integer suffix bounds are checked in these static operand scans. Unary
negative literals are checked as a whole, preserving minimum signed values such
as `-128_i8`. The correction does not infer arbitrary generic arguments from a
path without a value. Ordinary false, nil, void, Error and union values retain
their existing semantics and are not control transfers.

Dynamic source preserves its existing deferred checking behavior. An earlier
raise still wins over an unreachable bad call or literal; the new static checks
do not change definition-time enforcement in dynamic code. This is a bounded
compiler correction, not a resolution of every static/dynamic checking question.

No Java runtime, scheduler, Go interpreter/checker/AOT production, parser, AST,
canonical stdlib or archived workspace changes are required. General tasks keep
JVM virtual threads and the existing per-body pure task proofs. No nominal type
or workload receives a special lowering rule.

## Evidence and remaining scope

Focused tests cover every eager arithmetic/comparison operator, unary operations,
casts, integer widths and floating values; lexical exits, cleanup and prefixes;
placeholder and safe-call skipping; caller-side spawn failure; nominal operators;
Error identity; loops; scoped static diagnostics; and deferred dynamic failures.
The new shared fixture is `exec/06_13_eager_expression_transfers`.

The independent warmed workload defines an integer loop at runtime. Its increment
function returns from the right operand of addition. The first operand is a pure
read, so the native Go reference uses the equivalent direct return. Both perform
the same signed-i64 wrapping accumulation, checked by a separate Python series
oracle. Existing payload/native reference sources are retained.

Benchmark reporting now supports `--compact-warmups`. Each process's complete raw
JSONL is retained beside the primary report, with its hash and cohort identity.
Collection validates each warmup and sample checksum while retaining only samples
and boundary records in memory. Cohort merging avoids serializing and parsing all
records again. Default reports still retain inline warmups. Separate tests compare
inline/compact measurements, reject bad warmups and samples, preserve allocations,
and verify cohort summaries. Qualification independently streams the raw records.

Builds, tests and measurements use `../graal/run_bounded.py`: serialized verified
3 GiB cgroups, a 2 GiB pressure threshold, no swap, and an 8 GiB host reserve.
Fresh-process interpreter batches avoid cumulative parser/test retention. Failed
prototypes remain separate from selected validation; no quiet-host filter or
cohort rejection is introduced.

Workspace: `/var/tmp/able-graal-expression-transfers-qutaul9f`.
Source3 selects the corrected implementation and benchmark inputs; Source1 additionally
captures existing audit tools that were absent from the preceding inventory.
Those extra captured files were not implementation edits. Source3 has 5635 inputs
and 18 changed/new inputs relative to the preceding checkpoint. Source2's partial
full validation remains unselected after the operator-availability review.

Full v12, the 227-section normative review and universal warmed <=1.02x native Go
remain open. Remaining value/member/index/placeholder/generic contexts and the
static consumer of a runtime-imported optional nominal value need separate work.
General unions containing void, inferred/top-level propagation, nil/void Error
implementations and qualified dynamic headers remain explicit design questions.

Validation: `../docs/graal-eager-expression-transfers-2026-11-05.json`.
Measurements: `../docs/perf-baselines/2026-11-05-graal-eager-expression-transfers.md`.



## Selected validation

Full JVM: 1332 roots/3242 terminal passes, two skips. Both strict Go modes: 3264 passes,
three skips; all 1687 inventory roots and 16 fixture batches covered. Frontends: 835,
one skip. Scoped vet and identical cold build pass. Every terminal case <60s.
Corpus: 493/512 preserves all previous 511 sources/oracles/statuses; nine compile
failures, ten diagnostic cases and 227-section normative review remain open.

Fresh JVM/native rows: eager_operator_returns 0.077060x (qualified); call_operand_returns 0.077577x (qualified); open_callable_spawn 0.062041x (qualified). The exact profiles, cohort ratios and JIT checks
are recorded separately. All raw warmups/samples remain verifiable. Historical
qualifications do not transfer. Source2's partial full run is unselected after
scoped-contract review. Prototype syntax and mixed-rescue default-i64 dynamic-boolean failures
remain evidence; explicit bool consumers pass without claiming general inference.
The selected before/after reproduction and Future value/handle controls pass.
Separate native Go AOT rejects the new fixture with missing block return
expression; the required wrapper retains three historical spec-fingerprint failures.
Peak sampled guarded memory: 1.292 GiB, no observed OOM. All 5635 live/frozen input
hashes and prior seals match; 18 changed/new inputs. Full goal remains unfinished.
