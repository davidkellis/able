# Closed programs: a jar holds what main reaches

A program is *closed* when nothing its `main` reaches loads code at run time. All code it can ever
run is then known, so its jar holds only that, and a library function is lowered only when reached
code calls it. Every other program is *open* and is built whole: one that uses `dyn`, `dynimport`,
or a field or method of a value of unknown type.

What counts is whether such code is reached, not whether it is imported.

## How it works

1. The program's own packages and all package initializers are checked and lowered, so diagnostics,
   initialization order and effects do not depend on reachability.
2. `class_reach.go` follows class files from `main`, those of the runtime included. It knows nothing
   of the lowering. A method is reached when code names it, or when code calls a method of its name
   and type and its class can have instances.
3. `closed_program.go` lowers the library functions the analysis misses, and repeats.
4. A second analysis reads the final class files and must agree with them.

If the analysis reaches a class loader or metadata for run-time code, or does not settle, the
program is built open. The fallback costs time and size, never behaviour.

## Rules for runtime code

The runtime also finds things by name. The analysis sees that only through constant strings:

- A string in Java code that is the name of a method, a class or a jar entry reaches it. A name put
  together at run time is not seen, except as a prefix of class names. Such code must be reachable
  only from open programs, or keep the whole names in constants.
- `javaMethods` in `class_reach.go` lists what Java itself calls on the types generated classes
  implement. A class with another Java supertype keeps all its methods.

A name that is missed shows up as a missing method at run time, so new reflective code needs a
fixture whose program is closed.

## Switches

- `ABLE_GRAAL_PRUNE=open` builds every program whole. Java code from outside the program may then
  call functions that `main` does not reach. Comparing both builds is the first step in finding a
  pruning defect.
- `ABLE_PARSE_CACHE=off` ignores the stored syntax trees of library files, which are kept by the
  hash of source and compiler and checked with a checksum.
