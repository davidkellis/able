# Checked function values and module exports

Date: 2026-10-25
Status: partial v12 implementation; full language and native Go speed gates open.

## Retained corrections

The Go checker now resolves function groups in complete callable return and
binding contexts (§7.7). Parameter signatures remain invariant. Selection
precedes result compatibility: a generic declaration with a desired return
type cannot displace an applicable concrete declaration. Generic candidates
instantiate against the context and discharge their constraints. The selected
source declaration remains attached to the inference fact. Ambiguity, missing
matches, and incompatible signatures retain diagnostics.

Checked module bindings now enter the public package surface (§13.4), using
their final types from the module body scope. Coverage includes typed function
values, destructuring, qualified access, and selective imports. Imported
bindings and function-local names are not exported by collecting an entire
environment. Public overload groups exclude private siblings, including when
the private declaration precedes the public one.

The existing `13_11_overloaded_imports` fixture now produces its expected output
with **zero checker diagnostics in both Go modes**. A dedicated integration
test asserts both facts; ordinary runtime fixture success alone cannot prove
checked acceptance. No fixture input, canonical AST, grammar, stdlib source, or
JVM lowering rule changes in this tranche. The preceding function-group
implementation and rejected scratch experiment remain frozen in
`graalvm-function-overloads.md`.

This does not finish contextual inference across every call category,
runtime-polymorphic function values, partial application, or full generic
specificity/coherence. The checker still has broader callable-pool work.

## Static inventory change

The broad Go sweep exposed a saved semantic-executor inventory assertion:
402 expected code images versus 403 observed. An isolated source comparison
reproduces 402 with the preceding checker and 403 with this checker. A second
control isolates the change to module exports; contextual function checking
alone retains 402.

Only `array_slice_window` changes. Its existing explicit `Array.with_capacity`
call now reaches static lowering. The added image has one constant and five
instructions. No image disappears. Totals change from 744 to 745 constants,
645 to 646 prepared constants, 1,142 to 1,143 load sites, and 906 to 907 prepared
load sites. The current inventory assertion is updated after this comparison;
the historical feasibility report and both raw inventories remain unchanged.
All prepared-constant value, error, fallback, allocation, and captured-reach
checks pass with the new inventory.

The isolated control saves both checker variants and its source tree. This
inventory belongs to the Go semantic executor. It does not establish JVM
application support or refresh historical performance claims.

## Verification

The JVM corpus remains **152/307** with all 307 preceding inputs and pass
results preserved: 134 compile errors, four mismatches, ten unverified
diagnostics, and seven unverified setup cases. No compiler panic is recorded.
All 227 numbered spec headings still require a normative coverage audit.

The full Go interpreter suites pass in 137.719s and 132.401s with the bytecode
fixture flag. Focused checker, CLI, strict import integration, and vet pass.
The broad short sweep passes the JVM package (58.208s), compiler (365.729s),
and every other package except the two reported assertions. Its inventory
assertion is corrected and the complete focused constant group passes in
2.749s. The inherited benchmark-admission assertion still expects 21 executor
capabilities while the unchanged executor advertises 23. The broad sweep log
remains a failed run; it is not relabeled green. The repository wrapper also
retains its inherited evidence-ledger checked-selection failure.

## Warmed measurements

After the broad sweep finished, twenty workloads compared native Go, the
frozen function-group compiler, and this compiler in five alternating cohorts.
Each has ten warmups and ten timed samples per implementation. All **3,000
warmup and 3,000 timed checksums** match. Compilation, launch, first definition,
and warmup remain outside timed execution. Virtual-thread allocation counters
remain unavailable.

Twelve rows meet 1.02. Eight miss: array 1.39734, text_array 1.16290,
wide_array 1.54954, float_arithmetic 1.40967, wide_text_array 1.32080,
spawn_handoff 9.92967, ufcs_pattern 1.44897, function_overloads 1.68451.
Interface values remain faster than native Go but are 3.2% slower than the
frozen compiler in this run; interface composition is 5.1% faster. Preserve
these per-row results and process variation. No backend optimization was
introduced by this checker tranche. Earlier timing regressions and failed
experiments remain in their own reports.

## Provenance and next work

Compiler: `/var/tmp/ablegraal-v12-overloads-checked-final2`.
SHA-256: `6f92ba2316ca8a5215720a102709b71d28adb51d7f6a134c06bff093fec1ee1b`.
Snapshot: `/var/tmp/able-graal-checked-function-exports-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-checked-function-exports-`.

Continue the full spec audit, shared callable inference and specificity,
runtime overload values and partial application, general iterator/kernel/stdlib
lowering, dynamic payloads/namespaces, and Awaitable contracts. Use optimized
code and measured costs to guide arithmetic, representation, and scheduler
work. Eight warmed misses and absent verified JVM applications remain failures
to establish the requested performance goal. Keep the pending field-collision
and keyword decisions visible.

When a current source change invalidates a saved inventory, isolate the exact
graph difference before changing the assertion. Preserve historical reports;
a new static inventory does not retroactively validate their timing claims.
