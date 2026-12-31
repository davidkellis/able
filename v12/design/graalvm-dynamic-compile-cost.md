# Cost of compiling runtime-defined code

`dyn.def`, `dyn.eval` and `dynimport` run the compiler while the program runs.
A definition that imported `able.text.regex` took about 45 CPU seconds and
produced a 13 MB archive with 9042 classes (2026-12-23); the static build of
the same library use took 8 seconds and had 3949 classes.

## What was emitted, and who needs it

- **Library function bodies** were the cost. Dead-code pruning was off for
  runtime-defined code and for every program that uses `dyn`, because a later
  call can name any member. So the whole library was lowered, and each body
  demanded function classes, specialisations, partial calls and semantic
  classes of its own. Those families (`Fn*`, `Lam*`, `Semantic*`, `Partial*`)
  follow the bodies; they are not demanded otherwise.
- **Struct, union, interface and array classes** are needed for each type that
  a lowered body or a public signature mentions.
- **Metadata** (`META-INF/able-jvm-*`) is read when values and calls cross
  programs. It is 8-14 % of a static archive and at most 5 % of the compile.

## Late bodies (`late_bodies.go`, `dynruntime/LateBodies.java`)

Pruning is on for all programs. In a program that later code can call into, a
pruned function keeps its entry: an `invokedynamic` whose bootstrap compiles
the body at the first call, from the retained source and under the request that
left it out, and links it to the caller's classes. A request for one function
or specialisation lowers only what that function reaches.

`ABLE_GRAAL_PRUNE=late` leaves out every library body, which tests the
mechanism; `off` lowers everything.

## Linked libraries (`linked_library.go`, `dynruntime/LinkedLibraries.java`)

A program lists the library functions it lowered and the hash of each library
package's source in `META-INF/able-jvm-library`. The runtime passes the
archives of the live earlier programs of the execution to the compiler
(`-linked-library`), which leaves out functions that one of them has; the entry
links to that function directly. Only functions of library packages that
involve no type or implementation of another package take part, and only
between programs of the same compiler and library source.

A linked body uses the classes of its own program, so both programs must share
every library class they have. The loader shares classes with equal images; the
compiler checks this, and compiles again without links when a class differs.
That is now rare: a library package that is itself loaded with `dynimport` has
error classes that call its own functions. `TestLibraryClassesAreTheSame...`
compares the classes of programs, runtime packages and definitions. The registry
of programs is ordered: one lock covers checking that a jar knows every program
published so far, compiling it again if it does not, loading its classes and
publishing it. No Able code runs under the lock.

Package variables need no rule of their own. `NativeModules` already gives a
statically imported package one set of variables per execution and runs its
initializers once, so it does not matter whose function reads them. A package
that is itself loaded with `dynimport` keeps its variables in cells of its own;
its functions are not offered (`sharesPackageState`).

## Classes that do not depend on the program

A generic interface method (`map`) needs a slot for each set of types it is
called with, and these differ between programs. In a program with entries
(`interface_slots.go`) a slot is a JVM interface of its own, named by its name
and descriptor; the interface's class has only the methods written with it. A
call goes through a small static helper: `instanceof` the slot, then the
interface call. A view of another program that lacks the slot goes to
`ForeignSlotCalls`: when the view's implementation has the interface's default
body, the caller runs that body with the interface value as `self` (a late
body, compiled only then); otherwise the view's own program compiles the
method for these types. Closed programs keep the slots in the interface.

An `Error` struct's class calls its methods in `Program`. The compiler lists
each such class with a digest of the sources of the packages it calls
(`shared_callers.go`), and the loader shares the class where the digests are
equal, so `case f: Fail` matches a value of either program.

## Metadata of static programs

Leaving the metadata out of programs without dynamic code was considered and
not done. The Regex build would shrink by 0.65 of 4.86 MB, at no measurable
gain in time. Almost every program that uses the library has scoped calls or
captured generic slots, which read the same metadata, and a host can load
runtime code into a program that contains none.
