# GraalVM callable pools and payload patterns

Date: 2026-10-25
Status: partial implementation; full v12 and the 1.02 performance gate remain open.

## Implementation

Member calls now gather applicable inherent methods, interface methods, and
in-scope free/UFCS functions in one compiler-side pool (§§7.7, 9.4). Candidate
filtering checks receiver, arity, argument types, and available generic evidence.
Non-generic signatures beat generic ones. Generic parameter shapes compare
position by position, expanding aliases and preserving declaration identities;
an Array-shaped parameter is tighter than a variable. Incomparable mixed
signatures remain ambiguous rather than being ordered by a sum of scores.
Inherent, interface, and free categories do not receive category priority.
Renamed method-function imports also work through receiver syntax.

Callable function fields win before pool lookup. The receiver and arguments
execute once, from left to right. Candidate exploration clones contextual
lambda parameter annotations; only the selected call commits annotations.
Emission uses typed JVM static/interface calls and function interfaces. The
pool is not a runtime dispatcher and introduces no Go/interpreter bridge.
The nine reserved primitive integer arithmetic methods retain their intrinsic
behavior. Array scalar replacement rejects metadata calls selected as source
callables, preserving that call's semantics instead of substituting a length.

Generic struct patterns now select their instantiated nominal layout from the
subject (§§4.6, 5.2). Matching uses canonical definitions, including aliases and
package renames, instead of an arbitrary same-spelled generic layout. Option
and Result payload tests recurse through ordinary pattern emission. Concrete
error patterns inside interface-valued unions check the actual payload before
casting, so another Error implementation fails the pattern normally.

Literal tests support compatible union and outcome alternatives. Unguarded
whole-variant patterns remove proven alternatives when typing a following
catchall. A guarded case or value/field test does not remove the entire type.
When exactly one alternative remains, its binding loads the proper payload
carrier. General multi-alternative flow refinement remains incomplete.

Inline-union generic inference matches alternatives as a set. Fixed members
consume matching evidence; a remaining variable receives the unmatched types.
A fixed nil branch supplies no evidence for T in Maybe T, allowing a later
argument to bind T. The completed signature still validates compatibility and
alias bounds. Multiple ambiguous generic assignments are rejected. Nil
equality for language union/Option/Result carriers preserves operand effects.

## Go reference corrections

Both Go modes share fixes for generic alias struct patterns, method target
eligibility, and inclusion of free functions alongside inherent candidates.
A generic Array method no longer applies to a scalar merely because Self
was treated as unconstrained. Non-generic overloads outrank generic ones, and
the method target participates in generic Self specificity. Impl targets
retain constructor/union selection and nominal definition identity. A local
non-generic declaration remains authoritative when a global alias from another
package has polluted an older target's spelling.

The Go reference still retains its existing inherent/interface priority on
otherwise tied candidates because canonical stdlib currently depends on those
duplicate method pairs. This remains a §9.4 gap, not proof of full callable
coherence. The JVM's independent negative tests reject equal and incomparable
pool candidates without category priority. Further reference migration needs
to reconcile the stdlib's redundant inherent/trait methods and their public
exports through shared language rules.

Two previous fixture wrappers had the same name and receiver signature as the
interface method they called: label in 10_20_interface_self_factories and
render in 13_09_qualified_interface_identity. They are renamed render_label
and render_display, retaining their outputs and identity/factory checks.
Original inputs remain in the preceding snapshot and are recorded as ambiguity
controls against this compiler. Two backend-only wrappers are corrected the
same way. The Go test named TestAmbiguousCallablePoolWithInherentAndFreeFunction
now checks the ambiguity its name/spec describe. The cache invalidation test
uses a generic free fallback, so a newly added concrete implementation is
unambiguously more specific; its expected values remain unchanged.

## Validation and immutable inputs

Compiler: /var/tmp/ablegraal-v12-callable-patterns-final2.
SHA256: f0efe4e8e8b3856188bb6176cc8f698370044fc24471d2407b61e360eca20cfe.
Snapshot: /var/tmp/able-graal-callable-patterns-final-source.
Evidence prefix: 2026-10-25-graal-callable-patterns- under
v12/docs/perf-baselines/. The preceding
[method-target checkpoint](graalvm-method-targets.md) remains immutable.

The exec corpus passes 138/300 fixtures, compared with 132/298. Four existing
fixtures newly pass: generic union payload patterns, generic alias substitution,
and the two UFCS fixtures. Two new shared fixtures cover payload/residual/error
patterns and callable-field/UFCS specificity. Remaining results are 141 compile
failures, four output mismatches, ten unverified diagnostics, and seven
unverified setup cases. The corrected wrapper inputs are identified separately;
the prior input ambiguity is retained rather than hidden as an output change.
The 227 numbered spec-heading obligations still need a complete normative audit.

The backend short suite passes in 31.324s; vet and the frontend/module/driver/
runtime checks pass. Full Go interpreter package runs pass in tree-walker
mode (85.190s) and bytecode fixture mode (84.451s). Focused runs cover both new
fixtures and both corrected wrappers in both modes. No new individual test
exceeds one minute. The repository wrapper validates all 300 exec entries,
then retains the historical evidence-ledger selection failure before Go suites.

Seven additional static-import controls match outputs; manifest setup remains
unverified in the corpus. Independent original-input ambiguity controls pass
for both corrected wrappers. No compiler panic or preceding-pass loss is
recorded for the current fixture inputs; the original-input semantic correction
is identified separately.

## Warmed performance

Five alternating process cohorts use ten warmups and ten timed samples per
implementation. All 1,800 warmup and 1,800 timed checksums match. Compilation,
launch, and warmup are excluded. Virtual-thread allocation counters remain
unavailable, rather than zero.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.98674 |
| array | 1.58339 |
| text | 0.33987 |
| bool_array | 0.80163 |
| text_array | 1.15592 |
| wide_array | 1.57401 |
| float_arithmetic | 1.38513 |
| wide_bool_array | 0.67402 |
| wide_text_array | 1.34381 |
| spawn_roundtrip | 0.22014 |
| spawn_yield | 0.72768 |
| spawn_handoff | 10.03343 |
| interface_values | 0.71997 |
| wide_integer | 0.16143 |
| wide_integer_division | 0.85232 |
| interface_composition | 0.03405 |
| array_method_fold | 0.67232 |
| ufcs_pattern | 1.44379 |

Eleven of eighteen rows meet 1.02; seven miss. Blocking handoff remains
10.03343x Go. The new generic UFCS/pattern workload is 1.44379x, and remains a
performance failure. Native diagnostics show its generic helpers/callback
inline; JVM profiles show the specialized unfold/apply calls in the optimized
run loop. Inspect remaining union/payload checks and generated machine code
before choosing an optimization. The array fold is 0.67232x. None of these
kernels establishes representative application parity or the universal 2%
objective.

## Remaining work

The maintainer was asked about §9.4's non-callable-field rule: it says the field
blocks a same-named method, while existing Error/Named tests and APIs use that
fallback. Callable fields now have the specified priority; non-callable field
fallback stays compatible while that question is pending. No answer has been
assumed and this surface is not marked fully conformant.

Complete ordinary function overload declarations, optional trailing arguments,
general static/qualified/named calls, all visibility and coherence cases,
context-only generic lambda inference, and contextual widening in generic
inference. Candidate checks do not constitute a complete typechecker or a
proof that every generic constraint/specificity case is implemented. Generic
nominal patterns with several different instantiations of the same family in
one subject still need explicit narrowing.

The cached 0.1.0 regex source refers to ReplacementLiteral String and
ReplacementFunction without declaring those variants, contrary to §4.6.1.
The sibling canonical checkout has explicit replacement structs. Keep this
dependency defect visible; do not invent implicit nominal types, edit the
cache, or switch the pin to improve corpus counts. Nominal text integration,
other kernel exports, dynamic non-i64 interchange, full Awaitable/host/IO/
tooling semantics, and all earlier error/scheduler mismatches remain open.

Use typed, shared nominal mechanisms for subsequent layout/performance work.
The new UFCS/pattern benchmark has a direct generic Go control with an
independent checksum. Source/generic call support alone does not prove the
universal 2% target. Preserve previous rows and measure new workloads too.
