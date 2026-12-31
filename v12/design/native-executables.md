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

Whole runs of the suite on 4 cores, medians of 3, seconds and billions of processor cycles, 2026-12-31.
"Before" is the state without the changes of stage 3. Times vary by up to 20%, cycles by less
than 2% where one core works.

| | Go | jar | native before | native now | now / jar, time | now / jar, cycles |
|---|---|---|---|---|---|---|
| fib | 1.17 / 5.0 | 0.95 / 4.2 | 1.52 / 6.5 | 1.24 / 5.3 | 1.31 | 1.28 |
| nbody | 1.42 / 6.2 | 1.65 / 7.8 | 3.34 / 12.6 | 2.31 / 8.7 | 1.40 | 1.12 |
| matrixmultiply | 1.27 / 5.4 | 1.80 / 7.7 | 2.59 / 9.0 | 2.17 / 8.9 | 1.21 | 1.16 |
| sudoku | 9.35 / 39.3 | 6.68 / 28.0 | 16.09 / 68.0 | 10.60 / 46.0 | 1.59 | 1.64 |
| quicksort | 0.90 / 3.5 | 1.40 / 6.1 | 2.02 / 7.2 | 1.23 / 5.0 | 0.88 | 0.82 |
| mandelbrot | 1.39 / 6.0 | 1.60 / 7.3 | 1.59 / 6.3 | 1.43 / 6.1 | 0.89 | 0.84 |
| monte_carlo_pi | 1.87 / 8.1 | 2.06 / 8.9 | 2.30 / 10.0 | 2.36 / 10.0 | 1.15 | 1.12 |
| distance_field | 1.04 / 4.5 | 1.17 / 5.2 | 1.10 / 4.5 | 1.05 / 4.5 | 0.90 | 0.87 |
| fasta_generation | 0.95 / 3.2 | 1.18 / 5.3 | 1.15 / 4.0 | 1.14 / 3.7 | 0.97 | 0.70 |
| word_frequency | 1.20 / 5.4 | 2.13 / 13.3 | 2.01 / 7.5 | 2.06 / 7.5 | 0.97 | 0.57 |
| unicode_scalar_pipeline | 0.84 / 3.2 | 1.16 / 5.4 | 1.80 / 6.6 | 1.64 / 6.1 | 1.41 | 1.13 |
| k_nucleotide | 1.54 / 6.1 | 2.20 / 11.9 | 1.80 / 7.1 | 1.78 / 6.3 | 0.81 | 0.53 |
| reverse_complement | 1.64 / 3.4 | 2.27 / 7.4 | 2.48 / 6.9 | 2.27 / 5.9 | 1.00 | 0.79 |
| channel_rollup | 1.47 / 6.6 | 2.53 / 24.8 | 5.42 / 33.1 | 2.93 / 14.4 | 1.16 | 0.58 |
| pidigits | 1.26 / 4.7 | 1.08 / 6.7 | 1.50 / 5.3 | 1.38 / 5.6 | 1.28 | 0.83 |
| future_pipeline | 0.80 / 6.3 | 0.92 / 10.4 | 1.19 / 15.9 | 0.46 / 5.9 | 0.50 | 0.57 |
| binarytrees | 9.99 / 136 | 2.94 / 31.6 | 3.93 / 27.0 | 2.72 / 22.2 | 0.93 | 0.70 |

The jar here is that of the same day before the changes. The jar's compiler works on another
core, so its cycles are more than its time shows.

**`--small` and `--quick` are for programs that wait, not for those that calculate.** In a profile of
nbody with `--small` most of the time goes into allocation: the result objects of `xs.get(i)!` are not
removed, and each is made by a call. With `--quick` memory use shows the same objects; it was not
profiled. Multiples of the default's time, mostly from one run: nbody 58 and 15, matrixmultiply 30 and 6, sudoku over
18 and 8, binarytrees 4.4 and 2.5, the text programs 2 to 3 and 1.7 to 2.7, the others 0.9 to 1.6.
The default stays `-O3`.

| MB, build in seconds | default | `--small` | `--quick` |
|---|---|---|---|
| no files | 9.6 to 10.1, 39 to 43 | 5.0 to 5.2, 21 | 6.0 to 6.4, 20 |
| files (sudoku) | 25.2, 69 | 12.1, 34 | 15.0, 31 |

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

## What makes them fast

The image builder has no counts of branches and decides on inlining before it knows arguments.
So the generated code differs from a jar's:

- **Short arithmetic** (`NativeIntegers.java`, `native_integers.go`): a method per case in place
  of the ones that serve every width.
- **Rare branches are marked** (`rarely` in `native_branches.go`): misses of an access and
  failures that leave the function. Otherwise a loop that may miss counts as running about twice.
  The builder's directive must stand right before the branch, in generated code: one that is
  returned by a method can reach the builder as a value, and it then refuses the program.
- **No polls without tasks.** If the program cannot start a task, `NativeTasks.polling()` is
  replaced by a constant. The call kept fields from staying in registers.
- **VarHandles** are instructions only when they are constants of a class that is initialized
  while the image is built, and not parameters. Any other is looked up by reflection for each
  operation. This was why channel_rollup and future_pipeline needed twice the cycles.
- **The heap starts at 512 MB**, not 128. The serial collector otherwise grows it by collecting
  all that lives, over and over. A program that allocates less does not use the memory;
  word_frequency now peaks at 212 MB in place of 69.
- Larger inlining limits for `-O3`. Handlers of stack overflow were already only on functions that
  can recurse.

Tried without success: marking the exits from the middle of a loop as unlikely (nbody loses 10%, sudoku
gains only together with a lower threshold for loop peeling, 25%), and two branches in place of the
smaller of an array's two lengths (nbody loses 60%). Open: sudoku, which executes twice as many
instructions as on the JVM for a reason not found yet, and fib, which the JVM expands into itself.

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
3. **Speed.** 15 of 17 programs need at most 1.2 times the jar's cycles, but only 11 at most 1.2 times
   its time: fib, nbody, matrixmultiply (1.21), sudoku, unicode_scalar_pipeline and pidigits need more.
4. **Size.** A SQLite program carries all of TLS, because `Database.open` can also
   mean PostgreSQL. A program with files carries 0.7 MB of the JDK's cryptography: names of temporary
   files need random numbers, and `NativeOS` compares a checksum of its library. Removing only the first gains
   nothing. The rest is spread over 160 packages.

Not tried: a real PostgreSQL server, static linking, other operating systems.

## Start-up of the jar: what does not help

| | hello | SQLite | HTTP and HTTPS |
|---|---|---|---|
| class archive, as today | 78 / 79 | 240 / 118 | 1004 / 157 |
| JDK AOT cache from a training run, Graal JIT | 92 / 83 | 298 / 126 | 1065 / 159 |
| the same with C2 instead of Graal | 47 / 38 | 212 / 62 | 815 / 99 |
| class archive, only the C1 compiler | 67 / 57 | 188 / 74 | 790 / 87 |

With the Graal JIT the JVM switches off the parts of the cache that would help.
