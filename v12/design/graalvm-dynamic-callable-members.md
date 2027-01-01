# Dynamic callable members

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Sections 7.4.3 and 9.4 give a stored callable field priority over the callable
pool. Section 6.10 permits the receiver's type to become known at runtime.
The preceding compiler read such fields into local variables and invoked those
locals, but rejected direct object.callback(args) syntax. The parser, AST,
canonical stdlib and spec are unchanged.

## General native lowering

An open member call reads the field through the existing nominal projection,
then uses the existing producer-owned callable bridge. The receiver and callee
snapshot are each evaluated once before argument effects. The producer's
contract supplies arity, prefix application, omitted trailing nullable
arguments, checked conversion, and declared result packing. The implementation
supports native functions/closures and values with Apply evidence, including
generic fields and positional callable members. A non-callable or absent field
fails through the normal runtime Error boundary.

Known UFCS names must not preempt an unknown receiver's field during either
partial-call planning or bound-member planning. These planning paths now defer
to field projection. Tests include conflicting local generic UFCS names and
verify that direct calls, stored reads and prefix applications retain the
actual callable. When a compatible native UFCS target is already in scope, a missing stored
field uses the ordinary matcher and native invocation/partial plan. General
runtime-concrete method sets and overload choices remain open.

A dynamic import used directly as a member receiver previously inherited the
default i64 result lane. Both inference and emission now request its semantic
value, preserving the producer's actual return type before field access.
Static field/callable resolution keeps its ordinary compiled path. There is no
branch for a named user or stdlib container.

OpenCalls links a typed, arity-specific native target on the cold path. Its
bounded polymorphic cache uses the producer ValueView identity. Stable calls
use the exact typed bridge and its ordinary conversions; reflective lookup and
argument-array collection remain cold-link work. The JIT can inline the stable
field projection, bridge and native function together.

## Safe calls and Futures

An open safe-call plan observes its receiver before testing its actual nil
alternative. Nil returns immediately, skipping both field lookup and every
argument. Non-nil receivers reuse ordinary field/callable lowering. The result
retains the semantic outcome marker, including when a native callback returns
a Future handle. If a known UFCS contract accepts the raw receiver, the stored
field probe does not force a Future value view. This preserves a UFCS body that
releases the Future itself, for both ordinary and safe member syntax. Branch-local staging state does not leak across loop joins;
tests exercise calls under a live numeric stack prefix and inside loops.

A Future receiver is observed before field lookup and arguments; failure thus
prevents argument effects. The callee snapshot and its arguments remain raw
until the invocation contract supplies their expected views. Tests use blocked
Future arguments that a later argument or the callback releases, a Future
callable released by its argument, and an optional Future result passed to a
native callable field with an explicit Future context.

A separate boundary remains incomplete: DynValueArguments only projects its
supported scalar shapes for late-bound named function inputs. A ?Future i64
argument fails with an incompatible-shape Error on the preceding and selected
JVM compilers; both Go runtimes print pending and 7. The exact source and all
four runs are retained in nullable-future-probe2.json. Native callable-field
bridges use their existing richer producer conversion and pass this shape.
The failed broader boundary is not counted as implemented.

## Evidence and reference differences

Fourteen focused programs cover snapshots, UFCS collisions, native callable
signatures, prefix/nullable/void/Apply results, safe chains, numeric literal and
argument checks, field lookup/Error order, Future views, retained targets,
loop joins and generic positional fields. All pass with JVM verification. Root
class payloads match an independent cold compiler on all fourteen programs;
dynamic units still use the selected compiler. The cold compiler binary differs,
so this does not establish cold dynamic-compilation reproducibility.

Seven exact programs agree across all three runtimes. Their shared 40-line fixture
uses separate dynamic namespaces and the goroutine executor. Other probes
retain Go narrowing/range, raised diagnostic recovery, Future argument/callee/
receiver and bytecode positional-call differences. Early signature probes also
printed void/floats using different nonnormative representations; the common
void test now asserts the unit result rather than its formatting.

Nine built mutations disable member routing, restore a guessed direct-result
lane, reverse stored-field priority, remove the UFCS fallback, reverse the nil
branch, repeat the receiver, observe a Future callee before arguments, erase
literal context, or force a safe UFCS Future receiver into its value view.
Each fails its intended probe. Removing only the safe outcome marker did not
change its selected probe; that mutation is retained and excluded. Initial
failed probes retain the direct-result inference failure, an unannotated Future
binding's value view, and the unsupported late-bound nullable Future input.

An additional generic-union UFCS probe preserves 4 and 5 on the preceding
and selected compilers. Its first unspaced generic-union declaration was
rejected by the parser on both compilers; the spaced form succeeds. Both
sources/results remain retained for parser review. No parser change is made.

The existing overloaded-interface fixture is not a reason to implement interface
method overloads: §7.7 expressly requires one signature per interface method
name. Its original source/oracle/status are preserved. Check nonparticipating
surfaces against the normative spec before treating a legacy positive fixture
as a compiler feature request.

## Performance and remaining work

The new workload replaces a factory's callable from an offset of 3 to 7 before
warmup. A dynamic consumer repeatedly calls the returned object's callable
field. Native Go uses an ordinary inlinable pointer factory and a function-valued
struct field with equivalent callback work. There is no artificial reflection,
boxing, dispatch wrapper or noinline directive. The independent checksum is
n*(n-1)//2+7*n, checked at eight boundary counts. The preceding compiler cannot
execute the direct member-call workload to its checksum and receives no score.

The indexed-update control is remeasured on this compiler; every other workload
retains its original compiler scope. All 97 short checksum runs and all three pilots
remain unranked. Keep checked overflow and observable mutation order when
addressing the indexed loop's native Go speed gap.

General unknown method resolution, dynamic overloads, first-use generic
proofs, general simple writes, generic exports, retired nominal generations,
namespace routing and broader dynamic typing remain open. The proposed dynamic
simple-write conversion-order exception is still pending and is unchanged.
All 227 normative heading reviews remain unverified. Full v12 conformance and
universal warmed speed are not established.

Revision 1 passed its then-current full suites and checksum sweep, but an
additional probe exposed a regression: a generic UFCS call on an object without
a field of that name previously printed 4, 5 and 6, while the candidate raised
missing-field Error. Its pending timing runner was stopped before any timing
qualification. Preserve that rejected source, complete validation and failing
probe. Revision 2 restores native missing-field UFCS fallback and adds two
regressions, including raw Future handles. Both full Go suites, the JVM suite,
corpus and all 97 checksum runs are repeated on revision 2. ufcs-probe1.json
retains the rejection; ufcs-probe2.json verifies restored behavior.

The evidence root is /var/tmp/able-graal-dynamic-member-calls1, layered on the
immutable dynamic-comparison-values manifest. Retain failed probes, ineffective
controls and all preceding layers. Continue with producer-owned native argument
decoders for late-bound named functions or complete unknown method resolution.
See the [dated evidence](../docs/perf-baselines/2026-11-01-graal-dynamic-callable-members.md).
