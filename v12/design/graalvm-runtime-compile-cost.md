# What a definition costs at run time

A `def` compiles the package again, an `eval` what its expression reaches.
Both are compiled with everything the package imports, and for most packages
that is the library. What did not change since the last request is not done
again. One compile server (`compile_server.go`) answers all requests of a
program. It must give, byte for byte, what a new process gives; the tests
record the requests of a program and compare (`compile_server_test.go`,
`kept_library_test.go`).

Measured on four cores of a desktop Ryzen that was nearly idle (January 2027),
from the call to its result, before and after the changes described here:

| Case | Before | After |
| --- | --- | --- |
| The first `def` of a program, with `import able.std` | 0.88 to 0.93 s | 0.50 to 0.54 s |
| The second `def` | 0.39 to 0.43 s | 0.12 to 0.14 s |
| An `eval` in such a package, mean of 40 | 348 ms | 33 ms |
| A `def` in such a package, mean of 40 | 336 ms | 52 ms |
| An `eval` in a package without the library | 29 ms | 23 ms |
| The same `eval` again while no package changed | about 10 microseconds | the same |

The last case is the runtime's own (`Evaluations.java`): it keeps the last
eight evaluations of one expression that declare nothing, until what is loaded
can have changed.

## What is kept in the server

**Syntax.** A module whose files are as they were is not read or parsed again.
Size, time and identity of a file tell that (`driver/file_stamps.go`). A file
that was read within two seconds of its last change is read again.

**The lowered library** (`kept_library.go`, `state_image.go`). The declarations
of the imported packages are lowered before the unit and without its inputs
(`unitInputs`), in a process for one request too. So nothing about them can
depend on the unit. What the compiler knows then is its state: the variables
of `compilerState` and what those lead to. A unit changes that state in many
places, since a library type can get another implementation and a generic
function another specialization. So the server takes an image of the state, and
restores the changed objects in place for the next unit. Three images are kept.

Parsed sources are kept up to 8 MB, and each counts for 4 KB more than its
length. So thousands of evaluations do not stay in the server.

Every new global variable of the compiler must be in `compilerState`, or have a
reason in `TestCompilerStateIsListed`. One that belongs to a unit must be in
`unitInputs`.

**The checked packages** (`kept_check.go`). The compiler asks the type checker
where it finds no type itself, for example for a product of a method's result,
so almost every package with an implementation asks. The answer needs the types
of all imports. The server keeps the checker as it is after these, also with an
image, and checks the unit alone from there (`typechecker.ImportedCheck`). Three
are kept, about 50 MB for a program that uses one. The checker asks its program through functions. A function type that
has no state says so (`StatelessFunction`); any other function makes the image
fail, and then the whole program is checked each time, which
`ABLE_GRAAL_REUSE_DEBUG=1` reports. The first question of a program still costs
the check of its imports once.

An evaluation can need several attempts, when a part of it is found to fail
(`dynamic_evaluation_failures.go`). Each begins with the state after the
library.

## What is left out of a jar

**The library** (`unit_jar.go`). The jar of a package has the library packages
that no loaded program has completely. When there are none left, it has only
the package's own code, and those functions and classes of the library that it
needs and no program has yet: a specialization for its own types, for
instance. `DynLoader` finds the other classes in the linked programs
(`LinkedLibraries.java`). This needs a program of the same compiler; `able run`
and `ablegraal` both start their own executable as the server.

**The package** (`evaluation_unit.go`). An `eval` that declares nothing, that
is, one of expressions without `:=`, `=`, imports or definitions, leaves its
package as it is. The runtime passes the package's program
(`-evaluated-program`). The jar has the expression and what it reaches, and the
runtime publishes nothing of it. Other evaluations are compiled as a `def` is.

Its calls reach the loaded functions, so the expression decides no type in
them: where nothing said what a literal's parameter is when the package was
loaded, it stays open (`typechecker/evaluated_expressions.go`, spec 6.10).
Each loaded package lists the shape of its functions, and an evaluation that
comes to another shape for one that it calls is compiled as a `def` is. That
happens after a piece that declares a function and uses it:
`fn same() { { x => x } }; same()(1)`. There the use in the piece decided.

**What an interface of the program costs.** A value without a static type that
becomes such an interface is compared with the types that are known. Asking
whether a type implements the interface applies every implementation that fits.
`cannotImplement` (`dynamic_interface_open.go`) first excludes the types that no
implementation could give it: those of the library do not know an interface of
the program. And a class that only compares with library types
(`InterfaceMiss_`) does not bring them into the jar.

## What is left

- The first `def` lowers the library (about 0.25 s of processor time) and takes
  the image (0.1 s). Only code that runs before it could hide that.
- A `def` compiles all earlier definitions of its package again, about 4 ms for
  a struct with a function. To leave them out, calls between functions of a
  package would have to cross versions. They are direct calls today, and each
  version would keep those before it in memory
  (graalvm-loaded-code-lifetime.md).
- The first use of a library type with new type arguments can compile many
  methods: up to a second for a map of arrays of unknown elements.
- A package without a library import is compiled whole, in 20 to 40 ms.

## Known defects in loaded code

Each was seen with `p := dyn.def_package("d")!!`, `p.def("import able.std\n...")`
and `p.eval(...)`. They concern untyped functions and literals, not the speed.

| Loaded | Evaluated | What happens |
| --- | --- | --- |
| `fn twice(f) { { x => f(f(x)) } }` | ``twice({ n => `<${n}>` })(3)`` | "open value does not match String"; `<<3>>` is right |
| the same | `[1, 2].map(twice({ n => n + 1 }))` | "argument does not match J"; `[3, 4]` is right |
| `fn make() { { x, y => x + y } }` | `[1, 2].map(make()(1))` | "cannot infer type argument B of this call to map"; `[2, 3]` is right |
| `fn list() { [{ x => x * 2 }] }` | `list().map { f => f(2) }.sum()` | "argument does not match Lable/prog/Fn1_FieldValue_FieldValue;", which also names an internal class; 4 is right |
| `fn curry() { { a => { b => a + b } } }` | nothing | the `def` fails with "this function is not lowered yet" |
| `fn part(a, b) { a + b }` and `half := part(1)` | nothing | the `def` fails with "function part expects 2 arguments" |
