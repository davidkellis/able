# Canonical Future payload storage and typed dynamic handles

This is an implementation checkpoint, not completion of Able v12. The spec
hash remains `ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
The relevant contracts are generic type identity/invariance (§4.1.7), function
calling (§7), task publication and observation (§12.2–12.3), await (§12.5), and
explicit dynamic boundaries (§6.10). No AST, spec or canonical stdlib change
is required for equivalent anonymous union order.

## Representation and identity

An erased JVM FutureTask reference does not identify its stored payload. The
preceding compiler correctly rejected equivalent Future signatures because a
task could memoize one union class while another view cast it to another class.
Removing that rejection alone previously produced ClassCastException.

`future_payload_abi.go` now defines canonical payload storage through the shared
callable normalizer. A spawned worker converts its result before publication.
Explicit `.value()`, implicit value reads and native Future await arms first
read that storage and convert immutable components into the semantic view.
Await arrays adapt every arm before selection. Source-defined Awaitable arms
and channel callbacks keep their ordinary semantic result protocol.

The original task object remains shared. Status, cancellation, failure and
memoization stay on that object. Nominal payload objects and arrays are never
copied. Function values retain their closure cells and captured implementation
proofs. A returned !T remains one language result, without another result layer.
Named union identities and primitive widths remain invariant.

`boundary_value_conversion.go` places conversion scratch in small static helper
methods, outside the caller's loop and exception frames. Helpers use raw loads
from their own parameters. Await collection locals end with the expression;
otherwise a skipped loop path can reach a frame requiring uninitialized locals.
The original verifier failures remain in the raw probes.

Future metadata, specialization identities and union alternatives now describe
canonical stored payloads. Generic inference can merge equivalent storage views
only when complete member equivalence, physical storage and proof guards agree.
Array/iterator metadata normalizes an element only if its physical carrier
already agrees. This preserves mutation through existing aliases and does not
introduce nominal-type or benchmark-specific lowering.

## Dynamic boundary

Future tags contain the complete logical payload/proof identity, canonical
nested class graph and scalar value tag. Publication retains the declaring
program Class. `DynFutures` checks both logical identity and actual nested Class
identity between the caller and target loader. The existing nominal declaration,
class-image and dependency-closure checks control representation sharing.
A stable typed Future call then uses a direct method handle.

Dynamic arguments retain handles until the selected parameter type is known.
Scalar parameters use compiler-generated typed observers, preserving original
raised errors and FutureError cancellation. Reverse composition of argument
filters makes value observations execute left to right. Void parameters discard
the handle. Integer and f32-to-f64 widening follow the ordinary primitive rules.
Typed Future results use their declaration tag and a Future destination hint.
Broader dynamic result/value contexts still need work, as the condition probe
below demonstrates.

The loader control changes a generated union's class image and updates its
metadata digest, forcing an isolated representation. The selected compiler
rejects the bridge as an Able Error. Removing Class identity validation causes
a ClassCastException. The first mutation draft failed javac because it left an
unreachable checked catch; it is retained and excluded from accepted controls.

## Verification and remaining work

Future tasks now store a canonical payload representation. Explicit value
reads, implicit reads and await selections decode it into the caller's semantic
type without replacing the handle or copying mutable payloads. Equivalent Future
arguments also retain generic array aliases. Typed static/dynamic Future bridges
check logical payload identity and loader identity at link time; scalar argument
contexts use typed observers with left-to-right evaluation and normal errors.

Full JVM short passes (651.123s, 2061 pass events). Fresh full strict Go suites
pass (224.845s treewalker, 216.502s bytecode; 3218 events each). The final 78-line
fixture is separately checked on all runtimes. Scoped vet and byte-identical
closed rebuilds pass. Compatibility is 427/460 with every prior 459 source,
oracle and status unchanged. All 85 checksum smokes pass; 203 inputs preserve
all preceding 201. Short timings remain unranked. All 35 exact JVM probes pass;
both Go modes pass 29, with checker, scheduler, failed-Future argument and
payload-invariance differences retained. Four additional invariant Future
signatures reject. Ten accepted mutations fail without compiler/runtime build
failures; the rejected Java mutation draft is retained separately.

The dynamic Future producer/observer workload measures 0.128146x native Go,
with a descriptive paired 95% interval of 0.126726–0.129572. All five cohorts
and the upper interval meet 1.02 on this compiler. JVM warmup is 10000 calls
per cohort; native Go receives 100 cache/scheduler warmups. All 50500 warmup
checks and 1000 measured checks pass. Quiet admission and full monitoring pass;
no JVM compilation or invalidation overlaps the timed phase. The first,
unqualified run retains overlapping JDK compilation spans.

The preceding compiler fails the new workload before a valid checksum and has
no speed score. No qualification transfers to the preceding 84 workloads.
Indexed propagation used as a Future receiver still rejects on the JVM;
implicit Boolean Future conditions also need correction (the JVM's static and
dynamic paths disagree, while both Go modes use handle truthiness). Other
mutable nominal conversions, private-proof joins and dynamic publication remain
open. All 227 normative heading reviews remain unverified; the root runner
retains three historical spec-fingerprint failures. Full v12 and universal
warmed 1.02x native Go remain unmet.

The 35 exact JVM probes include static and runtime-defined callbacks, explicit
and implicit reads, unit/option/result payloads, await literals and arrays,
mutable aliases, generic array mutation, unions, wide primitive alternatives,
static/dynamic crossings, cancellation, scalar widening and failures, observation
order, void parameters, and redefinition. Four invalid Future signatures reject
width changes, extra alternatives, distinct named unions and mutable array
payload changes. Existing private-proof and callable invariance tests stay green.

Fresh strict Go suites exercise the final common fixture with the goroutine
executor. Its spawned suites explicitly end in void: the Go fixture print stub
returns nil, unlike CLI print. The original serial hang, goroutine nil-stub
failure, SIGQUIT dump and corrected short/full checks remain retained. The first
full JVM/corpus read used the preceding fixture text; fresh final-fixture checks
cover the current text on the identical compiler. Every prior corpus row is
unchanged; only the new fixture is replaced with its explicitly recorded replay.

Two exact open reproducers are retained in `open-probes1.json`. Both Go modes
print 17 for `(tasks[0]!).value()`; the JVM reports a union/FutureTask mismatch.
For a function returning Future bool resolved to false, the JVM prints false
statically and true dynamically; both Go modes print true in both paths.
Do not turn these failures into passing coverage or request a new language
choice for a compiler context bug.

The closed source chain has 7163 inputs and 757 accounted compiler-package
inputs. All 543 external runtime/stdlib input hashes remain unchanged. The
selected delta has 33 files, all code below 1000 lines. Compiler
`00cfc6e3f7d62b26b4077ffa11aa87a1a8012c22630d098101080ab85a36f36b`
rebuilds byte identically. Frozen source, rejected drafts, exact probes, full
checks, smoke artifacts and both timing attempts are retained through the
[dated record](../docs/perf-baselines/2026-10-31-graal-canonical-future-payloads.md).
