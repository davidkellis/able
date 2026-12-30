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
On 2026-12-29 (17 programs, medians of 5 interleaved rounds on an idle host) 14
met 1.02. Above it: nbody 1.15, quicksort 1.13 and fasta_generation 1.08. In
cycles fasta_generation equals Go; the rest is a copy of its output at the host
boundary. quicksort and nbody run as fast as plain Java written the same way,
or within a few percent of it, so what is left there is the JIT's.

**Standard library.** Added on 2026-12-23: `cli`, `log`, `io.glob`,
`encoding.csv`, `encoding.toml`, `compress` (gzip, zlib, deflate, zip),
`crypto.random` and `uuid`.

## Work, in order

1. A third pass over the spec: sentences and combinations of features that no
   fixture states (branch `fix-a3`). The gaps of the second audit are closed.
2. Settle the spec questions in `spec/TODO_v12.md` with the maintainer.
3. Performance: a warmed run of the whole suite on an idle host, then profile
   and fix each ratio above 1.02 with general compiler or runtime changes.
4. Standard library, by the style guide: a usability pass over all of it
   with real programs, time zones, HTML escaping and templates, decimals and
   statistics, TLS and WebSocket, SQL, then what web applications need.
5. Startup: a training-run AOT cache for built programs. (`able run` already
   reuses the jar of unchanged sources.) Compile time: 2 s with the usual stdlib.
   A program that never uses runtime code still carries several megabytes of
   metadata for it. Runtime-defined code links the compiled library and shares
   one compiler process; the slowest fixture takes 8 s.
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
