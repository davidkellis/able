# Able on the .NET runtime (CLR)

Status: 2026-12-30, viability being checked; nothing is built and no route chosen. The JVM is the reference and has
priority; this work must not slow it down or change it. Its purpose is a fair
comparison of the two runtimes. If the CLR is much faster, the maintainer may
make it the primary implementation.

## Open: how the two targets share the compiler

The maintainer wants .NET as a first-class second target (2026-12-30): programs
made for .NET, with its own runtime and representations, needing no Java to build
or run. Three routes are compared in the viability check, nothing is decided:

- (a) translate the compiled JVM classes (below, the first proposal);
- (b) a lowering of its own from the checked program;
- (c) one lowering to a target-neutral typed form, with a back end for each.

## Candidate (a): translate the compiled program

`ablegraal` turns a checked program into JVM classes. By then the language is
gone: generics are specialized (`HashMap_u64_i32`), interface dictionaries are
chosen, matches are branches, every local and field has a machine type. The
CLR backend reads those classes and writes a .NET assembly:

    Able source -> parser, checker, Graal lowering (unchanged) -> JVM classes
                -> translator (C#) -> CIL assembly + Able runtime in C# -> CLR

- **Same meaning by construction.** The rules of the language live in one place,
  the lowering. A feature added for the JVM reaches the CLR with it. A second
  lowering would be 100,000 lines that are always behind.
- **The boundary is the class file**, a stable and documented format. Nothing in
  `pkg/graal` knows of the CLR.
- **The runtime is written again**, in C#, with the same class and member names as
  `pkg/graal/dynruntime`, so translated code links to it. It uses what .NET does
  well (Span, SIMD, UInt128, value types), not a copy of Java's library.
- **The translator is a .NET library.** The same code builds assemblies ahead of
  time and loads code defined at run time.

Rejected: generating C# text (Roslyn makes builds slow, and it cannot express all
control flow); a CIL emitter behind the assembler in `pkg/graal` (couples the two);
IKVM (brings all of Java's class library and an old class file version).

## Where the CLR can be faster, and how to use it

The first translation keeps the JVM's shapes. Then, only where measurements
ask for it, and by rules about types, never by names of programs or containers:

- results and options (`!T`, `?T`, unions) that never need identity as value types;
- arrays of structs that never need identity without a pointer per item;
- pausing tasks and generators with the runtime's async methods;
- profile-guided tiering, ReadyToRun or NativeAOT for programs without runtime code.

## Rules

- Branch `clr`; code in `v12/clr`. No change outside `v12/clr` and this document. If
  one seems needed (host functions in the library, a hint in the class files), it is
  proposed to the architect, not made.
- The fixtures of `v12/fixtures/exec` and the library's tests decide, compared with
  the JVM's output. A difference from the JVM is a defect of the CLR version.
- JVM work goes first on both machines.
