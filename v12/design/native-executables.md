# Native executables

Status: `able build --native` exists (stages 1 and 2 below). The jar stays the default.
Approved 2026-12-30 with limits: a program that loads code at run time is refused when it
is compiled, and never built into something that fails or differs.

GraalVM's `native-image` (Community Edition 25.5) turns an Able program that loads no code
at run time into one file. A prototype rewrote finished jars the way the
compiler could emit them. 18 of 18 programs of `able-stdlib/examples` and 13 of 14
fixtures then gave the same output and exit status as their jars; the 14th
loads code at run time.

## What it gives and costs

`able build --native` today, on asusrog, 4 cores, with other work on the rest; medians of
20 starts and 7 runs. Start in ms / peak MB, size in MB, build in seconds on 12 cores:

| | jar | default (`-O3`) | `--small` | `--quick` |
|---|---|---|---|---|
| hello | 98 / 79 | 3.7 / 14, 9.6 MB, 46 s | 3.6 / 14, 5.0 MB, 24 s | 3.7 / 14, 6.0 MB, 22 s |
| SQLite | 315 / 119 | 11 / 26, 66 MB, 146 s | 13 / 20, 31 MB, 65 s | 12 / 22, 38 MB, 58 s |
| HTTP and HTTPS | 1153 / 158 | 44 / 43, 69 MB, 160 s | 49 / 27, 31 MB, 64 s | 49 / 32, 39 MB, 74 s |

Whole runs take longer than the prototype's, because its other changes to the code (stage 3)
are not made: fib 1.79 times the jar, nbody 1.95, word_frequency 0.9, channel_rollup 1.7 to 1.9.

The prototype, measured on asusrog (Ryzen 9 5900HS), 4 cores. Milliseconds and peak MB; 14 is the smallest value the
measurement can show, and `hello` really takes 7 to 9.

| Start-up | hello | SQLite | HTTP and HTTPS |
|---|---|---|---|
| jar with class archive, as today | 78 / 79 | 240 / 118 | 1004 / 157 |
| native | 3.4 / 14 | 9.9 / 25 | 35 / 37 |

Whole runs, seconds:

| | Go | jar | native | native / jar |
|---|---|---|---|---|
| fib | 1.31 | 0.94 | 1.15 | 1.22 |
| nbody | 1.44 | 1.62 | 2.00 | 1.23 |
| matrixmultiply | 1.27 | 1.69 | 2.14 | 1.27 |
| quicksort | 0.88 | 1.43 | 1.36 | 0.95 |
| k_nucleotide | 1.46 | 1.99 | 2.37 | 1.19 |
| word_frequency | 1.23 | 2.07 | 1.97 | 0.95 |
| binarytrees | 10.0 | 3.10 | 3.78 | 1.22 |
| channel_rollup | 1.37 | 3.02 | 5.00 | 1.66 |
| future_pipeline | 0.74 | 1.00 | 1.18 | 1.18 |

Geometric mean 1.19 times the jar, 1.38 times Go. The jar's time includes its start and
warm-up; against a warm JVM native code needs 1.49 times the cycles. Times
vary by up to 17%. Memory falls to between a half and a seventh.

- **File:** 5 to 8 MB for hello, 25 to 48 MB with HTTPS. It needs the system's
  glibc and zlib. The jar needs a 153 MB runtime beside it.
- **Build:** 19 s (`-Ob`) to 37 s (`-O3`) for hello, 54 to 115 s with HTTPS, on 12 cores;
  1 to 5 GB of memory. `native-image` is part of the GraalVM CE that `able` already
  needs; a C compiler is needed too.
- **Speed is mostly the shape of our code.** nbody in plain Java takes 1.28 s natively,
  less than Go. With default flags ours took 11.9 s.
- Community Edition has neither profile-guided optimization nor G1 here. Rare branches
  must be marked by the compiler, and the collector is the serial one.

## How it works

`cmd/able/build_native.go` drives `native-image`; the compiler writes the jar for it with
the hidden flag `-native` (`pkg/graal/native_image.go`).

- **Closed programs only.** The analysis of `graalvm-closed-programs.md` follows the class
  files from `main`. What it reaches decides: dynamic code that `main` cannot reach is no
  obstacle. For a program that it calls open, the chain of causes gives the place. In a
  library that is the place there and the one in the program that reaches it:

      able build: app.able:3:9 uses dyn.eval, which needs the compiler at run time.
      A native executable cannot load code. Build without --native.

- **No lookups in generated code.** Initializers, package variables and texts of structs are
  referred to directly, and `spawn` guards ask a static flag in place of a `SwitchPoint`.
- **A second build of the runtime.** `dynruntime` is compiled again with
  `NativeImage.IMAGE` true. It is a constant, so javac leaves the branches of the other
  kind out of each. String bytes go through `Unsafe` there (`NativeText`), and
  `same(a, b)` asks a list of the structs without fields.
- **Metadata for what is still found by name** (`native_metadata.go`). The analysis knows
  the classes in use and every constant string; a member whose name is such a string is
  listed. What the JDK needs, and what `native_os.c` looks up, is in
  `native_jdk_metadata.json`. `--exact-reachability-metadata` turns a gap into an error.
  A lookup that finds nothing must be listed as well, but not on a subclass of the class
  that has the member: the lookup ends there and quietly finds nothing.
- **Java code of packages** declares its lookups in a constant `NATIVE_IMAGE_METADATA`
  (`sql_sqlite_java.able` does). `-H:TrackDynamicAccess` reports the calls
  whose names `native-image` cannot work out; the build refuses those in Java code without
  the constant, with the place of the `extern`. Whether a declared list is complete is not
  checked.

- **Sockets.** With GraalVM CE 25.5 the JDK's virtual poller threads sometimes miss that
  a socket is ready, and the waiting task sleeps for ever: 4 of 10 runs of an echo server on
  our scheduler, 1 of 200 in plain Java on the default one, never on the JVM. Executables
  set `jdk.pollerMode=1` (platform threads poll): 0 of 1000. Try again with each GraalVM.

A jar made with `-native` also runs on the JVM. The tests use that.

Speed is stage 3: larger inlining limits are on for `-O3`. Open: short arithmetic helpers,
stack-overflow handlers only on functions that can recurse (also through Java callbacks),
out-of-range branches marked rare, no polls in programs that never spawn, and the result
objects of `get(i)!` (`inline-small-functions.md`).

## Tests

- Always: refusals, options, missing tools and the generated metadata (`native_image_test.go`,
  `build_native_test.go`).
- `ABLE_GRAAL_FIXTURE_NATIVE=1` with the fixture sweep: every fixture is compiled with
  `-native` and run on the JVM under GraalVM's tracing agent. What the agent saw must be
  in the metadata. No image is built, so all fixtures take about ten minutes.
  `ABLE_GRAAL_NATIVE_LIBRARY=<tests>` does the same for the standard library. The agent
  does not report lookups that find nothing. With `ABLE_GRAAL_NATIVE_RUN=<command>` the
  command gets each jar of the library's tests, to make and run an executable of it.
- `v12/graal/test_native.py`: real executables of 42 fixtures, all examples and
  `v12/graal/native`, compared with
  their jars. About 45 minutes one at a time; for the night.

## Stages

1. **Correct.** Done.
2. **Tests.** Done; the nightly run is not scheduled yet.
3. **Speed.**
4. **Size.** A SQLite program carries all of TLS, because `Database.open` can also
   mean PostgreSQL.

Not tried: a real PostgreSQL server, static linking, other operating systems. Not explained: why channel_rollup and future_pipeline need
over twice the cycles.

## Start-up of the jar: what does not help

| | hello | SQLite | HTTP and HTTPS |
|---|---|---|---|
| class archive, as today | 78 / 79 | 240 / 118 | 1004 / 157 |
| JDK AOT cache from a training run, Graal JIT | 92 / 83 | 298 / 126 | 1065 / 159 |
| the same with C2 instead of Graal | 47 / 38 | 212 / 62 | 815 / 99 |
| class archive, only the C1 compiler | 67 / 57 | 188 / 74 | 790 / 87 |

With the Graal JIT the JVM switches off the parts of the cache that would help.
