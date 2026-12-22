# Able vs Go benchmarks

Each benchmark pairs an Able program (in `v12/examples/benchmarks`, built
with `able build`, the Graal/JVM target) with a matched native Go program
(`go/<name>`). Matched means the same algorithm, data layout and output, so
the outputs are byte-identical; the runner checks that before timing. The
goal is Able within 1.02x of Go.

```sh
python3 v12/benchmarks/run.py --check-only            # build both, compare outputs
python3 v12/benchmarks/run.py                         # time everything
python3 v12/benchmarks/run.py nbody fib --runs 11     # selected benchmarks
python3 v12/benchmarks/run.py --wait-idle 1.0         # on a busy host
```

Options worth knowing: `--able <binary>` (default: `able` on PATH), `--work`
(builds and JSON results; default `/var/tmp/able-bench`, outside the repo).

Timing on another host that has neither Go nor Java: build there-ready
programs here with `--bundle --check-only` (each Able program gets a private
GraalVM CE runtime), copy the `--work` directory and the repo's `v12` to the
same paths on that host, and run `run.py --no-build` there.

How results are judged:
- Go and Able runs alternate in random order, so both see the same load.
- `noise` is the larger relative interquartile range of the two sides. When
  it exceeds `--max-noise` (default 2%), the result is `NOISY` rather than
  `PASS` or `MISS`: a 2% target cannot be judged on a noisy machine.
  `--wait-idle L` waits before each run until the 1-minute load average is
  below `L`; the load seen is recorded with each result.
- Times are whole-process wall clock, including JVM startup and JIT warm-up.
  The `cpu a/g` column compares user + system CPU time of the process tree;
  it is steadier on a shared host but also counts JIT/GC threads and all
  threads of concurrent programs.
  The startup of an empty program is reported separately. Measuring warmed
  steady state needs an in-process harness (open).

Large inputs are generated, not checked in: a benchmark's `input` names a
file under `<work>/inputs`, made once by a Go program here (`generator`, with
its `args`), as deterministic words (`words`, with `per_line` to a line and,
given a `vocabulary`, drawn from that many distinct words skewed as in real
text) or as comma-separated integers (`numbers`). `{input}` in its `args` is
replaced by that file's path.

Sizes are chosen so the Go program runs for one to two seconds, long enough
that JVM startup (about 60 ms) does not dominate the ratio. Each program's
size argument is optional and defaults to the small size its example and
tests use.

`suite.json` lists the benchmarks. Programs that do not compile on Graal yet
are left out until they do (see PLAN.md).

## Warmed performance

`run.py --warm 9` measures the ratio the completion gate judges: the program's
main runs repeatedly inside one JVM (`WarmDriver.java` calls the same entry
point as the launcher), the first `--warm-discard` runs (default 5) are
recorded as warm-up, and the others are compared with whole runs of the Go
program. Output is checked for every run. It needs `JAVA_HOME` set to the
GraalVM that `able build` uses. A Go run includes growing its heap from
nothing, which a warmed JVM run does not, so read allocation-heavy rows with
the whole-process table beside them.
