# Recursive Array formatting and host-copy experiments

## Required behavior and implementation

Section 6.12.0 requires bracketed, comma-separated recursive Array formatting.
The unchanged JVM compiler rejected direct Arrays and Array payloads inside
results/interpolation. Three read-only overlay controls reproduce the failures.
The independent production Go CLI already passes the new thirteen-line oracle
in both modes; its shared fixture callbacks lacked recursive formatting.

The selected emitter uses each Array's typed backing storage and initial length,
a StringBuilder, and the existing element stringifier. It emits primitive loads
with their width/signedness, recursive nested loops, and ordinary selected
Display calls. It preserves nil/void/Error distinctions and does not evaluate
Function or Future elements as calls/values. Dedicated temporary slots live
above existing method slots; their frame types are forgotten on completion so
union/result/rescue prefixes remain valid. Each loop retains scheduler polling.
No container-name optimization or new host aliasing policy is introduced.

Capture buffer and length without copying elements. A Display callback's write
to a later element remains visible; growing the Array retains the original
iteration buffer. Pinned probes produce [1, 9] without growth and [1, 2] with
growth, followed by length 34, matching both unchanged Go CLI modes. Permanent
strict/single-carrier tests cover these effects and Array-valued union/Future
handle contexts. Display raises propagate through rescue without printing a
partial outer result. The shared fixture printer reuses existing native/kernel
Array conversion and recursively formats primitive elements and characters.

This is concrete formatting support, not complete formatter coverage. Recursive
type graphs need shared generated helpers; the current depth guard diagnoses
unsupported recursion at 64 rather than exhausting the compiler stack. Runtime
FieldValue/open producer formatting, nominal fallback fields, and broader
interface/Error/fixture-formatter surfaces remain explicit work.

## Performance experiment and rejection

The retained earlier JFR has 53/576 execution leaves in host output conversion,
89 in Futures.poll, and 277 in already-inlined push. These are sampled diagnostic
observations, not exact costs. The first experiment removes per-element managed
get/set calls at primitive host-copy boundaries and uses array-copy intrinsics
when carriers match. Widened unsigned carriers keep scalar validation; nested
and reference arrays keep recursive copies. The second validates numeric
unsigned inputs during a fresh unpublished copy, then invokes the existing
scalar failure constructor on invalid input. Characters retain Unicode checks.
Snapshots, host retention, signed/unsigned bounds, invalid values at every
position, float payload/sign bits, nested copies and null results pass on the
baseline and corrected prototypes. Neither experiment changes annotations only
or exposes Able-managed buffers. Neither is present in selected source8.

Both comparisons include complete allocation/fill, OS pipe, spawned writer,
EOF drain, close/join and checksum. The reference is ordinary handwritten Go,
not Able-to-Go output. Every cohort and normal host activity is retained.
The direct variant's 0.64% point reduction is inconclusive; the aggregate
variant's 4.42% reduction is also inconclusive and four timed windows compile
sun.nio.ch.Poller.pollerLoop. Guest warmup alone is insufficient evidence for
all IO service paths. Do not reuse those trial means as qualified steady state.
Both are withheld. Current host-copy implementation remains byte-identical to
the baseline. The next performance proof should inspect actual specialized
loops/call effects and polling, preserving checks and concurrent progress.

## Validation and continuation

Concrete Arrays now format recursively for print and interpolation under v12
section 6.12.0, including nested/nullable/result values, primitive widths,
characters, void, functions and existing element Display behavior. Formatting
evaluates its argument once, reads elements in order, retains the initial buffer
and length, and propagates raised Display failures. New alias/growth probes
match both unchanged production Go modes. Future elements retain handle views.
The shared fixture printer now matches the existing CLI for these Array values.

All 334 checker roots, 520 selected Go roots and 243 selected JVM roots pass,
plus the final alias/Future root with two subtests (244 JVM roots total).
All 183 AST fixtures pass in both modes under the unchanged warn harness.
All 543 strict shared exec fixtures pass in both modes and both harnesses
(2172 explicit passes). Fresh JVM compatibility is 524/543, preserving every
preceding source/oracle/outcome; nine raw errors and ten default diagnostic
cases remain. Ten exact strict diagnostics, scoped vet, identical rebuilds and
actual-checkout focused/new-fixture tests pass. The required wrapper retains
three inherited fingerprint/admission preflight failures.

The broad unit/Go-fixture scopes use source7. Final source8 adds only one
regression file; all production, prior test, fixture and oracle bytes match.
Its alias/Future regression, rebuild, JVM corpus, strict diagnostics, app controls
and actual-checkout checks are fresh. Final completed scopes have no skips;
the initial unconfigured ownership observer and corrected rerun are retained.

Two primitive host-copy variants remain unshipped. Five alternating cohorts
per comparison use 80000 JVM/100 Go excluded warmups and 4000 samples/lane.
All recorded checksums pass. Direct copying is 3.274798x native Go with paired
trial/base interval 0.934050–1.053453. Aggregate validation is a descriptive
3.098717x with interval 0.856813–1.057538 and late IO-poller compilation in
four trial windows. Neither proves a reliable gain or meets 1.02. The latest
clean actual baseline is 3.241999x in its own compiler/workload scope.
All 1343 final application class instances match W13 after only compiler-path
normalization; five checksum smokes/app are unranked, not new qualification.
Handwritten native Go remains the denominator. Full normative v12 and the
application-wide <=1.02x target remain incomplete. JVM tasks remain virtual threads.

Next: shared formatters for recursive/open producer graphs and nominal fallback
rendering; remaining source/oracle, context and native/free-selection work.
Audit actual specialized append/copy loops and kernel effects, including scheduler
polling, before another performance change. Preserve aliases, growth, numeric
and error prefixes, selected callables and progress. Wider void-union coercion,
inferred/top-level propagation and nil/void Error implementations remain open.

Design: `v12/design/graalvm-recursive-array-formatting.md`.
Validation: `v12/docs/graal-array-formatting-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-host-array-copy-trials.md`.
Workspace: `/var/tmp/able-graal-host-array-copy-08ded_1u`; source8 (6034 pinned inputs,
6032 mapped actual inputs), compiler8 `4a745616a84b12aa3e4c2b24ec7e3c9c8a9155b71a08bc65a6eee94b0187d6d4`.
All heavy jobs use the original serial 3 GiB/zero-swap scope and 8 GiB reserve.
Peak observed memory is 1.201 GiB; no OOM is observed. Owned cache/tmp
cleanup removes 2045497344 allocated bytes; immediate
filesystem-free change is 371245056 bytes. All 26517 preceding
sealed files verify unchanged. Spec, canonical stdlib and archives are untouched.

The structured record names every input/scope and retained draft. No implementation
is applied from a failed test or an uncertain timing comparison. Source8 differs
from the fully tested source7 only by a separate permanent regression file;
the pre-gofmt inventory draft was finalized before its first build/test.
Preserve all older test/prototype records. Verify seals and actual hashes before
resuming, create a fresh workspace, and redirect every cache/tmp/JDK wrapper
before running another job. Do not write into preceding sealed workspaces.
