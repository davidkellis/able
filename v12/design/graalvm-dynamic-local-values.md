# Stored dynamic values and checked primitive operators

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

The previous checkpoint encodes direct dynamic-call comparison operands but
still guesses a native integer for an unannotated local. A String result stored
before comparison or captured by a closure therefore fails compilation. A runtime
replacement may also change the scalar type. Sections 5.3, 6.10, 7.2.3 and 12.3
require the stored value, assignment behavior, shared captures and Future views
to survive that boundary.

## Storage and producer ownership

An unannotated direct dynamic-call initializer uses the existing semantic
FieldValue carrier. Rebinding and shared-local planning keep that carrier when
runtime alternatives are open. Static native values and explicit annotations
retain their ordinary typed storage. Aliases preserve snapshots; shared captures
observe later rebinding through the existing shared storage machinery.

Public monomorphic dynamic exports emit both the existing observed result codec
and a raw $value codec. The raw codec packs the declared result without joining a
Future. Dyn selects that producer's codec through the original ABI binding and
physical carrier checks. Redefinition replaces the target and encoder together;
private/unavailable targets fail, and a later valid definition repairs linkage.
No caller metadata can substitute a result codec or remove parameter validation.

A packed Future carries its original handle and a producer-owned ValueView.
Storage, capture and handle projection do not join it. Truth, comparison, native
operators and required scalar projections request the value view. The observer
uses the existing Future join and canonical payload packing. Retired functions
retain their original payload decoder after redefinition. Displaying a stored
Future remains nonblocking. General mixed handle/value contexts remain open.

## Operators and arguments

An operator with a genuinely open primitive operand emits a small generated
helper. The helper dispatches on semantic kind/width, projects to native slots,
then uses the ordinary primitive compiler lowerer. It preserves checked overflow,
promotion, signed/unsigned widths, float behavior, Euclidean division/remainder,
bitwise operations, String concatenation and 128-bit carriers. An unsuffixed
literal adopts the runtime numeric context; explicitly suffixed values retain
their types. Arguments evaluate once in source order. Parser compound assignment
continues through its existing normalization and checked assignment conversion.

Generated methods plan and initialize all arithmetic scratch slots before
branch-local temporaries. Planning after a branch allocates locals can make
bytecode verifier types inconsistent or overwrite live values. This is a compiler
frame-planning requirement, not a different numeric implementation.

Runtime scalar arguments are checked against the actual installed declaration
before native projection. Widening preserves signedness; char remains distinct
from integer. Unit/nil and float conversion follow existing contracts. A known
nominal operator can accept an open scalar argument when the remaining candidate
parameter contract is the same; emission checks that contract before invoking its
body. Different runtime-dependent overload contracts remain an explicit missing
lowering rather than an arbitrary static choice.

Positive openness detection defers literal lambdas/placeholders and failed
context-free inference to the normal contextual consumer. Otherwise a fast
primitive probe can steal the expected callback signature from nominal operators.
A callback passed through an unannotated generic identity helper still has a
reproduced prior inference gap on both checkpoint compilers.
Ordinary static nominal operators continue through protocol selection. No named
container or benchmark receives special lowering.

## Validation and scope

Unannotated dynamic-call results now preserve their actual values through local
bindings, rebinding and captures. Primitive operators use checked native lowering;
scalar arguments and statically selected nominal operator arguments receive
checked projections. Stored Futures retain their handles and producer-owned
value decoders until a consumer requests the implicit value view.

Full JVM short passes (523.443s, 2095 pass events).
Both full strict Go suites pass (220.649s treewalker,
211.777s bytecode; 3233 pass events each).
The shared fixture checks 47 output lines. Compatibility is 432/465, preserving
all preceding 464 sources, expectations and statuses. Nine compile errors, three
output mismatches and 21 diagnostic/setup-unverified fixtures remain. All 91 checksum smokes
pass with 220 inputs, preserving the preceding 214. Smoke timings are unranked.
Four exact programs agree across three runtimes; eight mutation controls build
and fail their intended probes. Five Future/scalar edges and the malformed-return
ABI oracle pass. Scoped vet and pinned cached byte-identical rebuilds pass.

dynamic_local_values: 0.685188x native Go, descriptive paired 95% interval 0.660501–0.710981; meets 1.02 in every cohort and the upper interval.
dynamic_local_arithmetic: 0.636618x native Go, descriptive paired 95% interval 0.629480–0.643764; meets 1.02 in every cohort and the upper interval.
Each result applies only to this compiler and workload. Qualification requires
quiet admission, whole-host monitoring and a nested JIT phase audit. Each window
checks 100500 excluded warmup calls and 1000 measured calls in five paired cohorts.
No qualification transfers to the preceding 89 workloads.

Dynamic method/index/callable dispatch, runtime-dependent overloads,
generic exports, retired nominal generations and relative namespaces remain
open. All 227 normative heading reviews remain unverified. The root runner still
has three historical spec-fingerprint failures. Full v12 implementation and the
universal warmed runtime <=1.02x equivalent native Go goal remain unmet.

The eight JVM tests cover snapshots, rebinding/captures, native numeric rules,
blocked Future storage, failures/repair, scalar arguments/open returns, compound
assignment into native storage and nominal callback/argument contexts. The common
fixture uses explicit-width operands where the Go reference currently differs.
The Go runtimes retain separate unsuffixed-width/captured-flow/error discrepancies;
those are retained as reference evidence, not weakened shared expectations.

The final source was frozen after the nominal argument fix. Earlier failed JVM
runs and focused attempts remain in the evidence archive. All final leaf tests
complete within one minute. A default ten-minute suite timeout stopped a healthy earlier run; the
final run uses an explicit 30-minute suite limit while retaining the leaf bound.
The Go suites use the same unchanged fixture and Go
source as the frozen build; no Go runtime, AST, parser or spec edits occur here.

Four exact programs check the full common fixture in parts plus operand-order
side effects. Their 905 generated class payloads match a separate cold-cache
compiler, although the cold Go executable differs. Rebuilds with the pinned cache
are byte-identical. Alternate cache binaries and an early pilot are unselected;
their timings do not qualify the selected compiler.

Eight accepted controls remove stored carriers, raw result mode, stored comparison
recognition, Future decoders, native multiplication, argument validation, unsigned
argument widening or source operand order. Each compiler builds before its
intended probe fails. A first mutant harness build error remains rejected. The
ABI oracle also corrupts the saved declaration without changing the codec,
requires rejection and repairs the same call site with a valid producer.

Five minimal remaining-feature probes keep the boundary concrete. Stored member
access agrees across all three runtimes. Indexed values, stored callables and
generic exports work in both Go runtimes but fail in the selected JVM dynamic
consumer. The inherent-method case is not lowered by the JVM and also fails Go
runtime lookup; it stays outside the common fixture. All consumer bodies are
defined dynamically and cross an explicit dynimport boundary (§6.10).

## Benchmarks and evidence

The capture workload installs/replaces a String producer before warmup, stores
and rebinds each result, then reads it through a captured comparison. Its ordinary
native Go equivalent uses the same inlinable producer, variable, closure and
conditional sum. For m=(n+1)//2 the independent checksum is m*(m+6), or
250003000000 at one million iterations.

The numeric workload stores a dynamic i64 result and adds it to a native i64
accumulator using compound assignment. Native Go uses the same ordinary inlinable
producer and accumulation. Its checksum is n*(n-1)/2+7*n, or 500006500000. Eight
boundary counts per workload pass on both implementations. The previous compiler
cannot compile the capture workload; numeric prior correctness is recorded
separately. Neither gets a qualified prior speed score from these checks.

Each selected timing alternates five independent JVM/native process cohorts on
CPU 0 with 100 samples per implementation. Definitions, startup and 20000 JVM/
100 Go warmups per cohort are excluded and recorded. A 60-second quiet admission
precedes whole-host monitoring. The XML review scans all nested events and
compilation task spans with a 2ms clock margin. Excluded 20ms setup/teardown
pauses separate those phases. Concurrent pilots and all 91 short smokes remain
unranked. A descriptive five-cohort interval is not a universal speed bound.

Raw evidence: /var/tmp/able-graal-dynamic-local-values1. The selected compiler
SHA256 is 532093a2f7376bd6471fb2052576efc0fafdde54cc69dbd2b0dcd7a54937c592.
The source closure has 7218 inputs, all 1011 Go package inputs and 543 unchanged
external runtime/stdlib inputs. Publication adds two new documents (7220 closed
inputs); 38 selected source inputs plus eight documents link to the immutable
comparison checkpoint manifest 51683f380a951d06f001f7e32e66fba6d7536f9ff120ef58225df35cbd6d614d.
All selected code files stay below 1000 lines.

Basic stored nominal field access already passes the cross-runtime probe.
Next work is dynamic method/index/callable dispatch through the
shared nominal machinery, explicit runtime overload selection, generic exports,
retired nominal generations, namespace routing and the remaining normative audit.
Fully dynamic code must use runtime checks rather than guessed carriers or static
rejection. Remaining unknown nominal display and Future argument/view contexts
need that general implementation. Requalify representative applications on the
final compiler before asserting full v12 or the universal speed target.
