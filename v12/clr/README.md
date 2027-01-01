# .NET

`able build --target clr` builds programs for .NET, the whole benchmark suite among them, and refuses
with the reason what it cannot do yet. The translator and the C# runtime are in
`v12/interpreters/go/pkg/clr`; `trial/bench.py` measures its programs against the JVM's. `ceiling/` holds
the programs that measured whether .NET would be worthwhile (December 2026). Findings, plan and
numbers are in `v12/design/clr-backend.md` and `ceiling/RESULTS.md`.

**What still needs Java.** Nothing to run a program. Building one does, tried in January 2027 without Java on
the path: a compiler built from a checkout stops with "javac is required to build the dynamic runtime" even when its
cache is full, and for the same classes it needs a C compiler. The .NET program uses none of them; the
translator only reads in them what a runtime function does to its arguments. A release compiler
carries the classes ready-made; whether that one builds for .NET without Java has not been tried. The lowered
program is a jar on the way. New tests of `pkg/clr` need the JVM once, to make `testdata/*.out`.

**Names in the C# runtime.** A method `$x` of the JVM's is `dollar_x`, and a `_` at the end of a name is
dropped (`size_` is `size`). Of overloads the one is taken whose numbers and structs fit exactly.

- `J*.cs`: the benchmarks in the shape of Able's JVM classes. `N*.cs`: made for .NET.
  `NOptimal.cs`, `NExpand.cs`: with the rules our compiler would have to apply.
- `features/`: tasks, stack overflow, redefinition, errors, numbers; `Cmp.java` is the JVM side.

Build and run one program (name and variant, runs, arguments):

    cd v12/clr/ceiling
    dotnet publish ceiling.csproj -c Release -o /tmp/ceiling
    dotnet /tmp/ceiling/ceiling.dll nbody-o 1 1000

`bench.py` compares with Go and with Able on the JVM. Its paths at the top name the
measuring machine: Go programs, jars and inputs come from
`v12/benchmarks/run.py --work DIR --check-only`, `cycw` from `cc -O2 -o cycw cycw.c`,
and `MarkDriver.java` runs a jar several times in one process.

The drivers mark the end of each run on descriptor 9, which `cycw` opens and announces in
`CYCW_MARKS`; without it they write nothing, because 9 is then any file the runtime has open.
