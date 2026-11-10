# Producer-private Future signatures and required value contexts

## Contract and reproduced gaps

An imported interface default must call its producer's private helper even when
that helper takes or returns `Future T`. Section 12.2.3 preserves the handle
when the required type is Future; section 12.3 observes its memoized value only
when a payload value is required. Passing a pending handle must not wait for
its task, and an alias must keep cancellation, terminal status and payload identity.
The preceding sealed compiler rejects these signatures as unavailable producer
bindings. `baseline1` independently retains that rejection.

A focused test also exposed a pre-existing open-value assignment failure.
For an interface call returning a failed Future, `value: i64 := handle` could
return a type-pattern mismatch, followed by an undefined-variable diagnostic.
Section 12.3 requires the original task exception to be raised instead.
The unchanged `typed-interface-control2` source reproduces that failure on the
preceding compiler without any private helper. Simpler static/dynamic local
controls already behave correctly; the failure is specific to the open path.

## Implementation

Admit the existing native Future carrier during producer signature resolution.
Aliases still resolve in their original declaration environment. The shared
Future ABI records the complete payload graph, integer width/signedness,
canonical nominal identities and dictionary classes. Native call linkage checks
that graph and class ownership before installing a target. No alias-spelling,
container-name, interpreter or per-operation reflection path is introduced.

Function-value capture now checks Future payload owners as well as JVM method
types and semantic signature tags. An erased FutureTask descriptor and equal
class names do not prove that two loaders own the same nominal payload.
The consumer caller class supplies the existing ownership check. Weak owned
sites continue to allow retired importing loaders to be collected.

Simple open typed assignments now use the existing checked assignment converter.
That converter accepts a valid handle/union/interface alternative first, then
observes memoized Future layers when a payload is required. Task exceptions
escape unchanged; a genuine conversion miss still becomes an assignment failure.
An assigned Error remains a successful value of a suitable result union.
Destructuring and match patterns keep their separate matching path.

The producer still owns executable bodies, global cells and initialization.
Compatible replacement relinks fresh calls; saved functions keep their selected
versions. Parameter mismatch rejects before the body. Result mismatch follows
body execution. Capture checks reject an incompatible function before exposing
its facade; repair makes fresh capture/call sites usable again.

The single-carrier controls use real unbuffered channels. They prove that
passing/capturing a pending handle does not wait, that a private helper can
create an independent virtual-thread task, and that initialization runs once.
Coverage also includes cancellation, explicit versus implicit failure views,
void/nil/false, nested Futures, equivalent union orderings, returned Error payload
aliasing, nominal mutation and scalar payload replacement.

## Shared fixture and reference boundaries

Both preceding sealed Go CLI modes reject the valid Future receiver-style helper
expression `task.keep` with `Unknown future method 'keep'`. That positive case
remains in the JVM integration test. `reference-future-ufcs3/result.json` retains
an isolated producer-default reproduction, expected output, CLI hash and both
independent runtime failures. Static receiver syntax also meets a shared Go
checker rejection. Go runtime/checker sources are unchanged. The shared fixture uses an explicit closure
for that receiver-style reference gap; ordinary calls, saved function snapshots,
pending status, typed evaluation and compatible replacement remain checked.

The fixture requires the goroutine executor because it performs a real
rendezvous. Its task error is checked by its exact original message. Early
staged Go harness attempts found zero fixture cases and are invalid evidence;
the accepted lane runs in the actual checkout and counts every fixture.
The initial Go fixture failure, executor setup failure and missing String helper
import draft remain separate from accepted results. No previous fixture source
or oracle is weakened.

## Scope and remaining work

This connects explicit nongeneric producer-private Future signatures to existing
shared ABI machinery. It does not complete arbitrary nominal/union/array/function
parameters and results, inferred/generic/overloaded helpers, full executable and
static dependency graphs, unloaded sources or retained mixed generations.
The Go Future receiver-style helper gap and earlier Go alias/qualified-call
reference differences remain open. Direct canonical stdlib test discovery and
three inherited wrapper fingerprint/admission failures remain separate.

General void-containing union coercion, inferred/top-level propagation and user
implementations of Error for nil/void are unchanged design questions. Actual
void versus nil, def/set completion, indexed-assignment results, returned versus
raised failures, host boundaries and caller-side spawn preparation retain their
contracts. General tasks use independent JDK virtual threads.

Full v12 normative acceptance and application-wide warmed elapsed time at most
1.02 times equivalent handwritten native Go remain incomplete. Earlier buffered,
rendezvous and pipe measurements retain their compiler/workload scopes. A narrow
control replay cannot qualify the remaining applications or isolate the cost
of Future helper calls.

## Validation and measured limits

225 fresh selected JVM roots pass, with 243 subtest passes, no skips and a
22.13s longest root. All ten new roots also pass from the actual checkout.
Both Go modes pass all 539 strict execution/parity fixtures. Fresh single-run
JVM compatibility is 520/539; every preceding source, oracle and status is
unchanged. All ten exact strict diagnostics pass. The three inherited wrapper
fingerprint/admission failures remain separate.

The unchanged scalar alias control qualifies at 0.712075x handwritten native Go.
The new unannotated Future handoff/counter workload measures 1.646567x at 100000
iterations and does not qualify; one of five timed windows also contains
scheduler compilation. Its first million-iteration attempt timed out during
warmup and remains unqualified. The smaller replay uses identical source bytes.
All recorded warmup and sample checksums pass. Three application checksum/class
controls are unranked; only nine shared runtime class instances change among
1340. These controls do not refresh earlier application timing scopes.

All 322 recorded jobs verify the 3 GiB limit, zero swap and 8 GiB host reserve.
Peak observed usage is 1321725952 bytes; no OOM is observed, with 69 short scopes
ending before an event sample. Owned Go cache cleanup removes 898953216
allocated bytes; the immediate filesystem-free counter does not increase.
All 6837 files in the preceding sealed workspace verify unchanged.

Workspace: `/var/tmp/able-graal-producer-future-pu645gj4`.
Selected `source4.json` contains 6006 inputs (6004 mapped to the actual sources),
compiler `compiler3` SHA `09b75a1bc5a389496136c17e133beca1107ff66682e53787f4b4fc54f8d3a59e`.
Accepted code/test inputs in `stage3` are byte-identical to validated source3;
source4 adds only the three benchmark inputs and rebuilds the same compiler.
Rejected source1/stage and source2/stage2 remain intact. A rejected conversion
draft reached nested matching; the accepted nested matcher is byte-identical
to the predecessor. Resume performance work in a fresh bounded workspace.

Validation: `../docs/graal-producer-future-signatures-2026-11-07.json`.
Timings: `../docs/perf-baselines/2026-11-07-graal-producer-future-signatures.md`.
