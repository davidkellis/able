# Dynamic declaration scope — 2026-10-31

Dynamic package definitions now retain parsed nominal declarations, aliases,
private helpers, methods, implementations and imports for later extensions.
Retained nominals keep their source declaration identity; redeclarations get a
new identity. Replacement invalidates an old callable when the new declaration
has no supported public callable target. Failed definitions preserve the prior
snapshot. Existing initialized program state is kept without replaying its
initializers. Public/private implementation changes replace the same proof group.

Full JVM short passes (627.953s, 2071 pass events).
Both full strict Go suites pass (276.565s treewalker,
263.486s bytecode; 3227 events each). The shared fixture checks
seven output lines. Scoped vet and byte-identical closed rebuilds pass.
Compatibility is 429/462; all preceding 461 sources, oracles and statuses remain
unchanged. All 87 checksum smokes pass with 208 pinned inputs, preserving all
preceding 205. Short timings are unranked. Five accepted mutation controls build
and fail. Two exact programs agree across the JVM and both Go runtimes; additional
replacement and method-redefinition differences are retained.

The retained-declaration workload measures 0.077817x native Go, with a paired
descriptive 95% interval of 0.075644–0.080049. It meets the 1.02 limit in all five cohorts and the upper descriptive interval.
Quiet admission and whole-window monitoring pass, with no JIT compilation or invalidation overlapping measured calls.
JVM warmup is 100000 calls per cohort; Go receives 100. All 500500 excluded warmup
and 1000 measured checks pass. The previous compiler cannot run this workload
to a valid checksum and receives no speed score. No warmed qualification
transfers to the preceding 86 workloads.

A later dynamic function still cannot read an earlier mutable global on the
JVM; both Go runtimes return 7 in the retained reproducer. Fully dynamic typing,
value/type/callable interchange, relative namespace routing, generic exports,
and broader mutable nominal/proof publication remain open. The Go runtimes also
report ambiguous overloads when replacing a method and differ in private-import
errors. All 227 normative heading reviews remain unverified. The root runner
retains three historical spec-fingerprint failures. Full v12 and universal warmed
1.02x native Go remain unmet.

The measured program installs a generic `Box T`, alias, private adjustment
function and method in one definition, then installs a scalar function using
those declarations in a second. The loop calls that export one million times.
Native Go performs the same record construction and arithmetic through ordinary
inlinable functions. The independent checksum is `n*(n-1)/2 + 7*n`, or
`500006500000` at one million. Neither compiler receives a benchmark-specific rule.

| Implementation | Mean time per million iterations |
| --- | ---: |
| Native Go | 446463.198 ns |
| GraalVM | 34742.642 ns |

Five independent process cohorts alternate order on CPU 0. Each implementation
has 100 measured calls per cohort. Initial compilation, launch, dynamic install
and warmup remain separate from the measured loop. Every warmup and sample
checks its checksum. Whole-host build/test monitoring and JVM compilation logs
supply admission and phase evidence. The harness has excluded 20ms pauses before
warmup and after all samples to separate teardown from its conservative 2ms JVM
clock margin. The audit scans all nested JIT XML nodes. Both earlier timings
remain unqualified. A short checksum smoke is not qualification.

Raw evidence: `/var/tmp/able-graal-dynamic-declarations1/timing4/primary.json`,
`primary-monitor.json`, `review.json`, `progress.json`, per-cohort JVM logs and
`plan.json`. Full runs, accepted mutation controls, superseded attempts, source
closures and retained merged dynamic units are included in
`2026-10-31-graal-dynamic-declaration-scope-evidence/` and its source manifest.
See [the design](../../design/graalvm-dynamic-declaration-scope.md).
