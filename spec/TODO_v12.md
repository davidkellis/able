# Able v12: open spec questions

Each item is a place where the spec is silent, ambiguous or contradicts itself,
found by the 2026-12-22 audits. "Now" is what the JVM implementation does. The
older list is `v12/archive/plans/spec-TODO_v12-2026-12-22.md`.

## Contradictions

- **`Shl C I for I`.** 14.1.4 gives several implementations, 10.2.5 calls method
  calls on them ambiguous. Now: argument types select.
- **`Zeroable` in 10.2.4** clashes with the kernel's `Numeric.zero`.
- **13.6** describes installing the stdlib on first use, 13.6.3 an error.

- **`builder` in 7.6.3** is written without `=>`.
- **`ok: payload` in 8.3.5** as a rename conflicts with 5.2 (`payload::ok`).
- **Zip 90210 in 9.3** does not fit its `u16`.
- **`String.chars()`** returns an `Iterator`, but `.size()` is specified on it.

## Silent or ambiguous

- `Channel.try_recv(cb)` on a closed, drained channel. Now: raises.
- `!` and `!!` on a `void` operand. Now: accepted; `or` is refused (11.2.4).
- `:=` in a later `def` of a dynamic package: may it redefine a variable?
- `if @ > 2 { ... }`: is it one placeholder lambda? Now: rejected.
- `Channel String |> new(2)`: does a pipe reach a static method? Now: no.
- `Apply` for functions whose arity is not one.
- A trailing lambda on a new line inside parentheses (6.9).
- Does `match` on a `Future T` use the value view (12.3.2)? Now: no.
- `xs.group_by(f)[key]` needs `import able.collections.hash_map`, since the
  kernel declares `HashMap` but its `Index` and its methods live there (13.5).
  Should that package count as the home of `HashMap`, or the implementations
  move to the kernel? Now: the import is needed and the error asks for an
  implementation, naming the package only when the program loads it.
- An implementation at home is visible only if the interface's package is among
  the module's dependencies (13.5). Is that condition wanted, or should a home
  implementation always be visible?
- Does an empty `[]` argument take its element type from another argument's
  annotated lambda (6.1.7, 7.1.4)? Now: it needs an annotation.
- 14.2.2 writes `Result Regex RegexError`, but `Result` takes one parameter (4.6).
- `a..b` over a user type with a `Range` implementation: 14 suggests it, 8.2.5
  allows integers only. Now: integers only.
- 13.3 does not define `targets:`, `path:`, `git:` and `tag:` in `package.yml`.
- 17.2 does not say how test filters match, nor the exit code of an empty selection.
- `e as Cat` where a raised struct has a `Cat` field named `value` (6.3.5 E2).
  Now: accepted, then fails when it runs.
- 17.2 lists test exit codes 0, 1 and 2; a selection that matches no test exits
  with 3.
- May a manifest name be dotted (`bench.x`)? Now: yes.
- Two imported packages that each have an unnamed implementation for one
  interface and type: an error where it is used, or always (13.5 reads like
  always)? Now: where it is used, as for names from two wildcard imports (13.4).
- A bound inside a blanket named implementation under an outer `using`
  (10.3.5). Now: the unnamed implementation.
- `f := task` without an annotation (12.3.3) keeps the handle.
- May a function body use a package-level binding declared further down the file,
  as it may call a later function? Now: rejected as undefined.
- Import cycles: rejected, not mentioned.
- `5..4` counts down (8.2.5), not mentioned.
- Does `[]` in one branch of `if` or `match` take the other branch's type?
- Character classes on multi-scalar clusters in grapheme mode. Now: every scalar
  must be in the class.
- `future_yield` outside a task: rejected only where certain (package level and
  directly in `main`).
- A raised error that leaves `main` prints `runtime: file:line:col message`;
  15.3 says it prints the message.
- A library package that a program imports statically and also loads by
  `dynimport` (16.x). Now: two copies, each with its own package variables and
  its own initialization.
- May run-time code that imports nothing call a method of a non-kernel interface
  (`xs.map(f)` of `Enumerable`) on a value it is given (13.5)? Now: "missing
  field", as the interface's package is not among its dependencies.
- The texts `<Channel>`, `<Mutex>`, `<Package>` and `<interface Iterator>` of
  values without `Display` (6.12.0), and `Name { ... }` for a value reached
  again inside its own text (added 2026-12-29 without review).
- `using ByLast` around a call with `using Desc`, where `Desc` itself needs an
  `Ord`: which one does it build on (10.3.5)? Now: the unnamed one inside a scope,
  `ByLast` when both stand at one call.
- Does `name = Array.new()` to a field or variable without a known element type
  infer from later uses, as `:=` does? Now: no.
