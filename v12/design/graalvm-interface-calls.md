# Qualified calls and captured composite interfaces

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Concrete calls and default bodies

The unified callable pool incorrectly discarded methods classified static-only
because of additional or nested Self, even when the receiver was concrete.
Concrete methods and bound values now participate with their recursively
substituted signatures. Existential calls still reject static-only signatures.
Nominal Eq/PartialEq equality uses applicable interface slots, including a safe
captured PartialEq view; a free function named eq cannot supply an operator.
Arithmetic, ordering and the complete operator surface remain open.

Defaults on a known concrete carrier now compile with that carrier and the
selected dictionary in their Self metadata. This allows defaults to call
inherent methods and other visible contracts. The selected dictionary fixes
its own interface slots; it does not hide unrelated visible interfaces.
Definition-owned free names and generic bodies retain their original homes.
Interface-carrier defaults retain the erased safe route, while static-only
methods keep their declared carrier. Classification uses the existing raw
signature metadata rather than attempting to re-resolve a generic signature
without its interface substitutions. An initial classification attempt exposed
that mistake in the qualified kernel test; the corrected full suite passes.

## Explicit interface qualification

InterfaceName.method(receiver, ...) now selects that interface's implementation
for a concrete receiver, preserving target specificity, privacy and named-impl
exclusion. Package paths and resolved aliases use the existing type resolver.
Generic slots share ordinary specialization. Typed method values, partial calls
with sufficient context, pipes and statically constrained generic calls use the
same adapters. Existing named implementation behavior remains covered.

For an incoming interface view, qualification selects its captured slot and
never repeats consumer implementation selection. Generic safe methods remain
callable. A static-only signature is rejected before emission. An exact Self
return retains the originating view, including an inherited slot whose JVM
signature names a base interface. A checked view cast preserves the fully bound
receiver type without changing the JVM interface ABI or converting nominal
payloads.

## Composite dictionaries

An interface containing only base obligations can capture independently selected
constituent implementations. The canonical AST represents these obligations as
base interfaces; no AST field or parser mapping changed. The compiler combines
slots only after every constituent has a valid, unambiguous proof on the same
carrier. Conflicting slots are rejected. Synthesized dictionaries are internal
captures and never enter ordinary implicit method lookup as extra candidates.

Each non-generic slot retains its original function. Generic slots retain both
the composed dictionary identity and the original implementation's lexical home.
Private implementations from two producers remain distinct after consumer
imports, copies, generic calls and Self-returning methods. Payload identity and
aliasing continue through the shared nominal/interface lowering.

This does not establish every intersection conversion. Constituents with
different declared union carriers and interface-valued source composition remain
incomplete. Inherited required-method delegation, constructor/HKT targets,
generic statics, incomplete generic partial contexts, general first-class
namespaces and all coherence/proof cases also remain open.

## Go reference corrections and coverage

Interface definition qualification now precedes ordinary UFCS in both Go modes.
The previous order could inject the namespace itself as an extra receiver when
a free generic function shared the selected method name. Qualified lookup uses
the declaration identity, searches inherited signatures, and invokes an incoming
view's captured slot. Qualified Self results preserve that original view.

The shared fixture exercises concrete and captured qualification, callable
values, concrete Self methods, inherent defaults, generic/private composite
slots and retained Self results. Both strict Go modes and both full interpreter
suites pass it. The old default/composite fixture and named/inherent fixture
also pass their existing expected outputs on the JVM.

A separate reference limitation remains: while capturing a producer's private
constituent, Go can admit a consumer's competing public implementation and report
ambiguity. The original failed probes remain evidence. The stronger JVM test
uses that competing consumer and passes. The shared fixture uses a separate
nominal producer payload, where both references agree; it does not claim the
unresolved scope case as a reference pass.

Repeated JVM conformance passes **186/321**, with three independent executions
per compiled fixture. All preceding 320 fixture inputs and 183 passes are
preserved. Remaining: 113 compilation failures, four output mismatches, ten
diagnostics and eight setup cases unverified. The full spec and canonical AST
are unchanged; all 227 numbered spec headings still need normative review.

Compiler: `/var/tmp/ablegraal-v12-interface-calls-final`.
SHA-256: `d0d01744b8da9696b4f4d3f488a84ad46a52c39f84db33ff8a66aec58d4f3409`.
Snapshot: `/var/tmp/able-graal-interface-calls-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-interface-calls-`.

JVM short checks pass in 39.657s and the disabled-remainder control in 43.648s.
Full Go interpreter commands pass in 97.823s and 79.304s. Strict fixture checks
in both modes and vet pass. The repository wrapper validates 321 seeded entries
and then stops at the existing evidence-ledger assertion. Broad all-package
checks were not repeated; their preceding admission-count failure remains in
historical evidence.

## Warmed measurement

All preceding 26 workloads retain their frozen strong native controls. The new
qualified_composites workload dynamically defines two constituent implementations,
captures their composite, copies through an inherited Self default, mutates the
shared payload, then calls qualified methods. Its checksum is sum(4*(i+1)), or
2*n*(n+1). The native control preserves the aliasing and mutation while allowing
all concrete functions to inline. Go diagnostics confirm those inlines.

The harness adds only the new count/checksum and native run case. Existing
workload inputs/counts/checksums, source generation, timing and recording remain
unchanged. All validation completion markers are required before timing starts;
no additional checks run during the primary cohorts. Warmup is fifty executions,
followed by ten timed samples in each of five alternating cohorts. Definition,
source compilation and process launch are outside those samples.

**15/27** meet 1.02, including the new row at **0.910285x Go**. All **26,750 warmup**
and **5,350 timed** checksums match. The preceding 26 rows compare native Go,
preceding JVM, current disabled-remainder control and current JVM. The preceding
JVM is unsupported on the new row, which has native Go and both current variants.

| Workload missing the native gate | Current / native Go |
| --- | ---: |
| array | 1.602529 |
| text_array | 1.147465 |
| wide_array | 1.571434 |
| float_arithmetic | 1.409111 |
| wide_text_array | 1.342946 |
| spawn_handoff | 1.183714 |
| ufcs_pattern | 1.514495 |
| union_payload | 1.040968 |
| function_overloads | 1.727986 |
| generator_linear | 1.292985 |
| union_interfaces | 1.492811 |
| named_implementations | 1.895035 |

Current/preceding JVM misses remain for spawn_roundtrip (1.021152), wide_integer (1.024338). Both have identical Program bytecode in the comparison. Sixteen of 26 old
Program classes match exactly; changed classes and raw dumps remain available.
Default method signatures intentionally change on concrete carriers. Timing
variation is not attributed automatically to a source change.

Eight generator/future/union/named/composite traces show no Able compilation or
inlining during timed samples, and no primary first sample exceeds three times
the remaining-sample median. Virtual-thread allocation counters remain
unavailable. Full v12, representative application parity and universal native
speed remain unestablished.

## Next work

Complete remaining interface carriers, inheritance/coherence/constraints and
operator protocols; nested/contextual patterns, dynamic namespace/value ABI,
Awaitable/kernel/stdlib/IO/host/tooling, every native miss and representative
applications. Preserve the selected stdlib pin and old evidence. Invalid pinned
source declarations need a documented dependency update rather than invented
compiler declarations or silently edited cache inputs. Keep receiver evidence,
raw dynamic safety and originating dictionary identity distinct when extending
qualified calls or composite proofs.
