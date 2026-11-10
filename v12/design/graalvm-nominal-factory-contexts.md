# Generic static factories, receiver contexts and singleton patterns

Date: 2026-10-26
Status: partial v12. Full conformance and the universal 1.02 native Go limit remain open.

## Shared nominal lowering

Static functions on generic structs and unions now infer their owner arguments
through the same argument/result inference used by ordinary generic functions.
A Self return projects a matching concrete result context into the owner. Other
returns bind their own parameters: a map from Vessel T to Vessel U must not
mistake the result's U for the owner's T. Explicit types and concrete arguments
remain authoritative. Imported qualifiers retain declaration identity, so another
package's same-named struct does not supply its constructors or private methods.

Generic alias qualifiers resolve in their declaration packages. Their argument
order, fixed arguments and constraints are validated through the existing alias
and exact nominal machinery. Tests cover reordered arguments, fixed u8 arguments,
an explicitly supplied phantom parameter and rejection of concrete conflicts.
Nullable trailing arguments are completed before speculative method inference.
Contextual callbacks use the existing shared annotation and argument emitter.
There are no collection-name lowering branches.

A chained factory can recover its missing receiver type from the following
method's arguments. Ordinary receiver inference runs without the outer call's
result context. If it stalls, visible method declarations propose concrete owner
types. A type-qualified factory filters unrelated owner identities. Only a unique
owner is committed; normal member selection and constraints validate the call.
Inference, scanning and emission share that receiver context. This is conservative:
it does not claim complete backward inference through arbitrary UFCS functions,
multiple possible owners or later mutations of unresolved local initializers.

The lambda inference probe runs without the complete import environment. Its
checker was interpreting imported type names as free generic parameters and
leaving those speculative declarations on the lowerer's AST. The probe now
restores declaration generic parameters, inferred-parameter flags and where
clauses while retaining its intended lambda parameter facts. Normal lowerer
validation is unchanged. Exact failing probes and diagnostic overlays remain.

## Integer contexts and imported patterns

Unsuffixed integer literals can use a unique integer alternative in an optional,
result or named union context. Explicit suffixes are unchanged; multiple integer
alternatives retain ordinary defaulting and compatibility checks. Open non-Error
interface alternatives do not supply a unique integer context. Range validation
still rejects 256 in a u8 context. Tests distinguish i32 and i64 union alternatives.

Imported singleton aliases are now recognized as value patterns before lexical
renaming. A matching imported type/value alias keeps its declaration identity;
a local binding with that spelling remains a binding pattern. Names are resolved
in sorted order. This fixes canonical BigInt's imported Equal/Less/Greater match:
an earlier compiling attempt treated an imported case as a catch-all binding,
producing an incorrect sum and difference. The mismatching outputs and both
correct Go reference runs are retained. No Ordering or BigInt compiler branch
was added.

## Reference coverage and remaining differences

Four new shared fixtures pass strict checks in both Go modes: integer outcome
contexts, imported generic factories, chained factories and imported singleton
aliases with shadowing. JVM tests retain stronger cases that the Go references
currently fail. Exact sources and outputs are archived from
/var/tmp/able-graal-nominal-factories-reference-probe:

- An unrelated imported Vessel.empty makes the Go references report an ambiguous
  overload for the qualified constructor. The JVM checks template identity.
- Alias-qualified factories report Undefined variable Flipped in both Go modes.
- Generic union static some/none calls fail member access in both Go modes.
- Strict checking inserts two owner/method arguments for a generic static map,
  while the Go runtime expects one. Runtime-only execution accepts the explicit
  callback variant. The shared fixture tests the non-conflicting constructors.
- Contextual narrow integer returns still leave i32 values in the Go runtime;
  matching u8 then fails. The shared integer fixture uses explicit narrow suffixes
  while retaining unsuffixed i64 result context. The stronger JVM tests remain.
- A method named push on a non-array nominal receiver and an untyped map callback
  expose additional Go bytecode/runtime failures. The shared chained case uses
  the ordinary prepend method on a persistent nominal value.

Repeated corpus: selected cache 218/343, with 99 compile errors, six mismatches,
ten diagnostic and ten setup cases unverified. Frozen canonical stdlib/current
kernel: 232/343, with 86 compile errors, five mismatches, ten diagnostic and ten
setup cases unverified. Every preceding 339 fixture input and previous pass is
retained. Existing linked-list/lazy-sequence passes on both axes; canonical BigInt
also passes. All 227 numbered spec headings still need full normative review.

No normative spec, canonical external stdlib, selected cache or kernel source
changed. The two kernel copies still match. All old canonical snapshots and
String benchmark kernel inputs are preserved. Indexed assignment result policy,
non-callable field precedence and the other documented language/reference gaps
remain pending.

JVM short suite: ok  	able/interpreter-go/cmd/ablegraal	36.957s.
Disabled-remainder control: ok  	able/interpreter-go/cmd/ablegraal	47.736s.
Full Go tree and bytecode commands pass in 98.003s and
94.815s. Four strict fixtures and vet pass. The root wrapper
validates 343 seeded entries, then fails its existing evidence-ledger assertion
before running the Go suites. No gate or fixture expectation was weakened.

## Warmed performance and provenance

Five alternating cohorts, 50 excluded warmups and 10 timed samples. All 36,750
warmup and 7,350 timed checksums match. The prior 36 native controls, all prior
Able sources, and the old String stdlib/kernel inputs remain frozen. All 36
previous Program.class images are identical to the preceding compiler. Therefore
observed changes on those rows are measurements, not evidence of a new hot-path
optimization. The new generic_static_factories row exercises runtime-defined
static factories, contextual callbacks, receiver inference and aliased optional
fields; it runs at 1.527380013x native Go. Its Go factories, callback and reads inline
inside the loop without heap escapes. The initial Go wrapper exceeded the
inlining budget; the final control places the equivalent body directly inside
the loop, preserving the initial diagnostics rather than charging Go an extra call.

15/37 meet 1.02; 22 miss. Every miss, A/B regression and raw sample is
retained. Allocation counters on the virtual JVM benchmark thread remain
unavailable; no zero-allocation JVM claim is made. Diagnostic compilation traces
are separate from primary timings. There are 18 traces and
0 first-sample discontinuities above three times the later median.

Production, independent project-cache rebuild and default-cache rebuild match.
The disabled-remainder control rebuilds independently. Five compilations of each
of nine programs produce a single Program.class image per program. Checks finish
before primary timing. The initial copied variants script retained two previous
control output paths; both old binaries were restored byte-for-byte from their
immutable archive before comparisons or timing. Current controls use new paths;
the initial report and restoration record remain diagnostic evidence.

Compiler: /var/tmp/ablegraal-v12-nominal-factories-final
SHA-256: d27792e62843d010011157996c858bab3aa4d0eb1296c45ff3383b49bc39b12a
Source snapshot: /var/tmp/able-graal-nominal-factories-final-source
Evidence prefix: v12/docs/perf-baselines/2026-10-26-graal-nominal-factories-
Final capture audit: ../docs/perf-baselines/2026-10-26-graal-nominal-factories-final-audit.json

Current/Go misses:
```json
{
  "array": 1.6373344167896717,
  "text_array": 1.1358092327344893,
  "wide_array": 1.574389027456231,
  "float_arithmetic": 1.405934562297943,
  "wide_text_array": 1.3025093698037766,
  "spawn_handoff": 1.1716499049866769,
  "ufcs_pattern": 1.4936207704379625,
  "union_payload": 1.0335503115347389,
  "function_overloads": 1.7116728196377724,
  "generator_linear": 1.2885805919327937,
  "union_interfaces": 1.4579398211715922,
  "named_implementations": 1.8849883766233355,
  "operator_protocols": 1.1943063061955632,
  "inherited_implementations": 1.8280214594542195,
  "index_protocols": 1.2837399929815492,
  "module_reexports": 1.0273298670403443,
  "generic_result_context": 1.5868759774944854,
  "outcome_unions": 1.6026277408459653,
  "method_result_context": 1.5749900518268203,
  "primitive_string_source": 3.6106262871122556,
  "generic_default_constraints": 1.5722061358483344,
  "generic_static_factories": 1.5273800129151789
}
```

Current/preceding-JVM ratios above 1.02:
```json
{}
```

## Next work

Complete general receiver/result inference through arbitrary calls and later
local assignments. Canonical List.concat's unresolved reversed := List.empty()
is still blocked; basic factory chains now pass. Generic alias identity resolves,
but kernel-backed HashMap constructors and raw operations remain unlowered; regex
named captures reach this same boundary. BitSet/Heap also retain a propagation
failure. Implement these shared language/kernel surfaces, remaining host/IO and
dynamic ABI shapes, then complete the normative inventory before claiming v12.
Profile and remove the remaining measured costs without changing arithmetic,
error, dispatch, aliasing or concurrency semantics or weakening native controls.

Process: discover paths with rg before reading files, keep tool output bounded,
validate copied scripts' artifact paths before execution, freeze required-check
reports before timing and prepare audit scripts before the source snapshot.
