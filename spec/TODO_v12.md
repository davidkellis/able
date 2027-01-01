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
- Two clauses with the same literal (`case 3 => 1, case 3 => 2`): an error like
  other unreachable clauses (8.1.2)? Now: accepted, the first one wins.
- 7.1.4 calls `expect(x).to(eq(y))` with `x: ?i32` and `y: i32` an error, since
  `y` binds `T = i32`. The widening rules of the same section allow it, if `T`
  may become `?i32`. Which holds? Now: accepted.
- `next()` after `close()`: 14.1 says that it returns `IteratorEnd`, but the
  default `close` of `Iterator` does nothing, so the iterator of an array goes
  on. Should every iterator end, or is that promised for generators only? Now:
  generators end, others go on.
- Regex (14.2.3): does an empty match count directly after a match? `a*` on
  `"baa"` gives matches at 0-0, 1-3 and 3-3 in Perl and Python, without the last
  one in Go and Rust. Now: as in Perl and Python.
- A program whose only task waits for ever (`ch.receive()` and nobody holds the
  sender) hangs without a word. Should the runtime end it with an error, as Go
  does ("all tasks wait")? Now: it hangs.

## In the specification, not built yet

Adopted on 2027-01-01. The text is complete; the JVM compiler follows.

- A partial call of a function without parameter types (7.1.1): `xs.map(add(2))` and
  `xs.map(add(2, @))` with `fn add(a, b) { a + b }`. Now: a compile error that asks for
  two arguments; with written types both work.
- Functions for any container, `fn add_one<F _>(x: F i32) -> F i32 where F: Functor`
  (7.1.6; also 4.1.4 to 4.1.7). Built after the work on type inference. The untyped
  form, `fn add_one(x) { x.fmap { n => n + 1 } }`, works today.
- An interface may declare a method of its base again with another signature
  (10.1.5). Now: refused ("interface Derived changes method what").
- `map`, `filter`, `filter_map` and `flat_map` on every `Iterable` (14.1.2).
- Importing a package that package.yml does not list is an error (13.3). Now: accepted.
- `remove()` for packages made at run time, and the release of replaced versions (6.10).
