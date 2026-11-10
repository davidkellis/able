# Typed local named functions

Status: the implemented local callable cases and full regression checks are
recorded in the dated baseline. Full v12 and universal warmed 1.02 remain unmet.

## Lowering and lexical ownership

Named functions introduce values into their current scope (7.1.3), retain generic
inference and optional binders (7.1.4–7.1.5), and use lexical mutable storage (7.2).
The JVM resolver now represents local declarations with the existing typed lambda
machinery. Compiler metadata records their declaration names and block groups;
parser output and the canonical Go AST structure remain unchanged.

Resolve peer function names before their bodies. Predeclare typed callable slots,
create all peer cells together at block entry, then write each function value at
its original declaration. Self-recursive and mutually recursive closures keep
those same cells. Reads before initialization retain the existing ordinary Error
path. Re-entering a block creates new peer cells, preserving escaped iterations.
Monomorphic functions with inferred returns wait for preceding lexical bindings.
Local overload groups remain explicitly unsupported rather than silently losing
one definition.

Generic named closures reuse callable families, typed specializations and shared
projection adapters. The enclosing parameter/capture semantic types and ambient
substitutions identify their context before block locals exist. Capture metadata
is completed at the declaration, after preceding bindings and peer callable slots
are available. Existing specialization signatures receive the final capture ABI.
No runtime value map, reflective call or interpreter dispatch is introduced.
The existing inferred-parameter/free-binder normalizer applies to local functions.

Ordinary captured declarations also receive fresh cells when evaluated again,
so distinct loop iterations do not share one reused local slot. Function peers
are initialized together instead; recreating an individual peer cell at its
later declaration would strand closures holding the earlier cell. Lowered
function declarations remain statement values, not assignment-expression values.
All nominal translation remains general, without container-name cases.

## Reference checker

Local function signatures now retain explicit/inferred type parameters, bounds,
where clauses, definitions and constraint obligations. Shared binder resolution
resolves all names before peer-dependent bounds, and lambda metadata resolution
uses that same helper. Calls through aliases now instantiate independently and
reject missing interface evidence. Ambient type parameters remain outer binders.

General type reference resolution now includes nested function, Result and union
annotations through the existing lexical type resolver. Previously, a callable
inside an Array annotation became Unknown, and local callable return annotations
could lose their signature. The Go runtime implementations are unchanged; both
checked CLI modes and strict fixture harnesses exercise the checker correction.

## Verification and limitations

Compatibility is 371/411 with the current frozen canonical library and 358/411
with the older library. All 410 preceding fixture inputs and passes are
preserved. No fresh full timing window is accepted. No continuous idle admission
on the shared host; no measurement started. The last accepted preceding window
remains 50/57, with seven misses. Current 59-workload performance is unverified.
Full v12 and universal warmed execution within 1.02 times native Go remain
unmet.

Tests cover mutable scalar captures, concrete projections, inferred returns and
parameters, outer generic specializations, self/mutual generic recursion, escaping
monomorphic and polymorphic factory results with independent state, fresh loop cells, shadowing, declaration order, where constraints,
missing bounds and both private caller first-use orders. The new shared source
09_07 runs through both checked Go CLIs, both strict fixture harnesses and verified
JVM execution. The unchanged 09_06, 07_16 and testing-library fixtures also pass.

The full JVM suite passes. The first strict Go run exposes an in-process fixture
print callback returning nil where the CLI returns void. End the new !void helper
with an explicit empty do block; preserve the original input, failed full run and
unchanged expected output. Final targeted JVM/tree/bytecode checks and both full
strict Go suites supersede that fixture failure. Root wrapper ledger failure
remains independently recorded. All 1,093 Unicode cases pass.

The separate local UFCS probe is still unsupported: both checked Go modes print
7 and 1 for 3.combine(4), while the JVM cannot lower the local named method
candidate. Direct local calls and held values pass; this missing callable-pool
category remains explicit next work. Recursion tests use explicit result annotations;
the separate inferred-result recursive sum prints 15 in both checked Go modes
but still fails JVM lowering. Keep that negative probe as well.

227 headings; 47 without a mapped fixture and 48 without a passing fixture. This
is an inventory, not completed normative review.

Continue local UFCS and overload values, forward/inferred recursive signatures and broader
escaping polymorphic callable contexts; verify any remaining cases before claiming
all local declarations. Complete dynamic/nominal ABI, erased evidence, contextual
and eval gaps, host/async and the 227-heading normative review. Public String
iterator-size API remains undecided. Profile the seven accepted timing misses and
the two newer callable workloads. Inspect float conversion guards and dynamic-call
inlining without removing required overflow or boundary behavior.

Keep all 130 preceding benchmark sources/harnesses unchanged. Existing generic
closure and polymorphic closure workloads cover the shared typed closure machinery;
no new benchmark or special lowering is introduced by this tranche. Exclude and
record warmup, require quiet admission and observe the whole window. A failed or
contaminated window does not establish the target.

Process: use rg --files before choosing source names, keep command working
paths consistent, wait for builds to finish before invoking outputs, and append
Go tests only beyond complete raw strings. Inspect the full checked fixture paths,
not just CLI runs; their print callbacks differ. Preserve failed candidates and
fixtures with their source hashes. Keep commentary intervals under one minute.

[Preceding checkpoint](graalvm-unbound-method-values.md).
[Exact artifacts and reconstruction](../docs/perf-baselines/2026-10-28-graal-local-named-functions.md).
