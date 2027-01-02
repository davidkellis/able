# What a definition costs at run time

A `def` or `eval` compiles the source again together with everything its
package imports. Once a package has `import able.std`, each of them pays for
the library, also one that uses nothing of it.

Measured on an idle machine (January 2027, a Ryzen desktop), from the call to
its result:

| Case | Time |
| --- | --- |
| The first `def` or `eval` of a program | 0.16 to 0.2 s, 0.5 to 0.9 s with the library |
| One more, in a package without the library | 20 to 40 ms |
| One more, in a package with `import able.std` | 0.25 to 0.3 s |
| The same `eval` again while no package changed | about 10 microseconds |

About 0.24 s of the 0.27 s are the compiler; the rest is loading the class and
linking. On a loaded machine the same work took 0.8 s.

An `eval` that declares nothing and is one expression can run again as it was
compiled: the runtime keeps the last eight of them (`Evaluations.java`) until a
`def`, a removal, a package loaded from a file, or an `eval` of several
statements can change what is loaded.

What the process keeps from one request to the next:

- parsed modules, by the hash of their source (`parser.KeepModules`);
- the checker's facts about the library's files, by the hash of the library's
  sources (`library_facts.go`);
- proven derives, by the same hash (`derive.go`);
- tools and runtime classes.

What it repeats, as shares of the compiler's time:

| Work | Share |
| --- | --- |
| Emitting and finishing the program (`finishProgram`) | about 35 % |
| Collecting functions and applying implementations of the library (`compilePackage`) | about 25 % |
| Collection of garbage, and resetting the compiler between requests | about 15 % |
| Copying the kept modules, since the compiler rewrites their trees | about 7 % |

The bodies of library functions are mostly not compiled again: they are linked
from the program and from earlier definitions (`linked_library.go`). What is
left has no single cause. The largest single functions have 3 to 5 %.

## What incremental compilation would bring

To save the rest, the layouts, signatures and implementations of the library
would have to outlive a request, separate from what a definition adds to them;
today they are in the compiler's global state, which each request resets so
that it compiles like a new process. What could then go, for one more
definition in a package with `import able.std`, estimated from the profile:

| Kept between requests | Saves about |
| --- | --- |
| The library's trees, scopes and function signatures, read only | 25 ms (copies, binding of names) |
| Implementations applied to the library's own types | 60 ms |
| Classes of the library's types, views and packers, as bytes | 60 ms |
| Their metadata (proofs, late bodies, linked names) and their place in the jar | 30 ms |
| Collection of the garbage that all this makes | 30 ms |

About 60 ms would remain, near the time of a package without the library. The
condition is that nothing in the compiler writes into what is kept: layouts
get implementations and specializations added to them by every unit.
