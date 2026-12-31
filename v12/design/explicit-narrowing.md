# Explicit narrowing and impossible patterns (decided)

Changed 2026-12-31 (spec 6.11, 8.1.1 item 7): a condition that checks a local
variable for nil gives its reads the type without nil, and only nil and false
are falsy; a condition that may be an error is refused. `ast.MarkNilChecks`
marks the reads by syntax and scope, for the checker and the JVM compiler alike.

Status: decided and written into spec/full_spec_v12.md 2026-11-13 (text in
explicit-narrowing-spec.md, approved). Implemented 2026-11-14 in the
checker, both Go runtimes and Graal: impossible patterns and unreachable
clauses, fixed binding types with run-time conversion (5.1.3), narrowing `as`
and `as?`, `match?`, declaration `else`, refutable patterns only where
failure is handled, irrefutable `for` patterns, exhaustive `match`, and
condition scoping. A declaration `else` is desugared by the parser (`P := do
{ $else_N := E; $else_N match { case P => void, case _ => B }; $else_N }`,
flagged PatternChecked/DeclarationElse); condition scoping is also done by
the parser (a binding condition wraps the rest of its if chain, or its while
loop, in a block). See PLAN.md for the remaining notes.

Decisions (user, 2026-11-13):
- Rules A, B, C, D approved; `as?` approved (target may not contain nil).
- Conditions keep truthiness: a declaration in an `if`/`elsif`/`while`
  condition is true when it matched and its value is truthy.
- New names introduced in a condition (`:=` or `=`) are scoped to that
  branch's block or the loop body; `=` to an existing name updates it.
- Declaration `else`: `pattern := expr else { ... }`, the block must leave the
  scope (`return`, `raise`, `break`, `continue`).
- `match` must be exhaustive (compile-time error otherwise; a catch-all is
  always needed for interface components); `match?` may be non-exhaustive and
  evaluates to `nil` when no clause matches (type `?T`).
- Editorial fixes approved: destructuring `=` declares missing names; drop
  §5.2.7's "no variant selection" sentence; §6.11 examples use `else` and
  `e => ...`.
- `for` patterns must be irrefutable; filter in the body (approved).
- Binding types (approved 2026-11-13, spec 5.1.3): a binding keeps the type it
  was declared with; an unannotated declaration from a literal `nil` is an
  error. Reading of 6.1.1 ("`offset := 0` defaults to i32 until constrained
  later"): a binding declared from an unsuffixed literal takes its type from
  its first numeric assignment that the literal fits (`n := 0; n += 7_i64`
  makes n i64). Dynamic code may still retype unannotated bindings, so the
  retyping fixtures keep only their dynamic copies.
- Applying the text: an array literal on the right has a known length, so
  `[a, b] = [b, a]` stays irrefutable; the spec's array examples use `else`. Reconciles the
user's two rules with the rest of the v12 spec:

1. A pattern, annotation or cast that can never match is a compile-time error.
2. A check that might fail at run time happens only where the program asks
   for it explicitly; no declaration, assignment or loop performs one
   silently.

## What the spec says today (and where it disagrees with itself)

- §5.1.1 rule 2: checkers "should enforce" typed declarations; §5.2.7: such
  diagnostics are only advisory and a mismatch evaluates to an `Error` value.
- §5.2.7 ends "Assignment/declaration does not perform variant selection; use
  `match`", but its own examples do exactly that (`{ x: i32 } = val` with
  `val: ?i32`).
- §5.3 says a destructuring `=` needs every name to exist already (compile
  error otherwise); §5.1 and §5.3.1 say missing names are declared.
- §5.3/§6.11: a failed declaration is a falsy `Error`, so
  `if Point { x, y } := value { ... } else { ... }` branches on it (fixture
  06_01_compiler_assignment_pattern_struct_mismatch). But `:=` declares in the
  enclosing scope, so after a failed match `x` and `y` are in scope with no
  value; the implementations disagree on reading them (bytecode VM: `nil`;
  tree-walker and Graal: error).
- §8.2.2: a `for` element that fails the pattern makes the loop evaluate to an
  `Error` midway.
- §6.3.5 (`as`): narrowing a union to a member is not a permitted cast
  (rule C1.1 needs the value to be statically assignable already).
- §8.1.2: a match that is not provably exhaustive is allowed and raises
  `Non-exhaustive match` at run time.
- §6.11's example `or { |e| ... }` uses a lambda syntax v12 does not have
  (§11.2.4 writes `or { err => ... }`).

## Proposal

### A. Impossible patterns are errors (all pattern positions)

Applies to `match` and `rescue` clauses, `:=`/`=` patterns, `for` patterns
and `as` targets. Relative to the subject's static type (as §5.2.7 already
defines refutability), a pattern can never match when:

- a literal pattern's type cannot hold any value of the subject type
  (`case "a"` against `i32`);
- `case nil` against a type without `nil`;
- a typed pattern or discard (`x: T`, `_: T`), struct pattern (`Point {..}`)
  or array pattern names a type disjoint from every member of the subject.

No such error is reported when the subject (or the pattern's type) has an
interface component, a type parameter, or an unknown dynamic type: dynamic
code can add implementations at run time (§6.10), so disjointness cannot be
proven, in the same way §8.1.2 says enumerating implementations never
exhausts an interface. Array lengths are never proven, so `[a, b]` against an
`Array T` is refutable, not impossible.

### B. Unreachable clauses are errors

A `match`/`rescue` clause is unreachable when the unguarded clauses before
it already cover its whole domain, computed with the coverage rules §8.1.2
already defines for exhaustiveness. A clause after `case _`, `case x`, or a
typed pattern covering the whole subject is the common case. A guarded
clause after a catch-all is unreachable too.

### C. Refutable patterns appear only where failure is handled

A pattern is refutable when it is neither irrefutable nor impossible (§5.2.7
already defines irrefutability). Refutable patterns are allowed in:

- `match` and `rescue` clauses (unchanged);
- the condition of `if`, `elsif` or `while`: `if s: String := v { ... }`.
  The bindings are scoped to that branch's block (or the loop body), which
  removes the unbound-after-failure hole. This is the form §6.11 already
  shows; only the scoping is new.

Everywhere else (`:=`/`=` statements and expressions, `for` patterns) a
refutable pattern is a compile-time error that points to `if`, `match` or
`as`. Consequently a declaration or assignment never evaluates to a
match-failure `Error`; §5.3's failure rule and the §8.2.2 loop rule apply
only to the condition form, where failure means "take the other branch" or
"stop the loop".

`y: String := 4` is impossible (A). `s: String := v` with `v: i32 | String`
is refutable (C). Widening stays implicit: `n: ?i32 := 5` is irrefutable.

### D. `as` narrows explicitly

§6.3.5 C1 gains a rule: the target overlaps the source's static type (it is
a member of a union or nullable source, or the source has an interface
component). The cast returns the value when it has the target type and
raises otherwise (the existing runtime failure rule). Numeric conversion
(N2) applies only when the source's static type is a primitive numeric type;
`(v: i32 | String) as i64` is impossible (A) rather than a conversion, and is
written `(v as i32) as i64`.

```able
v: i32 | String := read()
s := v as String                      ## assert: raises if v is an i32
if s: String := v { use(s) }          ## test: branch, s scoped to the block
v match { case s: String => use(s), case n: i32 => use_n(n) }

[first, second] := parts              ## error: refutable (Array length)
if [first, second] := parts { ... }   ## OK
```

## Options for you

1. **`as?` (test that yields `?T`)**: `name := v as? String or { "" }`. One
   new operator that composes with `!`, `!!` and `or`; the `if` form covers
   the same need with more nesting. The target may not contain `nil`.
2. **Declaration `else` (Rust's `let ... else`)**: `[a, b] := parts else {
   return nil }` keeps the bindings in the enclosing scope after an early
   exit; the `else` block must leave the scope (`return`, `raise`, `break`,
   `continue`). New syntax; `else` is already a keyword.
3. **Exhaustive `match`**: rule 2 suggests a non-exhaustive match on a closed
   type should be a compile-time error too (write `case _ => raise ...` to
   assert). §8.1.2 currently keeps the runtime `Non-exhaustive match` for
   compatibility.

## Migration

Fixtures that expect a runtime mismatch Error from a declaration or `for`
loop (06_01_compiler_assignment_pattern_*_mismatch,
06_01_compiler_for_loop_*_mismatch) become diagnostics fixtures or move to the
`if` form. The stdlib, examples and fixtures are swept with the checker
before the change lands.
