# Prepared kernel and primitive calls

The v12 spawn rule separates preparation from execution. The caller evaluates
the receiver and arguments in order, including required conversions. The task
then invokes the prepared target. Kernel operations and primitive helpers obey
the same rule, including blocking channel operations and safe navigation.

Canonical kernel method declarations already have typed export bodies that
delegate to ordinary carrier operations. Callable lookup now reuses those
exports for spawned calls and bound or partial values. Ordinary member lookup
continues to exclude these exports, preventing their delegation bodies from
recursively selecting themselves. Ordinary applicable declarations retain their
existing resolution and specificity rules.

When a primitive or language kernel carrier has no source declaration in scope,
a typed adapter delegates to its ordinary method emitter. Receiver and argument
captures use the existing spawn calling convention. Array element, callback and
Future contexts retain their destination types in caller preparation. Integer
intrinsics retain exact operand widths, while unsuffixed literals adopt that
width. String arguments convert before task submission. The adapter contains no
new implementation of append, text operations, arithmetic or synchronization.
Its eligibility follows primitive types and actual language carrier kinds;
user-defined nominal names never select it.

The ordinary kernel candidate pool still needs conformance work. A retained
canonical Array.push versus generic UFCS probe reports ambiguity in both Go
modes and selects UFCS on the JVM. Keeping native delegation outside the pool
preserves the current behavior but does not establish the specified specificity
and inherent-tie rules. A future general pool repair must preserve the export
body's delegation boundary and cover ordinary, spawned and partial calls together.

Partial calls must construct their callable before crossing spawn. A complete
intrinsic adapter must not claim an incomplete source-backed application. The
partial planner runs before that fallback, preserving argument capture and the
later invocation of the target body. Safe partial calls retain the nullable
callable result and skip nil-receiver arguments.

Non-callable fields also require ordinary method fallback. A legacy String
metadata field named `len_bytes` previously prevented spawning the canonical
imported method. A struct can expose a field and an applicable method with the
same name as well. Spawn and partial planning now try Apply for such a field,
then continue ordinary callable lookup when the field has no applicable callable
contract. Plain field reads retain their value.

Static and runtime-defined tests cover typed writes, callbacks, stored Futures,
receiver snapshots, nil receivers, partial results, integer widths, text helpers,
blocking channels, task failures and caller failures. Future body exceptions
produce FutureError as required by section 12.2; its cause may remain nil. The
first test draft incorrectly expected the underlying kernel error directly.
Required stdlib imports are explicit in paired three-runtime controls. The Go
reference runtimes still reject an unsuffixed argument to a narrow intrinsic;
the original failure and an explicit-width control are retained separately.

The expanded suite runs without `-short`. This exposed two old Go-compiler parity
programs that used indexed Error unions directly in arithmetic or field access.
Both also fail with the preceding JVM compiler. Their revised positive programs
handle bounds errors explicitly and retain their existing output. The original
negative programs remain in the raw evidence. Earlier root counts included the
short-mode skip of this parity test; they did not execute those subtests.

This change does not complete spawn or kernel conformance. Fully open calls,
generic Apply contexts, further placeholder combinations, native constructor
targets and propagation inference remain open. Bound or partial kernel methods
without source declarations are still rejected. Unimported legacy String helpers
also need reconciliation with canonical result types: counts currently use i64,
and native character/byte iterators currently expose i64 elements. Canonical
stdlib imports use their ordinary source signatures.

The matched kernel benchmark launches and observes one append task at a time,
then checks the sum of appended values and the length. Native Go uses goroutines
and buffered completion channels with the same handoffs. Its independent oracle
is count*(count+1)/2. General JVM tasks continue to use virtual threads. No task
fusion or scheduler optimization is claimed by this correctness change.

Benchmark validation includes static, runtime-defined and native prefix controls.
The first source put postfix propagation inside an explicitly i64-returning
function. Static controls correctly rejected it; the runtime-defined compiler
accepted its successful path. That source and its timing window are retained
but ineligible for normative performance qualification. The corrected source
handles the returned FutureError explicitly with `or {err=>raise err}`. This
also exposes a remaining runtime-defined propagation-contract gap under 11.2.2.

Before freezing a future candidate, exercise canonical imports, incomplete calls
under spawn and plain non-callable fields beside methods. Compile new benchmark
sources in static controls before declaring a timing campaign. Record the exact
suite mode: a root-level short-mode skip does not exercise its parity subtests.
Any future task-fusion proof must preserve caller preparation, task-local
cancellation, Error handling, aliases and progress; general spawn cannot become
dependent on observing its Future.

All candidate outputs, failed drafts, source overlays, controls and timing
windows are retained under `/var/tmp/able-graal-spawn-kernel1`. The first timing
campaign was stopped when paired imports exposed the lookup failure; its
completed windows and partial output remain separate from the revised campaign.
Full v12 conformance and the universal warmed 1.02x native-Go target remain
unestablished.
