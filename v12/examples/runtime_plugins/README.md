# Loading Able source files at run time

A game engine that loads a plugin from a source file while it runs.

- `api/api.able`: the interface `EnginePlugin`, which every plugin implements
- `plugins/dragon.able`: a plugin
- `main.able`: the engine; `load_plugin` has the five steps

Run it in this folder:

```
$ able run main.able
dragon breathes 10 fire
dragon breathes 20 fire
dragon breathes 30 fire
```

Good to know:

- **Speed:** `def` and `eval` run the compiler, which takes around a second.
  The loaded code then runs as fast as the engine's own, so load a plugin once
  and keep the object.
- **Several plugins:** give each a package of its own, such as
  `plugins.dragon` and `plugins.miner`.
- **Reloading:** call `load_plugin` again and use the new object. The old one
  keeps working as before.
- **Removing:** `dyn.package("plugins.dragon")!.remove()` takes a plugin out of
  the program. Plugins in use go on working; their memory is released once
  nothing uses them.
- **Errors:** `def` returns an error for a file that does not compile. Its
  message starts with the package and the place in the text, such as
  `plugins.dragon:3:5`. An error raised inside a plugin can be caught with
  `rescue`.
- **Trust:** a plugin can do everything that the engine can, such as reading
  and deleting files.
- **Shipping:** a program made with `able build` carries the packages that
  plugins import, so `api/` need not be shipped with it. It needs the `able`
  that built it, to compile the plugins.
- **Native executables** (`able build --native`) cannot load code.
