# Kernel Array capacity contracts

Date: 2026-11-08 (local session date)

Array reserve now reaches the producer-owned ordinary callable ABI for dynamic
values, saved/bound/partial/safe members and captured receivers. Existing callable
fields and scoped functions retain precedence. Ordinary nominal structs named
Array retain shared nominal lowering. This is the §6.12.0 syntax/kernel buffer
boundary; no named stdlib container or benchmark receives a special branch.

## Argument and failure contracts

Both direct reserve and with_capacity now supply signed i32 expected context
and perform ordinary conversion. Context alone did not reject a concrete i64
carrier: the previous constructor silently truncated 4294967296_i64 to zero.
Unsuffixed literals and contextual generic results work; narrower signed values
can widen. Concrete i64/u32 and oversized i32 literals cannot silently narrow.
The same emitter serves read_slot/write_slot without changing their contracts.

Negative valid counts raise catchable Able Errors. Construction previously threw
an uncatchable Java IllegalArgumentException; native reserve previously accepted
a negative count as a no-op. The Go constructor/reserve hooks now use the Able
raise signal instead of returning a host diagnostic. Rescue handles these raises;
or still handles returned failures only. Ensure runs on a failed reserve.
Receiver/count evaluation order, saved receivers and data/alias preservation are
covered. Spawn argument conversion occurs in the caller; a negative count that
passes conversion fails in the task when reserve executes.

Successful public reserve returns actual void and never shrinks. Native reserve
keeps its existing exact minimum backing allocation rather than adopting the
separate geometric capacity-metadata setter policy. The raw Go reserve hook
still returns its original opaque handle. Direct Array.set remains !void;
indexed assignment still yields the assigned value on success. Writes of nil,
false and Error remain successful stores. No parser/AST change, canonical stdlib
edit or normative spec change is needed; declarations already use i32/void.

## Validation

Final compiler: `ed72c06802ea17a5f96ee1f8e22ef6b9c49c4266d21f21b3bb1cd5eea945d591`.
Workspace: `/var/tmp/able-graal-array-capacity-r6ecv_dt`.

- 107 affected JVM roots/107 subtests and 250 affected Go roots/74 subtests pass, without skips.
- All 552 strict execution fixtures pass in each Go mode and official harness:
  2208 explicit fixture passes. Both AST modes pass all 183 fixture IDs plus
  54 scheduler children with the existing explicit warn checking policy.
- Fresh JVM corpus: 533/552 pass, nine compile failures and ten diagnostic
  cases unverified by the default driver. The previous 550 sources, oracles and
  statuses are byte-for-byte unchanged. Separately, all ten strict diagnostics
  match exactly and emit no artifact; they are not relabeled raw corpus passes.
- Scoped vet, nine fresh actual-checkout roots and four new-fixture passes pass.
  All 6098 selected actual source inputs match. The actual compiler has its own
  hash and inherits no measured performance result.
- The original required wrapper still exits before Go on the same inherited
  budget/admission labels: test_checked_artifacts_are_current,
  test_current_design_does_not_admit_a_prototype and
  test_three_family_reach_without_backend_does_not_admit.

Each test root uses a fresh process with a 59-second deadline; corpus children
use 50 seconds. All changed/new source files remain below 1000 lines. The full
monolithic suite is not claimed. A first focused constructor failure was fixed
before the final build. The first corpus driver failed before running cases
because ast.py shadowed Python's stdlib ast. Renaming it to run_ast_fixtures.py
allowed all twelve final batches to complete. Both attempts remain recoverable.

## Current limits and next work

Isolated controls with the canonical Array import reproduce three pre-existing
constructor gaps on both previous and current compilers: first-class
Array.with_capacity, direct spawn Array.with_capacity, and a nonlocal return
inside the constructor count expression. Earlier probes without the import or
with duplicate main files are retained as invalid controls. Do not infer these
limitations from the invalid probes or call the constructor graph complete.

Go canonical receiver-bound nullable generic omission remains separately
reproduced in the predecessor workspace; shared fixtures provide explicit nil.
Next finish constructor/producer capture graphs and nonlocal operand control
flow, storage handles, metadata compounds and conversion results, and explicitly
reconcile uninitialized nonnullable slots. Complete iterator-close failure
propagation, normative/foreign coverage and native-Go application rows.
General coercion into void-containing unions, inferred/top-level propagation,
nil/void Error implementations and non-callable field collisions remain unchosen.

Fresh complete pipe is 1.646708x handwritten native Go after excluded warmup.
All five cohorts remain; JIT-clean windows: True.
Row qualified: False. No speed change is attributed to the
capacity correction, and no older workload qualification transfers. General
tasks still use virtual threads; polling quantum 1024 and the 1 ms time gate
are unchanged. The predecessor's JFR informs follow-up hypotheses only and is
not a profile of this selected compiler. Full v12 and universal <=1.02x remain unmet.

All heavy work uses the original serialized 3 GiB/2 GiB high/zero-swap runner,
128 pids and an 8 GiB host reserve. Pre-publication observed peak: 1.554 GiB;
no OOM observed. Owned rebuildable cache allocation removed: 0.972 GiB.
Sources, binaries, raw checks, timing records and failed controls are retained.
Frozen predecessors, archived workspaces and canonical external stdlib remain
untouched. Use a fresh workspace after sealing this checkpoint.

Validation: `v12/docs/graal-kernel-array-capacity-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-kernel-array-capacity.md`.
