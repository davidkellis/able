# Empty generic structs and named function values

Status: the language fixes are retained; the singleton-callable optimization is
rejected. Final focused/runtime, compatibility and source reconstruction checks
are recorded in the dated baseline. Full v12 and universal warmed 1.02 remain
unmet.

## Contract and implementation

Sections 4.1.5–4.1.6 require generic evidence and permit explicitly declared
polymorphic callables. Sections 4.5/4.5.1 describe empty structs; sections 7.1,
7.2 and 7.4 define first-class functions and binding. No new syntax, AST or
normative language decision is required.

The generic struct collector rejected singleton-kind declarations. Accept that
kind, reject inconsistent field-bearing singleton ASTs, and propagate the flag
into the same instantiated nominal layout used by other generic structs. Keep
all arguments and constraints even if no field mentions them. Identity is
Tag i32 versus Tag String, not a single erased tag.

Function-value lowering previously demanded a complete concrete context for
all named generic declarations. A single generic declaration now creates a
polymorphic plan through the existing closure family/demand machinery. A
registration-only lambda view retains the original parameters, return, body
and bounds; the cloned function signature retains its original declaration
home. A separate deterministic helper name avoids emitting the direct
specialization twice. Canonical keys include declaration base, home and full
substitution/evidence context. Pointer identity caused duplicate methods;
using a possibly empty JVM name alone conflated different root functions.
Both failed trials are retained in focused logs.

Body names resolve at the declaration; concrete argument evidence resolves at
the caller and remains in specialization identity. Aliases, private helpers,
qualified exports, reordered caller dictionaries, result inference, alpha-renamed
binders, concrete projections and direct calls are covered. Tests confirm each
invocation observes current mutable global state and executes effects.

This is shared nominal/callable lowering. No stdlib, benchmark or named-container
case is introduced. Captured named generic functions, overload families without
a concrete context and unbound generic method values are not newly supported.

## Measured decision

The new runtime-compilation workload is added alongside the preceding 57,
with independent closed-form checksum and native generic Go source. Both
checked Go modes validate its Able source. A proposed singleton carrier cache
was tested in five alternating cohorts with 200 warmups/100 samples each.
It is rejected: 1.00932632 trial/retained in diagnostic
means. Keep every cohort. Native Go remains faster for this workload; claim no
speedup or acceptance from this trial. JFR sampled allocations are not exact
steady-only allocation counts. Ordinary generic closures/captures remain intact.

## Scope and next work

Compatibility is 368/409 with the current frozen canonical library and 355/409 with
the older library, preserving all 407 preceding inputs and every preceding pass. No
fresh full timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The latest accepted preceding window remains 50/57,
with seven misses. Current 58-workload performance is unverified. Full v12 and
universal warmed execution within 1.02 times native Go remain unmet.

The original constructor-alias expression works on the JVM but both checked Go
runtimes fail its name lookup. Shared coverage uses an alias annotation and a
concrete constructor, retaining the original failing probe separately. The
canonical spec/test library gets past the empty matcher and then fails on its
imported unbound method value. Implement that through general receiver matching
and method lexical/evidence handling, without a library-name branch.

Continue general dynamic/nominal ABI, erased evidence and remaining lowering,
public String iterator-size API and the complete 227-heading normative review.
Profile the seven preceding performance misses and the new generic-values row
under admitted whole-window measurements. The historical root ledger failure
must remain visible. Preserve failed experiments, reference gaps and all
preceding fixture/native source identities.

The preceding checkpoint is [canonical synchronization errors](graalvm-canonical-sync-errors.md).
See [dated evidence](../docs/perf-baselines/2026-10-28-graal-empty-generic-values.md)
and its adjacent source manifest for exact reconstruction and next-step inputs.

## Next method-value design

An unbound method value must retain the visible target set and derive its
scheme from the receiver pattern plus owner and method binders. Keep those
binder scopes separate, including shadowed names. At concrete use, reuse the
existing receiver matcher and callable specificity logic; preserve declaration
names, caller dictionaries, privacy and renamed imports in specialization
identity. Emit typed family bridges through the selected method target. Test
multiple receiver instantiations, aliases, own generic parameters, private
evidence, overload ambiguity and concrete callable projections. Do not treat a
method export as an unrelated package function or add an assertions_to case.

## Process notes

Use checked CLI probes as well as fixture harnesses. Inspect whether a legacy
fixture deliberately ends in an invalid program before selecting a compiler
gap. Keep valid main signatures in propagation probes. Locate files with rg
before reading them; snapshot paths are repository-relative. Validate each
mutation before launching dependent builds/tests; the failed cache-source
restoration initially started a superseded suite against the rejected artifact.
The final selected artifact and complete rerun supersede it explicitly. Append
Go tests beyond complete raw strings, preserve all failed logs, and save large
JVM diagnostics to files instead of printing full class dumps.
