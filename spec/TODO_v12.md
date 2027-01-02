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
- A `union` declaration takes no `where`: `union May T where T: Hash = No | Yes T`
  is a syntax error, while structs, `methods` and `impl` take one (4.1.5). Should
  it? Now: a syntax error.

# Known small defects

Where the JVM implementation does not do what one would expect. Nothing here
needs a decision, only a repair.

- `self` with other arguments than the block's: in
  `methods Pipe A B { fn twice(self: Pipe A A, x: A) -> A { ... } }` the call
  `p.twice(1)` on a `Pipe i32 i32` is refused with "twice is a type-qualified
  function".
- A named function that returns an array, for a parameter that returns any
  iterable: `fn h(xs: Array A, f: A -> Array A) -> Array A { xs.flat_map(f) }` is
  refused with "(A) -> Array A, expected (A) -> Iterable A". `xs.flat_map { x =>
  f(x) }` works.
- A lambda inside an array literal decides no result type:
  `fn p(start: X, steps: Array (X -> Y)) -> Y` called as
  `p(1, [{ x => x + 1 }])` says "cannot infer type argument Y".
- A call that fails both a bound and what the implementation asks of its elements
  gives two errors for the one cause: with `fn both<F _, A: Hash>(x: F A, ...)`
  and an `impl Functor A for HashSet where A: Hash + Eq`, `both(s, ...)` on a
  `HashSet (i32 -> i32)` reports the missing `Hash` twice at the call.
- `M.pure(x)` where the result type of the function is left out:
  `fn wrap(x: M i32) where M: Monad { M.pure(1) }` says "cannot infer the type
  arguments of this call to M.pure", although the argument says them. With
  `-> M i32` it works.
- Six cases of untyped functions and literals in code loaded at run time (6.10,
  7.1.1, 7.2.2), such as `[1, 2].map(make()(1))` for a loaded
  `fn make() { { x, y => x + y } }`. The list with examples is "Known defects in
  loaded code" in `v12/design/graalvm-runtime-compile-cost.md`.
