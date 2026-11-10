# Map literals, primitive Clone and local field contexts

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Language syntax and shared nominal lowering

Map literals in v12 6.1.9 now construct fresh canonical HashMap values through
ordinary typed Able helper functions. Construction uses the canonical capacity
constructor; insertion delegates to its kernel host operation. Ordinary nominal
layout, fields, dictionaries and callable lowering remain shared. Consumer types
or values named HashMap do not replace the syntax's canonical provider. No named
collection optimization was added.

Entries evaluate their keys and values once in source order, inserting before
the next clause. Spreads evaluate once and enumerate in place; later entries
replace earlier values. Canonical maps use their raw enumeration method. Other
Map implementations with a matching for_each operation use normal member calls.
The generated destination is captured using the ordinary closure-cell machinery,
including callbacks absent from the original source AST. Spreads into a wider
value context use source callback parameter types and ordinary destination
coercions, rather than demanding invariant callback types match the destination.
Iterator-only custom-map enumeration remains to implement.

A concrete HashMap or canonical Map interface context supplies K/V for empty or
nonempty literals, including nested maps, optional values and contextual
callbacks. Inferred component types use the common flow join. Key Hash/Eq
requirements are checked before emission; invalid floats, incompatible explicit
values, out-of-range narrow literals and non-map spreads are rejected. Private
proof combinations, deferred component inference and complete generic contexts
remain broader work. The explicit #<K,V>{...} spelling in 6.1.9 is still absent
from the shared grammar/AST and remains an implementation gap; no full map-syntax
claim is made. The existing #{...} grammar has a new passing corpus and a parser
AST test preserving ordered entry/spread nodes and spans. No grammar, generated
parser assets, AST structure or normative spec text changed.

Unannotated array literals now join all known element types, preserving numeric,
bool and nominal variants rather than requiring the first type for every element.
An unresolved empty nested literal can retry against its siblings' common type.
Explicit/contextual element types stay authoritative. Typed matching now projects
through an optional/result wrapper whose successful payload is a union, fixing
mixed map payload matching. This is not a complete nested-pattern audit.

Declared field destinations can supply a missing local initializer context,
including aliases of that local and void-returning functions. Only failed
initializer inference retries against these facts. Concrete types remain
unchanged; conflicting destination types remove the speculative context. The
common mechanism unblocks TreeMap's intermediate Array.new without a TreeMap
branch. List.concat's intermediate empty factory still requires broader local
constraint inference.

## Implicit primitive Clone and stdlib compatibility

The JVM host supplies canonical Clone for bool, char, String, all ten integer
widths, f32, f64 and nil via ordinary interface implementations and shared Self
lowering. Tests include generic calls, wide values and existential Self returns.
Consumer redefinitions, including private nil implementations, are rejected.
A distinct user interface named Clone does not gain the canonical proofs.

The Go checker previously listed only a few primitive Clone types. Both Go modes
executed wider clone values, but strict checking rejected i64, f32, nil and wide
integer constraints. Its built-in proof list now covers all required carriers,
and the interpreter's ordinary built-in declaration bundle matches it. The same
checker and interpreter changes cover both reference modes.

Older canonical stdlib sources redundantly declare identity Clone for nil in
able.core.options and String in able.text.string. The compiler folds only those
exact canonical identity declarations into the host capability. It resolves the
Clone alias before comparing declaration identity and verifies the receiver,
return type, visibility and pure identity body. Other implementations retain
normal validation. The host proofs remain available before other modules are
lowered, so imports cannot change primitive capability availability. Source files
and frozen dependency inputs remain untouched by normalization.

The external canonical able-stdlib source removes the redundant nil declaration.
A separate immutable snapshot copies the preceding canonical stdlib and changes
only src/core/options.able. Its own ABLE_HOME override points at that new copy.
The old selected cache, canonical snapshot, String benchmark inputs, kernel
sources and previous evidence remain immutable. Re-running the preceding hash
compiler on the corrected snapshot passes 262/353, isolating the compiler's new
passes from this cleanup; the three new fixtures remain unsupported there.

## Verification and scope

Three new strict shared fixtures cover map evaluation/spread/freshness, local
field factory contexts and primitive Clone widths. Both Go modes pass them.
Stronger JVM cases retain custom-map enumeration, interface contexts, narrow
callback results, optional spread widening, mixed unions and built-in coherence.
Exact initial reference failures and successful repeats remain under
/var/tmp/able-graal-map-literals-reference-probe*.

Repeated selected-cache corpus: 237/353, 90 compile errors, six mismatches, ten
diagnostic and ten setup cases unverified. Both frozen and corrected canonical
axes: 273/353, 55 compile errors, five mismatches, ten diagnostic and ten setup
cases unverified. Every preceding 350 fixture input and pass is retained. Eight
existing fixtures newly pass: the map-literal/spread cases, mixed literal
inference, match patterns, if/indexing and TreeMap/TreeSet. All 227 numbered spec
headings still need a complete normative implementation audit.

JVM short suite: ok  	able/interpreter-go/cmd/ablegraal	46.524s.
Disabled-remainder control: ok  	able/interpreter-go/cmd/ablegraal	46.074s.
Full Go tree/bytecode suites pass in 91.188s and 88.444s.
Strict fixtures, typechecker suite, parser test, grammar corpus and vet pass.
The root wrapper validates 353 seeded entries, then retains its existing evidence
ledger failure before Go suites. An earlier wrapper invocation from the wrong
working directory is retained separately; it is not the ledger result.

Initial compiler/matrix failures are retained. The generated spread capture,
interface-context omission and optional union projection were corrected. The
first primitive Clone build rejected older canonical identity declarations; an
initial normalization then missed aliases. Their exact frozen String compile
failures and regressed diagnostic matrices remain. The final build restores every
previous pass and compiles all earlier benchmark inputs. The copied new home
initially retained the old absolute stdlib override; this was corrected before
final evidence. No cache, old snapshot, fixture expectation or gate was weakened.

## Warmed performance and reproducibility

Five alternating cohorts, fifty excluded warmups and ten timed samples. All
38,750 warmup and 7,750 timed checksums match. All 38 earlier native controls and
Able/module inputs remain frozen, including the preceding String kernel/stdlib.
Thirty-six earlier Program.class images are identical; String and hash images
change with the additional primitive capability methods. No new optimization is
claimed for unchanged hot programs. Required checks finish before timing and all
samples, A/B regressions and native misses remain in the reports.

The new map_literal row creates two maps per step, spreads/overwrites entries,
traverses values and clones primitive payloads. Its native control uses ordinary
Go map literals and maps directly inside the timed loop, with no wrapper or
noinline handicap. Seven counts from zero to 1,000 pass. The preceding JVM cannot
compile this source. Current/native Go ratio: 1.346284324. The handle registry still
retains storage for the process lifetime; that retention and GC cost are included
in execution. This does not establish unbounded steady-state allocation or
application parity. JVM virtual-thread allocation counters remain unavailable.

15/39 meet 1.02; 24 miss. Diagnostic inlining logs are separate from
primary timings: 20 traces show no Able compilation during timed samples, and
0 first-sample discontinuities exceed three times the later median.
Production and independent project/default-cache builds match. The checked
control disables only constant remainder masking and rebuilds independently.
Eleven programs compiled five times each yield one Program.class image per input.

Compiler: /var/tmp/ablegraal-v12-map-literals-final3
SHA-256: 8f5fea8214a2836be55283fe142db466c705016b3187f68af9555c30d381ef1c
Source snapshot: /var/tmp/able-graal-map-literals-final-source
Evidence prefix: v12/docs/perf-baselines/2026-10-26-graal-map-literals-
Final capture audit: ../docs/perf-baselines/2026-10-26-graal-map-literals-final-audit.json

Current/Go misses:
```json
{
  "array": 1.7494941011754817,
  "text_array": 1.158563636468621,
  "wide_array": 1.5722283999293265,
  "float_arithmetic": 1.402871575192159,
  "wide_text_array": 1.3515919399722631,
  "spawn_handoff": 1.1851971795527294,
  "ufcs_pattern": 1.481277346388046,
  "union_payload": 1.039787593243118,
  "function_overloads": 1.7155705220595154,
  "pipe_calls": 1.0337175230434843,
  "generator_linear": 1.3626379013462806,
  "union_interfaces": 1.4647792749180515,
  "named_implementations": 1.8307649774743264,
  "operator_protocols": 1.1976933044150828,
  "inherited_implementations": 1.8062196913249835,
  "index_protocols": 1.3436903888239773,
  "module_reexports": 1.0246681790769703,
  "generic_result_context": 1.5844924290895492,
  "outcome_unions": 1.6009731685389534,
  "method_result_context": 1.551329841601918,
  "primitive_string_source": 3.5935446116885674,
  "generic_default_constraints": 1.5794089370538902,
  "generic_static_factories": 1.5436339990206958,
  "map_literal": 1.3462843240714375
}
```

Current/preceding-JVM ratios above 1.02:
```json
{
  "array": 1.0498370915100235,
  "wide_text_array": 1.0226841621323646,
  "spawn_roundtrip": 1.0927997419330353,
  "generator_linear": 1.027067389038485
}
```

## Next work and process

Implement explicit typed-map syntax across grammar/AST/checker/runtimes, general
map enumeration and remaining literal contexts. Complete local/backward inference
through calls and assignments, generic nominal capability capture and broader
outcome/pattern contexts. PersistentMap still loses caller Hash evidence for a
custom key; PersistentQueue.each remains unresolved. BitSet/Heap and function
regex replacements retain propagation failures. Full ambient primitive services,
opaque handles, host/IO, await hooks, dynamic values and normative inventory remain
open. Keep the pending indexed-assignment result decision separate.

Design handle ownership and reclamation while preserving exposed raw integers
and aliases. Profile all retained array, arithmetic, allocation, dispatch and
concurrency misses against equivalent native controls. Neither full v12 nor the
universal native-speed goal is established by this tranche.

Process: validate provider identities through the same alias resolver as ordinary
calls; test old dependency inputs before timing. Keep new dependency overrides
explicit and verify them. Discover filenames and working directories before
commands, keep output bounded, preserve obsolete binaries/reports under unique
names, and rerun final evidence after semantic changes. Freeze checks before
primary measurement and prepare archive audits before snapshotting.
