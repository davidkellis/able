# JVM control results, unit literals and static generator callbacks

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Control-flow results

Loop and breakpoint expressions now retain their result in function and lambda
tails, including inferred return contexts. A bare break contributes nil. A
breakpoint joins reachable normal completion with breaks for its own label;
unreachable tails do not contribute a fictitious type. An empty breakpoint
returns unit. Loops with no local exit have the bottom type, including a literal
`while true` without a local break. The emitted bytecode has no fabricated false
condition edge in that case.

While expressions join the unit result of ordinary termination with local break
payloads. Literal true loops omit ordinary termination. Result slots are planned
during scanning, before emission decides whether the expression supplies the
function's final value. Ignored while results do not require runtime stores.
Shared cleanup-depth handling preserves ensure on local and nonlocal exits.
Inferred heterogeneous value joins cannot select the universal discard-to-void
conversion as their common type.

These changes implement existing language rules. They do not establish a full
audit of all flow typing, unreachable code or cleanup combinations.

## Unit syntax and the canonical AST

The shared tree-sitter grammar accepts the specified `void` literal in value and
pattern positions. Grammar tests were completed before adding the Go mapping.
An expression maps to the existing empty BlockExpression; a literal pattern maps
to the existing TypedPattern(WildcardPattern, void). These canonical nodes
already represent the single unit value and a pattern selecting that value.
There is no new AST node, global variable or change to AST field semantics.
Source spans survive normalization.

JVM typed-pattern resolution normalizes the void annotation to its unit value
carrier. Unit comparisons evaluate both operands and distinguish nil, Error
and other union alternatives. Tests cover returns, typed declarations, patterns,
heterogeneous results, struct fields, arrays and generator payloads. The Go
fixture printer now spells nil as `nil`, matching production stringification;
no existing expected result was relaxed.

## Static callback expansion

A producer need not suspend another thread when a statically known helper only
calls its yield callback in a straight-line body. Before continuation planning,
the lowerer proves that limited case and expands the helper into the producer's
internal plan. Original source ASTs remain unchanged.

The proof requires one concrete, nongeneric same-package function with a known
void return, no captures, at most 64 statements and compatible arguments. Only
direct top-level invocations of callback parameters are allowed. Callback
escapes, nested control flow, closures, spawning, propagation, rescue and cleanup
reject expansion. Empty unit expressions are allowed, but cannot reset a
previous rejection while visiting AST siblings. The expanded producer is capped
at 256 AST nodes. Larger or unproven producers retain ordinary calls and the
general suspension path.

Fresh typed locals preserve parameter conversion, argument order and one-time
evaluation. Source local bindings are renamed hygienically. Existing continuation
storage preserves locals across yields; existing ownership analysis separately
decides whether a private producer and consumer can fuse. Known callback
parameter types also constrain inference when a generator has no direct yield
call. Overloaded, generic, member and escaping callback contexts need further
work.

Expanded nodes retain their source and helper call site. Synthetic yield and
consumer calls inherit both. Source-site metadata encodes the logical chain
inside its existing base64 field; error reporting prints it alongside ordinary
stack locations. This affects diagnostic metadata rather than hot runtime
dispatch. A golden overflow test checks the helper, helper caller and next caller
locations. An exact overlay control disables only this expansion while keeping
the current semantics and diagnostics.

## Verification and remaining work

The corpus passes **174/316**: 121 compile failures, four output mismatches,
ten unverified diagnostic cases and seven unverified setup cases remain. All
preceding 313 inputs and 168 passes are preserved, without compiler panics.
The three old failures now passing are compiler breakpoint results, loop break
values and nonlocal breakpoint jumps. New shared fixtures cover unit literals,
control results through cleanup and static generator callbacks. The AST unit
fixture uses existing canonical nodes.

The full JVM suite passes in 56.292s. Full Go interpreter suites pass in
101.656s and 144.667s (the second with bytecode fixture mode); all three new exec
fixtures also pass strict checking in both modes without diagnostics. The
forced parser relink passes, all 34 active grammar cases pass, and vet passes.
Two keyword-policy grammar cases remain held. The broad Go short sweep passes
compiler/JVM/parser/interpreter packages but retains the pre-existing admission
count failure, 23 versus 21. The root wrapper validates 316 seeded entries and
then stops at its existing evidence-ledger assertion. Failed logs are retained.

Compiler: `/var/tmp/ablegraal-v12-control-flow-final2`.
SHA-256: `169391f8d7f9e525811085288fde638c9285849a96b862d1081262db2113accf`.
The production and disabled-expansion control independently rebuild to matching
digests. Snapshot: `/var/tmp/able-graal-control-flow-final-source`.
Source inventory, exact overlays, raw results and final integrity audit use
`v12/docs/perf-baselines/2026-10-25-graal-control-flow-`.

## Warmup correction and measurements

Ten warmups were insufficient. JIT traces and every generator cohort show a
compilation event in the first timed sample, followed by about 13 microseconds
per invocation. Treating that event as steady execution produced misleading
generator ratios in the earlier checkpoint and this turn's first run. Those
reports remain immutable under insufficient-warmup evidence. No samples were
removed or edited to obtain the corrected scorecard.

Every row was rerun with fifty warmups and ten timed samples, in five alternating
cohorts. Separate fifty-warmup generator and future traces have no Able program
or runtime compilation in the measured phase. No primary process has the
threefold first-sample discontinuity used to flag the earlier transition.
This diagnostic is not a universal proof that a fixed warmup count suffices for
future programs; inspect JIT traces and sample sequences when adding workloads.

All **18,500 warmup and 3,700 timed checksums** match. Old rows keep frozen strong
native Go controls; generator rows keep unchanged Go iter.Seq controls. Launch,
source compilation, first definition and warmup are excluded and recorded
separately. The primary virtual-thread allocation counters remain unavailable.
**15/24** meet the 1.02 gate. The retained misses are:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.57619 |
| text_array | 1.15481 |
| wide_array | 1.56877 |
| float_arithmetic | 1.40826 |
| wide_text_array | 1.31750 |
| spawn_handoff | 1.17321 |
| ufcs_pattern | 1.46723 |
| function_overloads | 1.73240 |
| generator_linear | 1.35785 |

Static callback generators take **0.15130x Go**, about **1,889x faster** than
the exact current compiler with expansion disabled, and about 1,899x faster than
the previous JVM on the same fifty-warmup protocol. This establishes this
optimization on this kernel, rather than general callback performance. General
escaping or nonlinear callbacks still suspend.

The linear JVM row is 1.03006x the preceding compiler. Its generated Program
class is identical with expansion enabled and disabled, so this comparison does
not implicate callback expansion. It remains a retained A/B miss, alongside its
native-Go miss. The earlier array/text A/B regressions do not recur above 1.02
in the corrected run; code comparisons and both raw runs are retained. Graal's
final tier inlines the tested producer and consumer lambdas, so lower-tier
"callee too large" messages do not establish a final inlining failure.

The full v12 spec is unchanged. All numbered normative headings still need a
coverage review. Selected stdlib declaration/pin conflicts, general dynamic
values, Awaitable registration, host/IO/tooling coverage and application
comparisons remain open. Optimized static helpers do not solve general
continuation performance or establish the universal 1.02 native Go gate.

Next address remaining value/typing and iterator composition cases, reconcile
canonical stdlib declarations and selected pins without hiding source failures,
inspect checked-code costs on the nine misses, and add representative application
comparisons. Future handoff remains a miss even after correcting warmup.

When resuming, use the frozen compiler and source manifest in the final record,
retain every previous fixture input and benchmark row, and keep the strong frozen
Go controls for preceding workloads. Check proof visitors for monotonic rejection:
AST Walk skips descendants on false but continues visiting siblings. Preserve
logical call frames whenever an optimization removes an ordinary source call.
