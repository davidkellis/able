# Able on .NET (CLR)

Status: **to be built after the JVM version** (maintainer, 2026-12-31; on hold
before). Checked for viability, not built. Work starts on a branch of its own, in
parallel, once the JVM version has the language decisions of 2026-12-31 merged and
all checks green. Until then the JVM is the only target. This document holds what was found and how to build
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
of the suite's 18 loops that use array items and take at least 5% of their program's time, 12
qualify for all their arrays, 3 for some, 3 not. Over library, examples and benchmarks,
tests left out, 62% of 741 such loops qualify fully and 70% at least in part. The commonest reasons against:
another array in each round (rows of a table), and a call or a push that may change the
size of this array or of one that may be the same.

Two more were needed to reach the C# (`pkg/clr/facts.go`, `share.go`): an index that
was tested is not tested again on the way from there, and loops after each other share a look at
the array when nothing between them can change it.

### Tasks

- A task is a runtime async method (`MethodImplOptions.Async`), run by our own
  scheduler on threads with large stacks. Microsoft's C# page still called this
  a preview feature in December 2026: check again.
- Such calls cost about five times a plain call. So the compiler must know
  which functions can pause and emit two versions where both are needed, library functions
  that take callbacks included. What cannot be known (interfaces, code
  defined at run time) takes the pausing form. How much of a real program that is, is open.
- .NET allows no pause inside `catch` and `finally`: the bodies of `rescue`
  and `ensure` move behind the handler, as the C# compiler does it.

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
  binarytrees a 256 MB nursery (27.1 against 35.7) or the server collector (28.6) helps.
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
- Any Able program compiled to .NET. Every number here is C# written by hand.
- Ordinary allocation-heavy programs. binarytrees is an extreme case.
