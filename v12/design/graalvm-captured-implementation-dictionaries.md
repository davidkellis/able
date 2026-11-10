# Captured implementation dictionaries on GraalVM

Status: integrated and validated on 2026-11-07. All 1,528 JVM roots,
both complete Go modes and all 528 strict fixtures pass. All 36 selected warmed
native-Go rows qualify on compiler4/source5. Full v12/application acceptance
remains open. [Validation](../docs/graal-captured-implementation-dictionaries-2026-11-07.json)
and [timings](../docs/perf-baselines/2026-11-07-graal-captured-implementation-dictionaries.md).

## Problem and implementation

An opaque rank-one generic closure could retain its producer declaration and
mutable cells, but failed when an enclosing type parameter carried an interface
implementation selected in the producer. A valid private implementation was lost
at the later compiler process. The retained control printed `7/7` in the Go
references after the lexical-scope correction and raised a JVM CallError before
this implementation.

The compiler now serializes declaration-owned implementation proof graphs.
Each node retains its interface family, original implementation declaration and
source origin, logical target, semantic target/interface argument types, and exact
constituent proofs for a composite interface. Dependencies share nodes. Compiler
pointers never enter the protocol. Restoration checks the same declaration,
family, target and dependent evidence; consumer visibility cannot substitute an
unrelated implementation. A specialization identifier is preferred when it still
exists, with a unique exact declaration/target match required otherwise.

Semantic children receive their retained proofs before their enclosing nominal
type is materialized. This covers type arguments, array/Future elements, callable
arguments/results and inline union alternatives. Nominal templates that need
argument proofs require the original field declarations. The graph's types also
participate in the nominal/image snapshot, including types reachable only through
a proof. Every recorded type path and proof node must be consumed.

Composite interface dictionaries record their actual selected parts. The shared
composite constructor now accepts those verified choices; replay does not select
parts again in the consumer. Ordinary composite selection still uses that same
constructor after its normal visibility checks. There is no per-container rule.

Anonymous closures in methods need their original method provenance. A dynamic
snapshot stores method names separately, although source syntax groups them in
one methods block. The descriptor identifies the method and its overload
ordinal, then the closure's ordinal inside that declaration. The source origin
comes from the original method record. This also distinguishes overloaded free
factory declarations and preserves old closures across package replacement.

The metadata header is `ABLE-JVM-POLYMORPHIC-VALUES-6`. Proof-bearing generic
requests use version 5. Ordinary generic requests still use version 1. A proof in
an ordinary request, a proof version without its descriptor, preceding versions,
or incompatible runtime metadata is rejected explicitly. Compiler/runtime caches
must keep their existing compiler identity separation.

## Go reference alignment

The Go reference controls exposed an independent problem: generic constraints,
constructor constraints, dependent implementation resolution and bound-method
lookup could consult shared `currentPackage` rather than the executing lexical
environment. The affected tree-walker, bytecode and caller-prepared spawn paths
now pass an explicit environment/package. Generic constraint, method-set and
bound-method cache keys include that package. Calls do not temporarily mutate
shared package state. Six focused tests prime the producer cache and verify
that a consumer cannot reuse its private proof; the producer remains valid.

This correction does not make a private implementation public. The scope of a
call at the factory boundary still determines the implementations available for
its new constraints; an already captured proof retains its original meaning.
The first full-suite attempt reproduced a lost public `Extend` implementation
inside an iterator default method. Go still lacks full caller-proof transport
for those generic/default bodies. Preserve the existing public host scope only
when the interpreter has an empty host package; private implementations remain
excluded. Method-presence checks for constraints use that same fallback. The first
complete fixture attempt exposed a caller-supplied public Hash implementation
inside a persistent collection helper; that regression is also corrected.
Every affected conformance/dictionary cache records whether the host scope is active,
so a host-primed entry cannot authorize a later non-host import site.
Method/default bodies still lack general caller-private proof transport. The failing
run and the corrected focused run are retained. This preserves the pre-existing
host contract rather than completing the broader Go dictionary boundary.
Broader overload/import visibility paths remain subject to the separate audit.

## Coverage and limits

New JVM controls cover eleven capture/result shapes, dependent and nested
implementation constraints, composite parts, recursive nominal data, method
`self`, union targets, returned Error identity, multi-method blocks, overloaded
factories, replacement generations, a static producer with a real dynamic
consumer, unrelated consumer methods, caller preparation and Future memoization.
The shared exec fixture `13_47_captured_implementation_closures` exercises both
strict Go modes and JVM execution. Archive mutation controls retain the original
artifact and reject changed owner/declaration/target/family, missing/unused
nodes, unknown type paths, unanchored proof cycles and incompatible protocol
versions. Individually timed regression cases remain below one minute.

Unsupported proof shapes stay explicit. Inherited implementation layouts without
captured constituent parts and opaque proof placeholders are refused. A cycle
cannot serve as its own conformance anchor; anchored recursive implementation
proof graphs still need a separate algorithm and coverage. Definition values
have a separate target descriptor: proof-bearing targets are refused until that
boundary carries their evidence, rather than silently erasing it. Executable
implementations originating only in a foreign caller need their own source/image
transport. Generic method-value descriptors and runtime-only receiver
specialization remain separate work.

A retained, pre-existing failure also remains: a nongeneric dynamic function
returning an interface view can be read through a producer's typed interface
helper, but direct open `view.method()` lacks the general interface-member
capability adapter. Both Go modes pass the direct form; the preceding JVM also
fails it. Do not mistake the successful typed helper control for a fix to the
open-member boundary.
A stronger competing-implementation control passes both Go modes, but is blocked
before reaching the proof call: defining the dynamic consumer implementation
fails with `unknown interface Valued` after a dynamic interface import. The
preceding and current JVM both fail there. Keep this control unqualified until
the imported-interface boundary is implemented, then repeat the exact-choice
check with the consumer's competing implementation.

Void, nil, false, returned Error, raised exception, converted assignment results,
transparent unions, Future handles and caller-side spawn preparation retain their
existing contracts. General tasks continue to use virtual threads. No broader
void-union coercion, inferred/top-level propagation, nil/void Error, noncallable
field, or package-header policy is chosen here.

## Reproduction and next steps

Evidence workspace (resume in a fresh successor after sealing):
`/var/tmp/able-graal-captured-dictionaries-nmf2co4l`.
The preceding sealed checkpoint is recorded in its `parent.json`; do not modify
that workspace. `source5.json` freezes the integrated semantic inputs after the Go reference
corrections. Compiler/JVM/checker/parser/fixture/benchmark inputs match source1;
Go runtime and test inputs are validated again on source5.
`build-label-correction1.json` records a rejected mislabeled experimental build;
`compiler-experimental4`, not the mislabeled experimental3 binary, came from the
third experimental source. Rejected parse inputs, partial reference overlays and
all earlier attempts remain evidence. The final compiler4 and its empty-cache rebuild are byte-identical; see
`compiler-equivalence5.json`.

Run builds, tests, timings and audits serially with `v12/graal/run_bounded.py`:
3 GiB maximum, 2 GiB high watermark, zero swap, 128 tasks, 8 GiB host reserve.
Long coordinators use a separate small user service; heavy children get their
own verified scope. Never edit compiler inputs while a test can embed a compiler
from those files. Test groups use fresh processes, preserving every original
root, case and oracle. Normal background host activity is permitted.

The new captured-dictionary workload compares against standalone native Go
source whose closure calls the concrete counter operation directly. The Go reference calls the concrete operation through a captured function field.
The independent checksum is the wrapping sum `n(n-1)(n+1)/6`. The complete
refresh retains all 35 preceding workloads and the new dictionary row, all five
paired cohorts, 33,218,000 warmup values and 810,000 timed values. Independent
review verifies every checksum and timed JIT window. Full normative review and
representative concurrent/IO applications remain required after this selected
36-row qualification.
