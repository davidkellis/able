# Semantic-bytecode static-call association feasibility authorized

Date: 2026-08-17

Decision: authorize one guarded live resolver tranche. A single
name-independent program-image association rule covers all eight projected
applications and exposes two later dispositions without adding an observed
call name, container name, application branch, or interpreter boundary.

## Exact inventory

The inventory starts from every `ProgramFunctionReachable` function and closes
transitively over statically selected `ProgramCall.TargetFunction` records. It
then recursively inspects each function image, closure image, and callable
image. This avoids both the old first-error bias and unrelated dormant stdlib
code.

Across the eight projected applications it finds 22 exact-source sites:

- eight imported zero-argument sites, one in every application;
- fourteen one-argument construction sites across five applications;
- 20 sites with a unique selected function identity; and
- two later builtin dispositions with no selected callable identity.

The deterministic 31,653-byte inventory has SHA-256
`3663da6d2c730baaea3a66d86c5ce79fbdef3af3cff5df0e7a86e4a1c0834f0b`.

## General defect and modeled rule

The current resolver first agrees on source, name, arity, and normalized image
and program-call owner. It then derives an owner from the selected function's
qualified-name text and requires a substring match. That second inference is
not valid for either imported free functions or aliases:

- the imported free-function rows normalize both owners to `os`, but the
  selected callable text yields `args`; and
- the generic static Array rows normalize both owners to `KernelArray`, but
  the selected callable text yields `Array`.

Consequently the current owner gate rejects 18 otherwise exact selected
functions: eight imported free-function rows and ten generic static Array
rows. This exactly explains the four `args/0` and four first
`with_capacity/1` errors observed after the argument-snapshot candidate.

The test-owned model uses the already frozen structural records instead. It
requires exact source, compatible call kind, exact package identity for
local/imported calls, exact concrete owner identity when present, compatible
arity, and one selected function whose package, name, and parameter count
agree. A statically selected member may retain a `dynamic` image owner only
when the whole-program record itself is not dynamic and supplies that exact
function identity. The rule never infers ownership from qualified-name
substrings.

The model associates 20 sites across all eight applications. Eighteen are new
associations and two preserve already valid imported/member associations. It
fails closed for missing or mismatched source, dynamic program calls,
incompatible kinds, package or owner mismatch, arity mismatch, missing or
mismatched callable identity, unsupported target flags, and ambiguity. The
fail-closed table uses arbitrary operation and carrier names, demonstrating
that neither observed call name nor a nominal/container identity participates
in the rule.

## Enumerated later dispositions

Two exact-source sites remain outside the model:

- `concurrent_graph_visitors`: inside `Queue<T>.with_capacity`, a member image
  target corresponds to a builtin program-call disposition with a dynamic
  owner and no selected function; and
- `versioned_telemetry_pipeline`: inside
  `TelemetryWindow<T>.with_capacity`, an imported kernel target corresponds to
  a builtin program-call disposition with no selected function.

They are not evidence against the structural association rule, and the live
tranche must not silently convert them into static calls. They remain explicit
later boundaries for renewed executor-preparation inventories.

## Verification and retained state

The inventory/model lane passes three times in 8.312 seconds. The full
`internal/semanticruntime` package passes in 28.527 seconds. The feasibility
file is 602 lines, and both test lanes remain below one minute.

Only test-owned evidence and this dated record are retained. No production
executor, program/image ABI, compiler, CLI, stdlib, legacy runtime or
interpreter, language, dependency, application-specific, non-primitive
nominal, benchmark-specific, or WASM behavior changed. No application A/B is
due for a production-neutral feasibility model.

## Next tranche

Implement the guarded structural association in the live resolver, replacing
only the qualified-owner substring inference after exact whole-program
selection. Add synthetic regression guards for every fail-closed case and run
three repeated executor-preparation inventories across all eight applications.
The live result must move all 18 currently rejected function-backed sites to
their frozen callable identities while leaving the two builtin dispositions
unresolved. Remove the candidate if it broadens dynamic resolution or changes
an unrelated call.

This is important because it repairs a shared metadata-association defect
before the semantic argument snapshot is reconsidered. Only a live, complete
preparation inventory can show the next true admission boundary while keeping
values and calls wholly inside the semantic runtime.
