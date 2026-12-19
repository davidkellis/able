# Able v12 workspace

Follow the [repository instructions](../AGENTS.md) for all work here. Read
[PLAN.md](../PLAN.md) and the [v12 spec](../spec/full_spec_v12.md) before
starting. The active implementation is the JVM compiler and runtime on
GraalVM. The older backends are historical references.

## Workspace map

- `interpreters/go/cmd/ablegraal` builds the compiler. `interpreters/go/pkg/graal`
  contains JVM lowering, the Java runtime sources in `dynruntime`, and tests.
- The shared AST, parser, driver and typechecker live under `interpreters/go/pkg`.
  Grammar work starts in `parser/tree-sitter-able`.
- `kernel/src` contains the bundled kernel. Use the external `able-stdlib`
  checkout for the canonical stdlib. Keep archival snapshots read-only.
- `fixtures/exec` contains executable conformance cases. The root instructions
  describe how to run the JVM sweep and select individual fixtures.
- `graal/run_bounded.py` runs builds, tests and benchmarks with resource limits.
  Use the root roadmap for measurement and workspace requirements.
- `design` holds the implementation records. See the
  [December integration record](design/2026-12-graal-integration.md) for
  the JVM stdlib smoke program checks.
