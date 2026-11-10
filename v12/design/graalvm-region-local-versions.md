# Native storage for branch and iteration-local bindings

This extends [sequential native local versions](graalvm-linear-local-versions.md)
to unannotated declarations confined to a branch or iteration. It also fixes
block-tail inference after planned writes and preserves distinct numeric
alternatives at unconstrained flow joins. Full v12 and universal warmed 1.02
remain unmet.

## Lexical lifetime proof

An outer binding written conditionally still needs shared storage or a flow
join. A declaration confined to the branch does not: each execution initializes
its own local before any successive native versions. The binding resolver
already assigns distinct identities to lexical declarations and shadowed names.

`regionLocalAssignments` collects the existing linear sequences inside each
if/elsif/else arm, block-valued match arm, while/for body and loop body. It
admits only writes whose resolved identifier has a declaration in that region.
Outer writes are left out of the root set; the existing exclusion walk blocks
them. A nested conditional write to a parent region's local is likewise left
out unless a fresh declaration belongs to the nested region. Captured/deferred
reads continue to block versioning. Iteration pattern bindings and parameters
retain their existing storage contracts.

This is a lifetime proof using the general nominal and primitive machinery.
There are no special cases for named containers, new runtime cells, AST nodes,
parser changes, Go interpreter changes or Java runtime changes.

## Inference and numeric result types

A value-producing arm exposed an additional compiler invariant. After scanning
`v:=if true {n:=0; n+=7_i64; n} else {9_i64}`, emission resets local versions
to their initial slots. Re-inferring the arm before emitting its writes then
saw n's old i32 type. The resulting carrier disagreed with the value actually
emitted and could panic in the assembler.

`enterBlockVersions` replays only already-planned sequential writes preceding
the block tail in a temporary inference environment. It restores the original
environment before emission. RHS-before-store ordering is preserved; nested
unconditional blocks are replayed in order, while conditional writes to outer
bindings remain excluded. The existing straight-line block-result control also
passes the preceding compiler and is retained as a nonregression control.

Early break results exposed a separate existing numeric flow-join issue.
Section 8.1.1 E1 requires differing numeric alternatives to remain a union when
no conversion context applies; §8.3.5 returns the terminating break's value.
The previous `joinFlowTypes` chose an assignable numeric candidate, silently
widening an i32 alternative to i64. It now declines that conversion when
numeric alternatives differ. General nominal common-type selection remains in
place, and explicit annotations still apply their required conversions.

The same correction covers unconstrained mixed-width arrays, `or` and `rescue`
results. It preserves integer and floating widths. A typed loop return and
typed array controls retain their required conversion behavior.

The broad suite then exposed a valid arithmetic context around a rescue union:
`7_i128 + ((1_i128//0) rescue {case _=>2_i32})`. Keeping the union exact exposed
an existing operator limitation. `numeric_union_binary.go` now projects an
anonymous numeric union when every pair of alternatives has the same primitive
operator promotion and both operands can widen to that carrier. Each operand
is evaluated once, left to right, then ordinary checked numeric lowering runs.
The plan uses the existing inferred operand types. Emission stages its values
after the reserved scratch locals, using the existing staging allocator.

Named unions keep declared protocol dispatch. An independent nominal-union
Add control returns 99 in both the preceding and candidate compilers; numeric
projection does not bypass it. Varying promotions, comparisons, shifts,
DivMod and numeric unions requiring other conversions still need broader
operator dispatch. These are remaining implementation gaps.

## Evidence and retained limitations

There are 29 independently expected cases in static and runtime-defined forms.
All 58 JVM and 116 Go reference executions agree. The shared fixture has 140
output lines and passes focused strict checks in both Go modes and parity.
Coverage includes branch values, nested loops, iteration restart, shadowing,
aliases, RHS rebinding, early return/break, continue, empty iteration, numeric
array/handler results, ordinary outer writes, typed outer writes and captures.

Seven supplemental numeric controls check f32/f64 arrays, loops, rescue, or,
explicit array conversion, region-local promotion/rebinding and annotated loop
returns. All JVM controls pass. Each Go mode agrees on six; for an explicitly
typed Array f64 initialized with f32/f64 elements, both Go modes retain the
first element's f32 width. The JVM converts it to f64. Keep this reference gap
visible rather than changing the expected result.

Four counterfactuals independently fail when removing region eligibility,
block-tail replay, numeric join exactness or uniform operator projection.
Failed candidate logs retain the assembler panic, scratch-slot collision,
early-break width discrepancy and the earlier full-suite operator rejection.
A named DivisionByZeroError draft failed in both Go modes; the shared union
arithmetic case uses a wildcard handler, while the existing JVM wide-arithmetic
test retains its named error check. Two initial while probes
using `index<3` hit a parser ambiguity in all runtimes. Spaced comparisons let
the storage probes proceed; preserve the compact spelling as a parser gap.
No parser or grammar change is included in this checkpoint.

The preceding compound and interface-pattern workloads reproduce every JAR
entry for their static wrappers and all ten runtime-generated artifacts.
Both full strict Go suites, the full JVM short suite and scoped vet pass.
Compatibility is 415/448 with all preceding 447 inventories/oracles/statuses
unchanged. All 75 checksum smokes preserve 183 inputs. The fresh compound
primary run averages 0.826049 times native Go with no JVM compilation or
invalidation during measured phases and no observed build/test interference.
Its cohort/sample variability is retained; it qualifies only that workload.
The prior interface-pattern miss is unchanged. See the
[dated record](../docs/perf-baselines/2026-10-31-graal-region-local-versions.md).

Continue conditional writes to outer bindings, captured mixed-type storage,
call-argument and other expression writes, general callable schemes, first-use
generic proofs, nominal representation conversion, namespace publication and
the 227-heading normative review. The historical root-runner spec-fingerprint
failure and every prior native-speed miss remain open.

## Process notes

Run isolated exact-source probes and the combined shared fixture in both Go
modes before broad validation. Static/dynamic declaration collisions and
contextual literal differences are separate reference gaps. Freeze the tested
source and propagate overlays into subprocess compiler builds. Compare JARs
using the original source paths; path-dependent metadata can otherwise create
false code differences. Keep failed drafts, counterfactuals and primary timing
phase diagnostics with their original compiler hashes.
