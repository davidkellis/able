# M5UF general interface existential-upcast feasibility — authorized

Date: 2026-08-04

Decision: authorize a separate live implementation tranche for general
interface existential upcasting. This tranche retains no production execution
code, changes no engine selection, and leaves legacy bytecode as the default.

## Outcome

The post-M5MI corpus contains 10 reachable
`interface-existential-upcast` rejections in 10 programs across 10 distinct
fixture families. Every occurrence is an incompatible register move from a
concrete source type to a frozen interface target.

Simply relaxing move validation would be unsound: the runtime would still
lack a frozen conformance decision, interface definition identity, method
dictionary, generic substitution, and ownership plan. M5UF therefore proves
one deterministic, AST-free representation before any live lowering changes.

The production-neutral model freezes numeric type/member, interface/base,
signature/default, implementation/method-table, type-argument, upcast-site,
and dispatch-site records. Its only value representation is the existing
shared semantic cell and heap layouts. It has no AST pointer, legacy
`runtime.Value`, interpreter environment, Go function, `any`, container name,
or user-type-name dispatch field. Its binary encoding is deterministic and
round-trips byte exactly.

## Semantic proof

The model proves:

- direct and composite-interface conformance through ordered base-interface
  closure;
- union-target implementation conformance for either concrete union member;
- exact preservation of the underlying semantic cell and generation-checked
  `ObjectID`;
- concrete implementation overrides, interface defaults, and default-method
  chains that continue to observe concrete overrides;
- frozen generic method arguments and result-type substitution;
- exact top-level `Self` reconstruction using the same existential identity;
- interface values stored in an unrelated nominal field retain their
  dictionary and dispatch behavior;
- dynamic sites reject before evaluating the source or allocating any object;
- interface definitions, underlying values, method cells, and containing
  nominals are visible through enumerated roots and collect to zero after all
  roots close;
- zero ordinary compiled/interpreted crossings.

The model consumes the same definition shapes already present in the program
image: interface definitions and bases, implementation-interface links,
implementation method links, generic parameters, and numeric types. A
separate inventory test loads all 10 actual witness programs and confirms
that their direct, composite, cross-package, generic, union-target, storage,
and recursive-`Self` cases expose those general inputs.

## Governing evidence

The model, codec, actual-image inventory, identity, dispatch, root, cleanup,
and dynamic-preflight proofs passed three times. Tree-walker/bytecode parity
also passed three times for all 10 current witnesses:

- `10_01_interface_defaults_composites`;
- `10_03_interface_type_dynamic_dispatch`;
- `10_04_interface_dispatch_defaults_generics`;
- `10_06_interface_generic_param_dispatch`;
- `10_07_interface_default_chain`;
- `10_08_interface_default_override`;
- `10_12_interface_union_target_dispatch`;
- `10_15_interface_default_generic_method`;
- `10_16_interface_value_storage`;
- `10_18_recursive_self_static_safety`.

The inherited M5MI corpus and admission counts remain unchanged: 284
inventoried fixtures, 28,992 flow functions, 245 preflight functions, 110
reachable rejections, and 135 unreachable rejections. The semantic ABI and
runtime packages, bounded stdlib/CLI gates, and complete fixture parity suite
in 16 memory-bounded batches pass. Every individual test remains below one
minute.

## Production decision

M5UF authorizes representation only. It adds no live opcode, image record,
lowering branch, executor behavior, cache identity change, compiler rule,
stdlib change, language change, named-container/non-primitive-nominal rule,
benchmark-specific path, or WASM work. Since production admission is
unchanged, no benchmark became newly executable and no performance comparison
or claim is made.

## Required next lane

Complete M5UI: implement the authorized general interface-upcast records in
the versioned semantic program image.

Why: feasibility shows that the broadest remaining repeated boundary can use
the existing shared-cell ownership model, while the live flow validator still
rejects all 10 concrete-to-interface moves.

What it entails: version and validate the image and codec; freeze conformance,
base closure, implementation selection, method dictionaries, and generic type
arguments; emit a general upcast operation; execute it with the existing
`InterfaceDefinition` and `InterfaceValue` layouts; preserve default/override,
union-target, storage, and exact-`Self` behavior; reject unresolved dynamic
sites before start; then renew corpus admission, exact semantic execution,
full parity/stdlib gates, and any newly admitted verifier-backed benchmark
comparisons.

Why it matters: only live implementation removes these 10 preflight
boundaries. Keeping it separate from feasibility prevents an unsafe validator
relaxation, named-type shortcut, duplicate value owner, or implicit boxing
veneer from entering production.
