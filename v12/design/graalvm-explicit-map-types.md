# Explicit map types, dynamic imports and primitive dictionaries

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Shared syntax and AST contract

The existing 6.1.9 spelling `#<K,V>{...}` now reaches the shared tree-sitter
grammar, Go AST/parser/checker, both Go interpreters, native Go nominal compiler
and JVM lowering. Grammar coverage passed before AST mapping. Multiline type
argument closure uses the shared rule and fixes ordinary generic calls.
Generated parser assets were regenerated; local/default Go caches were forced
to relink the parser.

Canonical `MapLiteral.TypeArguments` is an ordered optional type-expression slice
with JSON `typeArguments,omitempty`. DSL construction stays compatible; old
untyped fixture JSON is unchanged. Fixtures decode it and AST traversal visits
the arguments. Both explicit arguments resolve in the caller's generic/alias/Self
environment and take precedence over contextual inference. Tests cover empty and
populated maps, aliases, nested maps, callbacks, generic wrappers, concrete Self,
unsuffixed numeric contexts, rejection of range/suffixed mismatches and spread
widening.

The checker retains nominal field metadata and validates concrete key Hash/Eq
even for empty maps. Runtime type-reference resolution moved out of a platform-
excluded file for reuse by both Go modes; binding-use analysis visits the new
arguments. Native Go uses shared nominal carrier/type normalization and converts
spread keys/values before insertion, preserving widened hashing/types. Its
standalone IR explicitly rejects typed maps instead of discarding their arguments;
the tested native nominal backend handles them.

## Private key capabilities

JVM syntax helpers capture Hash/Eq selected in the caller's source scope before
switching into canonical library code. Dictionary identities participate in
helper specialization. No global fallback exposes private implementations.
A producer constructs a private-key map and a constrained consumer helper reads
it through the kernel. A different package cannot construct a fresh literal
using the producer's private proof.

General nominal capability capture remains incomplete. Both Go modes validate
an empty private-key map in the source package, but still lose private Hash during
insertion. JVM insertion captures the proof; unconstrained raw lookup can still
lose it. Stronger constrained JVM tests and exact failed Go source/tests remain
in the evidence. PersistentMap Hash evidence, PersistentQueue resolution,
List.concat contexts and iterator-only custom map spreads remain open.

## Static imports across dynamic definitions

The dynamic typed-map fixture initially failed when its second definition omitted
an already installed static import. Its source/expectation was retained.
The compiler now emits versioned UTF-8 metadata rendered from top-level static
import AST nodes: aliases, selectors, selector aliases, wildcards and Unicode are
preserved. Local and dynamic imports are excluded.

The runtime serializes definitions for a logical package, appends retained
imports after new source (preserving an optional first package declaration), then
compiles and installs with the same compiler. Import context commits only after
successful installation. New package objects with the same logical name retain
context; unrelated packages do not. Failed compilation preserves old imports and
call targets. Empty context adds no newline. Hot Symbol calls retain their typed
call-site path. General dynamic namespace/value/type ABI, global state, dynamic
imports and non-i64 boundary shapes remain open.

## Primitive dictionary cost

HashStorage previously returned primitive Ops through a final array whose
elements remain mutable. It now returns the same thirteen singleton Ops through
static final fields and a switch. Hash/Eq algorithms, encoding, storage,
owned-handle publication and shared nominal translation are unchanged.
Invalid codes retain array-index failure behavior. Randomized encoding/equality,
singleton/invalid-code and owned-storage oracles pass.

A three-cohort isolated pilot measured map at 0.615467x Go versus 1.036510x
for final2; hash measured 0.229474x versus 0.245570x. This is diagnostic.
The accepted five-cohort run below keeps every sample. A factory-only control
rebuilds exactly to final2
(`cea93271668f1d807f2055fb1a1f4fa02aec49f9cd674f748324a8de253669e4`),
isolating this primitive/kernel change from map/import correctness changes.
No nominal type name, benchmark, size or expected result selects lowering.

## Verification

Two new exec fixtures and one AST fixture pass strict checks in both Go modes.
Both full interpreter suites pass (90.583s tree, 82.616s bytecode). Grammar,
parser/AST/checker, native no-fallback typed-map execution and vet pass.
Accepted JVM short and checked-remainder suites pass; array-control hash/map
oracles pass. Individual tests remain below one minute.

Three-run corpora: **242/357 selected; 278/357 frozen/corrected canonical**.
All 355 preceding fixture sources and passing statuses remain. Selected failures:
89 compile errors, six output mismatches, ten unverified diagnostics and ten
unverified setup cases. Canonical: 54 compile errors, five mismatches and the same
20 unverified cases. All 227 headings still need normative coverage review.
The root wrapper validates 357 seeded entries, then retains its existing
evidence-ledger failure before Go suites. Historical evidence was not rewritten.

The normative spec is unchanged (SHA-256
`d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67`).
Both kernel copies, selected stdlib and frozen canonical inputs remain unchanged.
Indexed assignment RHS versus !void and other pending language decisions remain
pending. This phase does not establish full map or full v12 semantics.

## Warmed performance

All 39 preceding native controls and Able/module inputs remain frozen. Every
standard row measures native Go, owned-hash baseline, current and checked remainder
control. Hash/map add the array-factory control. A separate explicit spelling
comparison uses the same native algorithm and adds no application row; it also
measures current untyped and checked explicit spelling. Every compiler variant
reproduces byte-for-byte, including the default-cache production rebuild.

Checks finish before primary timing; isolation records hashes and timestamps.
Five alternating cohorts use 50 excluded warmups and ten timed samples. All
**40,750 warmup and 8,150 timed checksums** match. Means include all samples;
misses/regressions remain. Compilation/installation and warmup records stay
separate. Virtual-thread allocation counters report -1, so these records do not
establish zero allocation or complete GC costs.

| Workload | Current / Go | Array factory / Go | Checked / Go | Current cohort / Go range |
| --- | ---: | ---: | ---: | ---: |
| hash_kernel | 0.236338 | 0.254132 | 0.236516 | 0.231644–0.241367 |
| map_literal | 0.623753 | 1.005242 | 0.611804 | 0.581531–0.676622 |
| map_literal_explicit | 0.624066 | 1.065336 | 0.646430 | 0.605395–0.643795 |

**18/39** meet 1.02; **21** miss. Explicit spelling is 0.624066x Go
in its separate comparison. Representative application parity remains unproven.
Only map_literal changes Program.class versus owned-hash; runtime factory/import
classes also change. Class hashes are retained and eleven selected programs
reproduce five times. Twenty-one diagnostic inlining traces have no Able
compilation/inlining events during timed samples. The audit found no first-sample jumps over three times the subsequent median;
all primary samples remain.

Current/Go misses:

- array: 1.592708x Go.
- text_array: 1.152893x Go.
- wide_array: 1.664849x Go.
- float_arithmetic: 1.456218x Go.
- wide_text_array: 1.323509x Go.
- spawn_handoff: 1.184652x Go.
- ufcs_pattern: 1.488975x Go.
- function_overloads: 1.728297x Go.
- generator_linear: 1.326688x Go.
- union_interfaces: 1.494105x Go.
- named_implementations: 1.875135x Go.
- operator_protocols: 1.206363x Go.
- inherited_implementations: 1.816844x Go.
- index_protocols: 1.317612x Go.
- module_reexports: 1.053224x Go.
- generic_result_context: 1.583636x Go.
- outcome_unions: 1.603703x Go.
- method_result_context: 1.592248x Go.
- primitive_string_source: 3.592882x Go.
- generic_default_constraints: 1.613877x Go.
- generic_static_factories: 1.520729x Go.

Raw current/preceding-JVM mean ratios above 1.02:

- wide_array: 1.067380x preceding JVM; current cohort/Go range 1.521681–2.071302.
- float_arithmetic: 1.030408x preceding JVM; current cohort/Go range 1.364271–1.735764.
- interface_values: 1.104144x preceding JVM; current cohort/Go range 0.728286–1.027114.
- interface_composition: 1.036952x preceding JVM; current cohort/Go range 0.033422–0.040267.
- generator_callback: 1.020513x preceding JVM; current cohort/Go range 0.152583–0.161717.
- generic_default_constraints: 1.035069x preceding JVM; current cohort/Go range 1.518727–1.885745.

All process means and identities remain in v3-ab-review.json. Unchanged Program
images and noisy ranges do not prove a regression or excuse a failed ratio.
The final2 run (16/39; map 1.021933x, explicit 1.043667x) remains preserved as
pre-optimization evidence.

Compiler: `/var/tmp/ablegraal-v12-typed-maps-final3`
SHA-256: `519e6daad1f011630895ba024e3b8ce0cb6072097c560b7c878c74e76ef9e7c6`
Source snapshot: `/var/tmp/able-graal-typed-maps-final-source`
Evidence: `v12/docs/perf-baselines/2026-10-26-graal-typed-maps-`

## Resume

Complete remaining map inference/partial contexts, iterator-only spreads and
nominal capability capture across runtimes; retain private-key failed probes.
Complete propagation, host/IO/extern services, dynamic value/type ABI and scheduler
semantics. Exposed integer handles retain process-long roots. Address every miss
using generated-code/inlining evidence and equivalent frozen native controls.
Full v12 and the universal native-speed goal remain unmet.

Force all verification caches to relink regenerated parser C. New AST type
expressions need runtime binding-use traversal as well as parsing/checking.
Keep explicit spelling separate from the application count. Source overlays and
exact rebuilds isolate optimizations without changing benchmark algorithms.
