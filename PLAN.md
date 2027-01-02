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
   may hide a miss. Startup and warm-up are recorded separately. 1.02 is the
   worst acceptable result, not the aim: Able should be as fast as possible, and
   faster than Go where it can be. The one exception is a proven limit of the
   Java virtual machine (`v12/docs/performance-floor.md`); there Able must be as
   fast as plain Java written the same way (maintainer, 2026-12-30).

A missing feature or measurement counts as a failure to complete the goal.

## State

**Conformance.** Three passes over the spec (2026-12-22 to 2026-12-30) compared
the JVM with it section by section and in combinations of features. Their
defects are fixed; everyday programs written since then still turn up one or two
a day, mostly in type inference. The sweep has about 1600 fixtures, and every example and benchmark program is built by a test. Programs are type-checked strictly by default, and so is every
fixture. Where the spec is silent or contradicts itself: `spec/TODO_v12.md`.

**Performance.** `v12/benchmarks/run.py --warm N` measures what gate 2 asks for.
Compare processor cycles where one processor works; wall time varies by up to
15% between runs. On 2026-12-31 16 of 17 programs meet 1.02. One misses:
- quicksort takes 1.17 to 1.19 times Go's cycles (1.09 times its time). Plain Java takes 1.14,
  and 1.16 with Able's overflow tests (`v12/docs/performance-floor.md`).

nbody is at 0.97. reverse_complement and channel_rollup take 0.73 and 0.71 of
Go's time but, on several processors, 1.17 and 1.7 times its cycles. The eight
concurrency programs beside the suite are all faster than Go once warm; most of
them spend more cycles, channel_select 3.5 times as many.

**Standard library.** Since 2026-12-23: `cli`, `log`, `io.glob`, CSV, TOML,
compression, `crypto.random`, `uuid`. On 2026-12-30 a usability pass with real
programs, which are now `examples/` and run as tests: paths are `Path` values,
sorting and counting on every iterable. JSON and TOML read and write a
program's own types. New: decimals, statistics, more collections, task groups,
time zones, calendar days and date patterns, HTML escaping and templates, running
other programs (`process.Command`), SQL (SQLite, and PostgreSQL, tested against
version 18: `tests/sql/server`), TLS and HTTPS, WebSocket, web applications
(typed parameters, layers, forms with files, cookies, static files, streams and
events, compression), passwords, ciphers and signatures, property tests and
snapshots, XML, signals, watching files. Each area has a
page in `docs/` of `able-stdlib` whose examples were run. `able test tests` runs the
whole library in one process, in a quarter of an hour (asusrog, 12 cores).

## Paused on 2027-01-01

Everything finished is merged, tested and pushed. To go on, in this order:

0. A program with more than 65,533 classes does not build: "a jar with an unexpected
   directory". `able test tests` for the whole library is one; file by file it works. Such a jar has a
   Zip64 directory, which `readJarDirectory` and `withJarMetadata` (`pkg/graal/dynamic_imports.go`)
   neither read nor write. Cure: for those, copy the entries with `archive/zip`
   (`Writer.Copy`), which writes Zip64 by itself.
1. Approved by the maintainer, not built: an `impl` of an operator interface may leave out
   types that are the implementing one. `impl Add for Money` is `impl Add Money Money
   for Money`, and `impl Mul i32 for Money` is `impl Mul i32 Money for Money`. It has to go into the
   spec too (10.2 and 14).
2. Inference: `groups := #{}` with `groups.get_or_default(k).push(w)` or
   `groups.get_or_insert_with(k, { => [] }).push(w)` still needs a written type: the
   open result of a call on an open name should count as a use of that name. Then `fn empty() { [] }`, and
   the cases under "Known small defects" in `spec/TODO_v12.md`.
3. `import able.std` should bring the iteration over a `Channel`. Interfaces and unions of
   one name from two packages are told apart by name only. A failed task from `before_all`
   or the top level of a test file is reported, but the run passes.
4. `able` should warn on GraalVM CE 25.4 and 25.5, which compile some AES key schedules
   wrongly (fixed in 25.6.5.1).
5. Release the library as 0.2.0 (tag, `package.yml`, `DefaultStdlibVersion`,
   `STDLIB_REF` in `v12/graal/build_release.py`) and build the release again.
6. Measure the suite again on a quiet machine, with GraalVM 25.6.5.1.
7. After that the list below, and a numerics library.
8. Small: the JVM's `BufferedChannel.settle` looks whether others want the thread before it
   pauses at all; the other order was faster on .NET. And two tests depend on their place:
   `TestUnaskedFailureInLoadedCode` needs `ABLEGRAAL`, and `TestRunFileAutoDetectsCachedStdlib`
   fails with an `able-stdlib` in a folder above.

## Work, in order

1. The defects that library work and everyday programs find. Write such
   programs in kinds not tried yet; it finds more than another spec pass.
2. The language decisions of 2026-12-30: `clone()` as an independent copy, `src/` as
   the root of names and own names over `import x.*` are done, as are widening, ranges, `Ord` for
   floats, interfaces and methods common to union members (spec 10.2.8),
   `derive` for libraries (10.2.7), and `import able.std`, a bundle of the
   everyday packages (13.4). The kernel stays small.
   The decisions of 2026-12-31 are done as well: calls, `using` and `replace`; number
   literals that take the type they need; one equality per type; no statement drops a
   possible error; only nil and false are falsy; a checked variable isn't nil; a task is
   an ordinary value; `await` is a function.
   Of 2027-01-01, done: richer inference of parameters, results, lambdas and names that start
   as nil (5.1.2, 7.1.1, 7.2.2), partial calls of untyped functions, `map` and `filter` on
   every iterable, packages must be listed in `package.yml`, code loaded at run time
   can be removed, tasks that fail unasked are reported and fail their test, and other names for fields in
   a derive, functions for any container (7.1.6), and fast evaluation of code that
   imports `able.std` (33 ms in place of 348, `v12/design/graalvm-runtime-compile-cost.md`).
3. The remaining spec questions in `spec/TODO_v12.md`, with the maintainer.
4. Performance: small functions expanded at compile time, with results by branch
   (`v12/design/inline-small-functions.md`); keep the suite within 1.02 as
   features land.
5. Build time and size. A program that loads no code holds only what it
   reaches (`v12/design/graalvm-closed-programs.md`): hello is 67 KB, and
   77 KB with `import able.std`, which still costs 0.19 s more CPU, for
   checking. First builds of programs with HTTP take 2 to 3 s.
   `able.std` is imported by hand; only the kernel is implicit (decided 2026-12-31).
6. Startup. (`able run` already reuses the jar of unchanged sources.) A training-run
   AOT cache was measured and does not help with the Graal JIT. Runtime-defined code links
   the compiled library and shares one compiler process; the slowest fixture takes 8 s.
7. Native executables: `able build --native` makes them for programs that load no code
   (`v12/design/native-executables.md`). 4 ms to start in place of 98. Most
   programs need at most 1.2 times the jar's cycles; sudoku needs 1.6, fib 1.3. Next: size, and a nightly run of
   `v12/graal/test_native.py`.

.NET as a second target, on the branch `dotnet`, is paused since 2027-01-01. Warm it
takes 0.99 times the JVM version's cycles and 1.02 times its time; 72% of the valid programs do the
same, and most of the others load code at run time. The state and how to go on are
in `v12/design/clr-backend.md` on that branch. Open: whether able-stdlib's commit `1e22049`
(on its own branch `dotnet`), which .NET needs for fast text, goes to the library's main branch. The JVM
version stays the reference and has priority.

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
