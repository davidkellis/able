# Derived nominal iteration

Date: 2026-11-09

Strict checking now accepts concrete generic Iterator/Iterable implementations
through derived nominal interfaces, substituting base arguments at every level
and retaining renamed protocol declarations. Visible unnamed implementation
evidence, constraints, specificity and ambiguity retain their ordinary rules.
The shared fixture executes on the JVM and both Go runtimes, including cleanup.

The previous handoff misclassified Formatter interface overloads as valid.
Sections 7.7 and 10.2.5 require one signature per interface method name: Graal's
duplicate-method rejection is conforming. The legacy source/oracle is unchanged;
its raw corpus result remains a compile failure.

Fresh scope: JVM 240 roots/263 subtests, Go 424/150,
and all 342 checker roots/221 subtests pass without skips.
All 555 strict exec IDs pass per Go mode/harness (2220 explicit passes).
Both AST modes pass 183 IDs plus 54 scheduler children under the existing warn
policy. Scoped vet, focused controls, seven actual roots and four actual fixture
passes pass. Every selected root remains below one minute.

Fresh JVM corpus: 536/555 pass, nine compile failures and ten default unverified
diagnostics. All prior 554 source/oracle/status records are unchanged.
All ten strict diagnostics pass separately; no raw nonpass is counted as a pass.
The original wrapper retains its three inherited admission/budget failures.

Complete pipe: 208562.243 ns versus 104572.917 ns for
handwritten standalone native Go; 1.994419x after excluded warmup.
All five cohorts remain. Clean JIT windows: True;
target qualified: False. No speedup is attributed to this checker change.
Full v12 and universal warmed <=1.02x remain unmet. Tasks still use virtual threads.

The original serial runner enforces 3 GiB max, 2 GiB high, zero swap, 128 pids
and an 8 GiB host reserve. Observed peak: 1.527 GiB; no OOM observed.
Removed 1.031 GiB of owned caches. All 6114 selected actual inputs match;
seven code/fixture paths changed. Frozen predecessors, archives and the canonical
external stdlib remain untouched.

Next: remaining foreign/polymorphic graphs, kernel storage/metadata and the
normative acceptance matrix. Measure general host conversion/IO/loop costs
against native Go; audit legacy Go AOT cleanup separately. Wider void-union
coercion, inferred/top-level propagation, nil/void Error implementations,
nonnullable slots, nullable omission and field collisions remain open.

## Implementation, controls and next work


The checker previously asked only for direct Iterator/Iterable implementations.
It now gathers visible unnamed implementations whose declared interfaces reach
the protocol. Ordinary implementation matching retains substitutions, constraints,
specificity and ambiguity; base traversal applies fresh formal/actual bindings.
No runtime dispatch or per-container lowering path was added.

The shared fixture uses renamed canonical protocols, generic Read K V and
Rows K V, concrete typed values, completion and early-break cleanup. Expected
output is independently specified as 8, 1, 11, 1. The frozen parent compiler
rejects these exact final source bytes in strict mode with two for-loop
diagnostics and no JAR; the selected compiler accepts and runs them. A preliminary
untyped draft control is retained separately, outside the final comparison.
A String pattern is rejected for the derived i32 element without an artifact.
Checker controls cover multi-level argument reordering, Array element application,
aliases, hidden protocol names, named/missing evidence, unsatisfied constraints,
specificity and ambiguity.

The preceding sealed iterator-cleanup handoff incorrectly called Formatter a
valid next target. Normative §§7.7/10.2.5 are explicit, and the existing
TestV12InterfaceMethodNamesHaveSingleSignatures passes again. Its legacy Go
fixture exercises an extension; its source and positive oracle remain unchanged.
The raw JVM compile_error stays a nonpass. The current roadmap is corrected
without rewriting sealed history. Other failures require individual normative
and target review; the corpus does not establish full spec coverage.

The pipe benchmark retains complete allocation/fill, OS pipe creation, concurrent
producer, EOF drain, closes/join and all-byte checksum. Native Go is handwritten,
with no Able compiler or interpreter. All five cohorts and normal host activity
remain; per cohort, 320000 JVM and 100 Go initial warmups are excluded and checked,
then 4000 samples per lane. All timed windows are reviewed for regular-entry
level-4 JVMCI guest methods, JIT events and compilation spans. Raw clocks, records,
class/resource hashes and artifacts are retained. The separate actual-checkout
compiler receives correctness checks, not transferred timing qualification.

No runtime optimization was made here. Earlier ~666 KB/call allocation counters,
one write and 17 reads including EOF retain their earlier artifact scope and
do not establish elapsed-time attribution. Future changes must preserve host
copies, aliases, Error identity, cancellation and task progress. Wider void-union,
inferred/top-level propagation and nil/void Error questions remain explicit.

Evidence: /var/tmp/able-graal-derived-iteration-7yut7gcr.
Validation: ../docs/graal-derived-nominal-iteration-2026-11-09.json.
Performance: ../docs/perf-baselines/2026-11-09-graal-derived-nominal-iteration.md.
