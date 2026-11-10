# Dynamic 128-bit integer calls

Typed dynamic calls now carry i128/u128 arguments and results using the
existing immutable two-word `WideInteger` primitive representation. The same
boundary supports direct formatting, interpolation and discard. This extends
the preceding long-carried scalar boundary; it does not complete full v12 or
general dynamically typed values.

## Declaration evidence and conversion

Every exported signature containing a wide primitive now has explicit Able
ABI metadata. The physical carrier is shared between i128 and u128, so its
Java class cannot establish signedness. Call-site tags remain distinct and
linking validates both semantic signatures against their physical carriers.
Missing/ambiguous carrier evidence cannot impersonate a wide language type.

Safe integer widening uses the compiler's existing type-range rule. When a
long-carried argument enters a wide parameter, the cold linker binds the
source signedness to `WideInteger.fromLong` and installs a MethodHandle
argument filter. A long-carried result may similarly widen into an expected
wide result through a return filter. Signed i64 sign-extends; unsigned u64
zero-extends, preserving values above the signed range. Equal-width signedness
changes, narrowing and character/integer changes remain boundary errors even
when an individual value would fit.

Only the validated value conversion executes on a successful widened call.
Exact wide calls pass the existing immutable carrier directly. This introduces
no hot metadata parsing, reflective invocation, argument vector or interpreter
dispatch. Widening constructs the same carrier as static widening; allocation
elimination remains a JIT optimization to measure, not an ABI guarantee.

Formatting binds the existing i128/u128 formatter with the actual declared
signedness. Discard preserves effects and shares argument validation. Symbol
replacement still publishes the target and declaration together under the
symbol lock, followed by MutableCallSite retargeting and syncAll. Existing
runtime loader sharing keeps WideInteger identity across dynamic compilations.
No new nominal/container lowering rule or host extern type mapping is added.

## Coverage and reference checks

Tests cover both signed 128-bit limits, the unsigned maximum, typed
arguments/results, formatting, interpolation, discard, widening in both
directions across the call boundary, and nested dynamic-to-dynamic calls.
Rejection tests retain small-value narrowing and signedness mismatches,
character rejection, and once-only argument effects before failed invocation.
Same-carrier redefinition alternates signed/unsigned functions and recovers.

The existing cross-thread publication oracle adds i128/u128 definitions and
typed handles, including valid long-to-wide result widening. It retains its
exact 40,000 void-effect count, earlier scalar phases and unsafe conversions.
The former unsupported-wide compile assertion now covers unsupported Array
and nominal arguments; wide primitives have positive and negative runtime tests.
No assertion is removed without a replacement for its semantic obligation.

Both checked Go modes and the checked JVM CLI produce the same wide-limit,
widening and nested-call outputs on identical source examples. No Go runtime,
parser, AST, shared fixture, canonical library or normative spec change is made.
The preceding negative reference conversion/rescue differences remain open.

## Performance and remaining work

The new pilot dynamically defines `value(u128)->u128` and invokes it from a
second runtime-defined function. It checks both words through equality with
the input and returns the original integer. Native Go uses an ordinary
two-word value, identity function and full struct comparison. Both optimizing
compilers may eliminate identity work. A closed-form sum validates every
warmup and timed result; the pilot proves only this boundary, not general
128-bit application performance or wide arithmetic throughput.

All preceding 54 workloads, their corrected native controls, oracles, harnesses,
flags and budgets remain. A one-warmup diagnostic run is kept separately.
The complete JVM short suite passes in 205.896s; focused boundary/publication
checks pass in 7.876s; vet passes. Reference/library sources and the reproduced
native kernel remain unchanged. The fresh root wrapper retains its existing
performance-ledger failure.

Nominal/erased dynamic values, nil/unit, general dynamic inference and
contextual argument adoption, dynamic overloads, untyped rebinding, concurrency
observables and remaining conformance failures still need implementation.
Uncontextualized dynamic result inference retains its existing i64 lane;
wide typed results require an expected type (format/discard do not claim one).
The indexed-write result question remains pending. Full normative coverage
and universal warmed 1.02x native Go remain unestablished.

Final timing, conformance and frozen evidence:
`../docs/perf-baselines/2026-10-28-graal-wide-dynamic-integers.md`.

## Final checkpoint

Compiler SHA-256: `89d5dbee3091f47cdf1807f579943424b01297b3dbe258ceff873886ad1c995f`. Ported conformance remains 349/394 and
compiler-only conformance remains 341/394, with all preceding inputs/passes
preserved and no compiler panics. The quiet window passes 33/55 means,
with 22 misses and all 118,000 warmup / 104,000 timed checksums valid.
Every preceding comparison input remains; 0 classifications change.
The new u128 transport pilot averages 1.289963x Go. Raw records, matching
compiler/reference rebuilds and immutable source/dependency snapshots are
bound by the linked source manifest. Full v12 and universal 1.02 remain unmet.

## Pinned JIT diagnostic

A separate diagnostic uses the same CPU-0 affinity and processor/heap flags,
with inlining and compiled-code printing enabled. Its 200 warmup and five
sample checksums match; its timings replace no acceptance result. Graal/JVMCI
inlines step/value, the long-to-wide construction and wide comparison.

The final specialized method's 736 machine-code bytes were extracted without
gaps and decoded with objdump. The shown iteration body has no indirect
dynamic call, wide-carrier allocation or wide comparison remaining. It retains
checked-add overflow branches and safepoint polling. Native Go reduces to an
add/increment/compare/backedge loop. This makes general checked-reduction and
loop lowering concrete optimization candidates. It is an inference from a
diagnostic code shape, not causal proof of the entire 1.289963x primary gap.
Overflow behavior must remain intact; no unchecked benchmark shortcut is
licensed by the bounded input used here. Raw logs, decoded bytes/disassembly
and command/affinity metadata are retained in the source manifest.
