# Bytecode-Frontier Architecture Reconciliation Retained

Date: 2026-08-17

Decision: retain the general admission-accounting repair and the shared
executor capability source. No new runtime capability or performance claim is
retained. The authoritative next lane is a repeated semantic-bytecode
performance refresh for the three unlike applications that newly reach actual
production selection.

## Evidence repair

The production `semantic-bytecode` selector already included the complete M4
future/channel/mutex support returned by `semanticruntime.M4FeatureSupport`.
The 66-application admission tool included only print and hypot. Its prior
"same 12 admitted" result therefore described an obsolete audit support
profile rather than the live selector.

`semanticruntime.FeatureSupport` is now the single executor-owned list for
print, hypot, and M4 structured concurrency. The CLI and admission audit both
consume that function. This centralization preserves the exact production
capability set while preventing future audit/selector drift.

The admission report is schema version 2 and now distinguishes four boundaries
for every application:

- required program-image features and reachable preflight-only functions;
- program-image preflight under the old audit profile and current selector;
- actual `NewInstanceForProgram` plus `NewExecutor` preparation; and
- the CLI's pre-start program-argument selection rule.

Every unique required boundary records its occurrence count, whether it blocks
the old audit profile or current production, and its general architecture
owner. Owner projections admit an application only when every current blocker
belongs to that one owner. Mixed filesystem, dynamic-call, flow, executor, and
argument rows therefore cannot inflate a candidate.

## Corrected 66-application boundary

All 66 applications load, typecheck, lower, decode, and audit without error.
The old audit profile and the current production surface separate as follows:

| Boundary | Old audit profile | Current production surface | Difference |
| --- | ---: | ---: | ---: |
| Program-image preflight | 12 | 27 | +15 |
| Executor preparation | 4 | 7 | +3 |
| Actual CLI selection | 4 | 7 | +3 |

The 15 preflight-only gains are real retained concurrency capability, but 20
of the 27 preflight-admitted applications still fail executor preparation on
an unresolved call target. Explicit program arguments independently prevent
selection before lowering. Counting either group as semantic execution would
silently measure the fresh legacy-bytecode fallback.

The four applications admitted under the old audit profile and through the
current executor are `array_slice_window`, `distance_field`,
`fixed_width_128`, and `monte_carlo_pi`. The three newly reconciled actual
selections are:

- `future_await_race`;
- `future_pipeline`; and
- `mutex_ledger`.

Each new selection ran three independent times with selection tracing. Every
run reported `selected before program evaluation`, exited successfully, and
passed the canonical external Ruby verifier. The nine-row live record hashes
to `ace1ab7a952f6c4e911ecfd4ff79e8edd825946865aeaf7c69eafbeee98385fb`.
No fallback or mid-instance crossing was accepted as semantic execution.

## Architecture-owner ranking

The largest exact general owner is end-to-end program-argument services. It
combines the CLI's explicit-argument pre-start rule with the repeated internal
`__able_os_args/0` executor boundary. Removing that owner alone projects eight
unlike new selections:

- `concurrent_audio_voices`;
- `concurrent_graph_visitors`;
- `concurrent_packet_codecs`;
- `concurrent_scene_tiles`;
- `concurrent_state_machines`;
- `concurrent_stateful_pipeline`;
- `concurrent_tree_folds`; and
- `versioned_telemetry_pipeline`.

This owner clears the three-unlike-application gate. A live implementation is
not part of this tranche. It will require one semantic argument snapshot that
constructs the language-level `Array String` graph directly in the semantic
heap, supplies the empty snapshot to ordinary no-argument launches, passes
explicit CLI arguments before execution, and never converts through legacy
`runtime.Value` or falls back after start.

The next projections are two applications each for structured stdout/write
effects and mutex-await service, then one or zero for every other eligible
owner. Exact unresolved static targets remain separate. In particular,
`__able_hash_map_set/3` is classified as an ineligible named-container native
call and cannot authorize a compiler/runtime special case.

## Determinism and verification

Three independently rebuilt, executor-complete 66-application matrices are
byte-identical at SHA-256
`2537ddcbed841651030767f767bbd7a36d413e3dd981c363645270b6996a04eb`.
The durable JSON is compact to keep the record below the 1,000-line file
limit.

Verification passed:

- focused capability, boundary classification, exact-call separation, and
  single-owner projection guards three times;
- all semantic ABI packages, with `programlower` the slowest at 57.107 seconds;
- semantic runtime in 23.329 seconds, including the explicit audit-import
  allowlist;
- CLI in a 6.908-second semantic lane and a 53.195-second complementary lane;
- driver and typechecker packages; and
- three externally verified live runs of each newly selected application.

All touched Go and Markdown files remain below 1,000 lines. Work used
disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB memory limit. No
canonical stdlib, legacy interpreter/runtime, compiler, language, dependency,
nominal lowering, benchmark-specific behavior, or WASM change was made.

## Next recommendation

Next refresh semantic-bytecode performance for `future_await_race`,
`future_pipeline`, and `mutex_ledger` against their equivalent Python and Ruby
applications.

Why: these are the only three unlike applications newly proven to reach the
production semantic executor. Their current semantic performance is unknown,
and expanding the executor before measuring them would hide whether the
retained single-owner architecture is already competitive or has a shared
runtime cost.

What it entails: add a verifier- and trace-guarded semantic-bytecode benchmark
mode if the harness cannot already express it; run at least five independent
fixed-affinity Able/Python/Ruby pairs per application; retain every sample and
average; distinguish preparation/cache cost from execution without excluding
either from end-to-end results; and profile the largest shared owner if any row
misses the 1.052632x target.

Why it matters: this converts corrected admission into the first broad
application performance evidence for the interpreter-free semantic executor.
After that measurement, the qualified program-argument service is the next
admission tranche because it can add eight unlike applications without a
legacy value conversion boundary.
