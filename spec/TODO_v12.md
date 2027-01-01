# Able v12: open spec questions

Each item is a place where the spec is silent, ambiguous or contradicts itself,
found by the 2026-12-22 audits. "Now" is what the JVM implementation does. The
older list is `v12/archive/plans/spec-TODO_v12-2026-12-22.md`.

## Contradictions

- **`Shl C I for I`.** 14.1.4 gives several implementations, 10.2.5 calls method
  calls on them ambiguous. Now: argument types select.
- **`Zeroable` in 10.2.4** clashes with the kernel's `Numeric.zero`.

- **`builder` in 7.6.3** is written without `=>`.
- **`ok: payload` in 8.3.5** as a rename conflicts with 5.2 (`payload::ok`).
- **Zip 90210 in 9.3** does not fit its `u16`.
- **`String.chars()`** returns an `Iterator`, but `.size()` is specified on it.

## Silent or ambiguous

- `!` and `!!` on a `void` operand. Now: accepted; `or` is refused (11.2.4).
- `Channel String |> new(2)`: does a pipe reach a static method? Now: no.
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
  allows integers and characters only. Now: as 8.2.5.
- A named implementation of `Error` (10.3.5): may a clause carry it into an `Error` value
  (`text(f) using Quiet`)? Now: a compile-time error, since an `Error` value answers with
  the unnamed implementation of its type. `Quiet.message(f)` and `f.message() using Quiet`
  work.
- 13.3 does not define `targets:`, `path:`, `git:` and `tag:` in `package.yml`.
- 17.2 does not say how test filters match.
- `e as Cat` where a raised struct has a `Cat` field named `value` (6.3.5 E2).
  Now: accepted, then fails when it runs.
- A bound inside a blanket named implementation under an outer `using`
  (10.3.5). Now: the unnamed implementation.
- Does `[]` in one branch of `if` or `match` take the other branch's type?
- Character classes on multi-scalar clusters in grapheme mode. Now: every scalar
  must be in the class.
- The texts `<Channel>`, `<Mutex>`, `<Package>` and `<interface Iterator>` of
  values without `Display` (6.12.0; added 2026-12-29 without review).
- `using ByLast` around a call with `using Desc`, where `Desc` itself needs an
  `Ord`: which one does it build on (10.3.5)? Now: the unnamed one inside a scope,
  `ByLast` when both stand at one call.
- Does `name = Array.new()` to a field or variable without a known element type
  infer from later uses, as `:=` does? Now: no.
