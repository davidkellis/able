# Bytecode semantic-runtime M2R whole-program closure retained

Date: 2026-08-03

## Decision

Retain M2R. The program image now freezes and validates the complete
dependency-ordered `driver.Program`, and all three governing applications
again pass pre-start semantic-runtime admission.

M2's package-local codec and lowering remain retained. M3's historical
entry-only no-go remains valid evidence, but its missing-closure blocker is
closed. M3 may now restart as a separately gated opt-in executor tranche.

No production interpreter, VM, runtime, compiler, CLI, stdlib, language,
fixture, benchmark, dependency, compiled native carrier, or WASM execution
changed. No benchmark, named-container, or non-primitive nominal rule was
added.

## Retained implementation

`programlower.LowerProgram` now consumes the loader's full module graph and
merges every package-local image into one deterministic namespace. It remaps
strings, types, sources, imports, definitions, parameters, functions,
globals, initializers, call targets, capabilities, and required features.

The whole-program schema now records:

- struct fields and union variants;
- interface bases and signature-definition links;
- method and implementation function links;
- generic parameters, interface arguments, and constraints;
- globals and dependency-ordered initializer bodies;
- function-owned and initializer-owned calls and features; and
- exact reachable-function and required-feature flags.

Imported and receiver calls use the typechecker's exact method selection or
general package binding resolution. Explicit host functions take precedence
over imported Able wrappers. Callable-parameter invocations are classified as
dynamic and remain preflight-unsupported if reachable; they are not
misrepresented as static targets.

Reachability starts from entry `main` and every initializer target. Only
reachable structural functions and required unsupported effects block
preflight. Unreachable stdlib functions remain frozen for complete ownership
without forcing a legacy fallback. Initializers are always required.

The program format is AST-free and versioned. Validation checks every index,
range, owner, code identity, function mode, definition member, call
disposition, feature owner, and required/reachable relationship before state
allocation.

## Governing evidence

| Application | Modules | Functions | Flow / structural | Reachable flow | Definitions / members | Globals / initializers | Calls | Dynamic calls | Image bytes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Fixed Width 128 | 7 | 298 | 254 / 44 | 11 / 11 | 358 / 667 | 11 / 11 | 238 / 238 disposed | 9 unreachable | 1,337,107 |
| Distance Field | 8 | 365 | 316 / 49 | 1 / 1 | 367 / 709 | 11 / 11 | 230 / 230 disposed | 9 unreachable | 1,614,168 |
| Array Slice Window | 6 | 166 | 152 / 14 | 9 / 9 | 316 / 539 | 11 / 11 | 154 / 154 disposed | 3 unreachable | 844,143 |

All three exact execution closures have zero reachable structural functions
and zero reachable unresolved calls. Their whole-program reachability flags
match the independent typechecker-backed execution analysis at 11, 1, and 9
functions.

The only required features are declared scalar host effects: print for Fixed
Width and Array Window, and print plus `able.math.hypot` for Distance Field.
All callable-parameter dynamic calls belong to unreachable generic Option,
Result, Array, or Iterable helpers and therefore do not authorize execution
or force fallback.

Every image is byte-identical across two independent lowerings and
byte-identical after decode/re-encode. The checked identities are:

| Application | Program image SHA-256 |
|---|---|
| Fixed Width 128 | `77a10f43c40da95984113294f6feb8757edf2388609ac39f3ebb2e5834fc3031` |
| Distance Field | `af4c9c8ba8f51b112c73f1049712f651f21a1b263b76dcbcddb59b00c54f3614` |
| Array Slice Window | `9a3f98e6d58327fc873ff909499518b395bf1c679d308c2d19615571958bc58b` |

The checked JSON is
`2026-08-03-bytecode-semanticruntime-m2r-whole-program-closure-retained.json`
with SHA-256
`7a65b7ebed7aa233cf7dae37bb33928d5ddc0f96e269691d4fc14c43b8454cb8`.

## M5I dependent refresh

M5I intentionally changed flow code and type metadata, invalidating the
frozen program identities above. The checked JSON now carries the current
deterministic closure authority:

| Application | Flow / preflight-only | Image bytes | Current program image SHA-256 |
|---|---:|---:|---|
| Fixed Width 128 | 268 / 30 | 770,993 | `73450437c2d79daca19559e169440f3d184e1d108a90c90d7339144e9c415b60` |
| Distance Field | 334 / 31 | 903,300 | `f9c0996814902de73d8242f7e93b651717f57ff2679e9b2e9e816ffcefb65fe7` |
| Array Slice Window | 155 / 11 | 508,305 | `9f83aa8e8e68231b62204b6655acbaa1628f534172033341dc6fa0cce626a88c` |

The refreshed JSON SHA-256 is
`60e1a22aa26ad1f8f4ddac123ce865f60fc70a38d348731eb5dbe591d141b78b`.
Source closure, reachable functions, required features, deterministic
round-trip, and admission remain unchanged. Only the intentionally broadened
general flow lowering and its identities changed.

## M5CR dependent refresh

M5CR intentionally advanced semantic/image/program formats to v4 and added
versioned nested callable records. The checked JSON now carries these current
whole-program identities:

| Application | Flow / preflight-only | Image bytes | Current program image SHA-256 |
|---|---:|---:|---|
| Fixed Width 128 | 290 / 8 | 754,717 | `19e90da53def43cb2c0f6b1135d5209ab8c6a7a2746dd4bec20531d8dabb5204` |
| Distance Field | 356 / 9 | 887,840 | `553e7005e0f01ca84564e797a79907db8a3c5134e5abee7b9eb7a3b1a15b69fc` |
| Array Slice Window | 164 / 2 | 498,548 | `fb3ed5a8b5134553352d3be35837ce02ca25be124ec94c96c26291547e613f73` |

The refreshed JSON SHA-256 is
`a4ada400890e001099a40bc0a62ea4d55f88b9807797b1fa7de5d471f11791d4`.
The closure audit still admits every governing execution closure and rejects
entry-only images; only the intentional v4 encoding/lowering identities
changed.

## Guards

New and extended tests prove:

- entry-only images still fail the independent closure audit;
- complete single-module and transitive images pass;
- struct, union, interface, method, and implementation member links survive
  deterministic round trips;
- initializer calls own their call records, resolve to stable function IDs,
  and seed reachability even when `main` does not call the target;
- unreachable structural functions do not block preflight, while reachable
  structural functions do;
- required features cannot be owned by unreachable functions;
- Future Await Race remains rejected before instance allocation;
- all three complete governing images construct defensive semantic-runtime
  instances in conformance tests; and
- the production semantic-runtime import firewall remains unchanged.

The just recipes now check the M2R artifact rather than attempting to
regenerate historical M2/M3 reports under the repaired schema.

## Verification

Passed:

- `just bench-semantic-runtime-m2r-check`;
- `go test ./internal/semanticabi/... ./internal/semanticruntime/... -count=1 -timeout=60s`;
- `go test ./pkg/driver ./pkg/typechecker -count=1 -timeout=60s`;
- three complete deterministic audit generations, including a checked
  regeneration;
- `git diff --check`; and
- the sub-1,000-line source gate (largest M2R file: 617 lines).

The combined `go test ./pkg/driver ./pkg/typechecker ./pkg/interpreter
-count=1 -timeout=60s` attempt passed driver and typechecker, then the broad
interpreter package exceeded the package timeout while
`TestExecFixtureParity/14_22_regex_set_iter` was active. M2R does not modify
the interpreter package or that fixture. The tranche-specific semantic ABI,
runtime, loader, typechecker, and conformance gates all pass below one minute.

No performance timings were run. M2R changes only frozen-image construction
and pre-start validation; it adds no live execution lane against which an A/B
performance claim would be meaningful.

The external `able-stdlib` worktree was already dirty at
`219eff222c28406487231713753641bc49ee5b9a` and was preserved without edits.
Work used `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a disk-backed `/var/tmp`
workspace. The exact 433,788 KiB M2R workspace was removed after final
verification. The unrelated pre-existing `/tmp/able-v12-extern-go` directory
was preserved.

## Next recommendation

Restart M3 as an opt-in whole-instance semantic bytecode executor.

Why next: M2R now supplies the complete AST-free program, exact reachable
closure, declared scalar host effects, and pre-start rejection boundary that
the first M3 attempt lacked.

What it entails: select one semantic instance before evaluation; execute the
admitted function, nominal, Array, control, error/cleanup, initializer, and
scalar host-effect subset directly with semantic cells and IDs; keep legacy
bytecode as the default and parity oracle; prohibit live fallback and
`runtime.Value` conversion veneers; then run verifier parity and five balanced
serialized timing pairs for all three applications.

Why it is important: M3 is the first live proof that ordinary Able execution
can remain on one semantic owner with exactly zero boxing/conversion
crossings. It must preserve every governing row and reduce geometric target
excess by at least 10% before the architecture can advance to dynamic,
extern, and concurrency coverage.
