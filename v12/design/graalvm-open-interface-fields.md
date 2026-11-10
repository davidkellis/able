# Open-interface field patterns on GraalVM

Date: 2026-10-27
Status: implementation retained; full v12 and universal native parity remain open

## Runtime projection

Sections 5.2.3, 5.2.4 and 11.3.2 require structural patterns to inspect the
concrete value behind an interface. Enumerating the current implementation
list cannot implement that rule for an open interface: a later dynamic
compilation can introduce an error type unknown to the caller.

Every emitted nominal class now implements the compiler-owned `NominalFields`
contract. Generated methods read actual fields directly, provide positional
arity and distinguish a missing field from a present nil value. The lowerer
uses ordinary nominal field names/carriers; no container spelling selects a
rule. There is no reflective field lookup, interpreter callback or generic
opcode loop. Ordinary static primitive operations retain primitive carriers.

Only an open field read creates a `FieldValue` snapshot. It preserves the
semantic leaf identity, primitive width/signedness, char/unit/nil distinctions
and underlying object reference. Sum carriers are decoded without choosing a
known implementation. Typed patterns guard the actual leaf before unboxing
and applying permitted numeric widening. Integer literal tests preserve the
full unsigned/128-bit domain. Generic interface views project their actual
payload and identity through the existing interface-view ABI.

Unnamed patterns accept open Error/user interfaces and mixed unions containing
them. The existing closed-union planner remains specialized. Missing shapes,
primitive subjects and failed nested tests continue to the next clause.
Guards retain normal side effects: each clause reads again after an earlier
guard fails. Capturing a primitive field preserves the value already read;
capturing a nominal field preserves its ordinary reference/alias semantics.
No user formatting method executes during a structural test.

Explicitly captured interface formatting is preserved through a generated
`FieldText` entry that calls the already selected dictionary slot. The field
snapshot keeps that view. Formatting does not re-resolve a method in consumer
scope. Numeric literal matching uses the numeric payload independently of a
custom `to_string`. Several unrelated formatting slots produce an explicit
ambiguity failure rather than an order-dependent selection.

The runtime ABI metadata includes hashes for the projection/value/formatting
contracts. Compatible compiler-owned contracts share identity across dynamic
loaders; user nominal definitions keep their loader-local identity. A handler
compiled before a dynamically introduced error type can inspect its fields.
This does not complete general nominal interchange through dynamic functions.

## Reference correction and limits

The new shared fixture initially failed both Go modes: every interface-backed
struct missed an unnamed pattern, although typed patterns already unwrapped
the interface. The shared pattern helpers now unwrap only when inspecting a
struct shape, including collection, clause, assignment and singleton paths.
Identifier bindings retain the interface view. No AST/parser/typechecker,
normative spec, kernel or canonical stdlib source changed.

Open field values currently support typed/nested structural and literal
patterns, truthiness, printing/interpolation and capture. Arbitrary arithmetic,
calls, assignment through an interface, general typed interface upcasts and
complete dynamic nominal/proof transport remain unfinished. A bare nominal
field without an available captured formatter requires a typed pattern before
ordinary static Display dispatch; it raises an explicit language error rather
than using host object formatting. Generic native proof metadata still needs
the general nominal ABI work. Error.value provenance/payload projection is
separate; it is not implemented by returning every Error object as its payload.

The indexed-write result policy is still unresolved and was not changed.
No open interface is treated as exhausted by a finite implementation list.

## Verification and retained trials

Unchanged `06_01_compiler_rescue` and `06_01_compiler_ensure_rethrow` now pass.
New shared fixture `05_17_open_interface_struct_patterns` checks nine lines
covering real Error fields versus methods, missing fields, generic interface
payloads, guard mutation and captured snapshots. Both strict Go modes pass.
Focused JVM tests additionally cover mixed sums, nested arrays/structs,
numeric widening guards, all primitive carriers, large unsigned/128-bit
literals, incoming operand stacks, custom captured formatting and an error
type introduced by a separate dynamic compilation.

First candidate 42b679ca passes its initial suites/corpus but loses the
captured formatter. The isolated before/after probe prints `7` instead of
`custom integer`, then fails on a nominal interface payload; the corrected
compiler prints all four expected lines. Keep the initial binary, matching
source-overlay rebuild and probe artifacts. Interim formatter compiler
205a62a7 and its matching rebuild remain retained as well.

Early trials exposed missing typed-null returns and local-frame initialization
in newly emitted methods. Their failed logs remain evidence, not accepted
checkpoints. Generated projection temporaries now leave verifier frames with
only the locals initialized on every incoming edge; user pattern slots use
the ordinary initialized reference storage.

Final compiler `/var/tmp/ablegraal-v12-open-fields-final` has SHA
`ea143b63da48cf078a34386f420d27ac1957557a0c34901d3d1a8a7c8e0677c9`.
Its independent rebuild matches. Final JVM short passes in 102.679s and vet
passes. Both full strict Go interpreter packages pass in 98.439s / 97.443s;
their final focused fixture runs pass in 0.100s / 0.092s. The six native parity
groups remain skipped by JVM short. All changed source files stay below 1,000
lines. The root wrapper retains its historical ledger failure after validating
383 seeded fixtures.

Canonical conformance is 324/383: the two original handlers and new fixture
pass, with every preceding 382 fixture input and all 321 previous passes
preserved. Remaining: 33 compile failures, ten diagnostic-unverified, eleven
setup-unverified and five output mismatches. The normative 227-heading review
is still incomplete. These counts do not establish full v12 coverage.

## Performance evidence

The existing 47 programs, native controls, adapters and oracles are preserved.
An additional open-interface field-pattern pilot uses the same arithmetic and
independent integer oracle as the preceding closed-pattern pilot. Its Go
control uses ordinary nominal pointers, a two-method error interface and a
type switch. Both programs choose the nominal value from input parity, project
the field and branch on divisibility by seven. The programs and controls are
separate retained inputs; neither benchmark substitutes for the other.

A separate diagnostic JIT trace confirms `read` is inlined into `step`.
Native Go also inlines its helpers. The trace includes verifier/default-local
constructors and checked arithmetic paths; it does not establish their machine
code cost or prove allocation elimination. Diagnostic execution overlapped
verification, so its times are not performance measurements. Virtual-thread
allocation counters remain unavailable.

The fresh 48-program window passes 28, with twenty performance misses and no
benchmark failure. Every 104,000 excluded warmup and 97,000 timed checksum
matches. Mixed scalars take 1.500909x Go; source-backed calls take 1.441024x;
the closed-pattern pilot takes 1.843965x and the open-pattern pilot takes
1.989011x. Await's primary 1.018471x passes this window; its preceding misses
remain retained. Warmup, launch/source compilation and steady execution remain
separate. All cohorts/misses stay counted; no gain is attributed to semantic
changes or ordinary timing variation.

An isolated guard-code trial coalesces integer width tests that share the JVM
long carrier, retaining every semantic width/signedness guard. Candidate
797d2bf4 passes focused regressions and has a matching rebuild. In the paired
open-pattern comparison its mean is 2,821,057.576 ns versus 2,806,980.614 ns for
ea143b63: 0.5015% slower, with only one of five cohorts improving. Native Go
averages 1,443,717.768 ns in that paired window. The trial is rejected and never
applied to the worktree. Keep its overlay, source, binaries, raw cohorts and
all 3,000 excluded warmup / 1,500 timed checksums. This repeat does not replace
the primary open-pattern ratio.

A separate JFR diagnostic runs 200 excluded calls and records another 100,
checking every checksum on the same virtual-thread entry path. Its sampled/
TLAB allocation events name only the workload's Left/Right nominal classes;
the native timed control reports zero allocated bytes. This is evidence that
temporary nominal allocations survive in that execution, not an exact byte
total or proof that every other class is allocation-free. Diagnostic execution
overlaps compiler builds and supplies no timing result. Inspect conditional
nominal values and their consumers before selecting a general optimization.

Source/evidence inventory and frozen-source reproductions:
`../docs/perf-baselines/2026-10-27-graal-open-interface-fields-source-manifest.json`.

Next: complete general open values and nominal/proof transport, Error payload
provenance, raw synchronization handles, host IO/extern support and remaining
canonical failures. Profile checked arithmetic, temporary initialization and
shape tests before choosing a general optimization. Full v12 and universal
1.02 native parity remain unmet.
