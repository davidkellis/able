# Protocol declaration scope, static functions and field contexts

Date: 2026-10-26
Status: partial v12. Full conformance and the native Go performance requirement remain open.

## Shared lowering corrections

Inherited generic defaults now resolve their where clauses in the interface's
declaration package. Explicit override clauses still resolve in the implementation
package and must match the interface contract. The temporary trace identified
Iterator.collect's Default/Extend constraints being resolved in the consumer.
The fix changes constraint validation scope only; implementation visibility and
caller-selected dictionaries retain their existing ownership.

Successful truthiness guards now refine stable optional identifier reads, including
negated conditions and later arms. They prove presence, without assigning a type
fact to the falsy path. Writes anywhere in the function, captured bindings and
globals remain excluded. This extends the earlier explicit nil-comparison facts
and lets canonical filter_map yield its guarded payload. General short-circuit,
loop, result and mutable flow analysis remain incomplete.

Conditional integer literals receive context from a consistent concrete integer
arm. Branches with explicit suffixes keep their types and ordinary union joining;
conflicting concrete arms do not silently promote. Missing else still supplies
nil. Inference and emission share the branch type calculation. Typed suffixes,
integer fit failures, reversed arms and elsif chains have direct coverage.

Generated protocol for loops now retain the end-sentinel identity from the
Iterator declaration or generator family. A resolved typed pattern replaces a
consumer-side lookup of the spelling IteratorEnd. This works with no sentinel
import, and when the consumer declares an unrelated same-named type. The iterable
and next result still evaluate once, and close runs on completion and break.

Concrete type-qualified function declarations resolve before a same-named
interface static. This fixes a canonical pattern such as Numeric.zero delegating
to BigUint.zero without recursively selecting Numeric.zero again. A constrained
type variable carrying dictionary evidence retains interface dispatch. Transparent
aliases and copied type definitions retain the concrete declaration. No named
numeric/container branch was added.

Struct-field types now provide context while scanning named, positional and generic
literals; functional-update fields use expected-value emission too. Returned
nominal fields can supply a missing local initializer context recursively through
returned expressions and aliases. The fallback runs only after ordinary initializer
inference fails, so a resolved local type remains authoritative. For example,
BigUint.one's digits := Array.new() receives Array i64 from its returned digits
field. Nested function/lambda/generator returns still cannot supply an enclosing
function's context. The existing negative returned-local tests remain green.

## Kernel equality and reference limits

The active source kernel and its embedded copy now declare an ordinary Eq
implementation for Ordering. It compares the declared Less, Equal and Greater
variants through normal patterns; Eq supplies PartialEq through its existing
base contract. Canonical numeric helpers already use compare(...) == Greater
and need this capability. The compiler continues using shared nominal union,
interface, argument coercion and dictionary lowering. There is no Ordering or
named-container equality fast path in the compiler.

A first version declared both Eq and PartialEq and exposed ambiguous direct ne
calls. The final version has one Eq dictionary with its inherited base. Both
source attempts and failed results remain. The two current kernel files match
byte-for-byte; their old/new hashes and old source copies are recorded. The
canonical external stdlib, selected stdlib cache and four old stdlib snapshots
are unchanged. Conformance uses the updated kernel explicitly; the old String
benchmark retains the preceding frozen kernel as well as its frozen stdlib.

Seven new shared fixtures pass strict checks in both Go modes: conditional
integer context, struct-field context, truthy option guards, generic default
constraints, declaration-scoped iteration, concrete static delegation and Ordering
comparison. JVM tests retain stronger generic/alias and dictionary cases.

Exact Go discrepancies remain under
/var/tmp/able-graal-protocol-scope-reference-probe:

- Generic Eq calls on Ordering singleton values fail with No static method eq
  for Less in both Go modes. The shared case tests binary comparison; the JVM
  test additionally retains constrained eq and direct ne.
- Both Go modes choose the concrete inherent Counter.zero through a constrained
  type variable where the JVM retains its existing captured Factory dictionary.
  Their type-alias-qualified static call also reports Undefined variable Alias.
  The shared static case tests delegation where both reference outputs agree;
  the stronger JVM test and original failed Go probes are retained.
- A returned inferred Box containing Array.new produces Box<Array<<?>>> in both
  Go modes. The shared test spells the Box argument; the JVM test retains the
  inferred nominal result and returned-field context. Original source and failed
  logs are preserved before the shared adjustment.

The prior String immutability, method visibility/count widths, indexed assignment
result-policy conflict and other documented reference/spec gaps are unchanged.
No normative spec text changed. Its SHA-256 remains
d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67.

## Conformance and validation

Selected-cache repeated corpus: 213/339 (100 compile errors, six output mismatches,
ten diagnostic and ten setup cases unverified). Frozen canonical stdlib with the
updated kernel: 226/339 (88 compile errors, five mismatches, ten diagnostic and ten
setup cases unverified). All 332 preceding fixture inputs and every preceding
pass remain. Existing canonical BigUint, Int128, UInt128, Rational and
iterator-close fixtures now pass, along with the seven new fixtures. All 227
numbered spec headings still need complete normative coverage review.

JVM short suite passes in 50.439s; disabled-remainder control in 51.255s. Full Go
tree and bytecode commands pass in 105.860s and 84.662s. All seven strict
fixture checks and vet pass. The root wrapper validates 339 seeded entries then
fails its existing evidence-ledger assertion before the Go suites. An initial
missing coverage-status error in the new entries was corrected; that failed log
is retained. No gate or expected language behavior was weakened. Implementation,
test and kernel source files remain below 1,000 lines.

Production and control rebuilds match; an independent default-cache production
build matches the project-cache hash too. Five static compilations of eight
programs each produce one Program.class image per program. All 35 preceding
benchmark Program.class images match the preceding compiler under their frozen
inputs. Intermediate pre-kernel builds and probes remain diagnostic attempts;
final evidence uses the compiler and source snapshot below.

Compiler: /var/tmp/ablegraal-v12-protocol-scope-final2.
SHA-256: 05f4f419c0e56c41c3e411b8b163f2ece588001f2eff807476e2c6413c3a2f54.
Snapshot: /var/tmp/able-graal-protocol-scope-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-26-graal-protocol-scope-.

## Warmed performance and next work

Five alternating cohorts retain fifty warmups and ten samples each. All 35,750
warmup and 7,150 timed checksums match. All 35 preceding native controls retain
their exact source hash sets. The old String row also retains its preceding
kernel source rather than silently measuring changed dependency input. The new
generic_default_constraints row dynamically compiles imported default contracts,
contextual integer branches, guarded optional reads and nominal construction.
Seven independent checksum counts pass on JVM and Go. Native factories/helpers
inline without heap escapes. The preceding JVM cannot compile the new row;
unsupported is not counted as a pass.

15/36 meet 1.02; 21 miss. The new row is 1.561340x Go. Every miss remains in the
complete scorecard. Current/preceding JVM ratios above 1.02:
spawn_handoff 1.099184x. Those old Program.class images are unchanged;
measurements are retained without attributing variation to a code improvement.
Seventeen diagnostic traces contain no timed Able compilation/inlining events.
First-sample jumps above 3x: 0. JVM allocation counters remain unavailable,
so no JVM zero-allocation claim is made.

BigInt still stops at result context; generic receiver/factory contexts still
block List/Heap and other collection graphs. Regex reaches named-map method
lowering. Maps, outcomes/truthiness, scheduling/kernel helpers, host/IO handles,
dynamic ABI and tooling remain incomplete. Complete these shared mechanisms and
resolve pending semantic decisions without nominal shortcuts. Profile checked
primitive arithmetic, allocation and real applications against stable native
controls. Full v12 and every-row <=1.02 remain joint completion requirements;
neither is satisfied.

## Process notes

Use declaration-owned type environments for generated/default code and carry
resolved identities into synthesized AST. Follow returned field contracts only
when initializer inference is missing. Preserve explicit types and dictionary
evidence when resolving concrete qualified functions. Supply kernel capabilities
with normal Able implementations whenever the language does not require a
primitive boundary.

Keep explicit absolute workspace roots in orchestration scripts and stop
sequential commands on failure. Early commands with the wrong working directory
and a numeric-pattern test with the broad widening guard first remain diagnostic
logs/sources. The corrected type test checks the narrow guard first, consistent
with existing numeric guard widening. Snapshot diagnostic source before changing
it; distinguish intermediate attempts from the final reproducible checkpoint.
Prepare audit code before source capture, then leave the captured checkpoint
unchanged. Retain all preceding checkpoints and evidence.
