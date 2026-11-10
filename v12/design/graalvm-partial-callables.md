# Typed partial calls and bound callable values

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go speed gate open.

## Retained implementation

Calls with missing required arguments now produce typed callable values
(§7.4.1). Applicable complete calls, including omitted nullable tails, retain
their ordinary behavior. Coverage includes named/qualified/renamed and generic
functions, callable fields and returned functions, inherent/interface methods,
visible UFCS functions, and unqualified method exports with a supplied receiver.
Complete parameter contexts can resolve generic or overloaded bound values.
Return types never rank declarations.

Bound values capture the evaluated receiver once (§7.5). Partials evaluate the
callee/receiver and supplied arguments once in source order when constructed.
Each construction owns fresh captures, including construction inside a loop.
Reassigning an original binding cannot change a capture; mutation of a captured
object remains visible through its shared identity. Callable fields retain the
selected field value. Tests cover float, wide integer, void and Future carriers,
package privacy/defining scope, generic receivers, and callable return contexts.

Closures implement the existing typed function interfaces. Captures use private
final fields with primitive or shared nominal descriptors. Primitive arguments
and captures retain primitive carriers. Calls use typed targets without erased
Object argument arrays or reflection; nominal coercions keep shared encoding.
Bytecode and JIT controls retain the generated classes and inlining decisions.
Virtual-thread allocation counters remain unavailable; zero allocation is not
established by those controls.

Nominal values implementing `Apply` now support call syntax (§7.4.4), including
partial invocation, callable fields, returned objects and singletons. Another
interface's method named `apply` cannot intercept that operator. This is a
language protocol boundary; nominal carriers retain the shared translation rules.

Candidate checks isolate tentative partial/bound plans. A rejected candidate
cannot constrain the next one. Scanning supplies selected parameter contexts
and declared callable return contexts before reserving capture slots. A test
caught missing slots for a generic partial returned under an annotated function
type; that correction receives a fresh full JVM suite and rebuilt compiler.

## Shared reference correction

The zero-argument partial fixture exposed a Go bytecode panic: the inline call
lane read its first argument before rejecting an arity mismatch. It now checks
arity first and falls back to ordinary partial construction. The slotless lane
already guards that read. Both Go modes preserve the same observable behavior.

## Verification

The JVM corpus passes **157/310**. All preceding 307 fixture inputs and pass
results are preserved. Three new fixtures pass, and existing bound-method and
Apply fixtures now pass. Remaining: 132 compile errors, four mismatches, ten
unverified diagnostics, seven unverified setup cases. No compiler panic is
recorded. All 227 numbered spec headings still require a normative audit.

New fixtures assert expected output and zero checker diagnostics in both Go
modes. Full reference suites pass in 129.621s and 127.994s with the bytecode
fixture flag. The final JVM short suite passes in 28.114s; vet passes. The broad
Go short sweep passes compiler (351.331s), semantic runtime (322.368s) and every
package except the inherited benchmark-admission assertion: 21 expected versus
23 advertised capabilities. Its JVM run predates the last return-context fix;
the fresh JVM suite covers that localized change. The repository wrapper
validates 310 seeded entries, then fails its inherited evidence-ledger assertion.

## Warmed measurements

The primary run uses five alternating cohorts with ten warmups and ten timed
samples. Twenty preceding kernels compare native Go, the frozen checked-export
compiler and this compiler. The new `partial_callables` kernel uses Go/current;
the predecessor cannot compile it. All **3,100 warmup and 3,100 timed checksums**
match. Compilation, launch, first definition and warmup are excluded from timed
execution. No verified JVM application parity is established.

The new kernel combines free partials, a bound method and a partial method.
Its independent checksum sums `3*n+12`. The first Go helper exceeds the inlining
budget. A stronger equivalent control places the same native closures and
methods in the loop and is promoted to the primary reference. The JVM is
**0.90963x** its time. Source variants and optimization logs remain preserved.

Thirteen of twenty-one rows meet 1.02. Eight miss: array 1.38721, text_array
1.15733, wide_array 1.57726, float_arithmetic 1.41308, wide_text_array 1.32618,
spawn_handoff 9.71596, ufcs_pattern 1.45520, function_overloads 1.70780.

Interface values are 12.9% slower than the JVM baseline in the primary run:
four current cohorts are near baseline, one is substantially slower. Retain
that result. A diagnostic repeat is near 0.999x baseline and does not replace
it. One controlled baseline/current class-image pair matches byte-for-byte;
repeated compilations produce varying Program images in both builds. Compiler
and JIT variation remain unresolved. The repeat may overlap setup controls.
Union payload is also 2.02% slower than the JVM baseline in the primary run,
while remaining faster than Go. Every primary row is retained separately.

The first timing run overlaps conformance and is diagnostic only. A second
run retains the old native helper. The final primary run starts after tests,
conformance and preceding timing controls finish, using the stronger reference.
Its process-state and timestamp control is retained.

## Provenance and next work

Compiler: `/var/tmp/ablegraal-v12-partial-callables-final2`.
SHA-256: `448d2035c1b57d86becc46299398741935536564897e61df4eedf052f70927ca`.
Snapshot: `/var/tmp/able-graal-partial-callables-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-partial-callables-`.
Preceding checkpoints remain immutable.

Finish runtime-selected overload/partial groups, unresolved generic and
qualified static targets, null-safe bound/partial calls, generic interface
composition and full visibility/coherence. General generator/iterator,
kernel/stdlib, Awaitable, dynamic payload/namespace and remaining flow/numeric
work still blocks full v12. Preserve the pending keyword and field collisions.

Inspect checked arithmetic, array representation, scheduler handoff and code
variation against the remaining measurements. Check native compiler optimization
before crediting a JIT speedup; preserve stronger equivalent controls and rerun
affected scorecards after promoting them. Capture typing, planning and emission
must share the selected callable context.
