# Able v12: open spec questions

Each item is a place where the spec is silent, ambiguous or contradicts itself,
found by the 2026-12-22 audits. "Now" is what the JVM implementation does. The
older list is `v12/archive/plans/spec-TODO_v12-2026-12-22.md`.

## Contradictions

- **Keywords as names.** Section 2 forbids it, but the stdlib has methods named
  `match`, `union`, `or` and `spawn`. Now: allowed for functions, methods and
  packages only.
- **`1e10` as text.** 6.12.0 shows `1e10`; 14.1.7 requires plain decimal below
  1e16. Now: 14.1.7.
- **Channel errors.** 12.5 and 12.7 use different names. Now: 12.7.
- **Regex names.** 14.2.1 and 14.2.3 differ. Now: both, as aliases.
- **`Shl C I for I`.** 14.1.4 gives several implementations, 10.2.5 calls method
  calls on them ambiguous. Now: argument types select.
- **`Zeroable` in 10.2.4** clashes with the kernel's `Numeric.zero`.
- **4.5.2** marks `Point { ...origin_f64, x: 5 }` as an error, but 6.1.1 lets
  `5` be an f64. Now: accepted.
- **10.1.2 and 7.1.5** disagree on free type names in an interface's signatures.
  Now: they are generic parameters of the method.
- **10.2.6** derives for a struct without fields, which 4.5.1 makes a singleton.
- **13.6** describes installing the stdlib on first use, 13.6.3 an error.

- **`builder` in 7.6.3** is written without `=>`.
- **`ok: payload` in 8.3.5** as a rename conflicts with 5.2 (`payload::ok`).
- **Zip 90210 in 9.3** does not fit its `u16`.
- **`String.chars()`** returns an `Iterator`, but `.size()` is specified on it.

## Silent or ambiguous

- `impl<T> N for W T` beside `impl N for CU` with `union CU = W i32 | i32`: which one
  does a `W i32` use (10.2.5)? Now: the union's, which can call itself for ever.
- `d: DivMod i64 := 9 /% 4`: are the literals i64? Now: rejected as `DivMod i32`.
- `Wr.unit(7)` for a static method of an interface on `Wr _` (10.3.2): may it infer the
  parameter of `Wr`? Now: rejected.
- `v == nil` is accepted for an unconstrained `T` and for `void`, `3 == nil` is not
  (14.1.5). Intended?
- Unions that contain themselves: `union Json = i32 | Array Json` works, `union T1 =
  T1 | i32` is rejected. The spec has no sentence on it.

- A value several members of a union could hold (`i16` into `i32 | i64`).
  Now: the narrowest member that fits, then the one of the same signedness.
- `Channel.try_recv(cb)` on a closed, drained channel. Now: raises.
- `!` and `or` on a `void` operand. Now: accepted.
- `n := 0; print(n); n += 7_i64`: the later use makes `n` an i64. Is the
  earlier read one too? Now: yes, the binding has one type.
- The literal in `x * x + 1` when `x * x` is a type parameter bound to
  `Numeric`. Now: converted to that type.
- `:=` in a later `def` of a dynamic package: may it redefine a variable?
- Matching a literal in a named field of a struct pattern: how is it written?
- `if @ > 2 { ... }`: is it one placeholder lambda? Now: rejected.
- `Channel String |> new(2)`: does a pipe reach a static method? Now: no.
- `Apply` for functions whose arity is not one.
- A trailing lambda on a new line inside parentheses (6.9).
- `Holder { ...h, v: p }` where `h` captured an implementation (10.3.6): does the
  copy keep it or select anew? Now: keeps it.
- Does an implementation for `union Opt T = nil | T` apply to `?T`? Now: no.
- `a.eq(b)` on a type with separate `Eq` and `PartialEq` implementations.
  Now: the one of `Eq`.
- Does `match` on a `Future T` use the value view (12.3.2)? Now: no.
- A field of type `?(A -> B)` and a function in scope of the same name, called as
  `value.name(x)` (9.4 step 1 asks whether the field's value is callable). Now:
  static code goes by the declared type and calls the function, even when the
  field holds one; code defined at run time goes by the value.
- `xs.group_by(f)[key]` needs `import able.collections.hash_map`, since the
  kernel declares `HashMap` but its `Index` and its methods live there (13.5).
  Should that package count as the home of `HashMap`, or the implementations
  move to the kernel? Now: the import is needed and the error asks for an
  implementation, naming the package only when the program loads it.
- An implementation at home is visible only if the interface's package is among
  the module's dependencies (13.5). Is that condition wanted, or should a home
  implementation always be visible?
- May a type-qualified function (`Type.name(...)`) share its name with a field?
  Now: yes, since receiver syntax never finds it (9.4).
- Does an empty `[]` argument take its element type from another argument's
  annotated lambda (6.1.7, 7.1.4)? Now: it needs an annotation.
- `v := x or { e => ... e ... }` where `x` may be nil and `e` is then unbound
  (11.2.4): reject it? Now: fails when `e` is read.
- Two wildcard imports with the same name that nothing uses, or a local definition
  with a wildcard's name (13.4): an error? Now: yes, both.
- Two wildcard imports that bring aliases of the same name for one type
  (`type Id = i32` in both packages): a conflict (13.4)? Now: no, unless the
  types differ or the aliases have type parameters.
- 14.2.2 writes `Result Regex RegexError`, but `Result` takes one parameter (4.6).
- `RegexError.UnsupportedFeature` (14.2.1): are union-qualified variant names meant?
- `a..b` over a user type with a `Range` implementation: 14 suggests it, 8.2.5
  allows integers only. Now: integers only.
- 13.3 does not define `targets:`, `path:`, `git:` and `tag:` in `package.yml`.
- 17.2 does not say how test filters match, nor the exit code of an empty selection.
- `e as Cat` where a raised struct has a `Cat` field named `value` (6.3.5 E2).
  Now: accepted, then fails when it runs.
- `1__0`: 6.1.1 allows it, 6.9 ("between digits") does not. Now: rejected.
- Does an operator widen its right operand to the implementation's type
  (`money * n` with `Mul i64` and an `i32`)? Now: no.
- 17.2 lists test exit codes 0, 1 and 2; a selection that matches no test exits
  with 3.
- Do names from two wildcard imports conflict with each other or with local
  definitions? Now: no diagnostic.
- May a manifest name be dotted (`bench.x`)? Now: yes.
- Two visible unnamed implementations (13.5): reported where used, or always?
- A bound inside a blanket named implementation under an outer `using`
  (10.3.5). Now: the unnamed implementation.
- `f := task` without an annotation (12.3.3) keeps the handle.
- May a function body use a package-level binding declared further down the file,
  as it may call a later function? Now: rejected as undefined.
- Import cycles: rejected, not mentioned.
- `5..4` counts down (8.2.5), not mentioned.
- May a bound fix a type parameter (`C: Src V` fixing `V`, 7.1.4)? Now: no, the
  message asks for the type argument.
- May the outer expected type bind an inner call's parameter before its argument is
  inferred (`m: Any1 u8 := one(eq(1))`, 7.1.4)? Now: no.
- Does `[]` in one branch of `if` or `match` take the other branch's type?
- `u128 + i32` gives `u128` (6.3.2), though an `i32` may be negative.
- Character classes on multi-scalar clusters in grapheme mode. Now: every scalar
  must be in the class.
- `future_yield` outside a task: rejected only where certain (package level and
  directly in `main`).
- A raised error that leaves `main` prints `runtime: file:line:col message`;
  15.3 says it prints the message.
- Preludes in dynamic packages (16.5 bans extern bodies only).
- A library package that a program imports statically and also loads by
  `dynimport` (16.x). Now: two copies, each with its own package variables and
  its own initialization.
- May run-time code that imports nothing call a method of a non-kernel interface
  (`xs.map(f)` of `Enumerable`) on a value it is given (13.5)? Now: "missing
  field", as the interface's package is not among its dependencies.
- 6.3.2: "the compiler may keep the unsigned width" for `u128` with `i32`: keep or
  drop the sentence? Now: a compile-time error, as a negative value would be wrong.
- The texts `<Channel>`, `<Mutex>`, `<Package>` and `<interface Iterator>` of
  values without `Display` (6.12.0), and `Name { ... }` for a value reached
  again inside its own text (added 2026-12-29 without review).
- Does a union implement an interface that all its members implement? The spec
  says so only for `Eq`.
- A type and a union it belongs to both implement an interface (10.2.5). Now: the
  type's own implementation wins.
- Does a member of a named union have the union's methods and implementations
  (`impl N for U`, then `"text".name()`)? Now: no.
- `!`, `!!` and `or` pass the expected type on to their operand
  (`port: u16 := parse(8080)!`); 7.1.4 does not say so. Now: they do.
- `using ByLast` around a call with `using Desc`, where `Desc` itself needs an
  `Ord`: which one does it build on (10.3.5)? Now: the unnamed one inside a scope,
  `ByLast` when both stand at one call.
- Does `name = Array.new()` to a field or variable without a known element type
  infer from later uses, as `:=` does? Now: no.
- An interface method called on a value of the interface's own type, beside a free
  function of the same name and parameter (9.4 step 3 prefers names in scope over
  inherent methods only). Now: an ambiguity error.
