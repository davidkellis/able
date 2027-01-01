# Dynamic nominal comparison values

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Sections 6.3.1–6.3.3 and 14.1.5 require declared equality and ordering protocols
for nominal comparisons. Section 6.10 permits a value whose type becomes known
at runtime. The preceding open helper only compared primitive leaves. Unknown
nominal receivers now publish comparison capabilities through their existing
producer-owned semantic ValueView. The AST, parser, spec, Go runtimes and
canonical stdlib are unchanged.

## Native contracts

Inventory reads already materialized, visible protocol evidence. Eq takes
priority over PartialEq; Ord takes priority over PartialOrd. A same-named
inherent method or unselected named implementation grants no implicit proof.
Packing does not instantiate unrelated generic proofs. The current bridge
supports one concrete RHS contract per operation; runtime overload selection
and erased interface receivers remain open.

The dispatcher returns integer 0/1 for a boolean answer and 2 for no applicable
comparison. Its native helper reuses ordinary callable argument conversion and
invokes the selected protocol. Equality requires bool; != negates that result.
Ordering uses the declared Less and Greater union tags, including permutations
of their declaration order. There is no dependency on fixed numeric tags or a
particular user/container name, and no boxed boolean result packet on this path.
Failures cross the ordinary kernel operation boundary; returned Errors remain
values and raised Errors retain rescue behavior.

Operands evaluate once in source order. The receiver requests its value view
before evaluating the RHS. The RHS remains raw until the selected native
contract determines whether to observe it or retain a Future handle. Primitive
leaves observe it before comparison. Pure unsuffixed integer markers adopt the
numeric operand's type, with default i32 when there is no numeric context.
Stored and explicitly suffixed values do not acquire contextual narrowing.
Tests cover u8 bounds, u128 maximum values, large i64 literals and f32 rounding.

Passing a statically known Future through the internal open-value carrier used
to observe it immediately. emitExpectedRaw now preserves a handle for both a
Future destination and the semantic carrier. This general boundary fix also
preserves the indexed-getter Error short circuit when the RHS is a blocked
typed Future. The selected operation remains responsible for observation.

Optional/result presence tests against nil retain their existing outcome
semantics. A plain nominal receiver can invoke an explicit nil RHS contract;
an inapplicable contract leaves the intrinsic nil test available. This does not
establish every interaction among outcomes, heterogeneous contracts and Futures.

## Verification

Nine focused programs cover six comparison operators, protocol priority,
inherited generic-field evidence, alias mutation, contextual literals, explicit
argument checks, nil contracts/presence, blocked Futures, Error identity and
recovery. Primitive controls cover NaN, signed zero, Unicode scalar ordering,
mixed signed/unsigned wide integers and nil. All use JVM verification. Root
class payloads match those from an independent cold compiler on these nine
programs; dynamic units still use the selected compiler. The cold compiler
binary differs, so cold dynamic compilation reproducibility is not established.

Three exact programs agree across all three runtimes. The 36-line shared fixture
combines stronger protocol priority, primitive controls and inherited generic
fields under one producer protocol namespace. Other exact probes retain Go
differences in heterogeneous protocol selection, argument/literal checking,
Future views, explicit nil contracts, proof checks and diagnostic recovery.
No reference oracle is weakened to conceal these differences.

Nine built mutations remove inventory, reverse dispatch, break !=, swap Ordering
tags, erase literal context, observe raw RHS values, observe typed Future
transport, bypass outcome presence, or reverse strong/weak protocol priority.
Each fails its intended probe. An initial Ordering mutation did not compile
because it left a local unused; that attempt is retained and excluded. A replay
generator initially copied Go interpolation-concatenation syntax into Able;
corrected exact sources and outputs are retained separately. An initial Future
probe involving protocol redefinition timed out; captured dictionary and
replacement lifetimes outside the exercised contract remain open. Source the task
environment before every reference probe, and isolate standalone programs in
separate directories so the Go module loader cannot load duplicate mains.

## Performance and remaining work

The new benchmark replaces a nominal producer's comparison limit before warmup.
A dynamic consumer counts results of its PartialOrd operation. Native Go uses
an ordinary inlinable pointer factory and concrete method with the same count
guard and loop. It has no artificial reflection, dynamic dispatch, boxing or
noinline directive. The independent oracle is max(0,n-500001); twelve boundary
counts include both sides of the replaced limit. The preceding compiler fails
the correctness comparison and earns no timing score.

The indexed-update control is remeasured on this compiler; other workloads keep
their original compiler scope. All 96 short checksum runs and the pilot remain
unranked. A copied oracle description was corrected in source revision 2; its
executable benchmark and compiler inputs did not change. The new source overlay
rebuilds the identical selected compiler. Keep overflow checks and observable
mutation order when addressing the indexed loop's native Go performance gap.

Runtime-dependent overloads, first-use generic proofs, unknown member calls,
generic exports, retired nominal generations, relative namespaces, general
simple indexed writes and broad dynamic typing remain open. The proposed
dynamic-only simple-write conversion-order exception is still pending, and
no such semantic change is made here. All 227 normative heading reviews remain
unverified. Full v12 and universal warmed speed are not established.

The evidence root is /var/tmp/able-graal-dynamic-comparisons1, layered on the
immutable dynamic-operator-values manifest. Retain failed probes, unranked
measurements and all preceding layers. Continue with runtime overloads or
unknown member invocation, while preserving the checked mutation-loop miss.
See the [dated evidence](../docs/perf-baselines/2026-11-01-graal-dynamic-comparison-values.md).
