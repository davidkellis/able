# Retained compiler context for merged generic slots

Date: 2026-11-09
Status: merged native slot increment; full project acceptance remains open.

Merged `dyn.def` generations now retain the compiler inputs needed for late
captured generic slots: declaration origins, nominal prefixes, prior globals,
callable bindings, imported declaration snapshots and evaluation context.
Old views preserve their captured dictionary; fresh views can instantiate the
selected generic override/default after publication. Private helpers use their
original namespace, observe compatible replacement and share live root cells.

Fresh validation: 95 JVM roots pass without skips (maximum 13.52s).
The new fixture passes both official Go harnesses in both execution modes.
JVM corpus: 539/558 pass, preserving all 557 preceding sources/oracles/outcomes.
Nine raw compile failures and ten default unverified diagnostics retain their
previous disposition; all ten exact strict diagnostics pass separately.
Thirteen actual-checkout roots, scoped vet and an identical compiler rebuild pass.
The original wrapper retains the same three inherited admission/budget failures.
No Go runtime/checker, AST, spec semantics or canonical stdlib implementation changed.

Fresh warmed comparisons against standalone handwritten native Go both qualify:
original source path 0.309864x (484.094 vs 1562.279 ns),
merged-definition path 0.330360x (495.158 vs 1498.843 ns).
Each call resets state and executes the full 1000-step accumulation loop.
All ten cohorts and upper descriptive intervals meet 1.02, and all ten timed
windows are JIT-clean with active regular-entry level-4 JVMCI guest code.
JVMs receive 320000 excluded warmups per cohort; Go receives 100. All 3201000
warmup and 80000 timed payload rows are checked. Each exact timed JAR also passes
320000 warm calls and 18 changed inputs, including wrapping overflow.
No older qualification transfers to this compiler or to an untimed actual binary.

Full v12 and application-wide <=1.02x remain unmet. Consumer constraint/dependent
dictionaries, nominal slots, nested ownership graphs and other performance misses
remain. Previous pipe/cleanup windows keep their original compiler scopes.
Tasks retain virtual threads and caller-side spawn preparation. Heavy jobs remain
serial under the original 3 GiB cap, 2 GiB high, zero swap, 128 pids and 8 GiB
host reserve. Observed peak: 1.485 GiB; no OOM observed.

A separate non-generic compiled-backed dependency control prints 8/51/9 in both
the frozen and candidate Graal compilers. Both Go CLI modes stop after 8 with an
undefined Item error. Those failures remain separate evidence for dependency-state
and compiled-backed namespace investigation; no replacement oracle was selected.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementation questions remain explicit. Frozen workspaces and archives stay
read-only; the canonical external stdlib is unchanged.

Workspace: `/var/tmp/able-graal-generation-context-1f0zso6w`.
Compiler: `aa5a36bb1fa5c95259f940f188e42eab5c2c7a6768f9f82e03689c8378a6f71b`. Source inventory: `source.json`, 6139 files.
Record: `../docs/graal-merged-compiler-context-2026-11-09.json`.

## Implementation

`scoped_context.go` captures compiler inputs before resolution mutates working
prefix/type maps. Its JSON-owned snapshot has no AST pointers, inferred output
caches or copied runtime values. It restores declaration provenance, dynamic
root files, prior globals, callables, nominal graphs/prefixes, available/retained
type-import snapshots and evaluation flags. Incoming nominal graphs are merged
with collision checks. Ambient compiler state is restored on exit.

The source snapshot remains versioned and optional. Original source-only owners
retain their existing path. Merged owners advertise the new generic capability
only when their compiler context is present. Contexts requiring unresolved
AST-owned root producer-function capabilities still do not acquire that capability.
The ordinary method specializer continues to instantiate the captured method
identity; consumer implementation selection is never repeated.

`Dyn.loadScoped` gives a helper its original namespace. `DynLocals.link` consults
the original executable owner's publication state instead of treating the helper
as an empty, unpublished package. Thus retained private stateful helpers can be
called and later compatible definitions invalidate ordinary native sites. No
helper method is published over a user definition, and module initialization is
not replayed during specialization. Steady calls retain typed method handles.

This increment keeps the native signature/struct receiver boundary from the
preceding work. It does not admit nominal arguments/results or discard method
constraints. Existing exact class-image/receiver checks remain. Generic Self
results, general caller proofs and wider representation conversions remain work.

## Coverage and remaining controls

Fixture `13_58_merged_generic_context` checks one-time root setup, a retained
private helper, live receiver/global aliases, a generic default through its
original scope and helper replacement after the slot is already linked.
Both Go harnesses pass in both modes; coverage-index registration is included.
Focused tests additionally cover immutable compiler-input snapshots, dynamic
imported type headers/private defaults, original/fresh views after publication,
ordinary scoped arrays and cold cancellation/retry. Each JVM root has a 59-second
limit; fixture children keep 50-second deadlines.

The separate static-dependency control is deliberately non-generic. It establishes
that the dependency-state discrepancy predates this change; the Go missing-Item
failure prevents claiming a reconciled oracle. Raw source, outputs and compiler
identities remain in `static-dependency-state` and `static-dependency-state.json`.
The earlier static-imported-header generic probe is diagnostic, not acceptance.
Do not silently turn either observed result into canonical v12 behavior.

Both performance cases use the same independently optimized native Go state and
loop, with one extra excluded definition step for the merged case. Go may inline
and devirtualize normally; no Able-to-Go baseline is used. Normal host activity
is permitted, every cohort is retained and all compilation/deoptimization spans
are checked. The wrapping oracle uses an independent closed form; varied counts
check post-warmup fallback on the exact artifacts. Initial source compilation,
definition/specialization and JIT warmup remain separate recorded phases.

Next: consumer dictionaries/dependent obligations, nominal slot/ownership graphs,
compiled-backed visibility and imported dependency state, plus native-Go misses.
Keep this workspace immutable after sealing and use a fresh workspace for new work.
