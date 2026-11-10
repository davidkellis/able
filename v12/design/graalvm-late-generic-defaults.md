# Late native generic interface defaults

Status: implemented and qualified for the closed forwarding subset.
Parent: `/var/tmp/able-graal-generic-slots1` (sealed).
Current evidence: `/var/tmp/able-graal-late-defaults1`.

The retained failure loaded a producer before a runtime consumer requested a
new generic interface specialization. Earlier request transport can prepare a
known specialization before producer compilation, but cannot modify an already
captured method table. v12 §10.3.4 requires instantiation of the captured slot.
An explicit override must remain selected, and calls inside a default must use
that same captured view.

The compiler now admits a bounded, closed subset of defaults after loading.
The producer records which generic slots actually captured the interface
default. The evidence belongs to the concrete captured view class in its defining
archive. It includes the declaration family, method, generic arity, semantic
parameter/result patterns and a canonical body recipe. Explicit implementation
methods receive no default evidence, even if their text resembles the default.

A recipe can read non-receiver parameters and scalar literals, return them, or
call an existing non-generic native slot on the first receiver. Calls and their
arguments remain ordered. Multiple expression statements and explicit returns
are supported. The recipe cannot read globals, call free helpers, examine a
concrete representation, select an inherent method, or return/pass a Self value.
Constraints, dependent evidence and nominal argument/result transport remain
outside this path. A declaration without a retained package type context also
provides no default evidence.

The consumer specializes an eligible recipe into ordinary JVM methods. The
lowerer emits exact interface calls directly; ordinary method/UFCS resolution
would risk selecting a different implementation. A cold linker uses the helper
only when the native specialization is missing and the producer's captured
proof matches the consumer's proof. The helper receives the existing foreign view
and invokes its original slots through exact native handles; it creates no
temporary consumer interface wrapper. Primitive carriers
and ordinary assignment conversions remain in use. No runtime AST evaluator or
producer recompilation participates in this path, and no producer initialization
or receiver copying occurs.

Stable captured adaptation and conformance checks now use bounded class guards.
A positive adaptation cache entry retains its linked dictionary with a null
receiver; every use attaches the current captured receiver. It never caches a
newly selected ambient implementation. A separate captured-conformance predicate
caches immutable class metadata. Neither cache can replace a captured choice
with a newly published implementation. Four classes per call site receive
native guards; additional classes retain the general checked path. Replacement
classes miss their old guard and link independently.

A native producer specialization always takes precedence. A missing or different
proof, an explicit generic override, a body with a declaration helper/global,
or an unsupported carrier keeps the existing inspectable unavailable-slot
failure. These are remaining implementation gaps, not completed conformance.
The linker reads optional evidence from the defining archive rather than a
parent loader's resource. Consumer helpers resolve through the requesting
artifact's loader. Its bounded request cache retains the caller identity.

Focused checks cover private captured methods against an inherent-method
collision, live aliases, argument effects, Self-copy dictionaries, multiple
native result carriers, producer replacement, refusal to substitute a default
for an override, refusal to capture consumer globals, and mismatched proof
rejection. The six-line shared source fixture passes both Go interpreter modes
and the JVM. The previous compiler fails that identical source at the new generic
slot; the current compiler passes.

Two new workloads load the source producer before defining the runtime consumer.
One keeps a single interface view through a loop; the other reacquires a view
on each iteration. Both request a generic default forwarding to a private native
slot and check an independent arithmetic-series oracle. The equivalent Go
factory and methods remain ordinarily optimizable. Short checksum timings do
not establish the warmed performance target.

Keep compiler sources, embedded Java, test inputs and package file discovery
frozen throughout the complete JVM suite, including child compiler builds.
After validation, qualify each measured workload independently with recorded
warmup, alternating cohorts, whole-host quiet admission and recursive JIT-phase
checks. Never transfer a preceding compiler's speed scores. Preserve the
original sources/oracles and all failures. Full v12 conformance and universal
warmed execution within 1.02 times native Go remain open.

Artifact audits identify the producer's concrete view through its published
implementation proof. A consumer adapter also advertises ordinary slot records;
a slot name alone does not establish producer materialization. Treat an absent
or null method-request array as an empty request set, then verify the actual
producer archive and its captured-default record. Preserve the failing audit
attempts alongside the corrected classification.

The first warmed candidate exposed a repeated-factory bottleneck. Profiling
identified `ForeignInterfaces.captures` and its per-value ClassValue lookup as
the dominant sampled work. A guarded adaptation path reduced dictionary-link
lookup, and a guarded immutable captured-proof predicate removed the remaining
hot class-metadata lookup. Forwarding helpers also call native captured slots
directly. Receiver-release and six-class polymorphism controls cover these
changes. The early warmed trial remains unselected, including its timeout.

Every timing plan must select its workload explicitly when an adapter exposes
multiple rows. An omitted selector ran a second workload in the first new
window; preserve that failed trial and run separate complete windows after
correcting the selector. Never reuse its partially completed result.

Late runtime consumers can now specialize closed generic interface defaults
without rebuilding or reinitializing their producer. Producer-owned evidence
proves that the captured slot selected that default. The specialized native
helper uses guarded adaptation and calls the original captured private slots.
It preserves receiver aliases, argument effects, Self-copy dictionaries and
saved views across producer replacement. Existing native specializations keep
precedence.
Explicit overrides and defaults needing declaration globals/helpers are never
replaced with a consumer default.

The JVM short suite passes (816.378s,
2252 pass events). Both strict Go interpreter suites pass
(263.244s treewalker, 251.302s bytecode;
3259 pass events each). All 107 checksum smokes pass,
with 268 benchmark inputs retaining the preceding 262 unchanged. The six-line
shared fixture, thirty-two boundary-count checks, captured-proof rejection,
six-class polymorphism and receiver-release checks,
previous-compiler negative control, scoped vet and byte-identical frozen rebuild
pass. Every passing leaf test takes less than one minute.

Conservative source compatibility is 456/478. All 477 preceding sources,
expectations and reviewed statuses are unchanged. Five repeats of each of two
scheduler-dependent fixtures preserve their existing mismatches. Nine compile
failures, three output mismatches and ten unverified diagnostics remain; all
227 normative heading reviews remain unverified. The root runner still fails
three historical spec-fingerprint checks. The specification and external
runtime inputs are unchanged.

The two new late-consumer workloads qualify at
0.083348x (one factory) and
0.080525x (repeated factory) native Go runtime after warmup.
All nine preceding controls are freshly qualified on this compiler. Every
selected cohort and upper descriptive interval meets 1.02. The other 96 checksum
workloads receive no performance qualification from these results.

Full v12 conformance and the universal warmed <=1.02 native Go target remain
unmet. Late arbitrary generic overrides and defaults requiring declaration
state still need their original executable graph and live storage. Constraint
dictionaries, dependent obligations, consumer-only nominal arguments and
remaining overload, live-reference, dynamic-typing and return contexts remain
open. Missing proof or unsupported materialization retains an inspectable
unavailable-slot failure.

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-late-generic-defaults.md).
