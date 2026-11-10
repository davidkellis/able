# Dynamic integer result consumers

Control correction (2026-10-28): the original native Go control included a
range check around an Able integer `as` cast. Section 6.3.5 N2 specifies a
wrapping bit-pattern cast. Original sources/trials remain retained; the corrected
control and fresh comparison are recorded in
`graalvm-typed-dynamic-integers.md`. Treat the original ratio as historical
rather than evidence from the corrected control.

The partial JVM backend now formats and discards long-carried primitive dynamic
results using their explicit Able ABI metadata. It does not reinterpret a narrow
or unsigned result as i64 for typed calls. Full v12 and universal warmed 1.02x
native Go remain open.

## Cold adaptation and type safety

The existing ABI metadata records integer widths, signedness and character
identity when a JVM long descriptor is insufficient. Dynamic publication keeps
that metadata. Formatting/discard can consume a result without claiming it has
an unrelated language type; typed calls retain their existing shape checks.

The runtime validates the declared parameter vector before adapting a consumer.
Only the already supported signed-i64/String/bool/f32/f64 argument lanes qualify.
Unsupported narrowing remains an error even when a particular numeric argument
would fit. Argument expressions still evaluate once before linking failures.

Formatting binds the appropriate primitive formatter once at link/redefinition:
signed/narrow unsigned integers use ordinary decimal formatting, u64 uses its
full unsigned representation, and char uses Unicode scalar formatting. Discard
adapts the result to void and preserves body effects. A stable hot call retains
its typed MethodHandle target; there is no new per-call metadata parse,
reflection, argument array or lookup.

Redefinition changes targets and adapters together through the existing
MutableCallSite publication path. Tests cover integer limits, Unicode,
cross-type redefinition, typed-call rejection, argument effects and mixed core
parameters. The cross-thread oracle now includes i32/u64/char phases, retains
its exact void-effect count, and rejects unsafe typed integer calls. Its former
u64-formatting rejection was a test of the old unsupported boundary; the new
positive check preserves signedness instead of dropping that safety condition.

## Character values and receiver candidates

A dynamic char-return test exposed that a bare character literal was missing
from ordinary statement/tail-value classification. Character literals now work
as discarded statements and as tails of functions, blocks, lambdas, conditions
and tasks, using the existing primitive char representation.

The same test exposed a zero-argument free function named `value` suppressing
the intrinsic Future.value member. UFCS supplies a receiver, so a group of
zero-argument free functions cannot enter that candidate pool. The compiler now
checks that a receiver parameter exists. This is an ordinary applicability rule,
not a priority for a container name. Broader intrinsic callable-pool precedence
still needs work.

Both checked Go modes produce the same character statement/tail/closure/task
outputs as the JVM. No parser, AST, normative spec or canonical library change
was made, and the 394 shared fixture inputs remain unchanged.

## Verification and performance scope

Focused results and publication checks pass in 4.251s. The complete JVM short
suite passes in 197.126s; vet passes. The earlier suite failed only the old u64
unsupported-boundary assertion; its log is retained. An earlier focused test
also records the character-tail and receiver-applicability failures.

The current compiler is `/var/tmp/ablegraal-v12-dynamic-results-closed`, SHA-256
`9c35146ef7963bdd02ff3589250d9036963813cced220c0a851ddaebc7d1292f`.
Its candidate copy is identical. Go/reference sources and canonical stdlib are
unchanged; their preceding strict checks are retained with an input audit and
new checked character examples. The Linux native kernel remains byte-identical
to the preceding metadata checkpoint.

The new pilot dynamically defines an i32 result function, consumes its decimal
formatting in another runtime-defined function and observes UTF-8 length.
Native Go uses the same checked cast and decimal formatting. A closed-form sum
and decimal-digit-count oracle validates all warmup/sample results. The complete
window retains the preceding 52 workloads and their inputs/misses. Launch,
dynamic compilation/installation and recorded warmup remain separate from
execution timing. Its final result and snapshot are recorded below.

Typed narrow/unsigned/char dynamic result calls, narrow/unsigned/char dynamic
argument lanes, wide/nominal/erased values and complete dynamic overloads remain
open. So do untyped rebinding, concurrency observables, remaining compile/output
failures, diagnostic/setup verification and the 227-heading normative review.
The indexed-write result question remains pending. This consumer implementation
does not establish complete dynamic value support or full v12.

## Final primary result and checkpoint

Final conformance is 349/394, with the existing dynamic package/redefinition
fixture now passing. Compiler-only conformance on the frozen OS source is
341/394. All preceding 394 fixture inputs and all respective passes remain;
there are no compiler panics. Eighteen ported compile failures, six output
mismatches and 21 unverified diagnostic/setup cases remain.

The quiet window passes 33/53 means with 20 misses and no failed benchmarks.
All 114,000 excluded warmup / 102,000 timed checksums match. The 52 preceding
source/control/harness inputs, flags and budgets remain identical, and all
52 pass/miss classifications stay unchanged. The new runtime-defined i32
formatting pilot averages 0.428361x Go (6.998ms versus 16.336ms per million
operations). Its five cohort ratios are 0.426550, 0.427799, 0.426994, 0.428536
and 0.431938. The one-warmup smoke remains diagnostic rather than acceptance.

Source/dependency snapshots, failed attempts, checked examples, all raw timing
inputs/records and matching compiler/reference rebuilds are linked from
`../docs/perf-baselines/2026-10-28-graal-dynamic-integer-consumers-source-manifest.json`.
The native kernel and its exact reproduction are unchanged from the metadata
checkpoint, and all earlier compiler/native artifacts remain intact.
Full v12 and universal warmed 1.02x native Go remain unmet.
