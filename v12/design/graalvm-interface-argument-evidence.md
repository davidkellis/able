# Parameterized interface argument evidence

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Corrected behavior

The preceding Read<T:Score> probe now returns 7,107 from two packages whose
private Score implementations apply to the same Key type. Defaults, generic
slots, returned values and bound methods preserve the producer's choice even
when the consumer defines a third implementation returning 999. Both call
orders and repetitions pass. Interface and implementation parameter names may
differ; method generics can shadow interface parameters.

The new tests also cover aliases, inferred generic functions, nominal fields,
inherited slots and exact Self results. An Array can hold views with different
private argument proofs and invoke their captured default/generic slots.
Fresh callers cannot borrow a cached private proof to satisfy an interface
argument constraint. A caller with its own visible proof uses that proof for
fresh construction and leaves earlier captured choices intact.

## Metadata and JVM representation

Argument bounds resolve names at the interface declaration, then select
captured or caller-visible dictionaries before reusing an application cache.
The shared class cache stores evidence-erased argument and signature metadata.
Each semantic application keeps its own arguments and method substitutions on
the same JVM class. Ordinary type equality, carriers and interface descriptors
remain unchanged. No runtime proof field or named-container branch was added.

Interface values carry their semantic arguments through the existing type
metadata used by nominal fields, unions and function signatures. Interface
lookup, alias expansion, nested generic inference, map contexts and Iterator
element inspection read the current value's argument evidence. Declaration
bindings preserve incoming evidence when applying an erased canonical argument.

Generic slot identity belongs to the shared interface ABI. The signature cache
for a concrete use belongs to its semantic argument context. A newly demanded
slot is published to the shared ABI and applicable semantic contexts; every
captured view implements every demanded ABI slot. Each concrete implementation
builds its body and result metadata from its own argument substitutions. This
avoids both first-caller proof reuse and AbstractMethodError after heterogeneous
views reach a common interface type.

Inherited-slot testing exposed recursive materialization of the same target
under another caller scope before its first dictionary was published. Guarding
construction by normalized target metadata prevents duplicate dictionaries;
eligibility still includes caller scope and captured proofs. Inherited lookup
can complete the parent without publishing an incomplete child.

## Regression and reference checks

The shared fixture `10_27_parameterized_interface_evidence` exercises imported
argument constraints, defaults, generic slots, exact Self returns and generic
function inference. The preceding JVM compiler rejects it at Key.score. The
current JVM, both strict Go interpreter modes and native Go AOT with fallbacks
disabled print 14,18,14,18,14,18.

Both full Go interpreter suites (87.282s tree, 83.938s bytecode), the final JVM
short suite (56.179s), focused private/
negative checks and vet pass. The repository wrapper validates 363 seeded entries,
then retains its historical evidence-ledger failure before the Go suites.
Initial strict-check commands used an unsupported test flag; their failed logs
remain, followed by successful commands using ABLE_TYPECHECK_FIXTURES=strict.
CLI preflight initially used the repository working directory and encountered
archival source discovery; the corrected source-root-only commands run in the
fixture directory. No archival source was changed.

Three-run fixture results: **249/363 selected; 285/363 frozen/corrected
canonical**. All 362 preceding inputs and passes remain. All 227 numbered spec
headings still require full normative coverage review. The normative spec,
AST/parser/generated frontend, both kernel sources, selected stdlib and external/
frozen canonical inputs are unchanged in this phase.

The stronger two-private-package Read<Key> probe still fails in both Go
interpreters with Key not satisfying Score. Exact sources, commands and errors
remain evidence; the JVM matches 7,107. The preceding native Go compiler's
qualified-call omission remains a separate unresolved discrepancy, despite the
new fixture's native success. No reference behavior or expected output was
weakened to hide these differences.

## Performance and reproducibility

All emitted classes match the preceding compiler on every one of the 39 static
benchmarks and 39 dynamically installed inputs. A second comparison at the exact
archived source paths verifies those hashes against the preceding report, since
source paths contribute to implementation identities. Native controls, Able/module
inputs and runtime classes remain frozen. No new timing or speed gain is claimed
for identical executable images.

The last measured gate remains **17/39 at <=1.02x native Go; 22 miss**. Its
50,000 excluded-warmup and 10,000 timed checksums, all samples/misses and diagnostic
traces remain unchanged measurement evidence. The String source row remains
2.266767x Go. The newly supported interface program and persistent collection
applications have no measured native-speed pass.

The compiler reproduces with local and default Go caches. Eleven existing
programs and the private-interface, shared-fixture and persistent-collection
programs each compile five times to identical complete class images.

Compiler: `/var/tmp/ablegraal-v12-interface-evidence-final`.
SHA-256: `fd0daa0cc5546c70b5c85c47a1ec686db6e0c7c673e8e4f1e25cf0796e2bbdac`.
Snapshot: `/var/tmp/able-graal-interface-evidence-final-source`.
Evidence: `v12/docs/perf-baselines/2026-10-26-graal-interface-evidence-*`.

## Remaining work

A retained common-argument probe constructs two Read<Key> values with the same
private Score proof and different Extra proofs. Joining them in an Array retains
the common Score metadata, but lookup lacks a cached semantic application for
that reduced proof set and falls back to the erased interface. Calling
view.get().score() therefore fails to compile instead of returning 7,7. Project
the current argument metadata on demand after joins, preserving declaration
bounds without selecting an arbitrary Extra proof or confusing a view's hidden
obligations with a consumer's visible implementations.

Broader dependent/interface contexts, runtime heterogeneous proof selection,
backward inference, iterator-only spreads, PersistentQueue/List, host/IO/extern,
propagation, scheduler/error/dynamic ABI and exposed handle lifetime remain open.
The indexed-assignment result decision and earlier reference failures remain.
Full v12 and the requested performance limit are not complete.

Process lessons: separate a shared slot's identity from a use's semantic
signature; publish every demanded slot to every captured view; guard recursive
construction independently of caller eligibility. Exercise inference, storage,
inheritance, aliases, generic shadowing and cache rejection together. Use the
fixture typecheck environment variable rather than inventing test flags, and
preserve exact source paths when comparing generated implementation identities.
