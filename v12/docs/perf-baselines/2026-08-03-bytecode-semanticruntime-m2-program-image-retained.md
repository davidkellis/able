# Bytecode semantic-runtime M2 program image retained

Date: 2026-08-03

> Superseded in part on 2026-08-03: the deterministic codec and package-local
> images remain valid, but the whole-program completion and M3 admission below
> are invalidated by
> `2026-08-03-bytecode-semanticruntime-m3-program-closure-no-go.{md,json}`.
> The generator parsed only each entry file rather than the loader's transitive
> `driver.Program`.

## Decision

Retain M2's production-neutral whole-program image, deterministic lowering,
and pre-start feature census. Admit M3's opt-in whole-instance semantic
bytecode checkpoint for the three applications that pass M2 preflight.

M2 changes no interpreter, VM, runtime, compiler, CLI, stdlib, language,
benchmark, fixture, dependency, compiled-carrier, or WASM execution.

## Retained program-image closure

The root `internal/semanticabi` package now defines an AST-free versioned
`ProgramImage`. Its tables describe sources, imports, definitions, parameters,
functions, calls, capabilities, and required features by stable indexes.
Each function owns an encoded semantic-ABI code image and SHA-256 identity.
Encoding is deterministic JSON, decoding rejects unknown fields and trailing
data, cloning is defensive, and validation is exhaustive.

The AST-dependent `internal/semanticabi/programlower` sibling performs
load-time lowering only. It inventories top-level and nested definitions and
functions, freezes each function body, resolves every local call to a
function ID, catalogs non-local calls, and records host, dynamic, extern, and
concurrency requirements. Same-named methods on different nominal owners are
selected by collected function identity; they do not share or silently swap
code.

Flow lowering gained general Array-literal and string-interpolation coverage
through the existing invoke representation and now accepts complete
straight-line functions. Structural shadow lowering covers unsupported
spawn/await forms only so the full feature census can be recorded. Such code
is marked `preflight-only` and can never start a semantic instance.

No named-container, non-primitive nominal, application, or benchmark rule was
added.

## Pre-start boundary

`semanticruntime.NewInstanceForProgram` is now the only exported instance
constructor. It validates the complete program and rejects unsupported or
preflight-only code before encoding the immutable program or allocating the
heap, roots, host registry, or capability table. Successful construction pins
the exact program image and returns defensive snapshots.

This preserves the whole-instance rule: a caller may select a fresh legacy
instance after preflight rejection, but no started semantic instance may
convert live state or fall back.

## Four-application evidence

| Application | Functions | Calls | Capabilities | Image bytes | Result |
|---|---:|---:|---:|---:|---|
| Fixed Width 128 | 5/5 flow | 14 | 1 | 33,694 | admitted |
| Distance Field | 1/1 flow | 2 | 2 | 14,182 | admitted |
| Array Slice Window | 4/4 flow | 14 | 1 | 39,041 | admitted |
| Future Await Race | 1 flow, 1 preflight-only | 16 | 12 | 35,049 | rejected before instance |

Every image is deterministic and byte-identical after decode/re-encode.
Every frozen local call is resolved. Future Await Race records the complete
future/channel feature set and is intentionally deferred to M4.

The machine-readable report is
`2026-08-03-bytecode-semanticruntime-m2-program-image-retained.json`, with
SHA-256
`b42256bea2ae6c3c6281bbf7ccc2435c2f25e871226426f61a8686d998c98f64`.

## Verification

The focused M2 packages pass below one second each. The complete
`just bench-architecture-budget-check` passes:

- 12 Go packages across semantic ABI and semantic runtime;
- 70 focused Python tests;
- all generated manifest, flow, program, heap, and binding checks;
- the rejected live-pilot guard;
- the five-node architecture evidence chain; and
- 23/23 current evidence closures with zero invalidations.

`git diff --check` and the sub-1,000-line gate pass. The largest scoped Go file
is 548 lines.

The repository-wide `./run_all_tests.sh` wrapper was attempted. It again
stopped before Go tests at the unrelated pre-existing compiled static-boundary
census content-address check: the already-modified tracked frontier hashes to
`c5077f06e2af55bf5d6ef1d4ae9bec2064048844299a0e9480e4268229291be0`,
while the untouched July 31 census records
`96dcfc3a443b0f5de892b229a9e2a40789087c6558dbac3f58da46ce9245c25e`.
M2 changed neither input, and historical benchmark evidence was not relabeled
without rerunning it.

Work was serialized with `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a disk-backed
`/var/tmp` workspace. The exact 241,864 KiB workspace was removed after
validation; no direct RAM-backed `/tmp/able-*` directory remains.

## Source identities

| File | Lines | SHA-256 |
|---|---:|---|
| `program.go` | 144 | `666829b6c9bbf545e6e6c18769d55d13ef6811f4a056e7b9987619c6425c4da6` |
| `program_codec.go` | 64 | `02e1123befc282d6a75f1413238e35438b81677711327b33a3b6788e9dd1ccbd` |
| `program_validate.go` | 253 | `fe05d032785c16f1cf0d428dc2f879c5e36f1a2ab1309f6418dd3684c2593ab6` |
| `programlower/lower.go` | 163 | `5a02826fa14ec7ffe5a746b61bebe92428f8913eff0aeb34ac480f4b193f99fa` |
| `programlower/collect.go` | 186 | `4d5185225647c5696906bdcad86e29460d14a2facf01adda233e1a941f22ea65` |
| `programlower/census.go` | 157 | `cd3385d2edef26dd01b42cfff6f14bfcf5d2ce700f3c34c77dec9a0f43a03b1f` |
| `semanticruntime/instance.go` | 102 | `b2044d5d7f424f385f7886e1e47835103109c55ca64764e5d7d17c6057a0c392` |
| `cmd/programreport/main.go` | 257 | `b0e845f354a363a432f8c08b93f91e1fd0169fca5752aea92063a0e9f9485d07` |

## Historical next recommendation (superseded)

This recommendation was invalidated by the closure audit linked at the top of
this record. Do not begin the described M3 checkpoint until M2R passes.

The original recommendation was to complete M3: an opt-in whole-instance
semantic bytecode checkpoint for Fixed Width 128, Array Slice Window, and
Distance Field.

Why next: M0 owns the contract, M1 owns all semantic state, and M2 now freezes
the complete admitted program before any state exists. The next unresolved
dependency is a live engine that consumes those cells and IDs directly.

What it entails: select the semantic engine before evaluation; execute the
three admitted images using one `Instance`, heap, root set, frames, and
continuations; implement only their structured print/math host effects; keep
legacy bytecode as the default; prohibit legacy runtime calls and live
fallback; and require parity plus five balanced repeated A/B pairs.

Why it is important: M3 is the first proof that whole-program lowering removes
ordinary `runtime.Value` packing and compiler/interpreter-style crossings in
real bytecode applications. Its gate requires exactly zero ordinary
crossings, no governing-app regression, and at least a 10% reduction in
geometric target excess before the live path can be retained.
