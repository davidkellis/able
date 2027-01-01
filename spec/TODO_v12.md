# Able v12: open spec questions

Each item is a place where the spec is silent or ambiguous and nobody has
decided yet. "Now" is what the JVM implementation does.

- `xs.group_by(f)[key]` needs `import able.collections.hash_map`, since the
  kernel declares `HashMap` but its `Index` and its methods live there (13.5).
  Should that package count as the home of `HashMap`, or the implementations
  move to the kernel? Now: the import is needed, and the error names it.
- `Range S E Out` (14): its text says that `..` uses the `Range` implementations
  in scope, 8.2.5 allows integers and characters only. Should a type of one's
  own be able to have ranges? Now: as 8.2.5.
- The texts `<Channel>`, `<Mutex>`, `<Package>` and `<interface Iterator>` of
  values without `Display` (6.12.0) have not been reviewed.
- A placeholder lambda on the left of a pipe inside a function argument
  (`apply(@ |> inc)`) is refused. Should it be allowed (7.6.3)?
- `package.yml` (13.3): `build_dependencies` and `workspace`, and `registry`,
  `features` and `optional` of a dependency, are read but not described. Should
  they be described or refused until they mean something?
