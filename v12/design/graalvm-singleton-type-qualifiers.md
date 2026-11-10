# Singleton type qualifiers and guarded word reads

This checkpoint restores type-qualified calls through singleton re-exports and
corrects a canonical library propagation error. It adds no nominal-type
compiler fast path. Full v12 conformance and universal warmed 1.02x native Go
performance remain open.

## Type and value namespaces

A facade can export `type Maker = Original` alongside `Maker := Original`,
where Original is a singleton type. Lexical resolution previously rewrote every
use of Maker to its imported global value slot, including `Maker.make(...)`.
The next stage then saw receiver syntax and correctly excluded a type-qualified
function from that callable pool. This broke the unchanged RangeFactory fixture
before its iterator call; the initial diagnostic misleadingly hid which member
had failed.

Section 9.2 requires type-qualified functions to remain outside receiver/UFCS
syntax, and section 9.3 preserves the underlying declaration through aliases.
Keep the type qualifier when the imported singleton value matches its visible
nominal type, no lexical shadow replaces it, no captured dictionary changes its
meaning, and the underlying type has an applicable visible type-qualified
function. Resolve its arguments normally. Ordinary singleton value/instance
uses retain the imported global slot. Local receiver shadows still fail rather
than falling back to the type's function.

The regression uses unrelated Factory/Product types and a facade rename, with
a generic function returning Product rather than its owner. Its instance method
still works through a copied value. A shadowed parameter is a negative control.
The new shared fixture and the original Array/Range fixture agree across both
checked Go modes and GraalVM without changing their output oracles.

## Canonical BitSet correction

`contains() -> bool` used `words.get(index)!` after a bounds guard. Under section
11.2.2, that nil-propagating expression requires an enclosing return type that
accepts nil. Bool does not. Keep the compiler's propagation rejection.

Use the kernel-backed checked `read_slot` operation for reads after the existing
capacity, negative-index and loop bounds checks. This corrects the shared Able
source, rather than recognizing BitSet in the compiler. The existing BitSet/Heap
fixture is unchanged. A new fixture checks negative/outside queries and writes,
word edges 0/63/64/65, iteration, flip and clear in all three runtimes.
Only `src/collections/bit_set.able` changes relative to the preceding frozen
canonical library. Prior frozen source/performance roots remain immutable.

## Rejected performance experiments

The float arithmetic miss includes the required checked float-to-integer cast.
Two equivalent checks were tested against NaNs, infinities, raw IEEE boundary
patterns and randomized f32/f64 inputs. Ordered comparisons were 7.6% slower in
all five paired cohorts; an abs-based check also failed to improve the mean.
Restore the original magnitude-bit check, including its exact -2^63 case.

Generated methods also contain dummy slot initializers. Broad typed-null
initialization had mixed timings. Narrowing that change to nominal/array slots
still provided no reliable win. Both variants are rejected.

Two further prototypes remove unused internal scratch initialization, then
extend the proof to reads dominated by body writes. The latter uses a forward
must-analysis with intersected joins, loop entry and conservative exception
edges. It updates stack-map initialization states and rebases labels, branches,
exception ranges and line numbers. Padding preserves tableswitch alignment.
Focused semantic and JVM verifier tests pass, including increment-only reads,
conditional writes, loop backedges and exception entry. Neither prototype
reliably improves warmed timing across the three selected kernels. Do not ship
those passes or infer an allocation/inlining bottleneck from verbose bytecode.
A JIT profile must establish the limiting cost before further work here.

The final rejected prototype is retained as
`experiments/2026-10-28-graal-scratch-initialization.patch`. Its source overlay
reproduces executable SHA-256
`7800d22a37f2f6eb821a4873b4360b5637675c3421508cd7f166f281785be1ce`.
Retain every paired cohort, failed intermediate command, diagnostic probe and
candidate binary. The accepted compiler contains only the namespace correction;
its checked cast and slot initialization are unchanged.

## Validation and continuation

Final source-separated conformance, the complete unchanged 56-workload window,
source/dependency snapshots and reproducible artifacts are recorded in
`../docs/perf-baselines/2026-10-28-graal-singleton-bitset.md`.

Continue actual semantic gaps and profile every speed miss. Canonical-source
Unicode throughput still needs a representative performance workload. The
public String iterator-size API and indexed-write result decisions remain
pending; existing signatures, propagation rules and indexed-write semantics
are unchanged. All 227 numbered spec headings still require normative review.
