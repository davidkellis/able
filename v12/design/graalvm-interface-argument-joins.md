# Interface argument proofs after joins

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Behavior and limits

Joining Read<Key> views now retains a private Score implementation shared by
every producer even when their other argument proofs differ. The frozen
common-argument probe from the preceding checkpoint compiles and prints 7,7.
Array joins, branch joins, returned nominal fields, generic slots, bounded
generic calls and bound getters have coverage. Three-way joins and reversed
producer orders retain the same common selection.

An obligation can be guaranteed on every incoming edge while its selected
implementation differs. The compiler records an opaque proof for that
obligation. It validates dependent signatures without choosing a producer or
consumer implementation. For example, Packet<T:Extra> remains a valid result
type when every view's argument satisfies Extra, even though the Extra choices
differ. A captured Read slot can still dispatch to its producer's concrete
Extra implementation.

Runtime selection of an unknown proof on a returned raw Key remains unsupported.
Calling get().extra() in that situation produces a compiler error identifying
the need for runtime dispatch. An annotation cannot replace the unknown proof
with a consumer-visible implementation. These are explicit implementation
limits; rejecting those otherwise valid programs does not establish full v12.
The relevant contract is in spec sections 4.1.5, 10.3.4 and 13.5.

## Implementation

Flow joins retain exact shared dictionaries and opaque markers for other
shared obligations, including inherited ones. Opaque markers have stable
specialization identities, are never published as implementations, and contain
no callable method bodies. Combining an unknown choice with a known choice
does not narrow it. Coercion rejects narrowing recursively through nominal
arguments, unions, functions and outcome elements. Implementation eligibility
requires the guaranteed obligation to be present on the actual value.

Semantic interface layouts are projected on demand from the joined argument
metadata. Lookup errors propagate through ordinary, generic, partial, protocol
and Apply selection instead of falling through to another candidate. ABI
classes and slots remain shared. The branch inference path now uses the same
common-proof rule as other flow joins instead of retaining its first arm.

An inherited-obligation regression exposed a separate root cause:
linkInterfaceBases cleared the global inheritance graph for each package.
Only resetCompileState now starts that graph; package linking accumulates its
edges. This preserves imported base relationships for conformance, proof joins
and method lookup. A consumer cannot replace a hidden inherited Flag choice.

No runtime representation, nominal type special case, normative spec,
AST/parser/generated frontend, kernel source or stdlib source changed.

## Validation

The focused positive/negative JVM checks and complete JVM short suite pass
(69.936s aggregate); vet passes. Both full strict Go interpreter suites pass
(104.519s tree, 103.301s bytecode). The shared fixture
10_27_interface_argument_joins covers Array/branch joins, returned values,
defaults and bound methods using public constraints. Strong private-proof
probes remain separate because both Go modes reject their private constraints.
Two unsuccessful public/private fixture prototypes and their exact failures
are retained alongside the successful shared control.

The native Go compiler, with fallback rejection enabled, emits only one of
the shared fixture's eight expected output lines. This is an unresolved
reference discrepancy, in addition to the preceding qualified-call omission.
No expected output was weakened. The repository wrapper validates 364 seeded
entries and retains its historical evidence-ledger failure before Go suites.
The first wrapper run also caught the missing new coverage-index entry; that
entry was added before the successful coverage preflight.

Three-run corpora: 250/364 selected; 286/364 frozen/corrected canonical.
All 363 earlier fixture inputs and passes remain. All 227 numbered spec
headings still require full normative coverage review. Five independent builds
of each selected private/shared probe produce identical complete class images.

All 39 existing static and dynamic benchmark class images match the preceding
compiler, also at the exact archived input paths. There is no fresh timing or
speed claim. The last measured warmed gate remains 17/39, with 22 misses and
String at 2.266767x native Go. New interface/application performance remains
unmeasured. The String boundary still copies through intermediate byte buffers;
profile the general primitive conversion before selecting another optimization.

Compiler: /var/tmp/ablegraal-v12-interface-joins-final
SHA-256: c3208799be9bc81ce719a76a733255ae7fa4a7207587db31ac798334901b2c8c
Evidence prefix: 2026-10-26-graal-interface-joins.

## Next work

Implement runtime heterogeneous proof selection without consumer reselection.
Complete dependent/interface contexts, backward inference, iterator-only
spreads, capability capture/propagation, PersistentQueue/List, kernel/host/IO
and the dynamic value/type ABI. Preserve all earlier reference failures and
speed misses. A passing fixture corpus alone is not a full-spec audit.

For future join fixes, test shared choices and unknown obligations separately,
including a consumer-visible competing implementation and an inherited bound.
Verify the compilation-wide graph across package boundaries; signature caches
must not turn absence of evidence into a new selection.
