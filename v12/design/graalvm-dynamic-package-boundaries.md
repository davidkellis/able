# GraalVM dynamic package boundaries

Date: 2026-10-26

The v12 implementation and universal 1.02 native-Go target remain incomplete.
This tranche implements package lookup, lexical dynamic import bindings and
recoverable errors at the existing primitive dynamic-call boundary.

## Implementation

`Dyn` owns a concurrent package registry. `def_package` obtains the existing
namespace or creates it atomically; `dyn.package` looks up a namespace without
creating one. Missing packages produce ordinary Able Error values. The registry,
symbol call sites and retained import contexts are shared across dynamic loaders.

Module-level dynamic imports now enter each function's compilation environment.
Namespace aliases and selective aliases retain the lexical identities assigned
by the existing binding resolver. Deferred lambdas, generators and spawn blocks
capture that compile-time environment. Namespace calls use the same primitive
`invokedynamic` descriptors and mutable call sites as selective calls.

Failed definition compilation produces an inspectable Error rather than escaping
as a host exception. It preserves previously published functions and retained
imports. Missing names and incompatible callable shapes raise Able Errors at
the dynamic invocation, allowing `rescue` and subsequent relinking. Arguments
remain evaluated outside the link-error handler, in their existing order.

The successful call path retains direct primitive invocation, with an exception
table for its cold failure path. It introduces no reflective invocation or
argument-array carrier. Definition/lookup outcomes allocate outside hot calls.

## Error transport across loaders

A reproduced probe showed that a dynamic function's raised error bypassed a
static caller's `rescue`: each artifact loaded its own `Raised` class. Sharing
the exception class also requires sharing the Error interface and its Outcome
transport to preserve messages and causes.

Artifacts now contain `META-INF/able-jvm-runtime`, identifying compiler-owned
transport classes and ambient generated Error classes with class-file hashes.
The dynamic loader shares a class only when both artifact manifests identify
it and their hashes agree. It continues loading user nominal declarations in
their own artifact, even when names or class files coincide. This is a language
runtime boundary rule; it adds no container-specific nominal lowering.

The metadata covers `Raised`, `Error`, `Outcome`, `Unit`, and emitted ambient
Error layouts. It does not make arbitrary generated classes interchangeable.
Kernel/stdlib nominal errors that are not ambient layouts still need a general
identity-preserving bridge. The runtime cache now requires the new ABI reader
helper. Dynamic artifact URLs also handle escaped temporary-directory names.

The final compiler and local rebuild both hash to
`956aee6758233eea5e9485e610d9aba364ff9c85c2ec170be22cd0cbcf32c29b`.

## Language decisions still pending

Section 6.10 declares `dyn.Package.def -> !nil`; §11.2.2 propagates nil. Both Go
interpreters actually return void, and the existing `pkg.def(source)!` idiom
depends on that success being non-nil. The recommendation sent to the maintainer
is `!void`. No normative text or JVM success result changes before that decision;
the existing JVM success result remains 0_i64.

The separate §5.3 versus §14.1.1 indexed-assignment result decision also remains
pending. These conflicts must be resolved explicitly, not hidden in fixtures.

## Coverage and limits

The new shared fixture exercises lookup, module and nested import scopes,
failed-definition recovery, missing-name recovery, captured late binding,
dynamic builtin/custom errors, causes and nested dynamic-to-dynamic errors.
JVM checks additionally exercise concurrent package publication, generated
builtin Error identity, user nominal isolation and escaped artifact paths.

The Go dynamic reference resolver now raises language Errors for missing,
private and non-callable references, shared by tree and bytecode execution.
Native Go AOT still fails the new fixture: integer formatting and a returned
closure's dynamic namespace binding differ from the interpreter results.
Retain that failure without changing the fixture to accommodate it.

The dynamic callable ABI remains the strict i64 lane; other widths/signedness,
heterogeneous values, nominal values and dynamic result types require further
work. Existing unsupported-shape checks remain. `dyn.package` currently finds
dynamically created namespaces; compiled-backed namespaces, wildcard imports,
package evaluation/relative definitions, dynamic declarations beyond lowered
static forms, interface adaptation and host bindings remain incomplete.
Exact ParseError/incomplete-input payloads also remain unimplemented.

The final JVM short suite (68.808s), full strict Go tree suite (93.810s), full
strict bytecode suite (94.566s), and vet pass. The repository wrapper validates
366 seeded fixtures and retains its earlier historical-ledger failure before
running the Go suites. Native Go AOT's new-fixture failure is retained separately.

Selected-cache conformance passes 252/366, and both canonical dependency roots
pass 288/366. All 365 preceding fixture inputs and previous passes are unchanged;
each passing fixture runs three times. The original dynamic-package fixture now
compiles and reaches its remaining non-i64 ABI failure. Unsupported diagnostics
and fixture setup remain explicitly unverified. The 227 numbered spec headings
remain an inventory, not a completed conformance review.

## Evidence process

The preceding packed-integer checkpoint and all 39 Able/module/native benchmark
inputs remain frozen. New evidence uses the prefix
`2026-10-26-graal-dynamic-package-boundaries` under `v12/docs/perf-baselines/`.
Correctness checks and the three dependency-root conformance matrices complete
before matched timing begins. The comparison uses 200 excluded warmups, 100
samples and five alternating cohorts, retaining regular GC costs and all misses.

The first candidate and its failed cross-loader error probe are retained. The
final candidate adds explicit shared runtime transport. An initial conformance
comparison selected the preceding checkpoint's pre-correction Array fixture
report; the final comparison uses its final report, without changing any input.

Do not infer current speed from the preceding checkpoint's 14/39 gate result,
or full spec coverage from the selected execution corpus. Final counts, timings,
source hashes and retained artifacts belong in the dated audit and manifest.

## Warmed comparison

All 39 rows retain the preceding Able/module/native-Go inputs. The protocol is
200 excluded warmups, 100 samples and five alternating cohorts. Both compilers
pass 14/39 against native Go; 25 current rows miss 1.02. All 117,000 warmup and
58,500 timed checksums match. String is 1.933520x Go and 0.990390x the paired
preceding JVM; no String optimization was introduced in this tranche.

The primary handoff mean is 1.100608x the preceding JVM, with per-cohort ratios
from 0.8553x to 1.3214x. A separate repeat of the same protocol gives 1.003346x
(1.816689x native Go). Its extra 3,000 warmup and 1,500 timed checksums match.
Both series are retained separately; neither establishes a handoff optimization.

The 18 retained benchmark directories contain 210 files. Static caller classes
change in all 39 rows; raw dynamically installed `Program.class` bodies remain
identical in all 39. That structural check does not establish unchanged speed.

| Workload | Current / native Go | Current / preceding JVM |
| --- | ---: | ---: |
| `arithmetic` | 1.0400x | 1.0067x |
| `array` | 1.8991x | 0.9754x |
| `text` | 0.3144x | 0.9982x |
| `bool_array` | 0.8483x | 1.0000x |
| `text_array` | 1.1987x | 0.9976x |
| `wide_array` | 1.5927x | 0.9954x |
| `float_arithmetic` | 1.5314x | 0.9964x |
| `wide_bool_array` | 0.7487x | 0.9989x |
| `wide_text_array` | 1.3584x | 0.9899x |
| `spawn_roundtrip` | 0.0014x | 0.9996x |
| `spawn_yield` | 0.0340x | 1.0252x |
| `spawn_handoff` | 1.9934x | 1.1006x |
| `interface_values` | 0.8780x | 0.9997x |
| `wide_integer` | 0.1977x | 0.8721x |
| `wide_integer_division` | 0.9162x | 0.9983x |
| `interface_composition` | 0.0457x | 1.0155x |
| `array_method_fold` | 0.9158x | 1.0065x |
| `ufcs_pattern` | 1.5703x | 0.9981x |
| `union_payload` | 1.1072x | 1.0197x |
| `function_overloads` | 1.8879x | 0.9970x |
| `partial_callables` | 0.9499x | 0.9948x |
| `pipe_calls` | 1.1372x | 1.0127x |
| `generator_linear` | 1.4183x | 1.0020x |
| `generator_callback` | 0.1725x | 1.0095x |
| `union_interfaces` | 1.6770x | 1.0059x |
| `named_implementations` | 2.0781x | 0.9699x |
| `qualified_composites` | 1.1664x | 0.9952x |
| `operator_protocols` | 1.2665x | 1.0034x |
| `inherited_implementations` | 2.0791x | 0.9935x |
| `index_protocols` | 1.4405x | 0.9992x |
| `module_reexports` | 1.3491x | 0.9851x |
| `generic_result_context` | 1.8938x | 0.9924x |
| `outcome_unions` | 1.7580x | 1.0253x |
| `method_result_context` | 1.8810x | 0.9975x |
| `primitive_string_source` | 1.9335x | 0.9904x |
| `generic_default_constraints` | 1.9239x | 1.0305x |
| `generic_static_factories` | 1.8072x | 0.9994x |
| `hash_kernel` | 0.2019x | 1.0248x |
| `map_literal` | 0.3964x | 0.9721x |

Cohort variability and setup/GC history can move means even when hot method
bytes match. Preserve matched controls and all raw measurements; do not replace
the primary scorecard with a selected repeat or claim gains from separate runs.

Full v12, representative application parity and the universal 1.02 target
remain unestablished.

## Next work

Resolve the two pending result signatures, implement a general typed dynamic
value ABI and compiled-backed namespace bridge, and preserve class-loader
identity through those conversions. Continue the remaining full-spec inventory
and profile every warmed native-Go miss. Extend tests to cover the remaining
deferred dynamic-import and canonical nominal error identities.
