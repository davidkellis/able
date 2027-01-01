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
- Widening in typed patterns (5.2.7, 5.2.8 against the widening of 6.3): a typed
  pattern also matches a narrower number, so for `v: i32 | i64` the clause
  `case n: i64` takes an `i32` too, and a later `case n: i32` is unreachable. A
  value behind an interface is matched by its exact type. Should a typed pattern
  on a union match only the member it names? Now: it widens.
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
- A misspelled singleton as the last clause is a variable and matches
  everything, without a word:

      struct Red
      struct Green
      union Colour = Red | Green
      c match { case Red => "stop", case Gren => "go" }

  Here `Gren` binds the value. With `case Gren` first, the next clause is
  reported as unreachable, and the message says that `Gren` names no type.
  5.2.1 says nothing about capital letters. Proposal: in a `match`, `match?` or
  `rescue` clause, a plain name that starts with a capital letter and names no
  type is an error: "`Gren` names no type here; did you mean `Green`? A variable
  starts with a small letter". `:=` and `=` are left alone, since package
  constants such as `RATE := 3` are usual, and so are names inside struct
  patterns. Not built.

## Decided, not built: functions for any container

Adopted on 2027-01-01, to be built after the work on type inference. The rules
are written and shown with examples first; until then 4.1 forbids `F T` outside
interfaces.

    fn add_one<F _>(x: F i32) -> F i32 where F: Functor { x.fmap { n => n + 1 } }

To settle in the text (4.1, 7.1, 10.1):

- `<F _>` and `<F _ _>` on functions and methods; `F` stands for a type with that
  many open parameters.
- How a call fixes `F`: `Array i32` gives `Array`, `HashMap String i32` gives
  `HashMap String`, the last parameters staying open, as for `impl ... for HashMap K`.
  What is an error, and that the message stands at the call.
- `where F: Functor`, and what `x.fmap` returns in the body (`F i32`, `F i64`).
- `F.pure(5)`: a container made from nothing.
- Still forbidden: `?T` and `!T` in place of `F`, such a placeholder as the type
  of a value or field, and placeholders of higher order.

The untyped form, `fn add_one(x) { x.fmap { n => n + 1 } }`, works today.
