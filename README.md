# Able Language Workspace

Able is an experimental programming language. The repository now carries multiple versioned workspaces, but only the v12 tree accepts day-to-day changes:

- `v10/` — frozen Able v10 toolchain (spec, interpreters, fixtures, docs). Read-only unless a maintainer asks for a critical hotfix.
- `v11/` — frozen Able v11 workspace kept for historical reference.
- `v12/` — active Able v12 workspace where new language, spec, and runtime work lands.

Shared coordination docs (`README.md`, `PLAN.md`, `AGENTS.md`) live at the repo root so contributors can quickly see the roadmap and the “v12-only” expectation.

## Project Highlights
- **GraalVM implementation**: v12 emits JVM methods for static and dynamic
  Able code. Full v12 semantics and warmed execution within 2% of native Go
  remain the goal; the implementation is partial. Current scope and evidence:
  [`v12/design/graalvm-slot-bounds-and-nullable-arguments.md`](v12/design/graalvm-slot-bounds-and-nullable-arguments.md).
- **Spec-first**: `spec/full_spec_v12.md` is the active specification and must reflect behaviour before/alongside code. Older specs are reference-only.
- **Go-first runtimes**: the v12 workspace ships Go interpreters (tree-walker + bytecode VM). These must stay in semantic lockstep.
- **Canonical AST & semantics**: every runtime consumes the same AST contract captured in the spec. Divergences are bugs.
- **Uniform nominal lowering**: for AOT/compiler work, only primitive Able types get primitive-specific Go lowering. All non-primitive Able structs, unions, interfaces, and generic nominal types must lower through shared translation and semantic-encoding rules, not ad hoc per-structure compiler rules.
- **Cross-version clarity**: freezing v10/v11 preserves historical toolchains while v12 evolves the language.

## Repository Layout
- `spec/` — language specs (v1–v12) and supplemental notes.
- `v10/` — frozen Able v10 workspace.
- `v11/` — frozen Able v11 workspace.
- `v12/` — active Able v12 workspace (`interpreters/go/`, `parser/`, `fixtures/`, `stdlib/`, `design/`, `docs/`).
- Root docs (`README.md`, `PLAN.md`, `AGENTS.md`) describe the multi-version roadmap and onboarding steps.

## How We Work
1. Start with `spec/full_spec_v12.md`. Update wording (and the AST contract) before or alongside code.
2. Keep AST structure identical across the v12 interpreters. Divergences are bugs.
3. Mirror tests/fixtures across the v12 interpreters so behaviour stays consistent.
4. For compiler/AOT work, do not add bespoke lowering rules for specific non-primitive structs or containers; improve the general struct/union/interface lowering machinery instead.
5. Use the root `PLAN.md` for roadmap updates and `AGENTS.md` for onboarding guidance. Version-specific notes live under `v12/`.

## Getting Started
- **Build the CLI**: `just build` (or `cd v12/interpreters/go && go build -o able ./cmd/able`).
- **Run a program**: `able run main.able` (Go interpreter). **Build one**:
  `able build main.able` compiles with the Graal compiler into
  `target/jvm/<name>.jar` plus an executable launcher `target/jvm/<name>`
  (needs GraalVM Community Edition 25 to build; set `JAVA_HOME` or
  `ABLE_JAVA` to it — Able targets only the Community Edition). The launcher runs on a trimmed Java
  runtime (with the JDK's Graal JIT) that `able build` makes once per JDK
  under `$ABLE_HOME/runtime`; `--bundle-runtime` puts a private copy in
  `<out>/runtime` so the output directory runs on a machine without Java
  (refused unless the JDK is GraalVM CE).
  `ABLE_JAVA` overrides the runtime. The legacy Go compiler is archived in
  `v12/archive/go-compiler`. Installed or linked under the name `ablegraal`,
  the same binary is the Graal compiler that built programs use for dynamic
  code.
- **Go interpreter tests (v12)**: `cd v12/interpreters/go && go test ./...`
- **Parser regen gotcha (Go)**: after running `tree-sitter generate/build` in `v12/parser/tree-sitter-able`, Go's cgo cache can reuse stale `parser.c` when `GOCACHE` points at `v12/interpreters/go/.gocache`. Fix by deleting `v12/interpreters/go/.gocache` or running `cd v12/interpreters/go && GOCACHE=$(pwd)/.gocache go test -a ./pkg/parser`.
- **Frozen toolchains (v10/v11)**: run tests only if a maintainer explicitly requests verification of an archival regression.

Combined test suites:

```bash
# Run the v12 Go test suite + fixtures (default = v12)
./run_all_tests.sh

# Target legacy toolchains only when directed
./run_all_tests.sh --version=v10
./run_all_tests.sh --version=v11

# Run full compiler fixture matrix (manual/nightly)
./run_all_tests.sh --version=v12 --compiler-full-matrix
```

## Disk Cleanup

From the repository root, use `just cleanup` to preview only project-local
generated caches, temporary benchmark workspaces, fixture build targets, and
local test binaries and Python bytecode/test caches. It deletes nothing. Use
`just cleanup-apply` only when you are ready to reclaim that space. `just
cleanup-archives-preview` shows the same set plus archived local profiles;
`just cleanup-archives` removes it. These recipes refuse paths containing
tracked files and leave source fixtures, the external `able-stdlib` checkout,
and frozen v10/v11 workspaces untouched.

## Contributing
- Follow the roadmap in `PLAN.md`; update it when work progresses.
- Record architectural decisions in `v12/design/` with clear timestamps and motivation.
- Prefer incremental pull requests with mirrored tests across v12 interpreters.
- Coordinate changes across interpreters before modifying the AST or spec.

## Questions?
Start with `AGENTS.md`, then dive into `v12/README.md`, `v12/AGENTS.md`, or specific `v12/design/` notes. Reference the archived `v10/` and `v11/` docs only when you need historical context.
