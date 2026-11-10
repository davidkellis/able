# Retired nominal global storage

Dynamic package extension must preserve the referenced values and locations
already created in that namespace (§§5.0 and 6.10). Replacing the name `Box`
does not reconstruct an existing Box object, replay its initializer, or discard
its aliases. Previously old functions kept working, but a fresh function reading
that object failed because its original nominal declaration was unavailable.

## Declaration and storage identity

Runtime-defined struct carriers now include declaration provenance in their JVM
names. Retained declarations keep their original name; a replacement receives
a distinct one. Two generations can consequently coexist in a new compilation.
The logical foreign identity remains declaration plus complete type arguments.
No container name or workload name selects this behavior.

The version-3 declaration envelope adds resolved nominal storage graphs (`N`)
and declaration-owned carrier prefixes (`P`). The preceding version-2 envelope
remains readable. Java validates the cold envelope and passes it to the ordinary
compiler; it never parses Able source. Primitive types, type arguments, fields,
callable signatures and nested outcomes continue to use the existing semantic
type descriptions.

Only storage graphs reachable from live globals are retained. Graph traversal
reserves a node before following recursive fields. Current declarations retain
their published carrier prefix even when no global uses the type. Replacing a
declaration drops its prefix record; a still-live object graph retains the old
storage description independently. This does not accumulate every namespace
generation.

Restoration reserves the old layout before resolving its fields, then uses the
ordinary nominal emitter, codecs and loader. The existing complete class-image,
dependency-graph, logical identity and native location representation checks
remain mandatory. Known native globals use their original locations and objects;
no reflective field access or registry lookup is added to the hot loop.
Initializers and active functions keep their existing publication lifetimes.

Source-backed packages initially have their original carrier names. Those names
must survive extensions, including generic types that appear only in function
signatures. Recording only globals is insufficient: a returned object can remain
live in a caller even when the package has no globals. Dedicated controls check
both forms and observe mutation through aliases after extension.

## Scope and remaining work

Checked cases cover named, positional, nested, generic and recursive struct
storage, Arrays/callables/Futures containing those types, shared aliases, repeated
replacement, source-backed carriers and failed initialization. Restoration does
not recover arbitrary retired method bodies, constraint dictionaries, Error
implementations, interfaces or named union definitions. A retired Error carrier
requiring its original executable methods is rejected explicitly. General
runtime changes to a global's type, dynamic overload/generic selection and
namespace interchange remain open.

These storage descriptions do not grant conformance evidence or make different
nominal generations interchangeable. Generic field proof transport still needs
the broader captured-dictionary work. Full v12 conformance remains unestablished.

## Validation process

The original retained-generation program is preserved byte for byte. The parent
prints 7 twice, reports a compile Error for a fresh reader, then prints 7 again.
The selected path prints 7 four times. A new shared fixture checks 26 lines;
the six exact programs agree with both Go modes. Separate controls cover
source-backed packages, metadata roundtrip/pruning, original carrier retention
and failed publication. One direct dynamic field consumer is already outside
the supported open-result boundary; its failed draft remains recorded.

The first frozen revision exposed a source-backed generic carrier regression.
An intermediate fix preserved globals but did not record declarations unused by
globals. The final revision records current declaration prefixes independently.
Obsolete full-suite runs were stopped by identifying only this checkpoint's
owned processes; partial logs and all frozen revisions remain available.
The next monolithic run hit Go's default ten-minute package timeout, with no
individual test failure. The final complete suite uses four balanced batches
and an explicit package timeout. Its checked root inventory prevents omissions;
the individual leaf limit remains one minute. Keep package and leaf budgets
separate when planning large suites.

The source-backed factory example agrees with both Go modes. Two source-backed
global examples instead produce `Undefined variable 'item'` in both Go modes;
calling an original source function first does not repair the fresh function's
scope. Both original and preloaded variants are retained. The JVM executes their
specified shared-location behavior; these reference differences do not alter
the common fixture's independent expected values.

Four mutations are built: dropping nominal archive transport, removing distinct
generation names, omitting source-backed prefix publication, and retaining
unreachable storage graphs. Positive controls execute on the selected compiler;
each mutant fails the required behavior. Historical fixture expectations,
benchmark inputs and specification fingerprints are preserved.

The native comparison uses ordinary generic Go records, shared pointers and
inlinable operations. The new dynamic workload replaces the type name, then
compiles a reduction over the old global aliases. Its independent checksum is
`n*(n-1)/2+7*n`. Initial compilation and warmup are excluded and recorded.
Normal background activity is permitted by the maintainer; paired cohorts,
checksums and recursive JIT phase review remain required. A normal-host result
is not a quiet-host certification. Other workloads retain their original
compiler identities.

Final results and exact remaining gates belong in
`../docs/perf-baselines/2026-11-02-graal-retired-nominals.md`.
Raw sources, frozen overlays, compiler binaries, tests and timing records live
in `/var/tmp/able-graal-retired-nominals1`.
