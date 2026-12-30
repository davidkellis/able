# Able v12 Roadmap

This file selects future work. Finished work belongs in `LOG.md` and git
history. The previous plan, with its measurements and decisions in detail, is
`v12/archive/plans/PLAN-2026-12-22.md`.

## Mission

A complete Able v12 on the JVM: one `able` binary that checks, builds, runs
and tests Able programs, a rich standard library, and generated programs as
fast as equivalent native Go. Only the JVM implementation is developed. The Go
tree-walker, the bytecode VM and the Go compiler are paused, including parity
with them (maintainer decision, 2026-12-22); keep them compiling.

- Compile Able to JVM methods and let Graal optimize them. Static and
  runtime-defined code (`dyn.eval`, `dyn.def_package`, `dynimport`) go through
  the same compiler; redefinition relinks call sites.
- Primitives stay in JVM primitives, arrays in typed storage, and user types in
  the shared nominal representation. Never special-case a named container,
  application or benchmark.
- GraalVM Community Edition is the only supported runtime.

Architecture: `v12/design/graalvm-implementation-plan.md`.

## Completion gates

1. **Conformance.** Everything in `spec/full_spec_v12.md` works, including the
   required kernel and standard library, dynamic code, concurrency, host
   boundaries, modules and the test tooling. Evidence: executable checks with
   independently derived expected results, negative cases included.
2. **Performance.** Warmed Able time / native Go time <= 1.02 on every
   representative workload in `v12/benchmarks`. Every row counts; no average
   may hide a miss. Startup and warm-up are recorded separately.

A missing feature or measurement counts as a failure to complete the goal.

## State

**Conformance.** Three passes over the spec (2026-12-22 to 2026-12-30) compared
the JVM with it section by section and in combinations of features. Their
defects are fixed except those being worked on in branch `fix-a4`; the sweep has
1106 fixtures. Programs are type-checked strictly by default, and so is every
fixture. Where the spec is silent or contradicts itself: `spec/TODO_v12.md`.

**Performance.** `v12/benchmarks/run.py --warm N` measures what gate 2 asks for.
15 of 17 programs meet 1.02. Above it are nbody (1.15) and quicksort (1.13),
which are as slow as plain Java written the same way, or within a few percent
of it: what is left there is the JIT's.

**Standard library.** Since 2026-12-23: `cli`, `log`, `io.glob`, CSV, TOML,
compression, `crypto.random`, `uuid`. On 2026-12-30 a usability pass with real
programs, which are now `examples/` and run as tests: paths are `Path` values,
sorting and counting on every iterable. JSON and TOML read and write a
program's own types.

## Work, in order

1. The remaining defects of the spec passes, and those that library work finds
   (branch `fix-a4`).
2. Settle the spec questions in `spec/TODO_v12.md` with the maintainer. The most
   useful for programs: deriving library interfaces such as `ToJson`, methods on
   built-in types without imports, integer widening of mixed signedness.
3. Standard library, by the style guide: decimals, statistics, collections and
   task groups (branch `lib-l4`), time zones, HTML escaping and templates, TLS
   and WebSocket, SQL, then what web applications need.
4. Performance: keep the suite within 1.02 as features land; nbody and quicksort
   need an idea that beats plain Java.
5. Startup: a training-run AOT cache for built programs. (`able run` already
   reuses the jar of unchanged sources.) Compile time: 2 s with the usual stdlib.
   A program that never uses runtime code still carries several megabytes of
   metadata for it. Runtime-defined code links the compiled library and shares
   one compiler process; the slowest fixture takes 8 s.
6. A native-executable target for programs that use dynamic code sparingly.

## Cleanup backlog

- Replace the `v12/graal/bench_*.py` wrappers with `v12/benchmarks/run.py`.
- Condense the dated `v12/design/graalvm-*.md` notes, `LOG.md` and
  `v12/LOG.md` into a small set of topic documents.

## Working rules

- The spec and the canonical Go AST are authoritative. Correctness before speed.
- Test with the Graal unit tests (`go test ./pkg/graal`), the strict fixture
  sweep (`ABLE_GRAAL_FIXTURE_SWEEP=1`, `TestGraalExecFixtureSweep`), the
  checker and parser suites, and the test files in `../able-stdlib`.
- Heavy jobs run under a memory limit (`v12/graal/run_bounded.py` or
  `systemd-run --user --scope -p MemoryMax=3G`), one at a time per slot, and
  keep the machine responsive. Workspaces live under `/var/tmp/able-work/`
  and are deleted afterwards; raw logs and samples stay out of the repository.
- Compare speed only with matched Go programs whose output is identical, on an
  idle host.
- v10 and v11 are archival.

## Decisions that still guide work

- `!` returns the failure to the caller; `!!` unwraps or raises. `main` may
  return `void`, `i32`, `!void` or `!i32`.
- `==` goes through `PartialEq`/`Eq`; `same(a, b)` is identity.
- A failed match in an unconditional declaration or assignment raises; static
  code must use a condition, `match` or an `else` block (spec 5.2-5.4).
- Impl selection is by specificity; `using` designates an implementation;
  `derive` is an implementation written by the compiler.
- Stdlib: one error convention, one collection API (style guide in
  `v12/design`). Spec changes need the maintainer's approval first.
