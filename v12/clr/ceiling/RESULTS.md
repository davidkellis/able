# Is .NET worth building for? Measurements, 2026-12-30

Machine asusrog (Ryzen 9 5900HS), cores 12-15, under timing.lock. .NET 11.0.1, GraalVM CE 25, Go 1.27.
Everything in .NET is C# written by hand: it shows what a good Able compiler could reach, not
what one reaches. Repeat with `bench.py`; the feature tests are in `features/`.

## Speed when warm

Billions of cycles for one task, median of 3 processes (Go: whole runs); in brackets the ratio to Go.

| | Go | Able, JVM | C#, shape of the JVM classes | C#, made for .NET | the same + two rules | best .NET / JVM |
|---|---|---|---|---|---|---|
| fib 41 | 1.92 | 1.37 (0.71) | 1.71 (0.89) | 1.17 (0.61) | | 0.86 |
| nbody, 8 million steps | 1.97 | 1.91 (0.97) | 72.9 (37) | 4.71 (2.39) | 2.07 (1.05) | 1.08 |
| matrixmultiply 1000 | 3.16 | 3.15 (1.00) | 85.6 (27) | 12.1 (3.83) | 3.18 (1.01) | 1.01 |
| quicksort, 15 million | 3.49 | 4.15 (1.19) | 5.36 (1.53) | 5.02 (1.44) | 3.95 (1.13) | 0.95 |
| k_nucleotide | 6.12 | 5.72 (0.94) | 10.7 (1.76) | 5.62 (0.92) | | 0.98 |
| word_frequency | 7.49 | 4.85 (0.65) | 15.1 (2.02) | 6.84 (0.91) | | 1.41 |
| binarytrees 20 | 68.2 | 15.9 (0.23) | 40.2 (0.59) | 35.7 (0.52) | | 2.25 |
| channel_rollup | 6.59 | 12.9 (1.96) | 8.39 (1.27) | 5.80 (0.88) | | 0.45 |
| future_pipeline | 6.24 | 6.31 (1.01) | not written | 4.01 (0.64) | | 0.64 |

Spread between processes is up to 3%, but 4-7% for channel_rollup, future_pipeline and the last matrixmultiply
column in .NET, 9-21% for word_frequency (all sides) and 9-14% for the JVM on the two channel programs. nbody and
matrixmultiply in the JVM's shape were run once or twice. Geometric mean of the last column: 0.98.
On the clock the channel programs differ less: channel_rollup 1.47 s on the JVM and 1.61 s
in .NET, future_pipeline 0.55 s and 0.45 s.

The "two rules" are ones our own compiler would have to apply, because RyuJIT does not:
an array is looked at once before a loop that cannot change its size (a Span), and loops hold no
polls. nbody step by step: value types and `get` 4.71; `xs.get(i)!` expanded to test and
load, i64 indexes, unsafe loads 4.66; without polls 3.31; one bounds check fewer 3.02 (unsafe); arrays
looked at once, i64 indexes 2.91; i32 indexes 2.07; plain C# arrays 1.89. Graal does all
this by itself. The JVM's shape is so slow in number loops because every `get` allocates two objects
that Graal removes and RyuJIT does not.

binarytrees is the collector: .NET pauses all threads for about two thirds of the run. Settings
change little: concurrent collector on 43.9 (one run), off 35.7, a 256 MB nursery 27.1, server collector 28.6. The JVM uses four
times the memory here.

## Whole processes: wall seconds and peak memory (median of 3)

| | Go | Able, JVM | .NET, JIT | .NET, NativeAOT |
|---|---|---|---|---|
| empty program | | 0.080, 83 MB | 0.025, 26 MB | 0.003, <=14 MB |
| fib 43 | 1.30, <=14 | 0.93, 93 | 0.83, 26 | 1.15, <=14 |
| nbody, 25 million | 1.63, <=14 | 1.69, 187 | 1.53, 28 | 1.47, <=14 |
| matrixmultiply 1200 | 1.30, 48 | 1.74, 246 | 1.33, 71 | 1.28, 49 |
| quicksort | 0.88, 137 | 1.42, 341 | 1.16, 161 | 1.16, 139 |
| k_nucleotide | 1.42, 166 | 1.99, 374 | 1.47, 216 | 1.49, 191 |
| word_frequency | 1.04, <=14 | 1.78, 376 | 1.27, 55 | 1.05, 30 |
| binarytrees 21 | 10.0, 311 | 2.96, 2142 | 7.27, 564 | 6.47, 522 |
| channel_rollup | 1.28, 305 | 2.58, 1275 | 1.55, 821 | 1.30, 796 |
| future_pipeline | 0.73, <=14 | 0.93, 263 | 0.59, 33 | 0.46, <=14 |

14 MB is the smallest value this measurement can show. The NativeAOT binary (all programs) is 2 MB and cannot
load code at run time. The empty JVM program prints nothing, the C# one a line; both start a thread with a
1 GiB stack. The JVM starts with its class archive, as `able build` makes it.

Settings used: tiered compilation with TieredPGO (the default), workstation collector, concurrent collection
off. Without TieredPGO: fib 1.70, word_frequency 8.6, k_nucleotide 6.3. ReadyToRun for the
program itself does not pay: start-up 0.021 s, but a long loop entered once stays in the weaker code
(matrixmultiply 6.2 s).

## Features

Nanoseconds unless stated.

| | .NET | JVM |
|---|---|---|
| plain call / call that could pause but does not | 0.95 / 4.8 | 0.74 / 0.72 |
| the same in a loop, small callee | 0.37 / 4.6 | not comparable / 0.23 |
| through an interface, plain / could pause | 1.3 / 4.8 | |
| through a delegate, plain / could pause | 2.4 / 11.9 | |
| a million waiting tasks: start, bytes each, wake and finish | 2.7 s, 789, 1.3 s | 1.9 s, 1287, 17 s |
| waiting 30 calls deep (100,000 tasks) | 98 bytes a frame | |
| hand-over between two tasks | 1.6 us | 0.7-1.25 us (other queue) |
| 10,000 threads | 1.6 s, 20 KB each | |
| 8 tasks that spin without polls on 4 threads | a ninth ran after 99 ms (watchdog adds threads) | |
| replaceable function: inlined / flag before inlined original / delegate | 0.60 / 0.64 / 1.9 | relinked call site: as inlined |
| build, load and run an assembly with one class | 0.24 ms | |
| raise and rescue, 1 call down / 10 | 1327 / 3556 | 361 / 814 with trace, as Able does |
| a rescue nothing reaches | 0 | |
| recursion a million deep / a recursive call / with a stack check | 9 ms / 0.61 / 1.34 | 12-24 ms / 1.75 |
| i64 checked loop / i128 checked multiply-add / u128 multiply, remainder | 3.6 / 6.6 / 7.3 | 3.3 / - / - |
| double to text / text to double | 223 / 130 | 94 / 363 |

- Out of stack: .NET prints its own text and aborts (status 134). `features/overflow.c`, a signal handler in front of
  the runtime's, gives Able's message and status 1 at no cost to calls. Tested on Linux x64 only.
- Shortest float text: 100,000 random doubles read back exactly. The format (`5E-324`) differs from Able's.
- Unicode 16 categories and grapheme clusters work without ICU; NFC did nothing without ICU and worked with it.
- A pause is not allowed inside `catch` and `finally`; the compiler must move such code out, as C# does.
- The runtime page of Microsoft's documentation describes runtime async without reservation; the C# page still calls it a preview feature.

## The JVM classes of 1127 fixtures (for the translation route)

22,718 different generated classes, 6.5 million instructions, 168 opcodes (189 with the runtime and host
classes), 120 members of the Java library, 16 kinds of invokedynamic. No overlapping handlers. 8,284 jumps out
of protected ranges (`leave` in CIL). 251,508 branch targets with values on the stack; CIL allows
these. Not translated or run, only counted.
