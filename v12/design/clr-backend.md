# Able on .NET (CLR)

Status: **a trial since 2026-12-31**, on the branch `dotnet`, in parallel
with the JVM work (maintainer, 2026-12-31). **Paused on 2027-01-01** after stage 4: warm 0.99 times the JVM
version's cycles and 1.02 times its time ("Parity", with the state and how to go on). This document holds what was found and how to build
the .NET target. Measurements and their conditions:
`v12/clr/ceiling/RESULTS.md`; the C# programs behind them are beside it.

## The finding

.NET can carry all of Able: nothing tested rules it out. It would not make Able
faster. Hand-written C# in the shape a good Able compiler could reach, against
what Able reaches on the JVM today (cycles when warm, below 1 is better for .NET):

| | .NET / JVM | |
|---|---|---|
| channel_rollup | 0.45 | by the clock 1.10: the JVM uses more cores |
| future_pipeline | 0.64 | by the clock 0.82 |
| fib | 0.86 | |
| quicksort | 0.95 | with the two loop rules below; 1.21 without |
| k_nucleotide | 0.98 | |
| matrixmultiply | 1.01 | with the two rules; 3.8 without |
| nbody | 1.08 | with the two rules; 2.5 without |
| word_frequency | 1.41 | varies by 9-21% between runs |
| binarytrees | 2.25 | the collector; the JVM uses four times the memory |

Geometric mean 0.98; 1.16 without the two task programs.

- **Better on .NET:** start-up (25 ms against 80 ms; 3 ms with NativeAOT), memory
  (26 MB against 83 MB for an empty program), waiting tasks (789 bytes against
  1287), programs as one small native file.
- **Worse on .NET:** many small objects, raise and rescue (1.3 us against
  0.36 us), calls that might pause (4.8 ns against 0.7 ns, never inlined), and
  everything Graal's optimizer does that RyuJIT does not.

How far to trust this: the C# had one evening of tuning, Able on the JVM months;
on the other hand the C# may be cleaner than a compiler's output, and the two rules
were applied by hand. One machine (Linux, x64), .NET 11.0.1, GraalVM CE 25.

## The trial (stage 1, January 2027)

`able build --target clr` (`pkg/clr`) compiles four loop programs of the suite from Able. Cycles when
warm against the JVM version of the same commit, median of 7 processes, spread up to 2.4%
(`v12/clr/trial/bench.py`; by the clock the spread was 6-16%, too much to tell small differences):

| | Able, .NET / JVM | C# by hand / JVM |
|---|---|---|
| nbody | 1.11 | 1.08 |
| quicksort | 0.93 | 0.94 |
| fib | 0.85 | 0.86 |
| matrixmultiply | 1.02 | 1.00 |

Whole processes, start and warm-up included: 1.01, 0.69, 0.80 and 0.73 in this order (C#: 0.87, 0.70, 0.82,
0.73; spread up to 6%).

So a compiler reaches what the C# reached. What it took:

- **Both loop rules,** and: no second test of an index that was tested, one look at an array for
  loops after each other, `xs.get(i)!!` and short functions expanded before CIL is written.
- **The remaining distance in nbody is the tests in its inner loop.** Without any test the code
  took 0.97 (1.24 with them, at that time). Graal moves tests before the loop; RyuJIT does not. We would have to: a copy of
  the loop without tests, entered when the first and the last index are inside.
- **The form of the CIL counts.** RyuJIT expands a function in place by the length of its CIL.
  Values kept in variables that the stack could hold made fib 1.5 times slower.
- **The back end reads the lowered jar** (`ablegraal -net`), in which results and array items stay
  operations (`able/net/...`), not the assembler's calls as they are made. The analysis needs whole methods
  and callees, and the lowering stays one piece. Cost: names and types of the JVM have to be
  undone with a table in the jar, and effects of the runtime are read from the Java classes.
- **Integers:** what is known to fit is an `int32`, the rest `int64`. nbody did not need i32 indexes.

## The suite (stage 2, January 2027)

All 17 programs of `v12/benchmarks/suite.json` are compiled from Able, tasks included, and print what
the JVM version prints. Cycles against the JVM version of the same commit (`v12/clr/trial/bench.py`,
medians of 5 to 7 processes, other work on the machine's other cores):

| | warm | by the clock | C# by hand, warm | whole process | by the clock |
|---|---|---|---|---|---|
| channel_rollup | 0.76 | 1.38 | 0.58 | 0.71 | 0.94 |
| fib | 0.87 | 0.84 | 0.86 | 0.84 | 0.95 |
| quicksort | 0.92 | 0.94 | 0.94 | 0.64 | 0.69 |
| distance_field | 1.00 | 1.00 |  | 0.83 | 0.92 |
| mandelbrot | 1.00 | 1.02 |  | 0.88 | 1.00 |
| matrixmultiply | 1.01 | 1.01 | 1.01 | 0.64 | 0.79 |
| nbody | 1.10 | 1.17 | 1.09 | 0.98 | 0.98 |
| reverse_complement | 1.12 | 1.22 |  | 0.56 | 0.76 |
| fasta_generation | 1.28 | 1.40 |  | 0.80 | 1.02 |
| k_nucleotide | 1.31 | 1.34 | 1.03 | 0.71 | 1.10 |
| pidigits | 1.39 | 1.49 |  | 0.87 | 1.44 |
| monte_carlo_pi | 1.42 | 1.44 |  | 1.27 | 1.31 |
| word_frequency | 1.57 | 1.63 | 1.49 | 0.75 | 0.99 |
| future_pipeline | 1.58 | 1.60 | 0.73 | 1.69 | 1.53 |
| sudoku | 1.86 | 1.88 |  | 1.71 | 1.80 |
| binarytrees | 3.06 | 5.10 | 2.20 | 3.86 | 6.74 |
| unicode_scalar_pipeline | 15.87 | 16.27 |  | 10.40 | 13.09 |
| **geometric mean** | **1.45** | **1.59** | | **1.10** | **1.35** |

So .NET is slower than the JVM version on average when warm: 1.45 times, and 1.25 without
unicode_scalar_pipeline. For whole processes it is 1.10 times. binarytrees, word_frequency and the two programs with
channels varied by 10 to 40 % between processes, on both sides, unicode_scalar_pipeline by 18 % on .NET; the others by less
than 10 % on .NET. All ran on four cores.
The inputs of "warm" and "whole" are those in `bench.py`.

**Above 1.5 times, and why**, before stage 3, which cured most of it (tried by changing that one thing, except for the last two):

- **unicode_scalar_pipeline: the library.** `String.chars` walks by UTF-16 positions where the host has them
  and otherwise decodes bytes, with two or more objects for a char. Strings are UTF-8 on .NET, so it
  does the latter (ASCII text excepted). If the library left the width of a position to the host
  (`string_cursor_length`, `_at`, `_width`, `_count` for the three `string_utf16_*`), the whole
  process would take 14.8 billion cycles for 53; the JVM version stays the same (5.75 for 6.05). Not done: it
  changes the library.
- **binarytrees: the collector.** C# by hand has the same problem. A nursery of 256 MB does not help.
- **sudoku: a table of rows read in the inner loop**, `board.get(i)!!.get(j)!!`. In plain C#, with `int[][]`
  28.8 billion cycles, about the JVM's 28.1. An array that is a class with a size adds 10 (one more object
  to follow for each item), its index test 7 to 9 more, .NET's own test of the same index nothing. Able's
  is 47 to 49. Graal moves the look at a row out of the inner loop, RyuJIT does not. Looking at it once before the
  loop gives 37.6 in C#. We could do the same: the array plan refuses such a loop today as
  "another array each round". The read ahead must not raise an error, and it must be proved that the loop
  does not change the table.
- **word_frequency, future_pipeline:** not isolated. A larger nursery changes neither by more than 10%. In
  future_pipeline every value sent is an object in the channel and another when received; the C# program by
  hand keeps numbers as they are and takes half the cycles.

Smaller ones: monte_carlo_pi does two tests and two corrections for negative numbers that Graal
proves away. pidigits' loops of the C# runtime kept their carry on the stack (1.76 before, 1.39 now).

**Start-up** of an empty program: 0.04 s and 25 MB, the JVM 0.14 s and 87 MB. Peak memory of the suite is
0.16 to 0.77 of the JVM's: about a quarter in most, 0.47 in binarytrees, 0.64 in channel_rollup, 0.77 in
reverse_complement.

**Coverage.** Of 1,676 programs (fixtures, examples, suite; some twice) 230 do not pass the checker, on purpose, and
1,064 do the same as on the JVM: output, errors and exit status. 374 are refused with the reason: 319 because they
load code at run time, 33 use values of that machinery, 13 have host functions of their own, 9 need
something the runtime lacks. Five more ended at the sweep's limit of 900 MB and two (sudoku, twice) at its two minutes.
One, `07_04_06_tail_calls_split_methods`, did not build within the limits; by hand it builds and runs, but the JVM's side did not end
in 30 s, so nothing was compared.

What turned out differently, and what is left out:

- Every function of the C# runtime states its effects beside it (`[Effect("...")]`): what it stores, resizes,
  keeps, and whether it calls back or waits. Where the Java side is in the program, the compiler compares the two
  and refuses the program if they differ; a test refuses a function without a statement.
- **Positions of errors** are numbers the program passes to what can fail; the table is the JVM's.
- An endless recursion ends in .NET's own message and an abort (accepted).
- **Refused on purpose:** code loaded at run time; `FieldValue` and the raw kernel handles, which belong to it;
  a user's own `extern` bodies (there is no name for .NET hosts yet); the functions of `able.math` that Java defines bit by
  bit (`StrictMath`), as .NET uses the C library's; `able.process` and `able.term`; questions about single
  characters such as `code_is_upper`, since .NET has another Unicode version; programs so large that the JVM
  version is split.
- **Lines share the block they were read in**, up to 64 KB: a program that keeps one short line of each
  block keeps the blocks.

## Speed (stage 3, January 2027)

Goal: at most 1.2 times the JVM version's cycles on average when warm. Same programs, machine and way of
measuring as in stage 2, whose causes above 1.5 are the starting point:

| | warm, before | warm | by the clock | whole, before | whole process | by the clock |
|---|---|---|---|---|---|---|
| channel_rollup | 0.76 | 0.73 | 1.19 | 0.71 | 0.64 | 0.92 |
| fib | 0.87 | 0.84 | 0.80 | 0.84 | 0.80 | 0.87 |
| matrixmultiply | 1.01 | 0.88 | 0.94 | 0.64 | 0.63 | 0.71 |
| quicksort | 0.92 | 0.92 | 0.99 | 0.64 | 0.60 | 0.74 |
| mandelbrot | 1.00 | 1.00 | 1.02 | 0.88 | 0.87 | 0.96 |
| distance_field | 1.00 | 1.00 | 1.01 | 0.83 | 0.82 | 0.94 |
| reverse_complement | 1.12 | 1.05 | 1.24 | 0.56 | 0.57 | 0.73 |
| nbody | 1.10 | 1.12 | 1.15 | 0.98 | 0.96 | 1.01 |
| pidigits | 1.39 | 1.14 | 1.13 | 0.87 | 0.75 | 1.30 |
| word_frequency | 1.57 | 1.16 | 1.23 | 0.75 | 0.68 | 0.96 |
| k_nucleotide | 1.31 | 1.20 | 1.38 | 0.71 | 0.70 | 1.07 |
| fasta_generation | 1.28 | 1.28 | 1.45 | 0.80 | 0.80 | 0.92 |
| monte_carlo_pi | 1.42 | 1.31 | 1.27 | 1.27 | 1.15 | 1.24 |
| future_pipeline | 1.58 | 1.53 | 1.55 | 1.69 | 1.62 | 1.52 |
| unicode_scalar_pipeline | 15.87 | 1.57 | 1.60 | 10.40 | 0.98 | 1.29 |
| sudoku | 1.86 | 1.67 | 1.68 | 1.71 | 1.57 | 1.64 |
| binarytrees | 3.06 | 1.78 | 2.86 | 3.86 | 2.26 | 4.01 |
| **geometric mean** | **1.45** | **1.15** | **1.27** | **1.10** | **0.89** | **1.11** |

Medians of 5 processes, 9 for channel_rollup, pidigits, future_pipeline and sudoku. Other work kept the machine busy
meanwhile: word_frequency, channel_rollup and future_pipeline varied by 10 to 20 % between processes when warm,
matrixmultiply by 37 to 54 %, and the last three programs with tasks or long numbers by 12 to 37 % as whole processes.
A driver marks runs on descriptor 9 for the counter `cycw` and only if `cycw` says so: started by hand, one had
written its marks over a library of the SDK that was open under that number.

What was done, each proved first with plain C# or by changing that one thing:

- **A position in a String is the host's.** The library asks the host for the end, the char at a position and the
  width of a char (`string_cursor_*` in `text/string_chars.able`): UTF-16 units on the JVM, bytes here. A user never sees
  a position. The JVM version has the same speed.
- **A union is two words** (`V:` types, `unions.go`): a mark or object, and the bits of a number. As an object a
  `char | IteratorEnd` took 26 billion cycles for the work that takes 9 as a struct.
- **Between which numbers an integer lies** (`spans.go`) saves tests of overflow, corrections of remainders
  and branches. A division by a constant uses a reciprocal without repair if the range allows one (`divide.go`).
- **Rows of a table are looked at once** before the loop over them, if the loop cannot change the table (`rows.go`).
  The look ahead raises nothing: a row that is missing is found at the place where the program reads it (`defer.go`).
- **Plain copies of functions with callbacks** (`copies.go`, "Tasks" below).
- **A `?T` of an object or a String is the reference alone** (`may(T)`, `Maybe<T>` in `Values.cs`), not a struct of a
  reference and a mark. A node of binarytrees has 32 bytes for 48. A `?T` of a number, a union or an interface value
  that can itself be nil keeps its mark.
- **Long numbers** add, subtract and shift four words at once (`Words.cs`).

The code of the suite's programs did not grow (1 % less in all). Of 1,732 programs 1,069 do the same as on the
JVM, 394 are refused and 263 do not pass the checker, on purpose; the other six are those of stage 2.

Tried and dropped: channel operations in two halves without a `Task` (3 % in future_pipeline, nothing elsewhere:
runtime async has such a path already); no dynamic profiling (`TieredPGO=0`: the first run of future_pipeline takes half
the cycles, but warm quicksort, word_frequency, k_nucleotide and unicode_scalar_pipeline take 20 to 50 % more); a
larger nursery.

What remains above 1.3, and the floor as far as known:

- **binarytrees: the collector.** C# by hand, with the same 32 bytes for a node, is at 2.20, so this is about the floor.
- **sudoku:** C# with rows looked at once takes 1.45 times the JVM's cycles. The rest is the array as an object with a size.
- **unicode_scalar_pipeline:** a loop written by hand over the bytes takes three quarters of the cycles of our
  iterator, which RyuJIT calls for each char.
- **future_pipeline:** numbers are objects in a channel, and a received value is another. The program is short: after
  about eight runs it is faster than in the table. C# by hand is at 0.73.
- **monte_carlo_pi, k_nucleotide:** not isolated. C# by hand for k_nucleotide is at 1.03.

## Parity (stage 4, January 2027)

Goal: no slower than the JVM version on average, warm, in cycles and by the clock. The JVM side is GraalVM CE 25.6.5.1;
"before" is the end of stage 3, measured again beside it.

| | warm, before | warm | spread, % | by the clock, before | by the clock | spread, % | whole process | by the clock |
|---|---|---|---|---|---|---|---|---|
| channel_rollup | 0.79 | 0.68 | 11 / 10 | 1.29 | 0.92 | 20 / 12 | 0.65 | 0.90 |
| pidigits | 1.13 | 0.81 | 1 / 2 | 1.16 | 0.84 | 11 / 10 | 0.67 | 1.08 |
| fib | 0.85 | 0.83 | 0 / 3 | 0.83 | 0.77 | 12 / 12 | 0.85 | 0.92 |
| fasta_generation | 1.34 | 0.89 | 3 / 1 | 1.43 | 1.00 | 9 / 3 | 0.61 | 0.77 |
| quicksort | 0.91 | 0.90 | 2 / 1 | 0.95 | 0.90 | 6 / 7 | 0.69 | 0.84 |
| monte_carlo_pi | 1.32 | 0.94 | 0 / 1 | 1.33 | 0.93 | 2 / 8 | 0.86 | 0.98 |
| future_pipeline | 1.74 | 0.96 | 6 / 8 | 1.75 | 1.08 | 5 / 5 | 1.23 | 1.23 |
| reverse_complement | 1.14 | 0.97 | 3 / 1 | 1.18 | 1.01 | 5 / 6 | 0.56 | 0.77 |
| mandelbrot | 0.99 | 0.99 | 1 / 0 | 1.01 | 1.00 | 2 / 2 | 0.91 | 1.03 |
| k_nucleotide | 1.35 | 0.99 | 7 / 3 | 1.40 | 1.02 | 5 / 6 | 0.63 | 0.93 |
| matrixmultiply | 1.01 | 0.99 | 0 / 0 | 1.07 | 0.98 | 8 / 5 | 0.74 | 0.82 |
| distance_field | 1.00 | 1.00 | 0 / 0 | 0.99 | 0.97 | 3 / 3 | 0.86 | 0.93 |
| nbody | 1.10 | 1.03 | 2 / 2 | 1.09 | 0.96 | 10 / 8 | 0.93 | 0.96 |
| unicode_scalar_pipeline | 1.50 | 1.08 | 0 / 1 | 1.57 | 1.17 | 6 / 12 | 0.72 | 0.95 |
| sudoku | 1.60 | 1.22 | 6 / 3 | 1.59 | 1.13 | 7 / 13 | 1.17 | 1.21 |
| word_frequency | 1.31 | 1.23 | 20 / 3 | 1.31 | 1.14 | 17 / 5 | 0.55 | 0.90 |
| binarytrees | 2.18 | 1.74 | 5 / 10 | 3.58 | 1.92 | 11 / 10 | 1.83 | 1.89 |
| **geometric mean** | **1.21** | **0.99** | | **1.30** | **1.02** | | 0.81 | 0.98 |

Measured on 2027-01-01, 22:15 to 22:54, with nothing else on the machine, all rows with the same code. Warm: medians of 7
processes for fib, monte_carlo_pi, pidigits, unicode_scalar_pipeline, future_pipeline, channel_rollup and word_frequency, of 3
for sudoku, of 5 for the others. Whole processes: 5, and 3 for binarytrees and sudoku; "before" their means were 0.95 and 1.18.
The spread is (most - least) / median, of the JVM and of .NET. future_pipeline as a whole process varied by 50 % on .NET; an
earlier measurement of the day gave 0.78. On a busy machine word_frequency is at 1.09, as the JVM then loses more.

**Memory** at its most, three runs in a process: mostly a fifth to a third of the JVM's (pidigits 37 MB for 117,
future_pipeline 38 for 262). More alike are quicksort (408 for 510), channel_rollup (1,676 for 2,482), binarytrees (898 for 1,198)
and fasta_generation (227 for 233). **More than the JVM** take word_frequency (818 for 401) and reverse_complement (2,329 for 1,739).
Sudoku was not measured.

What was done, each measured by itself:

- **Conditions, divisions, loops** (`flags.go`, `divide.go`, `rotate.go`, `twice.go`, `unroll.go`): a comparison is
  used where it is made, remainders by a constant need no correction when the range is known, a loop tests at its end, and one
  whose checks can all be made beforehand is written twice, without and with them.
- **Ranges of numbers go through calls**, and package variables that never change are constants (`variables.go`).
- **Channels:** a task that finds a channel empty gives its thread to one that waits; one that waits looks for a value
  for a moment before it sleeps, unless others want the thread. Received numbers are not objects (`heard.go`).
- **The collector:** the server collector with four heaps, not concurrent, in the program's `runtimeconfig.json`
  (`toolchain.go`). It uses more memory than the workstation collector.
- **Maps:** an entry has 24 bytes, the order of insertion stands beside it; the key stays in registers.
- **Long numbers:** a multiplication does not wait for the carry of the word before (`mulx`, `Words.cs`).
- **Loops that append** keep the storage and the size in variables (`fill.go`). Other arrays of the type, which
  might be the same one, are looked at again only when the storage is replaced.
- **Constructors** do not store zeros into new objects (`blank.go`).

Tried and dropped, as nothing or too little came of it: huge pages; other spin lengths, single pauses; other settings of
tiered compilation, `RetainVM`; the three other write barriers; generation 0 of other sizes (binarytrees and
word_frequency no faster, sudoku slower with 1 MB); two heaps (binarytrees slower by the clock, half the memory); the
collectors `libclrgc.so` and `libclrgcexp.so`; long numbers in blocks and with vectors.

**Floors**, each from C# by hand with the same data and the same collector (sudoku against GraalVM CE 25.6.5.1, the
others against the one before it):

- **binarytrees:** C# by hand with the same 32 bytes for a node takes 1.44 times the JVM's cycles and 2.06 times its time. The
  rest is the collector.
- **sudoku:** C# with `List<List<int>>` takes 1.47 times the JVM's cycles, more than Able. With `int[][]`, which cannot
  grow, 0.80: the size beside the storage costs the second look and test for each item. An `Array T` has to grow.
- **nbody:** C# by hand is at 1.10. **word_frequency:** at 0.94, with more than 50 % between processes: the
  table is larger than the cache that all cores share.
- **unicode_scalar_pipeline:** one loop that decodes UTF-8. The JVM reads characters of 16 bits.

**Cycles and time** differ mostly for these reasons: the processor runs at 3.3 to 4.5 GHz, depending on its neighbours;
the kernel's time for fresh pages is not in the cycles (fasta_generation and reverse_complement: arrays of up to 254 MB);
and while the collector works in binarytrees, the program waits for it.

**Tests** of the last state of the code: `go test ./pkg/clr` passes, with the .NET SDK. Of 1,817 programs 1,111 do
the same as on the JVM, 421 are refused and 279 do not pass the checker, on purpose. The rest: `06_08_string_size_limit`,
base64 and binarytrees with their own large inputs run out of memory on either side in the sweep;
`07_04_06_tail_calls_every_name` does on .NET alone; `07_04_06_tail_calls_split_methods` does not build within the limits;
sudoku as an example hit the time limit once and passed in the sweep before. All 1,405 jars for the JVM
are byte-identical to those of `e7b1483f`. Measured before the two last fixes, which change nothing there but a name in
the table for .NET. `pkg/graal`: all pass but `TestUnaskedFailureInLoadedCode`
("ABLEGRAAL is not set"), `cmd/able`: all but `TestRunFileAutoDetectsCachedStdlib`, which finds an `able-stdlib` checkout in a
folder above. Both fail alike on master `e7b1483f`, on the same machine. The library, file by file on the JVM: 1,370 ok, 1 skipped.

### State on 2027-01-01, when the work was paused

**Commits.** Branch `dotnet` of this repository (the commit that holds this text; code: `f781d452`), with master
`e7b1483f` merged. Branch `dotnet` of able-stdlib: `b829bc1`. That holds one commit of its own, `1e22049` "the host says
what a String position counts". It is not on the library's main branch, and .NET needs it: without it `String.chars` is ten times
slower there. **Open decision:** whether it goes to the main branch. The speed on the JVM stayed the same when it was measured in
stage 3; that was with the GraalVM before 25.6.5.1.

**Build and test.** `DOTNET_ROOT` has to name a .NET 11 SDK. `able build --target clr --bin OUT FILE.able`;
`go test ./pkg/clr` (without `DOTNET_ROOT` the programs are skipped). Building from a checkout also needs `javac` and a C
compiler.

**Measure.** `v12/clr/trial/driver` runs a program several times in one process. The scripts of stage 4 are in
`v12/clr/trial/tools`. They hold the paths of one machine (`/var/tmp/able-work/agents/net` on asusrog), so they are a
record and a start, not tools for any place: `net.sh` copies the tree there and runs commands; `all17.sh` and `suite.py`
build and compare the suite; `stepu.sh` is the check after each step; `pair.sh` compares two states with the JVM in turns, `final-end.sh`
and `table.py` make the table above; `sweep.py` (`snapc.sh`) compares all programs; `zz.sh` translates one program
locally for a look at the text for the writer. Change one thing at a time, in turns with the old state: the
processor's speed and the shared cache vary more than most gains.

**Not built.** 421 programs are refused with the reason: 359 load code at run time; the others use values of that
machinery (`FieldValue`, `DynSemanticTypes`, `NominalFields`, about 30), the raw kernel channels (4), `able.term` and
`able.process` (3), or `Math.pow`. `extern csharp` for users' own host functions has a name but no code. NativeAOT,
Windows, macOS and ARM were not tried.

**Known defects.** An endless recursion ends in .NET's own message. The test `endless` compares times and failed once
on a machine with a load of 40. `binary_event_log` and `manifest_normalization` of the examples do not build.
Large programs are refused where the JVM version is split.

**Next**, if it goes on: (1) code loaded at run time, which is 85 % of
what is refused; (2) `extern csharp`; (3) word_frequency: `set` after `get` computes the hash and looks the slot up again; (4) binarytrees only with a new collector
of .NET: `ab.py` answers that in minutes.

## When to look at it again

- Start-up, memory or small native programs become the main wish **and** a native
  image of the JVM version (PLAN.md) does not deliver them. That is not measured
  yet and is far less work: try it first.
- Users need .NET libraries, or a platform where only .NET runs.
- A new .NET removes result objects and bounds checks in loops by itself, or
  collects trees of small objects much faster. `bench.py` answers that in
  minutes: if `nbody-n` comes near `nbody-o`, the largest obstacle is gone.

Peak speed alone is no reason, by these numbers.

## How to build it

### Principles

The maintainer wants .NET, if built, as a first-class second target: programs made
for .NET with representations of their own, no Java needed to build or run them.
The JVM stays the reference; a difference in behavior is a defect of the .NET
version. The work must not slow the JVM work down.

### Route: one lowering, two back ends

| | Translate the JVM classes | A lowering of its own | Shared lowering, two back ends |
|---|---|---|---|
| Until the first benchmarks run | about 6,000 lines | 10,000-15,000 lines | neutral operations for what they use, about 6,000 lines of back end |
| Until all fixtures pass | the runtime | about 25,000 lines more, and the runtime | 7,700 emit sites moved step by step, and the runtime |
| Keeps up with the language | by itself | no: `pkg/graal` grew by about 16,500 lines in ten days | rules by themselves; a new operation needs two expansions |
| Speed | up to 37 times slower in number loops | full | full |

These are estimates, except the counts of existing code and the measured speed. **Take the
third.** The first fixes the JVM's result objects in the classes, and RyuJIT does
not remove them. The second writes the language's rules twice.

`pkg/graal` has 104,000 lines without tests. About 44,000 never touch JVM output;
51,000 are in files that emit it. There is no layer between the rules and the
instructions, so the layer has to be made:

    checked program -> language rules (shared) -> neutral operations -+-> JVM: today's bytes
                                                                      +-> .NET: CIL

- **The seam is the `assembler`** (`pkg/graal/classfile*.go`): every emitted
  instruction goes through it. Add operations that say what is meant ("make a
  success", "take a result apart", "read an item or branch", "call, may pause")
  and let the JVM side expand each to the bytes it emits now.
- **Proof for each step:** the jars of all fixtures stay identical, byte for byte.
  Then a step cannot hurt the JVM version. Keep steps small and merge them within a
  day, since others edit the same files.
- **`valType` must lose its JVM names.** It holds class names
  (`java/lang/String`), slot counts and descriptors. Those move behind a
  table per target.
- **Assemblies** are written with `System.Reflection.Metadata` or
  `PersistedAssemblyBuilder` in a small .NET program, fed with the neutral
  operations. Not through C# text: Roslyn is slow and cannot express all control flow.

### Representations

| Able | .NET | Why |
|---|---|---|
| integers and floats | the CLR type of the same width | an i32 index compared as an i32 loses its bounds check; as an i64 it does not |
| i128, u128 | `Int128`, `UInt128` | 6.6 ns for a checked multiply-add |
| `?T`, `!T` | small structs: value and flag, value and error | the JVM's objects made number loops 27 to 37 times slower |
| structs | sealed classes | they have identity |
| Array T | class with a typed `T[]` and a size | as on the JVM |
| String | slice of UTF-8 bytes, a struct | what the measurements used |
| generics | specialized by our compiler, as now | shared .NET generics look types up at run time |
| interface values, functions | open: as on the JVM first, then measure | not measured except call costs |

Expand `xs.get(i)!` into its test and its load, as `expand_call.go` does for the
JVM: RyuJIT does not see through the merged flag of the struct.

### The two loop rules

Without them number loops lose a factor of 1.2 to 4. Both must be general rules of the
compiler, not tied to an array type or a program.

1. **Look at an array once.** Before a loop in which nothing can change the
   array's size or storage, take a `Span` of it. Allowed by spec 12.1.1: another task that changes
   the array meanwhile, without synchronization, is a data race, whose behavior is
   unspecified. A span keeps its own length, so it stays safe in memory. The
   loop may contain no call that could reach the array, and no pause.
2. **No polls in loops.** The scheduler starts another thread when work waits and nothing
   has finished for 10 ms (`Scheduler` in `features/Tasks.cs`; a waiting task ran
   after 99 ms). Spec 12.2 asks for eventual progress. The test
   stops at 256 threads: with more endless tasks than that nothing else runs, so a real
   scheduler needs an answer for that case.

**The first rule applies to most real loops** (`cmd/arrayloops`, counted at able 1935dabc):
of the suite's 18 loops that use array items and take at least 5% of their program's time, 13
qualify for all their arrays, 1 for some, 4 not. Over library, examples and benchmarks,
tests left out, 61% of 741 such loops qualify fully and 66% at least in part. The commonest reasons against:
another array in each round (rows of a table; they are looked at once as well now, see stage 3), and a call or a push that may change the
size of this array or of one that may be the same.

Two more were needed to reach the C# (`pkg/clr/facts.go`, `share.go`): an index that
was tested is not tested again on the way from there, and loops after each other share a look at
the array when nothing between them can change it.

### Tasks

**Base: runtime async** (`MethodImplOptions.Async`): the runtime keeps the locals of a waiting call, the
compiler emits plain code. Status on 2027-01-01: Microsoft's .NET 11 runtime page, updated for the
release, no longer calls it a preview, needs no preview switch, and the .NET libraries are built with
it; the C# page of the same date still says "preview feature". The C# compiler needs `runtime-async=on`
for it, Able's CIL only the flag on the method. Forbidden: a pause inside `catch` or `finally`, and a
`Span` or reference into an array kept over a pause. Able's handlers leave the `catch` at once, and a view of
an array never lives across a call that could pause.

**Which functions can pause.** A program is closed (code loaded at run time is refused), so the
compiler knows it exactly. Pausing are the runtime's operations that say so beside them (`channel.send`,
`receive`, `lock`, `value()`, `await`, `future_yield`, a generator's `yield`), and every function that
calls a pausing one. A call through an interface, a callback or an overridden method pauses when any
function of the program that it could reach does. Nothing else pauses; most programs have no such function.

**One form for each function, and a plain copy for callbacks that cannot pause.** A pausing function exists
in the pausing form only, another in the plain form only. Two gaps are closed by small adapters:

- *A plain function called where its neighbours pause* (an interface with one pausing implementation) gets
  an entry that wraps its result.
- *A pausing function called from code that cannot pause*: the C# runtime calls back (an
  `Ord` during a sort, a `Hash` inside a map). The task then waits with its thread, and the scheduler starts
  another thread if work is waiting. Correct, just dearer; it is what the JVM does for pinned threads.

A function that pauses only through a callback gets a second, plain copy, called where the callback is known to
be plain (`pkg/clr/copies.go`). Otherwise one pausing `map` in a program made every other 1.7 to 2.4 times as
slow. A test program that mixes both went from 610 to 455 ms (the JVM: 430) with 5 % more code; one that does
nothing else grew by 16 %. No program of the suite mixes the two, and none grew.

**The fast path stays plain.** A pausing operation has two halves: one that tries (`offer`, `take`) and one that
waits. The compiler emits `if (!offer(v)) await wait(v)`, so a channel that is ready costs a plain call.

**A task ("fiber") is an object of our own**, not a .NET `Task`: it holds what to do next, a mark that it was woken,
and its cancellation. `park()` and `unpark(task)` work as in `java.util.concurrent`, so channels, mutexes
and `await` are the JVM's algorithms line by line. `main` is a task that keeps the first thread. A generator is
its body's continuation, run on the thread of whoever asks for the next value.

**Loops without a pause hold their thread**; there are no polls. The scheduler has as many threads as
processors, and a watcher that looks at each of them every 10 ms while tasks wait. A thread that is still at the
task it had the last time is counted out, and another takes its place. Back at the scheduler it stays only if
there are too few. A thread whose task waits in code that cannot pause is counted out at once. So
every ready task runs in the end (spec 12.2), endless tasks do not slow the others, and they do not keep
a finished `main` from ending.

A thousand endless loops are a thousand threads. So that the rest does not get a thousandth of the machine, a
thread that is counted out for not coming back also gets a tenth of the share of the others (Linux
`nice` 10; it cannot be taken back, so the thread ends after its task). A task that computes for long in a
program with many short ones therefore runs behind them when all processors are busy. `testdata/thousand.able`
takes 2 to 19 s, most of it starting threads on a full machine; the JVM, which polls, takes 0.5 s.
The limit is the number of threads the system allows, where the JVM version needs none.

**Stacks:** tasks run on threads that reserve a large stack and touch only what they use, so recursion inside a task is
as deep as in `main`.

### The rest of the runtime

- **Size:** the Java runtime has 14,300 lines, 3,500 of them for code
  defined at run time. It is written again in C#.
- **Host functions:** 294 `extern java` in 52 library files. Able has no host
  name for .NET; adding one changes spec section 16 and needs the maintainer's approval.
- **Functions redefined at run time:** the original stays compiled in behind a flag
  per function; a redefinition sets the flag and goes through a delegate (0.64 ns
  against 0.60 ns before, 3 ns after).
- **Code defined at run time:** loading a small assembly takes 0.24 ms. The compiler itself is
  the same process as now. NativeAOT cannot load code, so it is only for
  programs that do not use it.
- **Stack exhausted:** .NET prints its own text and aborts. A signal handler
  (`features/overflow.c`) gives Able's message at no cost to calls; other systems
  need their own.
- **Text:** shortest float digits are right but the format differs from Able's
  (`5E-324`). NFC needs the ICU library or our own tables.
- **Collector:** measured with the workstation collector, concurrent collection off. For
  binarytrees a 256 MB nursery (27.1 against 35.7) or the server collector (28.6) helps. Since stage 4
  programs use the server collector ("Parity").
- **ReadyToRun** for the program itself does not pay: long loops stay in weaker code.

### Stages, each with a way out

1. **Trial.** Neutral operations for results and array access only, a back end for
   what nbody and quicksort need, the two loop rules in the compiler. JVM jars identical.
   *Stop if either stays above 1.2 times the JVM.*
2. **The benchmark suite**, tasks included, compiled from Able. Compare with
   `RESULTS.md`. *Stop if the average is worse than the JVM and start-up and memory
   are not the reason for the work.*
3. **All fixtures** in `v12/fixtures/exec`, then the library with its host functions.
   Expected output is the JVM's.
4. **Code defined at run time.**
5. **NativeAOT**, Windows, macOS and ARM: none of them has been tried.

### Never tried

- CIL for all control flow the lowering emits. It looks expressible: 8,284
  jumps out of protected ranges become `leave`, and no handlers overlap.
- Code that is loaded at run time, and most of the host functions. Numbers outside "The trial" are C# written by hand.
- Ordinary allocation-heavy programs. binarytrees is an extreme case.
