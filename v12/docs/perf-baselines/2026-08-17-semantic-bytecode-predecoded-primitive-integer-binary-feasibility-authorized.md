# Semantic Bytecode Predecoded Primitive Integer Binary Feasibility Authorized

Date: 2026-08-17

Decision: authorize a live, general, fail-closed predecoded binary plan for
direct primitive integer carriers of at most 64 bits. Retain the test-owned
model, exact current-corpus inventory, and this record. No production executor,
image, ABI, compiler, stdlib, legacy interpreter/runtime, language, dependency,
selection, benchmark-specific, nominal, or WASM change was made in this
feasibility tranche.

## Immediate question

Five profiles of each newly selected semantic-bytecode application identified
`Executor.integerBinary` as the only exact bounded CPU owner present in all
three: 4.76% cumulative CPU in `future_await_race`, 9.11% in
`future_pipeline`, and 12.40% in `mutex_ledger`. The question was whether
executor preparation can safely replace repeated operator/result-type string
interpretation with checked primitive facts, and whether the resulting ceiling
is large enough to justify a live A/B tranche.

The answer is yes for direct primitive integer carriers through 64 bits. It is
not yet established for heap-backed 128-bit carriers. The small plan has a
2.440x local measured speedup, remains allocation-free, is represented in all
three applications, and can reject every dynamic, nominal, malformed, float-
division, or wide shape back to the existing general path.

## Exact current-corpus inventory

The inventory recursively decodes every function, initializer, closure, and
callable image in seven current feature-covering applications:

- `array_slice_window`;
- `distance_field`;
- `fixed_width_128`;
- `future_await_race`;
- `future_pipeline`;
- `monte_carlo_pi`; and
- `mutex_ledger`.

It covers 1,460 images and 1,208 binary instructions. Exactly 76 instruction
occurrences have direct static primitive integer operand/result shapes: 61
small and 15 wide, across 27 distinct shapes. The remaining 1,132 instructions
are dynamic or nominal at preparation and therefore gain no plan. There are no
integer `/`-to-`f64` occurrences in this corpus.

The three selected applications contain 16 eligible small-plan occurrences,
and every application is represented. Their exact static shapes use `i64 +
i64 -> i64`, `i64 * i64 -> i64`, and `i64 == i64 -> bool`. The seven-
application row encoding is 3,716 bytes and repeats at SHA-256
`b4b24c26815a5f4ed1cae6c0a8dd73d2ec7ad01a05ebb202e5ad3fe140b01e9e`.

The 15 wide occurrences span seven shapes in `distance_field` and
`fixed_width_128`. They remain explicitly outside authorization because the
current carrier is heap-backed and its arithmetic/comparison behavior requires
a separate arena, sign, and lifetime proof. Inventory does not imply live wide
eligibility.

## Test-owned proof

Preparation accepts only exact built-in spellings for `i8` through `i64`,
`u8` through `u64`, `isize`, `usize`, and the existing primitive
`ArrayHandle` carrier. It predecodes the operation enum and exact operand and
result auxiliary carrier facts. Comparisons require a Boolean result;
arithmetic requires a non-narrowing direct small-integer result.

The model rejects dynamic and nominal types, qualified or generic primitive-
looking names, whitespace variants, integer `/` to `f64`, unknown operators,
malformed result types, narrowing results, static nominal dispatch, and all
128-bit shapes. Execution also checks that both runtime auxiliary carriers
still equal their prepared facts; drift returns to the general path.

The planned executor matches a separate model of current small-integer
execution across 203,643 boundary-value combinations covering arithmetic,
division/remainder, bitwise operations, shifts, signed/unsigned comparisons,
mixed carriers, and result masking. Deterministic sample plans encode in 377
bytes at SHA-256
`3f8a5892a360bc248c6b86f3fefaf2fb0afaf20dcf21dcaa32525c78e22c34f3`.

## Measured ceiling

Five one-second benchmark repetitions ran serially on CPU 15 with one Go
worker, a 2 GiB Go memory limit, warm disk-backed caches, and allocation
reporting:

| Path | Samples (ns/op) | Mean | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| Current string/type dispatch | 21.56, 21.44, 21.65, 21.59, 21.64 | 21.5760 | 0 | 0 |
| Predecoded plan | 8.997, 8.787, 8.821, 8.844, 8.760 | 8.8418 | 0 | 0 |

The plan is 2.440227x faster locally and removes 59.0202% of modeled operation
time. If every sampled `integerBinary` cycle in each profile were eligible,
Amdahl upper bounds would be 2.89% for `future_await_race`, 5.68% for
`future_pipeline`, and 7.90% for `mutex_ledger`. These are ceilings, not
claimed application gains: live execution coverage and surrounding executor
costs can reduce them, which is why repeated verifier-backed A/B remains the
retention gate.

## Authorized live shape

Executor preparation may attach a small optional plan to an already decoded
binary instruction only when the operator, both static operand types, and the
static result type meet the exact test-owned rules and no static nominal member
dispatch applies. Frame execution may try the plan only when both actual cells
are immediate integers with the exact prepared auxiliary carriers. Any failed
fact or guard must execute the unchanged general `binary` route.

The live tranche must preserve current checked semantics, errors, signed and
unsigned comparisons, masking, shift behavior, and `/` handling. It does not
authorize wide integers, new opcodes or image fields, relaxed validation,
boxing, callbacks, interpreter crossings, broad execution-context ABI work,
primitive-looking nominal aliases, or named-container rules.

## Verification and scope

- the exact inventory passes and is stable across three repeated runs;
- the model, corruption guards, parity proof, deterministic encoding, and
  zero-allocation guard pass three times in 4.096 seconds;
- the complete semantic-runtime package passes in 26.704 seconds;
- the five-pair microbenchmark completes in 16.274 seconds;
- both new test files remain below 1,000 lines and every test remains below one
  minute;
- work used disk-backed `/var/tmp`, no more than two Go workers, and a 2 GiB
  Go memory limit; and
- production behavior and external timings are unchanged, so no application
  A/B was due in this production-neutral tranche.

## Next recommendation

Next implement the live fail-closed predecoded small primitive integer binary
plan and run repeated verifier-backed A/B measurements for
`future_await_race`, `future_pipeline`, and `mutex_ledger`.

Why: the exact shared owner is general, represented in all three programs, and
has a stable 2.440x local ceiling without allocations or boundary crossings.

What it entails: attach the optional plan during existing executor
instruction preparation; guard exact immediate-integer runtime carriers;
retain the general path for every mismatch, nominal/dynamic instruction,
integer float division, and wide carrier; add preparation/execution/fallback
and full semantic-runtime guards; then compare at least five interleaved
baseline/candidate verified runs per application under fixed affinity.

Why it matters: this is the first measured cross-program opportunity to move
repeated semantic decisions out of the hot frame loop while keeping Able
primitives in native carriers and never crossing into the legacy interpreter.
The live A/B will determine whether that local gain survives at application
scale and therefore whether the production change is retained.
