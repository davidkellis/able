# Method result contexts and inherent/interface ties

Date: 2026-10-25 (local session date)
Status: partial v12; full conformance and universal native speed remain open.

## Approved language rule

The maintainer selected "Prefer inherent methods when signatures tie" after the
canonical Array.get conflict was presented. Spec 9.4 now prefers an inherent
method over an equally specific interface method with the same parameter
signature. Return types do not distinguish those signatures. Ordinary arity,
type, generic and constraint specificity still run first. Less-specific inherent
methods receive no priority; free/UFCS functions retain ordinary ambiguity.
Calls through an interface view still dispatch through its dictionary.

Generic implementations retain their declaration's receiver and parameter shapes
when entering the shared callable pool. Their instantiated signatures previously
looked concrete and incorrectly outranked generic inherent methods. Local impl
bodies and interface defaults now supply source shapes, owner constraints and
method parameter scopes. This uses the common nominal and kernel representation
rules; no named-container branch was added.

Shared 09_07_inherent_interface_ties tests unrelated nominal Box/Read types with
?T versus !T results, ordinary concrete signatures, Error failures and interface
views. JVM tests additionally retain free-function ambiguity and select a strictly
more-specific concrete or constrained interface candidate. Generic defaults and
method-parameter shadowing have direct coverage. All three new shared fixtures
pass strict checks in both Go modes. A separate exact reference probe shows the
Go modes still choose an unconstrained inherent method over a constrained generic
interface implementation. Their non-generic interface choice succeeds. This
remaining constraint-specificity gap is not hidden or counted as full parity.

Spec SHA-256 changed from 2dbcd78914900066394fb363ecd9a66182504a056aa7e1834b0c510b04c411c1 to
d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67. The approved section, exact diff and old frozen spec
are recorded. Indexed assignment results (5.3 versus 14.1.1), non-callable-field
policy and other pending language decisions remain unchanged.

## Shared method inference

Generic inherent instance/static methods and interface methods now use the same
two-pass argument/result inference as ordinary generic functions. Receiver/owner
bindings seed the call; explicit arguments resolve at the caller. Concrete
arguments constrain the signature before remaining type parameters receive the
result context. Empty arrays, untyped literals, callbacks and nullable tails then
receive parameter context. Declaration type names resolve in their own package;
constraint evidence is selected at the caller. Method parameters shadow
same-spelled interface parameters. Tentative candidates clone lambda annotations
and commit only after selection.

A returned local or a chain of local aliases can provide missing initializer
context. This fallback runs only after ordinary initializer inference fails;
already-resolved local types remain authoritative. Nested function/lambda/generator
returns do not supply a context to the enclosing function. Tests cover generic
nominal factories, array constructors, explicit returns, branches, aliases,
conflicting typed/default literals and nested scope isolation. Array capacity
construction now preserves earlier JVM operands at branch frames.

Shared 07_15_inherent_method_result_context covers empty arrays, callbacks,
primitive widths and static factories. 07_16_interface_method_result_context
covers concrete and existential receivers. The stronger unsuffixed array/callback
versions remain JVM tests. Both Go modes fail the unsuffixed interface-array
case; bytecode also fails the unsuffixed callback case after the array is made
explicit. Exact sources and failed logs remain in
/var/tmp/able-graal-method-context-reference-probe. Shared interface literals use
explicit u8 suffixes; tree and bytecode outputs then agree. Partial/failed
reference commands and a stopped intermediate suite remain diagnostic evidence;
final full suites run against the final fixed sources.

## Reproducible emission and conformance

Local and struct-update scratch initialization emit in stable slot order instead
of map iteration order. A closure/generator/update test repeats compilation twelve
times. Five separate compilations of six measured programs each produce one
Program.class image per program. The preceding checkpoint's nondeterministic
images remain immutable. This proves reproducibility for the tested inputs,
not a universal deterministic-build guarantee or a performance improvement.

Selected-cache repeated corpus: 205/330 (99 compile failures, six output
mismatches, ten diagnostics and ten setup cases unverified). Canonical frozen
sources: 208/330 (97 compile failures, five output mismatches, ten diagnostics and
ten setup cases unverified). All 327 preceding fixture inputs and all preceding
passes remain. New old-fixture passes cover array/struct literals, typed pattern
mismatch, trailing syntax, array helpers and, on canonical inputs, primitive
conversions and slicing. Newly compiled mismatches remain failures: indexed
assignment failure returns/raises and the old cached slice implementation still
need work. Three new shared fixtures pass. All 227 numbered headings still need
complete normative coverage review.

Canonical sources and the selected cache are unchanged in this tranche. The same
four frozen stdlib snapshots remain. Canonical text now reaches the nominal
String/primitive String representation boundary; String.empty's nominal result
cannot yet be returned through its primitive signature. The earlier Array.get
selection barrier and underconstrained returned array constructor are resolved.
Complete source/kernel identity and representation through general translation
rules. Do not introduce a nominal String/collection fast path to hide this gap.

JVM short suite passes in 38.191s; disabled-remainder control in 37.488s. Full Go
commands pass in 91.863s and 87.122s; strict three-fixture checks pass in both modes,
and vet passes. The root wrapper validates 330 seeded entries and then fails its
existing evidence ledger before Go suites. No historical gate or failure was
weakened. All changed implementation/test modules remain below 1,000 lines.

Compiler: /var/tmp/ablegraal-v12-method-context-final.
SHA-256: 62e1c87e54259e40c34dc41a1518a1272c828f366f300984aba79c4e56065245.
Snapshot: /var/tmp/able-graal-method-context-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-25-graal-method-context-.

## Warmed performance and next work

Five alternating cohorts retain fifty warmups and ten samples each. All 33,750
warmup and 6,750 timed checksums match. All preceding 33 native Go controls remain
frozen. The new method_result_context row dynamically compiles an ordinary
generic inherent method, contextual callback and nominal alias mutation. Its
native generic helper/callback inline into the direct loop and its carrier does
not escape. Seven checksum counts pass on JVM and Go. The preceding compiler
rejects it; that row has no fabricated baseline or unsupported pass.

15/34 meet 1.02; 19 miss. The new row is 1.539177x Go.
Every miss and A/B regression remains in the complete scorecard. Current/preceding
JVM ratios above 1.02: none.
No result is discarded because of initialization/JIT differences. Required
checks finish before primary timing; metadata describes the actual matrix.
Fifteen diagnostic traces show no timed Able compilation/inlining events.
First-sample jumps above 3x: 0.
JVM allocation counters are unavailable; no zero-allocation claim is made.

Complete nominal text/kernel identity, remaining generic receiver/operand,
qualified/named/partial/callable and flow contexts, constraint specificity,
full outcomes/truthiness, concurrency, dynamic ABI, host/IO and tooling surfaces.
Resolve indexed assignment results before their coordinated result changes.
Profile checked arithmetic, carrier costs and real applications with stable
emission. Language conformance and every-row <=1.02 remain joint completion
requirements; this checkpoint satisfies neither complete gate.
