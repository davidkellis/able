# Errors of any type, and dynamic imports that are checked

Status: built (branch audit-x5, 2027-01-01). Spec 11.3.1, 13.4 and 6.10.

## `impl Error for` any type

A struct's class is an `Error` itself. A `String`, a number, an array or a union
has no class of its own, so its value becomes an `Error` in a *view*, as it does
for every other interface. `pkg/graal/value_error.go` holds the parts:

- Making one: wherever an `Error` is expected (`raise`, `return` of a `!T`, an
  argument of type `Error`), `emitAsError` puts the value into its view.
- Taking it apart: a pattern that names the type (`case text: String`) looks
  through the view (`testErrorHolds`, `takeFromError`).
- `!T` keeps failures apart from results by class. With `impl Error for String`
  in scope, a `!String` is always a failure; 11.2 says the same of every `!T`
  whose `T` is an `Error`.

An implementation for every type, for an interface or for a union with `nil` is
refused: each would make `void` or `nil` an error, or need a test for an open set
of types wherever a `!T` is taken apart.

## `dynimport` in a block

The statement runs `DynImports`, which looks up the package and each name and
raises an `Error` at the import if one is missing. After one success the call
site does nothing more; the names stay late-bound.

At package level nothing is looked up. The statement would run before `main`, and
most programs define the package in `main`.
