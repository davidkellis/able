# Canonical callable ABI

`Box ((i64 | void) -> String)` could not be passed to a consumer of
`Box ((void | i64) -> String)`. Both Go runtimes print `integer` for the retained
reproducer, but the preceding JVM compiler rejected distinct physical Box/Fn
classes. §4.1.7 requires equivalent complete signatures without variance. The
fix changes representation, not the language, AST, parser or Java runtime.

## Representation

`callable_abi.go` normalizes immutable callable boundary components. Anonymous
union alternatives receive a deterministic internal carrier and tag order;
options/results normalize their payloads, and nested function signatures follow
the same rule. Named unions retain declaration identity. Mutable nominal and
container layouts are not recursively copied or rewritten. Primitive widths,
signedness, arity and complete result/parameter types remain distinct.

Each function value retains its original semantic parameter/result types and
proof evidence. `funcIfaces`/`funcShapes` cache erased ABI shapes. Equivalent
function arguments now have the same interface identity, allowing existing
shared generic nominal/container rules to reuse storage. Generic inference
merges equivalent callbacks in canonical order, retaining selected dictionaries.
Its original proof-conflict check remains enforced after canonicalization; a
regression test rejects merging different callback owner dictionaries.
Specialization keys retain the complete ABI storage shape beneath mutable
wrappers even when the JVM descriptor erases payload details. This prevents
equivalent logical Future payloads with distinct physical layouts from merging
nominal storage prematurely. Such conversions remain unsupported and checked.
Field evidence reification accepts equivalent semantic callback metadata only
when the stored physical carrier agrees. Arrays of callbacks share the same
backing object; mutation through either view is observable through its aliases.

`callable_abi_emit.go` keeps ordinary primitive calls direct. A boundary needing
payload conversion invokes a small static helper with the original semantic
arguments and return shape. The concrete closure implements the canonical
interface through a bridge to its original semantic body. No closure or captured
cell is reconstructed, and equivalent same-interface coercion allocates no
wrapper. This applies to lambdas, named functions, partial values, generic
closure adapters, record fields, spawn, await callbacks and hash traversal.
Generator/Runnable protocols with fixed boolean/unit signatures remain direct.

All parameters, including category-two values, precede conversion scratch. The
object scratch is initialized before branch joins. An initial implementation
allocated scratch in the caller: a loop path skipping the call then failed JVM
verification. Conversion helpers keep those locals in their own entry-initialized
frames. The original verifier failure and corrected probes remain retained.
A broad run also exposed use of the outer captured-slot map when loading bridge
parameters. Bridges and call helpers now use raw loads from their own method
frames. The rejected full-suite run remains archived.

Union conversion recognizes equivalent complete function alternatives before
interface/shorthand matching. An exact check of the physical layout rejected a
previously working callback stored in a sum. The reproducer records the preceding
compiler succeeding and an early draft rejecting the same program. Static and
dynamic callback-sum record probes cover the correction.

## Verification and scope

Fresh full JVM short passes (833.509s, 2023 pass events). Both fresh full
strict Go suites pass (412.420s treewalker, 393.583s bytecode; 3216 events
each).

The shared fixture checks 62 lines in static and runtime-defined code. Fourteen
exact cases run in both modes: records, mutable aliases, generic factories and
methods, callback arrays, option/result payloads, nested signatures, wide
parameters/effects, named/partial functions, spawn, generic closures, channel
transport, nested function union alternatives, and destructuring/copying.
All 28 JVM executions pass with bytecode verification. Both Go modes pass 27/28;
their static destructuring checker rejects
a generic Box containing a function, while dynamic evaluation passes. That exact
source and diagnostic remain separate from the common fixture. Initial raw
probes also retain Go/JVM unit-print spelling differences; revised tests match
unit explicitly and print `unit`, preserving the values under test.

Two additional probes retain checked rejection of unsupported Future payload
layout conversions, including payloads hidden by optional erasure. They are open
implementation gaps, not illegal v12 types.

Five invalid cases reject: width changes, added alternatives, result changes,
named union identity and callback array input changes. Both imported-generic
modes and a two-module private implementation test pass. Six counterfactuals
fail independently without build failures: remove canonical interface selection,
remove the closure bridge, bypass the caller conversion, discard the container
owner proof guards, omit equivalent callable union alternative matching, or
merge conflicting generic callback proofs.

Compatibility is 426/459 with all prior 458 sources/oracles/statuses unchanged.
The raw corpus run retained two 20-second compilation timeouts. Exact replays
passed in 8.598s and 9.860s under the same limit, compiler, source and oracle.
Remaining rows are nine compile errors, three output mismatches, ten unverified
diagnostics and eleven unverified setups. Every normative heading remains
unverified (227). All 84 checksum smokes pass; 201 input hashes preserve the
preceding 199. Root runner failures remain the same three historical spec hashes.

## Native comparison

The new `dynamic_callable_abi` workload installs source at runtime, builds a
generic callback record, creates an alias, replaces its callback through an
equivalent reordered-sum view and calls both aliases in a million-iteration
reduction. The independent checksum is `n*(n-1)/2 + 6*n`, or `500005500000` at
one million. Go uses a shared generic record, a value tagged union and ordinary
function pointers; timed native records allocate zero bytes.

The runtime-defined equivalent-callback record workload measures 0.015460x
native Go, with a descriptive paired 95% interval of 0.015290–0.015630. All
five cohorts and the upper interval meet 1.02 on this compiler.

The measurement plan fixes five alternating native/current process cohorts,
10,000 excluded warmups and 100 measured samples each, CPU 0, a 60-second quiet
admission and whole-window monitoring. Phase review checks JVM compilation,
invalidation and tasks spanning the timed phase with a ±2 ms clock margin.
The preceding compiler fails the new contract before a checksum, so it receives
no speed score. Every raw attempt and unrelated workload remains in its own
compiler scope. No new qualification transfers to any preceding workload.

## Next work

Complete physical conversions under mutable nominal arguments that still have
distinct carriers, heterogeneous/generic/overloaded callable contexts, private
proof joins and runtime publication. Preserve earlier Go checker and typed
callback-pattern differences. Complete the 227 normative reviews and final
compiler performance qualification across every representative workload.

Do not merge nominal objects by logical identity alone when their stored JVM
fields differ, and do not copy mutable containers to fake a representation
conversion. Normalize immutable ABI components before choosing storage, or build
an alias-preserving general storage boundary. Inspect callers that can skip
conversion when reviewing new scratch storage or stack-map changes.
