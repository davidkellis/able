# M5UI live general interface-upcast image retained

Date: 2026-08-04

Decision: retain the live, AST-free general interface existential-upcast
program image.

## Outcome

M5UI makes the M5UF representation executable. Version-7 program images freeze
the concrete source type, interface target, base-interface closure, selected
implementation definitions, method dictionary, generic type arguments, and
interface-call disposition. `InterfaceUpcast` constructs the existential with
the existing shared semantic heap and `InterfaceDefinition`/`InterfaceValue`
layouts.

The image format, semantic version, and program format are now version 7. The
image still has nine sections and now has 52 opcodes. The manifest identity is
`dea2439e8403edfa85676a80642f120cd5e54bed521244a5413596ac9eee30df`.
Encoding is deterministic, and validation rejects missing implementations,
empty dictionaries, repeated dispatch names, malformed ranges, and ambiguous
owner/site records before execution.

The implementation is one nominally neutral rule. It does not inspect a
container or user-type name, retain an AST node or legacy value, import the
legacy interpreter/runtime, or add a conversion veneer. Primitive values
remain immediate native carriers, static Arrays retain their native layout,
and all non-primitive values use the shared nominal/interface encoding.

Interface defaults are materialized only when selected by a typed interface
target or checked implementation selection. Concrete overrides remain in the
same frozen dictionary, default chains continue to observe those overrides,
generic arguments remain numeric frozen type IDs, and an exact-`Self` result
preserves or reconstructs the same existential identity. Package-root loading
is sorted so equivalent whole-program images encode byte-identically.

The tranche also corrects singleton pattern lowering: an uppercase identifier
such as `Alpha` or `Beta` is the language's zero-field nominal pattern, not a
new binding. This is the general singleton-struct rule already specified in
§4.5.1 and is required to preserve union-target identity.

## Admission result

The prior qualified gap contained 10 reachable concrete-to-interface
rejections in 10 programs from 10 fixture families. All 10 are now live.

The complete corpus moved:

| Measure | Before M5UI | After M5UI | Change |
|---|---:|---:|---:|
| Flow-lowered functions | 28,992 | 29,065 | +73 |
| Preflight-only functions | 245 | 192 | -53 |
| Reachable rejections | 110 | 100 | -10 |
| Unreachable rejections | 135 | 92 | -43 |

The 53 recovered functions are the 10 reachable interface boundaries and 43
unreachable dependency occurrences. Selective materialization adds 20
previously absent interface-default bodies, so the flow-function increase is
73 rather than 53. The representative set moves from 1,661/8 to 1,666/4
flow/preflight functions; one newly selected default body accounts for the
extra total function.

## Semantic proof

All 10 governing programs ran through the semantic executor three times with
exact output, zero ordinary compiled/interpreted crossings, and no retained
roots or hosts:

- `10_01_interface_defaults_composites`
- `10_03_interface_type_dynamic_dispatch`
- `10_04_interface_dispatch_defaults_generics`
- `10_06_interface_generic_param_dispatch`
- `10_07_interface_default_chain`
- `10_08_interface_default_override`
- `10_12_interface_union_target_dispatch`
- `10_15_interface_default_generic_method`
- `10_16_interface_value_storage`
- `10_18_recursive_self_static_safety`

Together they cover direct and composite conformance, union targets, concrete
dispatch, defaults, overrides, chained defaults, constrained and default
generic methods, unrelated nominal storage, singleton identity, and recursive
exact `Self`. Removing a required upcast record is rejected before evaluation,
root creation, or heap allocation.

The same 10 fixtures passed tree-walker/legacy-bytecode parity three times.
All 284 fixtures passed in 16 memory-bounded batches. The complete semantic
ABI/runtime/program-lowering, driver, and typechecker packages, the focused
CLI semantic-bytecode selection and stdlib/interface gates, generated
manifests, and deterministic report checks pass. Every touched source remains
below 1,000 lines, and every selected test stays below one minute.

## Benchmark disposition

An explicit current-source audit lowered all 66 external applications. Seven
images contain interface-upcast records. Three already-admitted applications
contain only unreachable numeric-stdlib default sites, so their admission
does not depend on M5UI. The four applications with source-level interface
upcasts retain unrelated unresolved-call, callable, channel, or future
preflight blockers.

No external application is newly admitted. Therefore this tranche does not
trigger an equivalent-language A/B timing comparison and makes no performance
claim. Production selection remains unchanged: semantic bytecode is opt-in
and legacy bytecode remains the default.

## Next

Complete M5IF, a production-neutral general iterator-literal feasibility
tranche.

Why: after M5UI, `IteratorLiteral` is the largest qualified reachable owner:
seven occurrences in seven programs across six unlike fixture families.

What it entails: freeze an AST-free iterator/generator state-machine model for
yield, resume, termination, nested control flow, re-entrancy, and cleanup.
Prove native primitive/Array carriers, shared nominal identity, deterministic
encoding, pre-start rejection of unresolved cases, and parity across the
seven current witnesses before authorizing live execution.

Why it matters: iterator literals are now the widest general boundary keeping
otherwise lowerable bytecode in preflight. A separate feasibility gate is
important because generators introduce resumable control state; implementing
them directly without a frozen ownership and continuation model could create
a second runtime, hidden boxing, or incorrect re-entrancy.

The machine-readable record is
`2026-08-04-bytecode-semanticruntime-m5ui-live-general-interface-upcast-retained.json`;
the exact refreshed censuses are the adjacent `-representative.json` and
`-corpus.json` files.
