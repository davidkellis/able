# Typed assignment guards and precise inferred unions

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Runtime assertions

Sections 5.1.1 and 5.2.7 allow refutable typed declarations and assignments.
A value that fails its annotation produces an Error; advisory static diagnostics
cannot replace execution semantics. The previous JVM declaration path rejected
an i32 annotation over an i32 | String subject before it could inspect its tag.

Refutable standalone identifier annotations now use the existing match emitter
and atomic assignment machinery. The RHS evaluates once, its concrete payload
is checked into a temporary binding, and the destination changes only after
success. The assignment expression returns its original RHS on success and a
PatternMismatchError on mismatch. Existing bindings and their captured cells
remain unchanged on mismatch. Proven assignable ordinary declarations retain
their direct typed lowering. General function arguments and coercions have not
been made permissive.

A newly introduced refutable binding uses guarded typed storage. Its undefined
marker clears only on successful assignment. Primitive captured cells have
primitive-returning guarded reads; no reflective or generic interpreter call
was added. Re-entering a declaration after RHS evaluation creates a fresh cell,
so escaped callbacks retain their original iteration. Existing assignments
reuse the original cell. Tests cover primitive/reference carriers, captured
reads, recovery after a failed declaration, numeric and character mismatch,
optional/result/interface payloads, RHS effects and assignment truthiness.

## Go reference alignment and controls

The Go assignment matcher previously used a different type-check/coercion path
from match clauses. It could match an interface payload in a clause but fail
the equivalent concrete typed assignment. Both Go modes now reuse their existing
canonical typed-pattern guard. Array/struct assignment collection, slow clause
matching and parameter pattern binding share the same helper and mismatch
message. The AST schema and full v12 spec are unchanged.

The new shared fixture tests union assertions, existing captured bindings,
RHS evaluation, option/result guards, concrete interface extraction, returned
RHS values, and escaped callbacks from distinct loop iterations. It passes
explicit strict checking in both reference modes. A failed binding is never
replaced by a valid zero value in the JVM.

Tests that formerly demanded a compiler rejection for a proven-incompatible
standalone typed assertion now exercise the specified runtime Error behavior.
Their static numeric/character, private implementation, composition constraint
and cyclic proof controls are retained at ordinary typed calls. A private-view
assertion must fail, leave its binding undefined and never expose the hidden
implementation; a typed call requiring that same view must still be rejected.
Out-of-range literals and incompatible existing binding annotations still fail
compilation. This preserves those boundaries while distinguishing them from
legal refutable assertions.

Undefined lookup is not completely aligned: Go currently emits an unrescuable
runtime lookup diagnostic, while a JVM guarded read raises a language Error.
The shared fixture checks successful escaped bindings; JVM-specific negative
checks exercise undefined reads. Diagnostic identity/catchability remains an
explicit review item, not a full-parity claim.

## Inference corrections

The early generic discovery walk used a not-yet-inferred return placeholder as
void and then specialized a caller with Unit. The resulting unused wrong
specialization rejected a nil arm. Pending return types now provide no early
type evidence; the regular typed pass infers the callee and demands the actual
specialization. Concrete and generic inferred callees have regression coverage.
No match reachability exception was introduced.

Branch joins also reused the first containing union from a Go map. Once a
refutable assertion introduced an Error-bearing union, an unrelated String/i32
conditional could nondeterministically acquire that impossible Error member.
Union reuse now requires the exact flattened alternative set and uses class
order as a deterministic tie-breaker. A regression repeatedly compiles a program
with both exact and wider declared unions, then checks its output. This is a
general type-domain rule, independent of nominal names or benchmarks.

## Checkpoint and remaining work

Repeated conformance passes 180/318 fixtures, with every compiled program run
three times. All previous 317 fixture inputs and 177 passes are preserved.
Remaining: 116 compilation errors, five output mismatches, ten diagnostic cases
and seven setup cases unverified. Two preceding failures and the new fixture
pass. Union-target interface dispatch advances from compilation failure to an
undefined binding at execution and remains a mismatch. All 227 numbered spec
headings remain unreviewed for complete normative coverage.

Compiler: `/var/tmp/ablegraal-v12-typed-patterns-final3`.
SHA-256: `766e9abd7af60b0a11c5655beb096de22f54e3a2648360f6b66caef61406bb90`.
Snapshot: `/var/tmp/able-graal-typed-patterns-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-typed-patterns-`.

The final JVM short suite passes in 31.205s, and the exact disabled-remainder
control suite and vet pass. Full Go reference commands pass in 128.719s and
105.933s, including command overhead. The candidate broad short sweep passes JVM, parser,
compiler and reference packages; its only failure is the existing semantic
admission count (23 versus 21). The root wrapper validates 318 seeded entries,
then stops at the existing evidence-ledger assertion before invoking Go suites.
Initial failing JVM suites are retained alongside the final checks.
No source pin, frozen native control, AST schema or full-spec text was changed.

Bytecode inspection found redundant initializer entries introduced by using a
pattern-temporary allocator for ordinary bindings. Ordinary declarations again
use their original local allocation path, and refutable destination bindings
are initialized once. The initial measured binary and disabled-remainder
control independently reconstruct from the final source using exact two-file
overlays; their entire first warmed run remains separate evidence. The final
JVM suite passes after this cleanup. Reference sources and all fixtures are
unchanged from the passing full Go suites.

## Warmed measurements

Five alternating cohorts use fifty warmups and ten timed samples, preserving
all 24,000 warmup and 4,800 timed checksums. The unchanged 24 rows use the frozen
strong native Go sources. Compilation, launch, initial definition and warmup
are separate. The earlier complete initializer run retains another 24,000
warmup and 4,800 timed checksums and its reproducible source overlays; it is not
substituted for the final run.

**14/24** meet 1.02. Ten miss:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.632024 |
| text_array | 1.158121 |
| wide_array | 1.560437 |
| float_arithmetic | 1.424322 |
| wide_text_array | 1.328637 |
| spawn_handoff | 1.177102 |
| ufcs_pattern | 1.509342 |
| union_payload | 1.037271 |
| function_overloads | 1.723120 |
| generator_linear | 1.282725 |

The maximum current/preceding JVM mean ratio in the final run is 1.01944
(array). The initial initializer version has retained previous-JVM misses:
spawn_roundtrip 1.06061 and generator_linear 1.02241. These runs do not establish
a general optimization gain. Both final and preceding native scorecards pass
14/24, but pipe_calls passes now and union_payload fails. Threshold changes
and small differences require care; all failed rows remain visible. Virtual
thread allocation counters remain unavailable. No application parity or
universal 1.02 result is established.

Sixteen of 24 Program classes are identical to the preceding compiler. The
remaining instruction diffs are retained; they include local zero-initialization
ordering. Primitive cell class images change to support guarded reads. Five
current generator/future diagnostic traces show no Able compilation or inlining
events during the timed phase after fifty warmups. No primary cohort has a first
timed sample over three times the remaining-sample median. Diagnostic timings
are excluded from the speed gate. These observations do not establish whole
application parity or eliminate the ten retained native misses.


Complete the remaining typed/nested/global/generic pattern contexts and union-target
interface conversion, then dynamic values/namespaces, Awaitable registration,
kernel/stdlib integration, IO, host interop and test tooling. Keep all warmed
native misses and previous-JVM regressions visible; microkernel improvements
cannot establish representative application or universal native parity.
