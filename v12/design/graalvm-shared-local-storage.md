# Shared heterogeneous local storage

The bounded change supplies native union storage for captured and conditionally
written unannotated locals. This is a historical checkpoint under the preceding
assignment rule. The maintainer later chose post-conversion assignment values;
[converted assignments](graalvm-assignment-conversions.md) supersedes its numeric
interpretation and supplies the current implementation and verification.

## Storage and lexical identity

The existing local-version planner keeps ordinary uncaptured straight-line
locals in separate native slots. `shared_local_literals.go` handles excluded
root declarations when every subsequent write is a simple primitive literal
assignment. It visits deferred bodies and control-flow blocks using resolved
lexical binding identities. Parameter/block shadows remain separate. It stops
at unconditional transfer statements and excludes typed/destructuring/compound
or arbitrary-expression writes.

A binding with incompatible alternatives gets the existing native union layout.
Closures retain the same cell, so aliases, deferred writes and reads before and
after a write observe one location. Existing nominal translation and union
coercion supply the representations. No interpreter or Go-value fallback, named
container rule or new AST structure is introduced. Literal adoption remains
unchanged. Multiple distinct numeric widths/kinds decline this extension because
later literal adoption can depend on preceding writes. Unchanged numeric locals
retain their previous storage and widths.

Only actual widening disables scalar-array, UTF-8 snapshot and finite-callable
whole-body analyses that assume one storage type per binding. Eligible ordinary
local versions remain on their preceding path.

## Assignment values

The typed-call control exposed an earlier general union assignment issue:
`assigned := (location = 11)` inherited the destination's union type. The common
binding store now optionally preserves the actual RHS before converting its copy
into the storage carrier. Inference uses the RHS with the destination's numeric
context. Single identifier/typed-binding union assignments expose that value;
statement stores retain their existing behavior. Tests cover one-time RHS
evaluation, typed calls, width adoption, reference aliasing, f32 and void
rejection. A further control exposed missing explicit integer widening into a
union: both Go modes convert `13_i32` to the `i64` alternative of `i64 | String`.
The union matcher now admits a unique primitive widening after existing exact,
interface and shorthand matches. The assignment result preserves that primitive
conversion before wrapping the stored value. Multiple widening destinations
remain outside this extension. This implements the maintainer's RHS decision without changing the
specification or destructuring/index/field rules.

## Truthiness placeholders

The missing placeholder case was independently unsupported: `@ || !location`
requires a generic parameter because truthiness accepts every operand type.
Logical `&&`, `||` and `!` placeholders with no monomorphic callable context now
use ordinary generic closure templates, specialized at each concrete use.
Templates are cached by source expression and reset with compilation state.
Generated binders avoid source identifier collisions. Contextual callable
conversion uses the existing generic closure machinery. Operand-return and
short-circuit semantics are retained; parameters are not forced to bool.

## Evidence and continuation

Thirteen isolated programs pass in the first prototype and both strict Go
references. The intermediate candidate passes full JVM short (492.599s), both
full strict Go fixture suites (209.807s/208.846s) and all 73 checksum smokes.
Its subsequent RHS control fails as expected and the retained second prototype
corrects it. Candidate 2 passed full JVM short (601.376s), 20 exact sources in all three
runtimes and 73 smokes before the additional width gap was reproduced. Candidate
3's focused width control still failed; prematurely launched own broad runs were
stopped and retained. Candidate 4 passes full JVM short (547.490s), fresh compatibility 410/443 and
all 73 checksum smokes. Its 21 exact sources pass their observed-output checks,
but wide-first numeric guards prove compatibility rather than an exact width.
Both full strict Go suites pass (209.807s/208.846s); later JVM-only changes leave
those reference and fixture inputs unchanged. Keep these results scoped to the
old specification and artifact; they do not validate the later conversion rule.

Arbitrary-expression writes, heterogeneous callable schemes, globals and wider
flow-sensitive precision remain open. Generic first-use proofs, nominal
conversion, namespace publication/lifetime and the 227-heading normative audit
also remain open. The root wrapper retains its historical spec fingerprint
failure. Full v12 and universal warmed 1.02 completion are not established.

A separate six-row concurrent diagnostic belongs to the preceding Result
compiler. It retains 60,000 excluded warmup and 6,000 sample checksums, but has
observed interference and is unranked. The dynamic crossings no longer exhibit
the historical multi-fold slowdown in that run; float arithmetic is about 1.127x
native Go. These observations select profiling work, not accepted speed claims.
Actual hidden argument-specialized float bodies were captured (1,247/1,877 main
code bytes); all source/binaries/flags and failed setup are retained. No scores
transfer to the storage candidate.

See the [dated record](../docs/perf-baselines/2026-10-30-graal-shared-local-storage.md).

## Numeric decision pending

Candidate 4 passes full JVM short (547.490s), 73 smokes and fresh compatibility
410/443, preserving every preceding source/oracle/status. Its source and binaries
are frozen, but it is intermediate. Wide-first numeric patterns accept narrower
values and therefore do not establish exact retained widths. Narrow-first
controls show both Go runtimes retaining an explicit i32 RHS in both the returned
assignment value and a typed i64 destination after a plain reassignment. The JVM
uses i64. The maintainer is asked to choose the intended RHS/destination rule.
No prototype changing this interpretation is selected while that is pending.
Prototype 5 preserves raw RHS values, but remains isolated and has an additional
pre-existing f32-to-f64 assignment gap. Keep the expected failing controls and
correct the test oracles only after the language rule is settled.

A subsequent isolated boundary audit confirms valid field/index/interface
assignment-value programs pass both Go references and fail in the JVM. Continue
those cases without depending on the numeric decision. No full-spec or speed
claim follows from the bounded storage validation.

The original width notes used a wide-first guard and are insufficient proof of
retained widths. A narrow-first follow-up also finds Go retaining i32 in a
plain reassignment to an annotated i64 binding. The pending question explicitly
separates the assignment result from destination storage. Keep prototypes and
expectations provisional until that decision; do not infer a width conversion
from an i64 guard alone.
