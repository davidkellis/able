# Generic nominal fields and per-value evidence

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Evidence and physical layout

The preceding checkpoint's imported `Crate T where T:Score` method failed at
`self.value.score()`. Its generic argument had captured the caller's implementation,
but field reads returned the erased concrete carrier. Adding a private dictionary
to the global layout would bind later callers to the first caller's implementation.

A nominal `valType` now retains its semantic type arguments. Canonical layouts keep
their declaration template and evidence-erased storage types/substitutions.
The shared field resolver projects each original field annotation through the
receiver's semantic arguments in the declaration's type scope. It checks that the
result still has the canonical JVM storage carrier. Caller implementations travel
with captured arguments; field projection does not reopen the declaration in the
consumer's global scope. No named nominal type selects a lowering rule.

Generic method specialization enriches `Self` with those argument bindings.
Nested fields, array elements, field writes/updates, patterns, destructured callbacks
and member-call resolution use the shared projection. Generic argument inference,
expected constructors, inferred factory results and functional copies retain it.
Constructor staging uses a shallow semantic view and never changes global layouts.

This is compiler metadata. The phase adds no runtime proof field, boxing boundary
or interpreter fallback. Runtime mixtures requiring different private implementation
choices remain unsupported; it does not establish a complete nominal capability ABI.

## Callable shapes and contextual lambdas

Global function-interface caches now hold ABI-only shapes. Each function value
retains its own parameter/result evidence; call sites recover that semantic shape
through a shared helper. A callable stored in a generic field therefore preserves
the caller's return/parameter proof even when another caller uses the same JVM class.

Synthetic resolved-type annotations include the recursive evidence key. Primitive
annotations carrying evidence use that same mechanism. Contextual lambda annotations
are cloned per compilation context: specializing one generic template no longer
mutates its source lambda's annotations for all later specializations.

Tests specialize the same source with two packages' private Score implementations,
both on a shared nominal Key and on i64. The old mutating-lambda implementation
was restored only through a source overlay; its primitive two-specialization test
fails with conflicting captured implementations. The production test passes.
That counterfactual source, overlay and failure remain in the evidence.

Dictionary specialization keys now include nested argument and element evidence.
Repeated bindings merge compatible proofs and reject conflicting implementations.
Flow joins retain only evidence guaranteed on every edge. The negative mixed-proof
tests prevent silent first-caller dispatch; rejection is not full v12 support for
runtime values with heterogeneous captured implementations.

Legacy union-method compatibility registration accepts only declaration-parameter
headers. Renamed, fixed or reordered generic receiver targets use the existing
general matcher. This removes the spurious failure for `methods Cell U` when the
declaration calls its parameter T; there is no nominal-name special case.

## Cross-runtime checks and limits

Two new exec fixtures cover nested/array/callable fields, patterns, renamed method
parameters, imported bounds, caller implementation scope and a shadowed interface.
Both pass strict checking and evaluation in both Go reference modes.
The first also executes through the native Go compiler with fallbacks disabled.
No AST schema, grammar, parser-generated asset or normative spec changes this phase.

Three-run corpora: **245/360 selected; 281/360 frozen/corrected canonical**.
All 358 preceding fixture inputs and passing statuses remain. Selected failures:
89 compile errors, six mismatches, ten unverified diagnostics and ten unverified
setup cases. Canonical failures: 54 compile errors, five mismatches and the same
20 unverified cases. All 227 numbered headings still need normative review.

Both full Go interpreter suites pass (95.960s tree, 95.377s bytecode).
JVM short and checked-remainder suites, frontend/AST/checker checks, native execution
and vet pass. Individual tests remain below one minute. The root wrapper validates
360 seeded entries, then retains its existing evidence-ledger failure before Go suites.

The stronger two-private-package probe fails in both Go modes: Key does not satisfy
Score because score is missing at the generic call. Its exact sources and raw
diagnostics are retained. The analogous JVM test returns 14,214 repeatedly.
This difference is recorded as a reference implementation gap, rather than
claimed as shared-fixture coverage.

PersistentMap still loses Hash evidence in hash_key. PersistentQueue, List contexts,
declared nominal-bound proof capture, generic unions/interfaces and runtime proof
selection remain open. So do iterator-only map spreads, general dynamic value/type
ABI, host/IO/extern, scheduler/error semantics and exposed process-long handle roots.
The private-map lookup gaps and pending indexed-assignment result decision remain.
This phase closes the tested field/callable propagation failure, not every capability
or generic context.

Normative spec SHA-256 remains
`d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67`.
Both kernel copies, selected cached stdlib, canonical external stdlib and frozen/
corrected canonical inputs remain unchanged. Preceding snapshots remain immutable.

## Warmed performance

All 39 native controls and Able/module inputs remain frozen. Every static and
dynamically installed benchmark class image matches the preceding nominal-bounds
compiler. Fresh timing variation on those identical images demonstrates no runtime
optimization. Measurements compare Go, that preceding JVM compiler, current JVM
and a control disabling only positive constant remainder masking. A separate
explicit-map spelling comparison uses the same native algorithm and adds no row.

Required checks finish before the isolated timing gate. The additional private
reference probe also finishes before timing; its raw failed results remain.
Some inherited raw scope strings still say typed-maps or new grammar. The compiler
paths/hashes establish the actual nominal-bounds baseline and unchanged grammar.

Five alternating cohorts use 50 excluded warmups and ten timed samples.
All **40,000 warmup and 8,000 timed checksums** match; every sample and miss is
retained. Installation/compilation and warmup remain separate. Virtual-thread
allocation counters report -1, so these records cannot prove zero allocation or
complete GC costs. Twenty-one diagnostic traces report no Able compilation/inlining
events during timed samples. The audit retains
0 first-sample jumps
above three times the subsequent median without removing samples.

| Workload | Current / Go | Checked / Go | Current cohort / Go range |
| --- | ---: | ---: | ---: |
| hash_kernel | 0.235473 | 0.230364 | 0.222046–0.260605 |
| map_literal | 0.590820 | 0.589913 | 0.583383–0.604205 |
| map_literal_explicit | 0.608636 | 0.618698 | 0.586267–0.626651 |

**17/39** meet 1.02; **22** miss. The explicit spelling comparison is
0.608636x Go. Representative application parity and universal speed remain unproven.

Current/Go misses:

- array: 1.560829x Go.
- text_array: 1.159992x Go.
- wide_array: 1.563798x Go.
- float_arithmetic: 1.550435x Go.
- wide_text_array: 1.331839x Go.
- spawn_handoff: 1.175921x Go.
- ufcs_pattern: 1.478696x Go.
- union_payload: 1.058494x Go.
- function_overloads: 1.744844x Go.
- generator_linear: 1.300425x Go.
- union_interfaces: 1.480203x Go.
- named_implementations: 1.878606x Go.
- operator_protocols: 1.245616x Go.
- inherited_implementations: 1.841222x Go.
- index_protocols: 1.314462x Go.
- module_reexports: 1.069507x Go.
- generic_result_context: 1.723194x Go.
- outcome_unions: 1.565974x Go.
- method_result_context: 1.515198x Go.
- primitive_string_source: 3.635243x Go.
- generic_default_constraints: 1.579230x Go.
- generic_static_factories: 1.535221x Go.

Raw current/preceding-JVM mean ratios above 1.02:

- float_arithmetic: 1.114025x preceding JVM; cohort/Go range 1.371424–2.168008.
- operator_protocols: 1.050283x preceding JVM; cohort/Go range 1.112206–1.498351.
- generic_result_context: 1.103738x preceding JVM; cohort/Go range 1.562560–1.995658.

## Reproduction and next work

Production compiler: `/var/tmp/ablegraal-v12-field-evidence-final`.
SHA-256: `0d4a4977638ded7c30ec7e191a13eee1bb9a0251c20f9e8dec515e573168a122`. Local/default-cache builds and the checked control reproduce
byte-for-byte. Eleven selected programs compile five times with one Program image.
The retained reports include full static/dynamic class hashes, all fixture matrices,
native control source hashes, raw samples/traces, failed probes and source overlays.

Evidence prefix: `v12/docs/perf-baselines/2026-10-26-graal-field-evidence-`.
Source snapshot: `/var/tmp/able-graal-field-evidence-final-source`.
The source manifest inventories current sources, external/build dependencies,
compiler artifacts and preceding immutable evidence; final-audit checks live and
archived hashes. The conformance harness makes no full-spec claim.

Next trace PersistentMap's remaining Hash loss through the actual constrained
function/nominal path and implement the shared proof flow it exposes. Keep separate
the harder runtime selection of heterogeneous private implementations and the
broader generic union/interface/dynamic ABI work. Profile measured misses before
changing runtime lowering; identical benchmark images are no performance gain.

Process lessons: cache physical storage separately from semantic evidence; include
nested proof identity in specialization and generated-annotation keys; never mutate
a shared template AST for contextual specialization. Pair two-private-package tests
with same-carrier repeated specializations, primitive callbacks and negative leak
checks. A passing public fixture alone cannot expose these scope errors.
