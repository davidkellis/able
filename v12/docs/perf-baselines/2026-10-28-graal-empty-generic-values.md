# Empty generic structs and named generic function values — 2026-10-28

Compatibility is 368/409 with the current frozen canonical library and 355/409 with
the older library, preserving all 407 preceding inputs and every preceding pass. No
fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The latest accepted preceding window remains 50/57,
with seven misses. Current 58-workload performance is unverified. Full v12 and
universal warmed execution within 1.02 times native Go remain unmet.

Compiler: /var/tmp/ablegraal-v12-empty-generic-final
SHA-256: a530244807e39bf0cb7c29aa6945bc0ea10ae511bf2c29be005ee01b92f076c7
Reference: /var/tmp/able-graal-empty-generic-go-ref
SHA-256: 6dcd16ab2049b42333e8ae1807219a630f0f7395adf51bbc60fb8bf772dc9797

## Language changes

Generic singleton declarations now use the shared nominal template pipeline.
Phantom type arguments, bounds, aliases, inherent methods and interface evidence
remain part of nominal identity even when there are no fields. Malformed
singleton ASTs with fields are rejected. No type-name or container fast path
is added, and the canonical AST/grammar and normative spec text are unchanged.

A single generic named declaration can be held without a monomorphic callable
annotation. It reuses polymorphic closure families, per-use binding and typed
JVM bridges. Reassignment, differently named binders, concrete callable
projection, contextual results, inferred returns and direct-call coexistence
have coverage. Imported aliases and qualified exports preserve the declaration
home; private caller dictionaries remain distinct in either first-use order.
Original function metadata remains authoritative; a synthetic lambda view is
used only to register the existing callable scheme.

The declaration cache uses semantic home, declaration base and substituted
self/evidence identities. The separate JVM helper name avoids collision with
the direct generic specialization. Named references allocate the ordinary
immutable callable carrier; results and mutable global state are never cached.
Captured named generic functions and general unbound method values remain open.

[Design and next steps](../../design/graalvm-empty-generic-values.md).

## Validation and remaining gaps

Final JVM short/focused, both full strict Go interpreter packages, checker and
vet pass. Both new shared fixtures pass the checked Go CLIs and JVM execution
with -Xverify:all. All 1,093 official Unicode cases pass all three modes. The
root repository wrapper still fails its historical performance-ledger assertion
(expected current, observed invalidated). It is not a successful full root gate.

The new shared fixtures cover phantom identity, type-alias annotations,
inherent/interface methods, generic value aliases, reassignment, concrete
projection and direct calls. The JVM additionally supports the alias constructor
probe; both checked Go runtimes reject that original probe at runtime, so it is
preserved separately and is not reported as checked parity.

The canonical test-library fixture advances beyond BeEmptyArrayMatcher Item,
then stops at assertions_to: an imported unbound generic inherent method used
as a value. A minimal Box.extract value alias prints 7/word in both checked Go modes
and fails JVM compilation at the alias, confirming the general next gap.
This work does not complete the testing-library surface. General
dynamic/nominal ABI, erased evidence, contextual/eval and other host/async
lowering gaps and the 227-heading normative review remain open. The final heading
inventory has 48 headings without a mapped fixture and 49
without a passing fixture; a passing fixture mapping is not normative review.

Exploration also retains rejected union-overload and non-void-main probes.
Both reference modes reject the former; the latter violates the required main
signature. The valid propagation variant already passes the frozen JVM.
Neither exploration is represented as a new compiler fix. An Add-bound benchmark
setup was rejected by all runtimes for missing primitive interface evidence;
the retained workload isolates named generic values without that unrelated
constraint. Failed declaration-cache keys, class-format diagnostics, an initial
wrong-directory Go invocation and a superseded cached suite are retained.

## Timing and rejected optimization

No fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The latest accepted preceding window remains 50/57,
with seven misses. Current 58-workload performance is unverified.

The preceding 57 sources, native controls, adapters, frozen libraries and sample
budgets are unchanged; all 124 preceding benchmark source/control hashes match.
A 58th workload exercises two differently bound generic
entries, reassignment and runtime compilation. Its native Go control uses
ordinary generic functions and optimizable branches. Independent closed-form
checksums validate every excluded warmup and timed record. No old workload is
removed, simplified or rescored to make the new feature pass.

A diagnostic five-cohort A/B trial compared the retained compiler with an
immutable singleton-callable cache. Retained mean: 0.785140 ms;
trial: 0.792463 ms; native Go:
0.392735 ms. Trial/retained:
1.00932632; retained/Go: 1.99915792.
All 3,000 warmup and 1,500 timed checksums match. The trial provides no warmed
improvement and is rejected. These are diagnostic timings without quiet-host
admission; they do not establish performance acceptance.

JFR sampled allocations from the retained artifact include named callable
carriers. Samples span installation, warmup and measured execution; their weights
are not exact per-operation or steady-only allocation counts. No allocation
speedup is claimed. The rejected binary, source overlay, all cohorts, emitted
JARs, raw runtime directories and JFR records are retained.

Full acceptance admission requires 60 continuously idle seconds, bounded by
120 seconds, followed by observation of unrelated builds/tests throughout the
whole 58-workload window. Unavailable or contaminated windows are retained
without promotion. Source capture and reconstruction run afterward. The adjacent
manifest binds final/rejected compiler reconstruction, reference reconstruction,
source/dependency layers and successful/failed evidence to their hashes.
