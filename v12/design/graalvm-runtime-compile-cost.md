# What a definition costs at run time

A `def` or `eval` compiles the source again together with everything its
package imports. Once a package has `import able.std`, each of them pays for
the library, also one that uses nothing of it.

Compiler CPU of one more `def` or `eval` after `import able.std`, sampled in
the compiler process (January 2027, a loaded machine): 1.25 s before the facts
about the library were kept, 0.8 s with them.

What the process keeps from one request to the next:

- parsed modules, by the hash of their source (`parser.KeepModules`);
- the checker's facts about the library's files, by the hash of the library's
  sources (`library_facts.go`);
- proven derives, by the same hash (`derive.go`);
- tools and runtime classes.

What it repeats, as shares of those 0.8 s:

| Work | Share |
| --- | --- |
| Emitting and finishing the program (`finishProgram`) | about 35 % |
| Collecting functions and applying implementations of the library (`compilePackage`) | about 25 % |
| Collection of garbage, and resetting the compiler between requests | about 15 % |
| Copying the kept modules, since the compiler rewrites their trees | about 7 % |
| Writing the jar's metadata | about 6 % |

The bodies of library functions are mostly not compiled again: they are linked
from the program and from earlier definitions (`linked_library.go`). What is
left has no single cause. To save it, the layouts, signatures and
implementations of the library would have to outlive a request, separate from
what a definition adds to them; today they are in the compiler's global state,
which each request resets so that it compiles like a new process.
