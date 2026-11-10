# Shared dynamic global locations

Section 6.10 allows extending an existing dynamic namespace. Previously,
`p.def("value := 7_i64")` followed by `p.def("fn read()->i64 {value}")`
failed JVM compilation with an unknown name. Retaining function/declaration
source was insufficient: replaying an initializer would reset state and copying
its value would break aliases and closures.

## Storage and declaration data

The version-2 declaration envelope adds global records containing binding name,
original source path, stable location key and resolved type description. The key
hashes the original declaration path and binding name. A later compiler process
seeds its scope from those records without evaluating or inferring the original
RHS. Stored type data preserves integer width/signedness, generic arguments,
nominal provenance, callable signatures, sums, arrays and generator families.
Types are restored through the shared nominal instantiation machinery. No
container name or benchmark name selects a special lowering rule.

`DynGlobals` owns namespace locations with native long, float, double and boolean
fields, plus reference locations. Each generated Program holds static final
references to its locations. Primitive operations use direct native field
reads/writes. A reference location initially publishes a constant MethodHandle
target through a MutableCallSite, allowing Graal to see stable object identity
and aliases. Its first rebinding updates that call site to an ordinary bound
field getter and calls syncAll; later reads and writes stay in the native field
model. This transition occurs once per location, avoiding repeated recompilation
for repeatedly reassigned globals. Every compiler reference store goes through
the write helper, so warmed old and new functions see rebinding. Field mutations
through the referenced object keep ordinary JVM semantics. Hot accesses require
no registry lookup, reflection, value serialization or primitive boxing.
Definedness guards preserve access-before-initialization diagnostics.
Ordinary field accesses follow §12.1.1's data-race-free requirement. Future joins
supply the synchronization in the cross-thread fixture.

A cold registry lookup validates the semantic contract and the actual reference
representation before linking. Nominal reuse still requires matching semantic
identity, complete class images and their dependency closure. The loader checks
the actual owner artifact, including transitively shared classes, and retains
the checked graph so related classes use the same loader identity. Generator
proofs include both the native iterator and its end marker. Captured interface
globals retain their original dictionaries when later implementations appear.

New nominal declarations can leave unused old global types unmaterialized.
Original stateful function targets remain installed and refer to their original
program, dictionaries and locations. New functions can use the same globals
without recreating those old functions. This does not implement unrestricted
runtime changes to global types: the current dynamic callable ABI remains typed.

## Initialization, publication and ownership

Program class initialization resolves locations but runs no Able initializer.
A thread-local, nestable transaction stages newly allocated locations. Runtime
initialization and callable linkage must succeed before those locations enter
the shared registry. Failed linkage is returned through the dynamic Error API,
including class-initialization LinkageErrors, and leaves the old targets and
snapshot usable. This does not undo IO or writes to previously existing objects.

The namespace retains original owner classes only for its live global keys.
Replacing a global removes that key from registry ownership and the owner map.
Already active programs keep their static final location references and continue
to work. Repeated definitions referencing the same globals do not retain every
compiler generation. Symbol publication remains at symbol granularity; broader
publication/race audits stay open.

The compiler now distinguishes missing globals from ordinary `=` initialization
when inferring a first top-level binding. It also seeds ready retained globals
when no current initializer is being inferred. That nil-initializer distinction
matters for mixed destructuring updates. The test that previously repeated
`counter := 0` now uses `counter = 0_i64`: §5.1 and both Go runtimes reject `:=`
without a new binding. The once-only effect count is unchanged.

## Validation and measured scope

Later dynamic definitions now share initialized global locations with earlier
functions. Native scalar cells and checked reference cells preserve mutations,
aliases, closures, captured interface dictionaries, Future visibility and
resumable generators. Initializers are not replayed. Failed initialization discards
new staged locations; replacing a global releases namespace ownership while
active functions retain their original locations. Initialization side effects
and writes to existing locations are not rolled back.

Full JVM short passes (625.088s, 2082 pass events).
Both full strict Go suites pass (286.049s treewalker,
273.776s bytecode; 3229 events each). The shared fixture checks
63 output lines. Eight exact programs agree across all three runtimes. Eight
accepted mutation controls build and fail. A separate ownership probe verifies
failed initialization, bounded owner retention and active old functions.
Scoped vet and byte-identical closed rebuilds pass. Compatibility is 430/463;
all preceding 462 sources, oracles and statuses remain unchanged. All 88 checksum
smokes pass with 211 pinned inputs, preserving all preceding 208. Short timings
are unranked.

The shared-global workload measures 0.554624x native Go, with a paired
descriptive 95% interval of 0.512866–0.599370. It meets the 1.02 limit in every cohort and the upper descriptive interval.
Quiet admission and whole-window monitoring pass; no JIT compilation or invalidation overlaps measured calls.
JVM warmup is 20000 calls per cohort; Go receives 100. All 100500 excluded warmup
and 1000 measured checks pass. The previous compiler cannot execute this workload
to a valid checksum and receives no speed score. No warmed qualification
transfers to the preceding 87 workloads.

New functions still cannot reconstruct a global's retired nominal declaration
after that type is redeclared; both Go runtimes succeed in the retained example.
Fully dynamic typing, value/type/callable interchange, relative namespace routing,
generic exports and broader nominal/proof publication remain open. Unannotated
dynamic-import String comparisons
also fail on this JVM and the preceding compiler; both Go runtimes pass. A local
String annotation works on all three runtimes. All 227
normative heading reviews remain unverified. The root runner retains three
historical spec-fingerprint failures. Full v12 and universal warmed 1.02x native
Go remain unmet.

The new Java invariant oracle deliberately corrupts a reference cell. Linkage
returns an Error before publishing the replacement, the original value/target
can be restored, and a later valid definition repairs the missing site. After
20000 calls, both old and new readers observe the first and all subsequent
reference rebindings. The
ownership oracle checks pending-slot cleanup, release after replacement and
continued access from old functions. Eight source mutations remove prior scope,
stable keys, ready-global seeding, checked owner graphs, representation checks,
transaction staging, registry release or reference-reader invalidation. Every accepted mutant builds and
fails its intended bounded probe. The first mutation harness accidentally left
an unused Go range variable; its build failure is retained and unaccepted.

Revision 1's original isolated measurement is a phase-clean failure at
1.390472x native Go (822391.704ns JVM, 591447.710ns Go per million updates).
All five cohorts miss; retain that result and its original source closure.
Assembly from the actual specialized body shows registry and definedness checks
already hoisted outside the loop. Initial-reference specialization exposes the
stable object aliases to Graal without relaxing checked arithmetic or mutation
semantics. A three-cohort experiment improved the loop but remains unranked.
The initial short timing and concurrent JIT diagnostic also remain unranked.
Revision 2 repeats the full JVM suite, conformance scan and all checksum smokes.
The Go reference binary and fixture inputs are unchanged, preserving both full
strict Go runs. The selected measurement admits a 60-second quiet interval, monitors host work,
alternates five independent JVM/native cohorts on CPU 0 and scans all nested JIT
XML nodes, including `tty`, with a 2ms clock margin. Excluded 20ms pauses isolate
harness setup/teardown from that margin. JVM warmup uses 20000 calls so each
process remains under the existing one-minute leaf limit. Native Go uses 100
warmups. No earlier workload inherits this compiler's performance qualification.

The retained nominal-generation example prints 7 twice on the JVM, returns a
compile Error for the new `fresh()` function after `Box` changes shape, then
prints 7 again through `old()`. Both Go runtimes print 7 four times. Keep this
failure visible while restoring old nominal generations for newly compiled code;
do not reinfer the global from a now different initializer or new type binding.
Fully dynamic type changes and compile-time callable globals also remain open.
An extra reference-closure program warms an old reader, rebinds through a stored
closure and subsequent definitions, and matches both Go runtimes. Its first
attempt used ambiguous unspaced `!=` syntax; the spaced repeat exposed a separate
pre-existing inference gap for an unannotated dynamic-import result in a String
comparison. Ordinary literal and parameter String comparisons compile; the
original broad failing-control assumption was rejected. A minimal `read() !=
"changed"` program with dynamically imported read fails on this compiler and
the preceding retained-declaration compiler while both Go runtimes print true.
Assigning read() to a local annotated String makes all four runs print true.
Those probes remain archived, outside the unchanged 463-fixture denominator.

The selected compiler and raw records are in
`/var/tmp/able-graal-dynamic-globals1`. Twenty-five selected source inputs and
eight documents link to the immutable retained-declaration checkpoint. The
source closure has 7191 inputs, all 1000 Go package inputs are accounted for,
and all 543 external runtime/stdlib inputs remain unchanged. The canonical
spec, parser/AST and Go runtimes are unchanged. Source files remain below 1000
lines. New local slots must be allocated during prescan, not emission; native
cell stores reuse the existing stack shuffle. Cold null Class arguments need
an explicit typed checkcast for assembler verification.
