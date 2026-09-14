# Bytecode semantic-runtime M3 program-closure checkpoint no-go

Date: 2026-08-03

## Decision

Complete M3 as a pre-implementation no-go. Do not add or retain a live
semantic bytecode selector until M2R freezes and validates the loader's full
dependency closure.

M0 and M1 remain retained. M2's deterministic codec, package-local function
images, source IDs, and pre-allocation feature checks remain useful. Its
whole-program completion and M3 admission claims are invalidated.

No production interpreter, VM, runtime, compiler, CLI, stdlib, language,
fixture, benchmark, dependency, compiled native carrier, or WASM behavior
changed.

## Checked invalidation

The M2 report parsed each benchmark entry file directly with
`parser.ParseModule` and passed that single AST to `programlower.LowerModule`.
It never consumed the dependency-ordered `driver.Program` used by real
execution. Imports and non-local call names were catalogued, but imported
function bodies, definitions, globals, initializer order, and ordinary call
targets were absent.

The corrected audit loads each application through `driver.Loader` over the
current kernel and canonical external stdlib sources, then compares every
loaded executable declaration with the entry-module image:

| Application | Loaded modules | Functions frozen | Definitions frozen | Unfrozen initializers | Unresolved ordinary calls |
|---|---:|---:|---:|---:|---:|
| Fixed Width 128 | 7 | 5/256 | 0/251 | 11 | 7 |
| Distance Field | 8 | 1/337 | 0/254 | 11 | 0 |
| Array Slice Window | 6 | 4/138 | 0/210 | 11 | 10 |

The three images therefore omit 721 loaded functions and 715 definitions.
They contain no representation for any of the 33 loaded initializer
occurrences and leave 17 ordinary imported/member calls unresolved.

This is not a reachability or optimization dispute. The accepted M2 contract
requires the complete loaded program to be frozen before instance creation.
For example, Fixed Width 128 cannot execute `UInt128.new`, `add`, or `sub`
without the generic imported Able definitions and bodies. Array Slice Window
cannot execute Array and `IndexError` semantics without the same closure.
Adding named `UInt128` or Array substitutes would violate the nominal-lowering
guardrail; calling the legacy runtime would violate whole-instance ownership.

All three corrected M3 preflights are therefore rejected. The parity,
zero-crossing, and five-pair performance gates are not reachable, so no A/B
timings were run and no performance claim is made.

## Retained guard

`programlower.AuditProgramClosure` independently inventories the loaded module
graph and the frozen image. It accounts for:

- every top-level and nested function by package and qualified owner;
- every struct, union, alias, interface signature, implementation, methods
  block, and extern definition; and
- every top-level initializer that the current image cannot represent.

`ValidateProgramClosure` rejects incomplete images with compact counts and
examples. Synthetic tests prove that a complete single-module image passes
and an entry-only image with an imported dependency fails. The deterministic
`programclosureaudit` command runs the real loader for all three applications,
pins loaded-source and entry-image SHA-256 identities, and reproduces the
checked JSON record.

The existing M2 and complete architecture checks now invoke this audit. This
prevents an integrity-green package-local image report from being interpreted
as whole-program admission again.

## Source state

The external `able-stdlib` worktree was already dirty and was preserved
without edits. Its observed commit was
`219eff222c28406487231713753641bc49ee5b9a`; the governing imported sources
included:

- `src/numbers/uint128.able`:
  `c2f7e76a0926c4ed06362feaf69418827075f07f3f2719355d20dc31e2902582`;
- `src/collections/array.able`:
  `a82306e0ee517dd69dc7cf5b93dcc83fe669e449a573c10131d8692910aa5f98`.

The per-application transitive source identities and entry-image identities
are recorded in the checked JSON. The retained guard source identities are:

| File | Lines | SHA-256 |
|---|---:|---|
| `programlower/program_closure.go` | 224 | `4d5b1c464ed48121c611fe7d37d9070d4c2851cc2f85d29cea92247a38dc22bd` |
| `cmd/programclosureaudit/main.go` | 263 | `dae2ff10ba593fb81b0a96018f1f9ee8be9669450d6600148b0ac0c68fe7caed` |
| checked JSON | 145 | `817b074ff5d97332d0d3f8e788290de2854195490d6f6e194643fc58621cc7ad` |

## Verification

Passed:

- `just bench-semantic-runtime-m3-closure-check`;
- `go test ./internal/semanticabi/... ./internal/semanticruntime/... ./pkg/driver -count=1 -timeout=60s`;
- `just bench-semantic-runtime-m2-check`, now including the closure audit;
- `just bench-architecture-budget-check`, including 12 semantic packages, 70
  focused Python tests, all checked generators/reports, five architecture
  evidence nodes, and 23/23 historical evidence closures;
- `git diff --check`; and
- the sub-1,000-line source gate.

The repository-wide `./run_all_tests.sh` wrapper was attempted with the
disk-backed workspace and memory controls. It again stopped before the Go
suites at the unrelated pre-existing compiled static-boundary census
content-address mismatch: the current already-modified frontier hashes to
`c5077f06e2af55bf5d6ef1d4ae9bec2064048844299a0e9480e4268229291be0`,
while the untouched census records
`96dcfc3a443b0f5de892b229a9e2a40789087c6558dbac3f58da46ce9245c25e`.
This tranche changed neither input and did not relabel historical evidence.

Work was serialized with `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and a
disk-backed `/var/tmp` workspace. The exact 174,600 KiB workspace was removed
after final validation; no direct RAM-backed `/tmp/able-*` directory remained.

## Next recommendation

Complete M2R, the whole-program dependency-closure repair.

Why next: a semantic engine cannot execute an entry-only image without
structure-specific substitutes or a live legacy fallback.

What it entails: lower dependency-ordered `driver.Program`; assign stable
package, function, definition, global, and initializer IDs; encode executable
struct fields, union members, method/implementation associations, and
initializer order; resolve imported and receiver calls generically; and make
the closure audit pass for all three applications while preserving
determinism, AST-free validation, and pre-start rejection.

Why it is important: M3 can prove zero ordinary boxing and
compiler/interpreter-style crossings only after every executable Able
dependency has one frozen image identity and one semantic owner. M2R closes
the precise gap that would otherwise encourage forbidden nominal shortcuts.
