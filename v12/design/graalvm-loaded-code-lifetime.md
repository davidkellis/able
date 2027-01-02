# The lifetime of code loaded at run time

Every `def`, and every `eval` that declares something, compiles the whole
package again and loads the result with a class loader of its own
(`dynruntime/DynLoader.java`). The result is a *version* of the package. An
`eval` that declares nothing makes no version: it has a loader of its own that
finds the package's classes in the newest one, and goes with its value
(graalvm-runtime-compile-cost.md). An old version has to go when no object, function or
task of it is in use (spec 6.10). The JVM unloads a class loader as a whole, and
only when nothing refers to it, its classes, or their objects. So the rule for
the runtime is:

**Nothing that lives longer than a version may refer to it, unless it answers a
question that only this version can answer.**

## What may refer to a version

- The symbols of the package refer to the program whose function they stand for
  (`Dyn.Symbol`). A name that the newest program no longer has is withdrawn,
  except variables and the functions that came with them.
- A variable whose type every program has (a number, a String, a value of
  unknown type) needs no class of the program that declared it. The next unit
  compiles a new reader for it. For another type the package keeps the program.
- A loader keeps the owners of the classes that its program also has
  (`declarationOwners`). Others would chain each version to all before it.

## What refers weakly

- A symbol to its call sites. A site belongs to the class that it is linked in.
- The list of interface proofs to the program that gave them, when the proof is
  for a class of a loaded package. The class itself keeps that program.
- The names of loaders, which a stack trace needs, to the programs. The source
  positions are read when a trace is printed.
- The metadata of a program, and its open archive. They are read at the start
  and seldom again, and were most of the 2.6 MB that a small version used.

## Caches

A call site outside the package that links a target for an object's class keeps
that class. It cannot know that the class is out of use. So each version that
the newest program needs nothing of is marked as *ended* (`Dyn.endVersions`),
and all caches that met a class of it forget what they have linked
(`CallCaches`). An object of the ended version that is still in use links
again at its next call. Nothing tells when the last such object goes. The
caches are therefore swept again after one second, then after two, four, and so
on up to ten minutes, as long as they meet ended versions.

`Specializations` holds the functions compiled for the argument types of one
call. Compiling takes time, so an entry of an ended version is not dropped but
held weakly: it lasts as long as the compiled function is linked somewhere.

## Removed packages

`remove()` takes a package out of the program while its objects, functions and
tasks go on (spec 6.10, "Removing a Package"). So a name can stand for two
things: for what the package's own code was linked to, and for what other code
finds now.

`DynSpace` holds what the names of packages stand for. All packages are found in
`DynSpace.live`. A removed one gets a space of its own (`DynSpace.detach`): its
symbols, variables, declarations and implementations move there. Only its
`DynPackage` refers to that space, and only the loaders of its programs refer to
the `DynPackage`. So the space goes with the last class.

- Whoever looks a name up says for which class: `DynSpace.of(type, pkg)`.
- The package's own calls keep their symbols. The calls of other packages move
  to a new symbol of the name (`Symbol.leave` and `adopt`), which raises the
  usual error, or is defined when a new package gets the name.
- A function value that other code holds keeps the old symbol. Its site has the
  mode `held`, not `capture`, which looks the name up for each `spawn`.
- `remove` and `def` take the lock of the package (`ImportContext`). A `def` that
  waited for it then sees that the package was removed.

The types that other loaded packages name were resolved when those were
defined. `Point { x: 1 }` in another loaded package still makes an object after
the package of `Point` was removed, and keeps that package's class in memory.

## Two traps

- A `ClassValue` that is a field of an object leaks when its value leads back to
  that object: the class then keeps both forever. All are static.
- A heap dump does not show what hangs on a `Class` object (`ClassValue`
  entries, reflection data). A loader that is alive but without a path to a root
  in the dump is held there.

`TestReplacedVersionsAreCollected` reloads packages that use each of these ways
and counts unloaded classes. Use it as the first check after a change here.
