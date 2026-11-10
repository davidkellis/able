# Explicit named implementation calls

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Declaration identity and dispatch

Sections 10.2.1, 10.3.2–10.3.3 and 13.8 require named implementations to stay
explicit. Previously their methods were registered on receiver layouts but the
implementation name was neither exported nor callable. The existing imported
named-default fixture failed while importing Fancy.

A package now retains a named implementation declaration and its concrete
instantiations. Selective imports, renaming, wildcard imports and package paths
share that declaration identity. Private namespaces remain local. Duplicate
named imports and collisions with value, function and type names are rejected,
including reversed import order. A local lexical binding retains precedence.
Named dictionaries remain excluded from implicit method calls and upcasts.

An explicit call chooses only that declaration's dictionary, then binds its
method signature. Generic targets use receiver evidence or a complete callable
context. Generic method slots use ordinary specialization and constraints,
with concrete Self bound before argument matching. Calls with additional Self
parameters remain valid when the concrete carrier is known.

The external signature retains primitive or shared nominal carriers. A generated
JVM adapter calls the selected implementation directly. When the selected body
is an interface default, the adapter constructs the view with that exact named
dictionary; calls from the default through self retain its overrides. Default
Self results unwrap to the declared concrete/union carrier. This also handles a
union implementation returning a different alternative. No nominal name gets
a special lowering rule, and no runtime namespace map enters the hot call path.

Adapters participate in the existing callable machinery. Named method values,
partial applications and pipes preserve the same selection and typed argument
order. Namespace privacy and ordinary signature matching still apply.

## Coverage and remaining scope

Focused JVM tests cover imported defaults, two named choices on one receiver,
statics, additional/generic Self, changing union Self results, generic targets
and methods, callable contexts, partial calls, pipes, renamed/package/wildcard
imports, private access and name collisions. Negative checks confirm that a
named implementation alone supplies neither implicit instance dispatch nor
implicit conformance.

The new shared fixture covers imported generic choices, private defaults,
concrete Self results, statics, callable values, partial calls and pipes. Both Go
reference modes pass with strict checking. Their full interpreter suites pass.
The old imported-default fixture passes its direct JVM expected-output check;
the corpus retains its conservative setup-unverified classification.

The repeated corpus passes **183/320**, with three independent executions per
compiled fixture. All preceding 319 fixture inputs and 182 passes are preserved.
Remaining: 115 compilation failures, four output mismatches, ten diagnostics
and eight setup cases unverified. The full spec and canonical AST are unchanged;
all 227 numbered headings still need normative review. This is not complete
v12 conformance.

Generic constructor/HKT named targets, generic statics, incomplete generic
partial contexts, first-class namespaces, fully qualified interface calls and
all import/coherence combinations remain incomplete. General dynamic values
and package identity, patterns/context typing, Awaitable/kernel/stdlib/IO/host
and tooling coverage remain open. The existing Go interface-alternative union
limitation is unchanged.

Compiler: `/var/tmp/ablegraal-v12-named-impls-final`.
SHA-256: `65589c086e66d7a1c412a36f56640b7a21a7ae1fc0c89373b54aecddc9895e62`.
Snapshot: `/var/tmp/able-graal-named-impls-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-named-impls-`.

JVM short checks pass in 47.755s and the disabled-remainder control in 47.462s.
Full Go reference commands pass in 102.234s and 80.940s. Strict fixture checks
pass in both modes and vet passes. The root wrapper validates 320 seeded entries
then stops at its existing evidence-ledger assertion. Its first attempt exposed
the missing new coverage entry, which was added before the successful index
check. No assertion was relaxed. Broad all-package checks were not repeated in
this tranche; the preceding checkpoint retains its admission-count failure.

## Measurement and process

The preceding 25 workloads and their strong native controls stay frozen. The
new named_implementations row dynamically defines two named implementations on
one nominal carrier, then calls a default and a Self result through each. Its
independent checksum is sum(6*i+9), or 3*n*(n-1)+9*n. Native Go calls concrete
functions for both explicit choices. Build diagnostics confirm those functions,
the defaults and their helpers all inline into the native loop.

The harness adds only the new count, checksum and native run case. Its program,
timing and recording functions and all preceding counts/checksums are unchanged.
No previous native workload is switched to the current Go source root.

An early conformance command preceded completion of its compiler build and
failed without executing fixtures. A queued benchmark command observed the gap
between the two reference modes and stopped before timing; readiness now requires
both results and all completion files. A short strict fixture check subsequently
overlapped the first 22-row timing batch. That complete batch remains diagnostic
evidence, including every raw miss. A separately named isolated batch runs after
all validation and profile processes finish. No sample is removed from either.

Keep completion markers explicit when scheduling independent processes. Checking
for the absence of a process at one instant does not establish that a preceding
multi-stage task has completed. Do not start additional verification after the
isolated timing gate has opened.

The isolated scorecard passes **14/26** at 1.02. All **25,750 warmup** and
**5,150 timed** checksums match. The prior 25 rows compare native Go, the preceding
union-interface JVM, the current disabled-remainder control and current JVM.
The new row compares native Go and both current JVM variants; the preceding
compiler is unsupported. Runtime source definition, compile, launch and fifty
warmups are outside the ten timed samples in each of five alternating cohorts.

| Workload missing the native gate | Current / native Go |
| --- | ---: |
| array | 1.624233 |
| text_array | 1.107074 |
| wide_array | 1.592437 |
| float_arithmetic | 1.587989 |
| wide_text_array | 1.318754 |
| spawn_handoff | 1.175912 |
| ufcs_pattern | 1.502176 |
| union_payload | 1.051466 |
| function_overloads | 1.733830 |
| generator_linear | 1.207861 |
| union_interfaces | 1.505763 |
| named_implementations | 1.885634 |

Current/preceding JVM results above 1.02 are float_arithmetic (1.068138), spawn_roundtrip (1.088450), array_method_fold (1.034577), generator_linear (1.030875). All raw misses remain. Fifteen of 25 old Program classes match exactly;
inspected array, float and union differences reorder zero-local initialization.
Other changed class bytes remain available for inspection. Timing differences
are not attributed automatically to named dispatch. Seven generator/future/
union/named traces show no Able compilation/inlining during timed samples,
and no primary first sample exceeds three times the remaining-sample median.
Virtual-thread allocation counters remain unavailable. Representative application
parity and universal native speed remain unestablished.

## Withdrawn concrete-default experiment

A Go overlay compiled an explicitly selected default with concrete Self and
its exact dictionary metadata, avoiding the immediate interface view. It passed
the full JVM short suite in 32.855s. Five-cohort pilots retain 2,250 warmup and
450 timed checksums for named_implementations, interface_values and union_interfaces.
The named row remains about 1.89x native Go; specialization provides no meaningful
improvement. Production keeps the original implementation. Exact source overrides,
an archived experimental backend and an independently identical rebuild retain
the experiment without adding unused production paths.

Keep typed call adapters general, preserve concrete/default definition scopes
and dictionary selection, and profile generated code before assuming that an
interface view survives JIT optimization. Complete the remaining spec gaps and
address every native miss with strong, unchanged controls.

