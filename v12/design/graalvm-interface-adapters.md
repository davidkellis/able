# Explicit interface adapters and import-scoped proofs

The §6.10 entry point `dyn.as_interface(value, Interface)` was absent from
the JVM compiler and both Go interpreters. The original reproducer rejected
the JVM lowering and reported a missing member in both Go modes. This tranche
adds the entry point and reuses ordinary interface conversion and captured
method dictionaries. It does not complete the general dynamic nominal ABI.

## Implemented boundary

The JVM accepts concrete, fully bound interface definition values, including
bindings of those definitions and generic interface witnesses. Known values,
optional/Result values and finite unions return an optional interface view.
Successful conversion retains nominal identity, mutation visibility, defaults,
generic slots and exact-`Self` returns. Re-adapting an existing compatible view
keeps its captured dictionary. Static-only methods remain unavailable through
the interface lens.

Erased semantic snapshots first check their saved interface view. Otherwise,
the compiler's known implementation layouts supply checked conversions through
the same nominal translation rules. Primitive identities distinguish logical
widths, signedness and `char`. Known nonconformance returns `nil`. Ambiguous
concrete conversion is a compilation error; ambiguity discovered from an erased
or alternative value raises an Error at runtime. Adaptation does not catch
arbitrary failures and relabel them as nonconformance.

The compiler evaluates value and definition arguments once, in source order.
Generated adapter methods isolate their temporary locals from surrounding loop
frames. Outcome joins preserve verifier state across nested conversions. The
optional interface result is an internal JVM representation of ordinary Able
values, not a new AST node or language construct.

Foreign or otherwise unrecognized nominal carriers still raise an explicit
unsupported-boundary Error. Returning `nil` for every unknown class would
silently reject objects that actually conform. The exact-source foreign-object
probe expects `true` for nonconformance; both Go modes pass and the JVM remains
unsupported. A shared nominal proof/adapter ABI, including generic interface
slots and redefinition, is the next required step. This entry point must not be
described as a complete implementation of §6.10.

## Go reference corrections

Both Go modes register the same native entry point and capture dictionaries in
the caller's package. Existing views preserve their producer's choice. The
tests exposed three pre-existing scope problems:

- Unnamed implementations were rejected globally, even when defined in
  different packages. Registration now enforces coherence within a package.
- Public implementation lookup ignored imports. Lookup now follows the import
  closure; private implementations remain local. Successful imports invalidate
  cached proof selections. Host-created VMs without an Able package retain
  their explicitly loaded public implementation environment.
- Several fast argument-binding paths converted interface arguments in the
  callee's scope. They now use the caller's scope after canonicalizing the
  parameter type. This also fixes the stdlib testing framework's registration
  through `register_framework` in bytecode mode.

No named container receives a special lowering rule. The shared Go AST, parser
grammar, v12 spec, frozen workspaces and archived stdlib snapshot are unchanged.
The AST fixture `alias_reexport_impl_ambiguity` keeps its source and checker
oracle; its runtime oracle now expects the precise import-scope ambiguity
diagnostic instead of rejecting the second package at registration.

## Coverage and evidence

Two exec fixtures cover adapters and package scopes. Their expected outputs are
18 and 11 lines. JVM tests also cover receiver evaluation, wrappers, unrelated
interface views, primitives, generic witnesses and ambiguity. Six independent
CLI probes supply five cross-runtime successes and the retained foreign-nominal
gap: 17/18 implementation results pass. Error-valued adapters are inspected by
matching; `or` would intentionally handle a returned Error as a failure.

The derived compatibility matrix is 399/434. All preceding 432 fixture sources,
oracles and statuses are unchanged. It includes two explicit replays: the new
scope fixture after correcting an invalid free-function/interface name
collision, and the persistent-map fixture after a 20-second compile timeout
under concurrent validation. The latter compiles in 7.85 seconds on replay,
with the original timeout, compiler, source and two executions. The original
run remains evidence; this is not a single uninterrupted corpus result.

The final JVM suite, both strict Go suites, checker/vet and all 1,093 Unicode
comparisons pass after the fixture helper was renamed.
The root test wrapper still fails its inherited historical ledger check.
Neither that ledger nor exclusions were changed to obtain a pass.

The unchanged 69 benchmark workloads and one new adapter workload pass checksum
smokes: 140 excluded warmup and 700 timed checksum checks, with 164 source inputs.
All preceding 161 inputs remain byte-identical. The new native Go reference
uses the same two mutable objects, missing-object case, buffered transport,
interface methods and independent integer checksum as the Able workload.

## Warmed dispatch cost

A delayed JFR profile samples the original large adapter method in the hot
loop. It samples no hot view/carrier allocations; this is not proof of zero
allocation. Splitting successful proof dispatch from cold nonconformance and
unsupported-ABI checks removes that hot method from the later profile. Both
paths retain the same semantics, and no adapter cache or nominal-name branch
is introduced.

An unranked three-cohort comparison uses 1,000 excluded warmups and 100 timed
calls per process, alternating native Go, the original compiler and the split
compiler. The mean times are 3,806,017.73 ns native, 12,472,084.98 ns before and
4,108,928.98 ns after. The split costs 0.329450 of the preceding JVM time but
still costs 1.079587 of native Go. These are diagnostics, not an accepted quiet
window or evidence that the 1.02 requirement is met. Virtual-thread allocation
counters report unavailable; the profiles provide only sampling evidence.

The full 70-workload plan retains the earlier rows and settings: 1,000 warmups,
five cohorts, 100 samples except the existing await row, 700,000 warmup and
119,000 timed checksum checks. The completed window passes quiet admission and
continuous monitoring, with no unrelated build/test activity observed. Every
checksum matches. The independent score is 63 passes, seven performance misses
and no failed benchmarks. All preceding 161 inputs remain byte-identical; the
new workload adds three inputs.

| Workload | Warmed JVM / native Go |
| --- | ---: |
| Float arithmetic | 1.078738 |
| Wide boolean array | 1.035105 |
| Spawn handoff | 1.235027 |
| Recursive quicksort | 1.209610 |
| Canonical ratio | 1.021108 |
| Nullable dynamic field reads | 1.497201 |
| Dynamic interface adapters | 1.070251 |

The canonical ratio remains a miss at the unrounded 1.021108 ratio. Direct
dynamic field reads pass at 0.573752. The selected adapter mean is
3,946,102.20 ns versus native Go's 3,687,080.90 ns. This qualified result
supersedes the unranked adapter/native comparison for the selected compiler;
the earlier paired comparison remains evidence about the dispatch change.
No universal performance or full-spec completion claim is justified.

## Operational lessons and next work

Force-relink tree-sitter before attributing parser failures to language changes.
Use consistent toolchain/cache settings for the host and extern Go plugins;
an isolated build cache resolved the stale parser and `internal/goarch` plugin
ABI failures encountered here. Those failed runs remain separate from the
final validation. Workspace and closed-overlay builds reproduce the selected
compiler and reference binaries.

Keep uncommon validation outside the hot proof dispatch. Restore verifier
locals at joins, and keep raising scratch slots separate from parameters.
Give test helper functions distinct names when the test is about dictionary
scope rather than UFCS ambiguity.

Complete the shared dynamic nominal/interface ABI, including unknown carriers,
generic slots, captured evidence and atomic redefinition. Keep the adapter's
remaining CPU cost and the other six measured misses, heterogeneous callable dispatch,
namespace/protocol scope, atomic multi-arm await review, static Array lookup
and the 227-heading normative review open. Full v12 and universal warmed 1.02
remain unmet.

Source and retained evidence:
`../docs/perf-baselines/2026-10-30-graal-interface-adapters-source-manifest.json`.
