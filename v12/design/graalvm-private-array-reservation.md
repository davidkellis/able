# Bounded private Array construction

Private primitive Array construction now reserves its ordinary final backing
capacity for a proven closed, counted fill. The Array must be fresh and unexposed;
the counter starts at zero, advances by one and compares with an initialized bound.
Only the actual native kernel push and scalar expressions qualify. Positive fills
whose backing fits 1 MiB allocate the same final doubling capacity up front and
publish into the original wrapper before later capture, aliasing, host calls or
spawn. Other counts, source overrides, earlier escape and effectful/unsupported
shapes retain their actual calls. Source arithmetic, failures and scheduler
backedges remain. This is a language Array/kernel rule; no nominal container or
application name appears in the optimization. General tasks use virtual threads.

The unchanged complete 65536-byte pipe application now averages 166042.044 ns
versus 199502.502 ns for the paired preceding compiler: 16.77% less elapsed time,
ratio 0.832281. Every paired cohort improves; the paired descriptive ratio
interval is [0.747482, 0.918986]. All ten measured JVM windows are JIT-clean and
have active regular level4 JVMCI guest entries. Independently written standalone
native Go averages 102482.882 ns. Able is 1.620193x native Go, still above <=1.02.
Every cohort, normal host activity and full checksums remain included. Launch,
installation and initial warmup stay excluded and separately recorded. No older
application or selected-row qualification transfers to this compiler.

Final source4 passes 154 selected JVM roots/176 subtests and
223 Go roots/66 subtests, without skips. Maximum roots are
25.57s and 4.39s. Both strict Go exec
harnesses pass all 548 fixtures in both modes (2192 explicit passes); 183 AST
fixtures per mode pass with the inherited warn policy explicitly selected.
JVM compatibility is 529/548; all preceding 547 fixture source/oracle/status
records remain unchanged. Nine raw compile errors and ten default unverified
diagnostic cases remain separate; all ten exact strict diagnostics pass. Scoped
vet, an identical selected-compiler rebuild, unchanged channel control graphs,
nine actual-checkout roots and the added fixture in both modes/harnesses pass.
The original wrapper retains precisely the same three inherited evidence/admission
failure labels. These are scoped checks, not a fresh full final-source unit suite
or exhaustive normative v12 acceptance.

Source1 exposes an uninitialized temporary on the JVM fallback edge; source2
initializes it on every path. Source3 adds the new cap/shape/failure controls and
shared fixture. Source4 changes only the scheduler test from a fallback fill to
an eligible 1000000-byte fill. Production/fixture inputs match the timed source3;
selected compiler3 retains its exact measured artifact. The old header-promotion
experiment remains separately withdrawn. No spec, parser/AST, canonical stdlib,
frozen workspace or archived stdlib implementation changes here.

Next: complete normative coverage, broader producer/consumer, open/interface and
foreign/redefinition graphs, and application-wide native-Go qualification. Fresh
JFR and a captured runtime argument-method replay identify construction, checksum,
host and polling contexts; sampled weights/BCIs do not establish elapsed costs or
machine-code hoisting. Quantify those paths before changing checks or budgets.
Preserve earlier withdrawn trials and host-copy ownership. The legacy Go input
borrow marker still needs removal/review or a real proof under section 16.2.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementations remain unchosen. Full v12 and the universal performance gate are
not established.

## Eligibility and semantic proof

This is a language Array-literal/kernel optimization, independent of source,
package, benchmark or nominal container names. The compiler has no workload key.
The old private header-promotion experiment remains separately withdrawn.

Eligibility is a complete top-level prefix of declarations only: initialized
native scalar values or fresh empty Array literals. Parameters may provide scalar
inputs; captured/imported producers and dynamic sources are excluded. No earlier
call, alias, closure, mutation, reference expression or dynamic scope can expose
the selected Array. Its binding is assigned only once in the entire function.
A later closure, alias, host call, return or spawn observes the original wrapper
only after publication. The counter is a declared zero, its condition is counter
< bound, and the two body statements are the actual selected kernel push of a
closed native scalar expression and counter + 1. Decrement/nonzero/other strides,
user/ambiguous push, references, unsafe prefixes, active cleanup and large local
budgets retain source lowering. Native scalar operators/conversions are emitted
normally, preserving failures and payloads; no callback or user effect can change
the counter/bound or expose the private value. Generic nominal dispatch is not
special-cased by a container name.

At runtime only a positive bound whose final backing fits 1 MiB can reserve.
This cap is measured in bytes across all native element widths, not elements.
Capacity is max(4, next power of two at least count), exactly the repeated-push
capacity from an empty Array. Counts <=0 keep zero capacity. All larger counts
invoke the actual original push on every source iteration, including its native
void or Able Unit completion. No old header-only optimization is used in the
fallback. Reserving moves allocation earlier; the bounded policy does not claim
identical host allocation-failure timing. The partial array has no source observer.

The guarded path appends into fresh typed storage and updates a local length.
It preserves each argument evaluation/coercion and the original condition,
counter update, backedge and scheduler instrumentation. Normal exit publishes
backing and length into the original wrapper before any later observer. No alias
can inspect a transient capacity or partial length. Scalar failures or cancellation
abandon an unexposed value; enclosing caller handlers observe the original failure.
Host copies, nil/void, Error identity, assignment results and Future contracts do
not change. General concurrency remains JVM virtual threads.

Tests cover exact small growth/capacity and both sides of the reservation cap,
multiple storage widths, warmed argument-specialized method cloning, later capture
and alias mutation, earlier escape, source push override, rescue prefix fallback,
native arithmetic failure and actual single-carrier peer progress on an eligible
1000000-byte fill. Shared fixtures run on both reference interpreters. Reaching
Program.class and its highestOneBit guard in the complete canonical pipe program
is checked before timing; 623 other classes match, and the only spawn helper delta
is the generated target method label. The benchmark is unchanged and times the
entire application against ordinary independently written native Go.

Source1 fails JVM verification because a temporary int local is not initialized
on the non-reserved edge. Source2 initializes it on all paths and passes all seven
initial roots. Source3 adds cap/shape/failure tests and a shared fixture, passing
nine roots. Source4 changes only the single-carrier test count from an ineligible
10000000 to an eligible 1000000, with identical production and fixture hashes.
The selected/timed compiler3 is built from source3; source4 provides final testing.
No failed or provisional result is relabeled as a final passing run.

An initial result-consolidation helper counted slash depth incorrectly for AST
fixture IDs. The raw tests already pass; the corrected summary explicitly matches
every one of the 183 module.json paths and retains the 54 scheduler child passes
in each mode. The failed consolidation and original helper summaries remain
separate. No source, expected output or test execution changes for this correction.

## Diagnostic limits and next work

Fresh diagnostic scope: the exact selected pipe JAR receives 80000 excluded
warmup calls and 40000 checksum-checked JFR calls on a virtual root. All 120000
results match 8189175. JFR records 2100 execution samples and 3211 native samples;
2060 execution and 259 native samples include the guest. Native waits stay separate.
The recording includes compilation/deoptimization events and is not qualification.
Allocation sample weights have high variance and may span warmup; they are not
exact byte accounting or a basis for an allocation-cost claim.

A separate Java-agent replay of the same JAR/input captures the actual runtime
ArgumentProfile class after 1024 checked calls. Its checksum loop is at BCI 844,
construction condition at BCI 352, and polling calls at 586/896. Of the 1068
execution samples whose leaf is Futures.poll, caller contexts are construction
989, the source append helper 49 and checksum 30. The emitted source budget is
already 1024: these samples do not imply polling on every element. Loop-head
bytecode and sampled frames also do not prove what Graal hoisted or its exact
cost. Retain the raw JFR, the captured class, class/JAR hashes and disassembly;
quantitative/native-code attribution is the next step before changing budgets.

## Resources and evidence

All expensive jobs use the original common serial runner: 3 GiB maximum,
2 GiB high, zero swap, 128 pids and 8 GiB host reserve. Across
88 pre-close reports, peak observed memory is 1.324 GiB;
no OOM is observed. 4 scopes lack final
event samples, with limits verified. The census excludes cleanup's own scope and
final publication/seal/audit. Owned cache/tmp cleanup removes
1340432384 allocated bytes; the separately observed
immediate filesystem-free delta is 13729792
bytes. All source snapshots, compilers, diagnostics, raw timing/JIT records and
initial failures remain. The final external audit verifies all 43600 preceding
sealed files unchanged.

Workspace: /var/tmp/able-graal-private-reserve-xzg77e90. Source4 pins 6073 inputs; 6071 match the actual repositories.
Selected compiler3 SHA-256: 42f964b2bd971c474870b783f278d344e1423d2f52ef9f7d6a5411fa3f2d9061.
Production identity: source4-production-identity.json. Timing:
qualification-pipe3/{primary.json,review3.json,effect3.json,graal-compiler-proof3.json}.
Audit pointer: /var/tmp/able-graal-private-reserve-xzg77e90/audit-location4.json.
