# Proved primitive Array append loops

A whole-function proof now replaces a pure forward optional-get/push loop with
bounded System.arraycopy chunks. The proof inspects the complete three-statement
body, private i32 length/index bindings, exact typed match and increment. Function
and package names are immaterial. Both parameters must have the same primitive
kernel Array carrier. Captures, dictionaries, dynamic scopes/imported producers,
open/safe/partial calls and all nonprimitive element carriers retain ordinary
lowering. This is the language Array syntax/kernel boundary, not a fast path for
an arbitrary nominal container.

Actual member resolution runs before accepting len/push/read_slot as native or
kernel delegates. A selected language getter must itself be proved: receiver
alias, native length, exact bounds guard returning nil and native read_slot.
Custom getters, custom UFCS push/read_slot, failures and ambiguities retain their
selected source bodies. The whole-function proof can therefore optimize the
canonical source append helper without assuming its declaration identity.

Each copy ends at the earliest of remaining elements, current destination free
capacity or the 1024-iteration scheduler budget. Growth still uses the original
native get/push path. Appending ten elements leaves capacity 16, and self-append
of ten leaves capacity 20. No eager final-size reservation changes allocation
failure prefixes or growth. Distinct Array objects sharing one backing buffer
use scalar forward reads, preserving observations of earlier overlapping writes.
Self-append copies only the original source prefix. Integer widths, boolean
false, Unicode scalar values, float NaN payloads and signed zero retain their bits.

Polls occur at the original source-iteration budget boundary, including a final
full chunk, with the existing bootstrap gate. A deterministic compiler oracle
throws from the third poll and observes precisely the original 3072-element
prefix and capacity 4096 in both baseline and optimized code. This classpath-only
oracle tests emitted poll/store ordering; it does not replace the production
scheduler or prove language-level cancellation by itself. Existing single-carrier,
yield and cancellation tests remain in the fresh JVM scope. General tasks still
use JVM virtual threads. Ordinary size/element fields gain no atomicity or new
happens-before edge; the spec's data-race-free contract is unchanged.

New tests cover growth, self-aliasing, empty input, canonical strict source,
selected getter/push/read_slot effects and raised payloads, every primitive
carrier, raw floating bits, shared buffers and poll failure prefixes. Separate
negative coverage keeps nullable, nominal, void, Error, wide and union elements
on ordinary source lowering. Five behavior roots also pass with the unchanged
baseline compiler implementation. Numeric suffix probes retain baseline compile
errors/runtime diagnostics; no broader numeric rule is selected.

The real pipe application reaches the lowered helper through read_all. The
artifact audit follows the actual BootstrapMethods profile handle and static
calls, rather than assuming a source method name appears in mangled bytecode.
Earlier diagnostic scripts with incorrect name/static-run assumptions are
retained alongside the successful reach proof. Those script failures are not
omitted performance cohorts or new runtime compatibility failures.

The complete application improves 36.5% and still misses native-Go acceptance.
Fresh post-change JFR samples point to remaining construction/push, host Array
conversion, growth and poll work. Execution leaves and sampled allocation
weights are diagnostic observations, not exact time shares or copy counts.
Measure current IO write sizes/partial writes before reusing older amplification
claims. Any host-copy change needs a general ownership proof and must preserve
conversion, mutation isolation, failures and Future/void/nil boundaries.

Process lesson: prove actual callables and observable growth before replacing
source loops; an existing bulk helper is not automatically equivalent. Keep
behavior controls independent of emitted-code assertions. Confirm full-application
reach and use all paired cohorts against handwritten native Go. A strong causal
speedup can justify shipping while remaining above the overall target.

Remaining normative gaps include runtime-only/open producer/interface formatting,
broader Display/Error/native-free selection and phase/oracle review. General
coercion into void-containing unions, inferred/top-level propagation and whether
user nil/void can implement Error remain unchosen. This optimization changes no
language rule, AST, shared fixture, Go runtime/checker, kernel or canonical stdlib.

## Validation and continuation

General primitive Array append loops now use bounded bulk copies after proving
both the complete source body and its selected getter/push effects. Native
per-element growth preserves observable capacity and completed failure prefixes;
self-append, overlapping buffers, primitive bits and scheduler polls are covered.
This is a syntax/kernel Array optimization; arbitrary nominal containers retain
the shared nominal lowering rules. JVM tasks continue to use virtual threads.

Fresh validation: 260 selected JVM roots/202 subtests pass without skips,
maximum root 22.31s. All 544 JVM compatibility outcomes and their source/oracle
bytes match the preceding checkpoint: 525 pass, nine raw compile errors and ten
default diagnostic cases; all ten exact strict diagnostics pass separately.
Eight focused roots also pass in the actual checkout. Vet and an identical
compiler rebuild pass. The original test wrapper stops at precisely the same
three inherited BytecodeNativeHotTierBudgetTests evidence/admission failures.
Unchanged Go/checker/parser/AST/fixture/kernel/stdlib bytes retain the preceding
334 checker, 520 selected Go, 183 AST fixtures per mode and 544 strict exec
fixtures per mode/harness (2176 explicit passes). These are retained results,
not fresh Go runs. No shared fixture changed in this increment.

The full 65536-byte pipe application improves 36.5%: 341790.540 to 217090.486 ns,
from 3.241893x to 2.059110x equivalent handwritten native Go. All five paired
cohorts improve; the trial/base descriptive 95% interval is 0.596227–0.675063.
All ten timed JVM windows are JIT-clean after 160000 excluded warmups per process.
All cohorts/background activity and checksums remain included. This is still
above 1.02; full normative v12 and application performance acceptance are
incomplete. Source2/compiler2 was timed; final source3 adds only one regression
file. Final strict application controls verify identical executable class images
after normalizing only the cold compiler-path constant. No final-source retiming
or qualification of other applications is implied.

Next: separate remaining construction, host unsigned-array conversions and
scheduler/reduction costs using fresh IO size/partial-write counts. Preserve
host copies until ownership is proved. Continue runtime-only/open producer and
interface formatting, broader Display/Error/native-free selection and normative
phase/oracle review. Wider void-union coercion, inferred/top-level propagation
and user nil/void Error implementations remain explicit open questions.

Workspace: `/var/tmp/able-graal-append-copy-v9668r5q`. Final source3 pins 6047 inputs,
6045 matched in the actual repositories. Compiler3 is
`009bb77bc3f89b44d47a0db20240cfb9207f2d236dab88eecb5eef5e45f18db4`.
All heavy jobs ran serially with the original 3 GiB cap, zero swap and 8 GiB host
reserve. Across 62 pre-seal reports peak observed memory is 1.171 GiB;
no OOM is observed. Two short scopes lack final event samples; limits verify.
Owned cache/tmp cleanup removes 1082335232 allocated bytes; the immediate
filesystem-free delta is 5685248 bytes, a separate observation.
All 44699 preceding sealed files verify unchanged. Spec, external canonical
stdlib, frozen workspaces and archived stdlib are untouched.

Design: `v12/design/graalvm-primitive-append-loops.md`. Validation: `v12/docs/graal-primitive-append-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-primitive-append.md`. Final seal verification:
`/var/tmp/able-graal-append-audit-c64xlux5/verification1.json`.
