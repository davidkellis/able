# Open interface members on GraalVM

Status: integrated and validated on 2026-11-07. All 1,535 JVM roots
(3,729 leaves, 2 unchanged skips; max 14.45s) pass.
All 529 strict Go exec/parity fixtures pass in both modes. The unchanged Go unit
and frontend input closures retain their preceding complete results.
All 37 selected warmed native-Go rows qualify. Full normative v12 and
representative application/native-Go acceptance remain open.
[Validation](../docs/graal-open-interface-members-2026-11-07.json) and
[timings](../docs/perf-baselines/2026-11-07-graal-open-interface-members.md).

## Problem and implementation

A runtime-defined function could return an interface view containing its
producer's private implementation, yet a later `view.value()` raised
`missing field value`. Passing that view to a typed producer helper worked.
Both Go interpreters returned the expected 7 for the direct call. The
original failing source and preceding compiler result remain retained.

Semantic interface values now carry a producer-owned member capability. Its
inventory comes from the interface's resolved slots, including inherited and
composite slots and fully bound interface arguments. Static-only methods and
uninstantiated generic methods remain excluded. The existing shared Error
capability is unchanged.

Member access binds the original interface view held by the semantic value.
It does not extract the concrete payload to select another implementation.
The generated bound function reuses ordinary partial-call lowering and the
existing checked callable, optional-argument and spawn-preparation adapters.
Calls invoke the captured interface slot with native JVM parameters/results;
no old interpreter or hot reflective call is introduced. Exact `Self`
results retain that view's interface and dictionary. Nominal data and
containers still use shared translation rules.

The member inventory contributes to the capability cache key. Recursive
result types reuse the existing reserved semantic class. No new wire version
is required: metadata remains polymorphic version 6 and proof request version
5, and the pre-existing ValueView member contract is used. Artifacts built by
this compiler receive the new capability; preceding artifacts retain their
own recorded capabilities and limitations.

## Coverage

Focused controls exercise private dictionaries, saved methods, mutation and
receiver snapshots, defaults, exact Self returns, nullable-tail omission, safe
calls, caller-prepared tasks, memoization, arity/type failures, missing members,
parameterized/inherited/composite interfaces, static-only rejection, transparent
void/nil/false/Error results, Error payload identity and producer replacement.
A shared exec fixture adds direct, bound, default and Self methods, mutable
aliases, optional arguments, tasks and old-generation values to both strict Go
fixture harnesses. The source inventory and prior fixture oracles are preserved.

The new runtime-defined counter workload compares open interface calls against
handwritten standalone native Go calling the equivalent concrete method. Go
source is built directly with native go build. The independent oracle is the
wrapping sum n(n-1)(n+1)/6. Initial source compilation, JIT warmup and timed
execution are recorded separately. The previous 36 selected rows remain in the
refresh; their preceding measurements retain their compiler identities.

## Remaining work

Dynamic imported interface declarations still fail before a consumer can
define a competing implementation. The retained source continues to fail with
unknown interface Valued on the preceding and current JVMs; both recorded Go
runs print 7/900/11. This member capability does not resolve that declaration
boundary or establish the stronger competing-implementation proof scenario.

The next declaration change must supply imported interface evidence before
implementation headers are collected. The current subprocess receives retained
local declarations and generic-request nominal records; top-level dynimport
bindings are established later during scanning. Preserve the producer's family,
source origin, interface arguments, defaults and declaration scope when seeding
that evidence. A same-spelled local interface is not an equivalent replacement.
Use parser-owned import discovery and the existing source/image transport rather
than lexing Able source in Java. Keep imports late-bound and privacy checks intact.

Generic open interface method values need their own producer-owned scheme.
Inherited/anchored recursive and definition-target proofs, foreign caller-only
executable implementations and runtime-only receiver specialization remain
explicit. Complete the wider callable-pool/visibility audit and representative
concurrent/IO applications before claiming full acceptance. General tasks
continue to use virtual threads; pure bounded task elision retains its existing
proof requirements.

The wider void-union coercion, inferred/top-level propagation, nil/void Error,
noncallable-field and qualified dynamic package-header questions are unchanged.

## Reproduction

Workspace: /var/tmp/able-graal-open-interface-ouwpjhgk. The preceding checkpoint
is recorded in parent.json and remains sealed/read-only. source1.json freezes
5947 semantic inputs; compiler1 and the empty-cache compiler-cold1 match.
All heavy jobs run serially through run_bounded.py with verified 3 GiB maximum,
2 GiB high watermark, zero swap, 128 tasks and 8 GiB host reserve. Long
coordinators use separate small user services. No compiler inputs are edited
while validation or timings run. Resume in a fresh workspace after sealing.

The complete JVM inventory runs through one prebuilt test binary and test2json
in fresh processes for every retained shard. This removes repeated go test
launcher work while preserving every original test root, subcase and oracle.
The affected shared fixture harnesses run freshly in both strict Go modes;
unchanged Go unit/frontend results retain explicit source-identity provenance.
