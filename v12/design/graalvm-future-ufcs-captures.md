# Future receiver-style function captures and strict checking

## Reproduced gap and scope

A pending Future must remain a handle when a function's first parameter accepts
that Future type. Calling or capturing such a function with receiver syntax is
ordinary UFCS. In the preceding compiler, an inferred handle from spawn cannot
capture keep with task.keep in strict source mode. Both Go runtime modes also
reject the captured member as an unknown native Future method. The JVM backend
already accepts the valid program with source checking off.

The preserved parent checker fails the new direct, captured and alias controls
with “future handle has no member keep”. The unchanged parent source uses a
read-only test overlay; the snapshot itself remains intact. The new source passes
those controls and still rejects an incompatible String receiver. A real
unbuffered channel proves that selecting and invoking the bound helper do not
wait for the task. Both Go modes and a single-carrier strict JVM control pass.

## Implementation

On an unknown native Future member, the Go interpreter now consults the existing
scoped method/UFCS pool, just as iterator members already do. It binds the raw
handle to the selected ordinary function. Existing native members retain their
current path, and a failed pool lookup preserves the original diagnostic.
No result is observed merely to capture the helper.

The checker's inferred Future receiver branch likewise considers visible method
sets, implementations and UFCS functions before reporting an unknown member.
It excludes type-qualified functions, as section 9.4 requires. Alias matching
uses existing receiver binding and type resolution. No new AST, runtime Future
representation, generic payload tagging or compiler nominal fast path is added.

Shared fixture exec/12_34_future_ufcs checks two pending aliases, a bound call,
a later direct receiver call and terminal status. The goroutine executor is
required by its unbuffered rendezvous. Existing fixture sources/oracles remain
unchanged. The strict JVM control uses one carrier; ordinary tasks remain
independent virtual threads.

## Test context and preserved drafts

The initial draft incorrectly assumed an inherent/native method must beat a
same-name free function. Section 9.4 supplies no such priority over UFCS/free
functions. That draft and its observed direct-call result remain retained;
the accepted non-colliding control does not depend on a broader priority rule.
Direct versus captured native/free-function specificity remains separate work.

Function parameters annotated Future T use the existing AppliedType member path;
spawn expressions infer FutureType. Initial controls tested the former path and
therefore did not exercise the reproduced checker rejection. The accepted
controls infer the handle from spawn and use a complete ProgramChecker context.
The old annotation path's missing-member diagnostics remain open. No global type
normalization is added that could change user-defined type shadows.

An empty .git directory marks the isolated source view for the unchanged fixture
helper's repository-root discovery. It is test scaffolding, not a VCS checkout;
BuildVCS is disabled and every fixture pass/name must be counted explicitly.
The canonical stdlib override is installed before any job starts. All sources,
fixture oracles and runtime inputs are pinned; the earlier zero-case staging
problem is not accepted as validation.

## Validation and remaining work

The selected source1 in /var/tmp/able-graal-future-ufcs-h7igh6en has 6017 pinned
core inputs and 6015 mapped actual-source inputs, plus one byte-pinned example
used by an existing Go regression. Initial missing-example and missing-javap
staging failures and corrected retries are retained separately. The bounded
javap wrapper matches the parent. Its two compiler builds are byte
identical. The parent overlay proves the original rejection; both baseline and
selected source snapshots remain intact. The eight changed/new paths are applied
to the actual checkout after the complete staged checks and tested there again.

297 fresh JVM roots pass (339 subtests; longest 26.23s, no skips).
262 selected fresh Go interpreter roots pass (138 subtests; longest
4.37s, no skips). The full checker suite passes 332 roots and
190 subtests. Both Go modes execute all 540 shared fixtures in both
execution/parity harnesses, with 2160 explicit case names/pass events. The fresh
JVM corpus passes 521/540, preserving all 539 preceding sources/oracles/statuses.
Nine compile gaps and ten default diagnostic cases remain; all ten exact strict
diagnostics pass. Actual-checkout checker/runtime/JVM smokes and the new shared
fixture pass. The required wrapper retains three inherited fingerprint/admission
failures. Scoped vet and byte-identical rebuilds pass.

All 1343 application class instances match after only literal compiler-path
normalization; all three checksum smokes pass without new timing claims.
Builds/tests use the original shared bounded runner, 3 GiB/zero swap and an
8 GiB host reserve. No OOM is observed. Resource, cleanup and sealed-parent
verification details are in the dated JSON report. Unit roots remain below one
minute. No canonical stdlib, frozen or archived implementation is modified.

This closes inferred-handle helper checking/capture, not every Future member
selection or producer graph question. Complete builtin/free-function specificity,
annotation-path diagnostics, generic/nominal producer graphs and full normative
v12 acceptance. Wider void-union coercion, inferred/top-level propagation and
nil/void Error implementations remain unchanged design questions.

No new timing qualification is inherited. The preceding loop compiler retains
its own 1.176866x and 1.692013x native-Go Future/counter rows, both unqualified.
Future/IO application costs and stable optimized loop performance remain work.
