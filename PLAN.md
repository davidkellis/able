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

**Conformance.** On 2026-12-22 six audits compared the JVM with the spec section
by section and found about 140 gaps. Nearly all are fixed, with some 170 new
fixtures. Programs are type-checked strictly by default, and so is every
fixture in the sweep.

**Performance.** `v12/benchmarks/run.py --warm N` measures what gate 2 asks for.
The warmed run of 2026-12-23 (17 programs, most rows still noisy) met 1.02 on
11. Above it: channel_rollup 1.26 (2.42 the day before), quicksort 1.20,
nbody 1.13, word_frequency 1.05, unicode_scalar_pipeline 1.05 and
binarytrees 1.05.
Since then (2026-12-29, medians beside Go): channel_rollup 0.90 and
word_frequency 0.88, after line reading stopped growing one large list and
short Strings are cut without branching on their length. unicode_scalar_pipeline is
at 1.01 in cycles. Still above the target: quicksort, nbody and binarytrees.

**Standard library.** Added on 2026-12-23: `cli`, `log`, `io.glob`,
`encoding.csv`, `encoding.toml`, `compress` (gzip, zlib, deflate, zip),
`crypto.random` and `uuid`.

## Work, in order

1. Close the gaps of the second spec audit (2026-12-23: about 40, mostly generic
   inference across calls, checker rules, packages and CLI; branches `fix-h1`,
   `fix-h2`, `fix-i1`; sections 1-7 are still being audited).
2. Settle the spec questions in `spec/TODO_v12.md` with the maintainer.
3. Performance: a warmed run of the whole suite on an idle host, then profile
   and fix each ratio above 1.02 with general compiler or runtime changes.
4. Standard library, by the style guide: SQL, TLS and WebSocket support, HTML
   escaping and templates, time zones; merge the `try_x`/`x` pairs in io, os,
   process and term.
5. Startup: a training-run AOT cache for built programs. (`able run` already
   reuses the jar of unchanged sources.) Compile time: 2 s with the usual stdlib.
   Two structural costs remain (measured with `able.text.regex`): runtime-defined
   code compiles every stdlib package it imports again (50 CPU seconds; it should
   link the package's compiled form), and a program that never uses runtime code
   still carries several megabytes of metadata for it.
6. A native-executable target for programs that use dynamic code sparingly.

## Cleanup backlog

- Replace the `v12/graal/bench_*.py` wrappers with `v12/benchmarks/run.py`.
- `v12/fixtures/bench` predates today's rules: about 40 of its programs no longer
  type-check, and only the paused Go interpreters use it. Port what
  `v12/benchmarks` lacks, drop the rest.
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
