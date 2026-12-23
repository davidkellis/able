# Able Project — Agent Onboarding

The active mission is to fully implement Able v12 on the JVM and optimize its performance on GraalVM. The v10 and v11 workspaces are frozen for archival purposes. Do **not** modify them unless a maintainer explicitly calls out a critical fix.

Unconditionally read PLAN.md plus `spec/full_spec_v12.md` before starting any work. `spec/full_spec_v10.md` and `spec/full_spec_v11.md` are reference material only.

## Mission & Principles
- Keep the v10/v11 specs authoritative for historical reference while staging all new language text in `spec/full_spec_v12.md`. Treat the v12 spec as the arbiter for new runtime work.
- The Go AST definitions are canonical. The JVM compiler uses the shared parser, AST, module loader and typechecker in `v12/interpreters/go`.
- Prioritize JVM correctness, complete v12 language and stdlib coverage, and measured JVM performance. The tree-walker, bytecode interpreter and archived compilers are historical references. Leave their implementation, optimization and parity work out of scope unless the maintainer explicitly requests it.
- Prefer incremental, well-tested changes. Exercise static and runtime-defined Able code on the JVM. Follow the measurement criteria in PLAN.md and distinguish compiler cost, startup, warmup and steady-state execution.
- Document reasoning (design notes in `design/`, issue trackers) so future agents can follow decisions.
- Validate JVM behavior with focused `pkg/graal` tests, shared executable fixtures and relevant canonical stdlib tests.
- Align code changes with the current design notes (e.g., `design/pattern-break-alignment.md`) and update `spec/TODO_v12.md`/`PLAN.md` when work lands.
- Modularize larger features into smaller, self-contained modules. Keep each file under one thousdand (i.e. 1000) lines of code.
- Defer AST mapping work until the parser produces the expected parse trees (as captured in the grammar corpus) for every feature under development; once grammar coverage is complete and stable, implement the mapping logic.
- For JVM lowering, only primitive Able types may receive primitive-specific lowering rules. All non-primitive nominal types (`struct`, `union`, `interface`, generic nominal types, stdlib containers, user-defined containers) must lower through the shared nominal translation rules and semantic encoding machinery. Do not add new compiler fast paths or lowering branches just because a specific structure is `HashMap`, `LinkedList`, `TreeMap`, `Heap`, or any other named non-primitive type unless the special case is required by a language-level syntax/kernel boundary rather than by that nominal type itself.

## Repository Map
- `v10/`: Frozen Able v10 workspace kept for historical context. Do not edit unless a maintainer assigns a blocking hotfix.
- `v11/`: Frozen Able v11 workspace kept for historical context.
- `v12/`: Active Able v12 workspace (`interpreters/go/`, `parser/`, `fixtures/`, `stdlib-deprecated-do-not-use/`, `design/`, `docs/`). All day-to-day work happens here.
- Canonical stdlib source now lives in the external `able-stdlib` repo; the in-tree `v12/stdlib-deprecated-do-not-use` directory is archival only.
- `spec/`: Language specs (v1–v12) and topic supplements.
- `interpreter6/`, `old/*`: Historical artifacts; do not modify.

## Getting Started
1. Read `spec/full_spec_v12.md` (skim `spec/full_spec_v10.md` and `spec/full_spec_v11.md` only for historical context) plus the versioned README under `v12/`.
2. Review `PLAN.md` for roadmap updates. The v10/v11 sub-plans are archival; only update the root PLAN when progressing v12 work.
3. Set up tooling:
   - Use the Go toolchain in `v12/interpreters/go/go.mod` to build `./cmd/ablegraal`. Set `ABLEGRAAL` to the absolute path of the resulting binary for JVM integration tests.
   - Use GraalVM for JVM tests. Set `ABLE_STDLIB_ROOT` to the matching canonical stdlib checkout when testing a development build.
   - **Stdlib cache/bootstrap**: run `./v12/able setup` (or `./v12/interpreters/go/able setup`) so canonical stdlib + kernel are available in `$ABLE_HOME/pkg/src`.
4. If you regenerate tree-sitter assets in `v12/parser/tree-sitter-able`, force Go to relink the parser by deleting `v12/interpreters/go/.gocache` or running `cd v12/interpreters/go && GOCACHE=$(pwd)/.gocache go test -a ./pkg/parser`.
5. Before changing the AST, check how the parser, typechecker and JVM compiler use it.
6. Run builds, tests and timings through `v12/graal/run_bounded.py` as described in PLAN.md. From `v12/interpreters/go`, select relevant tests with `go test ./pkg/graal -run ...`. Run large suites in batches.

## Collaboration Guidelines
- Update relevant PLAN files when you start/finish roadmap items. The current typechecker roadmap lives in `design/typechecker-plan.md`.
- Keep `spec/TODO_v12.md` current when implementation work exposes gaps that need spec wording updates.
- Cover language changes in the JVM compiler and runtime, including dynamic compilation where applicable. Update shared fixtures to reflect the v12 spec.
- Treat the external `able-stdlib` repository as the canonical stdlib source. Mirror required runtime-facing changes there and keep this repo’s stdlib-deprecated snapshot read-only unless a maintainer explicitly asks for migration work.
- When improving compiler lowering, prefer fixing the general nominal lowering pipeline over adding per-structure rules. If a change appears to require structure-specific treatment, document why the case is actually a language-syntax/kernel exception before proceeding.
- For exec fixtures, set `ABLE_GRAAL_FIXTURE_SWEEP=1` and run `go test -count=1 ./pkg/graal -run '^TestGraalExecFixtureSweep$'` with `ABLEGRAAL` set. Limit the run with `ABLE_GRAAL_FIXTURE_FILTER` or set a suitable suite timeout for a full sweep. Check that the intended fixtures ran.
- Fixture manifests can include an optional `setup` array when multi-module scenarios are required (e.g., dyn-import packages); the Go harness evaluates those modules before the entry `module.json`.
- Use concise, high-signal comments in code. Avoid speculative abstractions.
- Update the spec (`spec/full_spec_v12.md`) as behaviour becomes canonical; log gaps in `spec/TODO_v12.md`. v10/v11 spec edits should only happen for emergency errata.
- At the end of every session: document progress, current state, and next steps; update PLAN/todo/docs accordingly; capture lessons/process adjustments in design notes so the next contributor can resume seamlessly.
- Mark off and remove completed items from the PLAN file once they are complete.
- Remember to keep files under one thousand lines and to refactor them if they are going to exceed one thousand lines.
- Tests should run quickly; no test should take more than one minute to complete.

## Workspace & Repository Hygiene
- Commit working increments regularly on a feature branch; do not leave weeks of work uncommitted or new source trees untracked.
- Temporary build/test/benchmark workspaces must be deleted when the job finishes. Keep them under one root (`/var/tmp/able-work/`) and never mark them read-only. Retaining a workspace is opt-in (e.g. `--keep-artifacts`) and must be cleaned up before the session ends.
- Raw evidence (logs, JFR/profile dumps, archives of binaries, per-run command/audit/preflight records, source manifests) does not belong in the repository. Commit only a short human-readable summary (design note or `v12/docs/perf-baselines/<date>-<topic>.md`) with the numbers that matter; reproduce raw data from the committed benchmark sources when needed.
- Prefer updating an existing design note over creating a new one per increment.

## Concurrency Expectations
- Preserve the observable v12 semantics of `spawn` and `Future` in the JVM runtime, including status, value, cancellation and cooperative helpers.
- The runtime exposes `future_yield()`, `future_cancelled()`, `future_flush()`, and `future_pending_tasks()` so fixtures/tests can drive (and introspect) the scheduler deterministically.
- Document any deviations or extensions; tests should exercise cancellation, yielding, and memoization scenarios.

## When in Doubt
- Ask for clarification if spec vs implementation conflicts arise.
- Capture decisions in `design/` and reference them from PLAN documents.
- Preserve the shared AST contract from the tree-sitter parser through JVM code generation.
