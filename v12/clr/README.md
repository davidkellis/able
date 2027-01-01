# .NET

There is a trial: `able build --target clr` builds a few programs for .NET and refuses
the others with the reason. The translator and the C# runtime are in
`v12/interpreters/go/pkg/clr`; `trial/bench.py` measures its programs against the
JVM's. `ceiling/` holds the programs that measured
whether one would be worthwhile (December 2026); the answer and a plan are in
`v12/design/clr-backend.md`, the numbers in `ceiling/RESULTS.md`.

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
