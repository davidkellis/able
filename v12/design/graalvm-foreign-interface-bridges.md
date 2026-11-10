# Foreign nominal interface bridges

This document records the preceding checkpoint. Current declaration identity,
shared nominal representations and executable published dictionaries are described
in [the shared nominal ABI handoff](graalvm-shared-nominal-abi.md). Measurements
below retain their original compiler scope.

The previous adapter could handle values whose JVM carriers were known to the
caller. A value produced by a separate dynamic compilation instead reached an
unsupported-operation guard, even when nonconformance should return `nil`.
The retained baseline reproduces both that failure and a conforming foreign
object that should adapt successfully. Both Go references handle those cases.

This checkpoint adds explicit proof metadata and typed bridges for supported
foreign values. It does **not** complete the dynamic nominal ABI or v12.

## Representation and selection

Each generated artifact has versioned `able-jvm-interface-proofs` metadata:

- `N` identifies a nominal carrier and its declaration provenance.
- `P` identifies a materialized dictionary, its visibility, implementation
  identity, more-specific alternatives and generated view constructor.
- `U` keeps unmaterialized generic evidence explicit. Missing generated code
  is never converted into a successful nonconformance result.
- `V` records an existing view's interface identities, including inherited
  interfaces. `S` records its typed, object-safe method slots.

Interface identities include declaration provenance and fully bound JVM type
specializations. Slot signatures additionally retain Able integer widths,
signedness and character identity; equal JVM descriptors alone are insufficient.
Nominal provenance distinguishes independent declarations with the same JVM
spelling and includes instantiated struct arguments. Root/import identity and
general nominal conversion still need a complete common semantic encoding.

An erased value first retains a compatible captured view. Otherwise selection
uses the caller's package and visible imports. Executed `dynimport` statements
record dependency edges; a helper called later in the same package sees those
edges. Public evidence follows transitive imports, private evidence belongs to
its defining package, and named implementations do not become implicit proofs.
Ambiguous evidence and unavailable dictionaries remain raised Able Errors.

Proofs published by another artifact cannot establish nonconformance merely
because the carrier's archive has no matching dictionary. Namespace-owned
scalar hints keep those cases explicit until shared nominal conversion can
apply the other artifact's implementation. A new unrelated function definition
does not discard prior hints. Replacing a proof slot replaces its hint, including
visibility. Hints contain no class loader, method handle or compilation history.
The namespace and existing symbol targets retain their ordinary ownership.

## Calls and lifetime

A generated bridge implements the consumer's typed interface. Linking validates
the complete slot signature and obtains exact method handles from the producer's
view. Stable method calls use `invokedynamic` with at most four dictionary guards.
The fallback uses an already linked invoker for additional dictionaries. It does
not extend the guard chain or allocate a new invoker on every megamorphic call.

The selected dictionary and original payload stay together. `Self` returns wrap
the producer's returned view with the same plan. Default methods, inherited
views, primitive results, mutation through aliases and old views after symbol
replacement retain their original behavior. Iterator bridges preserve a
captured close operation; unsupported raw iterator materialization is explicit.
Formatting uses the same captured `FieldText` path as other interface views.

Cold inventories and constructors use `ClassValue` ownership. The producer's
typed-plan cache holds at most 16 consumer requests: an unbounded Class key
would otherwise keep retired consumer loaders alive. A collection check keeps
the producer reachable, verifies 48 consumer dictionaries and observes 48 live
retired loaders before the correction versus 16 afterward. A call site retains
at most four guarded dictionaries. The new machinery adds no global
registry holding every dynamic loader. Existing runtime lifetime policies still
need their broader review; this is not a reclamation proof for the whole runtime.

Only representable slots cross directly: primitives, shared kernel values and
supported primitive-bearing outcomes/services. A shared outer `Outcome` does
not make a nested foreign nominal payload castable to a consumer's class.
Nominal arguments/results, including those nested in `?T` or `!T`, require
general conversion and currently raise a precise boundary Error. Top-level
`Self` has its separate captured-view rule. No named container receives a
special lowering rule.

## Go parity correction

The new shared fixture exposed an independent bytecode bug. A typed local
assignment called the unscoped `matchesType` predicate before lexical interface
coercion. A function using its own private implementation could therefore leave
the local unbound; a later channel receive produced nil and propagation ended
the caller early. Typed slot stores now use the same lexical typed-pattern
matching as the tree-walker. The strict fixture harness exercises both modes.

The shared fixture replaces a function returning a distinct nominal declaration.
The JVM additionally tests replacement using the same nominal spelling. Both
Go modes still reject that latter definition as a duplicate unnamed impl. Its
independent desired-output probe is retained as a reference gap.

## Evidence and limits

Focused checks cover foreign nonconformance, public and private proofs, generic
witnesses and already generated generic slots, primitive slot arguments,
inherited views, mutation, defaults, `Self`, independent same-spelled types,
publication/import visibility, six concurrent dictionaries and redefinition.
The shared fixture is `exec/13_30_dyn_foreign_interface_proofs`.

The original six exact-source probes pass all 18 implementation results after
the change. Independent desired-output probes keep missing generic slots,
unmaterialized blanket implementations, nominal outcome conversion and
separately published implementations visible as JVM failures. Guard tests for
those unsupported boundaries are not counted as language-conformance successes.

The first foreign-call diagnostic spent most samples in method-handle machinery
and the uninlined producer. Bounded dictionary guards remove those hot top
frames. A three-cohort diagnostic changes the mean from 4.394409 ms to 1.109508 ms
against native Go's 1.612526 ms: 0.252482 of the earlier JVM cost and 0.688056x Go.
It ran alongside validation and is unranked. Virtual-thread allocation counters
are unavailable; no zero-allocation claim follows from them.

The appended benchmark uses a foreign mutable counter, a checked interface
adapter and one million typed method calls. The native Go control uses an
interface assertion after the same buffered-channel transport. Its independent
oracle sums cumulative 0/1/2 increments; counts 0 through 199 are checked against
a direct summation and one million calls yield 499,999,833,333. All preceding
70 workloads, their oracles and 164 inputs remain unchanged. The new row adds
five inputs. All 71 checksum smokes pass; the final timing disposition follows.

The selected compiler passes the full JVM short suite (428.852s), including
loader retention and lazy import linking. Both full strict Go fixture suites
pass (131.052s tree, 114.122s bytecode); their runtime/fixture sources and reference
binary are unchanged by the final JVM import correction. Scoped vet passes.
Compatibility is 400/435 in an uninterrupted two-execution corpus run, preserving
all preceding 434 sources, oracles and statuses. Original probes pass 18/18;
seven additional probes pass 17/21, retaining the four JVM gaps above while both
Go modes pass them. The normative 227-heading review remains incomplete.
Unicode was not rerun; the predecessor's 1,093 cases retain their earlier scope.

The broader Go audit and root wrapper still fail older admission/ledger,
semantic-runtime and generated-Go checks. Representative failures reproduce
on the preceding frozen source. Two CLI dependency tests pass with a clean home;
the benchmark home's deliberate stdlib override conflicts with their bundled
source assumption. Final runtime suites use the pinned canonical stdlib/kernel.
A default-library generic union failure reproduces on old/new compilers. Invalid
environment and stale plugin-cache runs remain retained. The correct bytecode
run uses `-exec-mode=bytecode`; the accidental earlier selector is recorded.

## Import linking and measurements

The first complete foreign-bridge compiler6 window passes quiet admission and
scores 58/71 means at the unrounded 1.02 limit, retaining 13 misses. All 710,000
warmup and 120,000 timed checksums match. Several scalar programs regress because
a dynimport inside their hot helper repeats concurrent-map bookkeeping.
That entire qualified window is retained for compiler6, rather than transferred
to the selected compiler7.

An executed dynimport now records visibility during its first call-site link,
then returns an empty constant target. Its owner and imported name are fixed;
namespace import edges are monotonic. Function targets still relink separately
on redefinition. The [Java invocation API](https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/invoke/package-summary.html#timing-of-resolution)
specifies first-execution linkage and permits concurrent bootstrap attempts;
the set update is idempotent and thread safe. A regression checks untaken helper
imports, concurrent first use, repeated calls and later redefinition. In a
concurrent three-cohort diagnostic, typed-integer processing costs 0.007473 of
the earlier JVM cost and boolean arrays 0.516766. These are unranked diagnostics.

Two full 71-row attempts on the selected compiler are interrupted by unrelated
Go builds at commands 65 and 3. The monitor terminates only its active benchmark
process group. Both attempts remain unqualified; all 64 completed reports from
the first attempt are independently checked and retained without composing
windows. The earlier 25-row compiler5 window was stopped for the cache ownership
correction and also remains unqualified. Unrelated processes were not signalled.

A separate quiet window qualifies only the new foreign-interface workload at
0.634667x matched native Go: 973395.434 ns JVM versus
1533711.248 ns Go. Five alternating cohorts exclude 1,000 recorded
warmups per process, then time 100 invocations. All 10,000 warmup and 1,000 timed
checksums match. Every raw mean, cohort and threshold decision is independently
verified. Each invocation adapts once, then makes one million typed mutable
calls. Repeated adaptation, megamorphic methods and nominal projections still
need dedicated measurements. This is not a complete frontier qualification.

The selected compiler is `a07004276eff2272014aa0e5aa233372aade0dce5672998ce0eb79d050a67107`;
the reference is `9871c2d991aca55d3afbbf44dd8a50956ef45f7ef0c9dfaf14ade892fd8d5f71`.
Workspace and frozen-closure builds produce identical binaries. The validated
closure contains 6,406 existing inputs and two earlier deletions. Final document
updates are recorded separately from validated runtime source/data. The normative
spec is unchanged. Complete source/evidence:
[measurement record](../docs/perf-baselines/2026-10-30-graal-foreign-interface-bridges.md),
[source manifest](../docs/perf-baselines/2026-10-30-graal-foreign-interface-bridges-source-manifest.json).

## Continue

Complete nominal argument/result conversion and canonical identity across
artifacts, first-use generic slot generation, generic proof materialization and
runtime proof selection for known static carriers. A separate artifact's hint
cannot substitute for executing its dictionary. Complete callable/value/union
dispatch, remaining compatibility failures and the full normative review.
Retain every measured performance miss. Full v12 and universal warmed 1.02
remain unmet.
