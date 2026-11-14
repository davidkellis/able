# Spec text: explicit narrowing and impossible patterns (draft for approval)

Implements the decisions in `explicit-narrowing.md`. Each entry quotes the
current wording of `spec/full_spec_v12.md` and gives the replacement. New
sections are marked NEW. Nothing is implemented until this is approved.

---

## 1. §5.2 Patterns: new paragraph after the binding-form rules (NEW)

> **Where patterns appear and what failure means.** Patterns appear in
> `match`/`rescue` clauses, on the left of `:=`/`=`, in `for` loops, and in
> the conditions of `if`, `elsif` and `while`. Relative to the static type of
> the value being matched, a pattern is *irrefutable* (it matches every
> value), *impossible* (it matches no value), or *refutable* (otherwise);
> §5.2.7 defines these.
>
> - An impossible pattern is a compile-time error everywhere (§5.2.8).
> - A refutable pattern is allowed only in a `match`/`rescue` clause, in an
>   `if`/`elsif`/`while` condition (§8.1.1, §8.2.1), or in a declaration or
>   assignment with an `else` block (§5.4). Elsewhere it is a compile-time
>   error; narrow first with `as` (§6.3.5), a condition, or `match`.
>
> Consequently a declaration, assignment or loop outside those forms never
> fails to match at run time.

## 2. §5.1, `=` with a destructuring pattern

Current:
> *   Match failure leaves all bindings untouched and returns an `Error` (see §5.3).

Proposed:
> *   The pattern must be irrefutable unless the assignment has an `else`
>     block (§5.4) or is a condition (§8.1.1). A match that fails in those
>     forms leaves all bindings untouched.

## 3. §5.1.1 Typed Declarations, rule 2

Current:
> 2.  **Type checking:** The evaluated value must be assignable to `Type`. Static checkers should enforce this, but runtimes must evaluate to an `Error` value (e.g., `"Typed pattern mismatch"` or a specific diagnostic) if the value fails the annotation at execution time.

Proposed:
> 2.  **Type checking:** The annotation is a typed pattern (§5.2.7). When the
>     value's static type is assignable to `Type` (widening, such as `i32` into
>     `?i32`), the declaration is irrefutable. When no value of the static type
>     can have `Type` (`y: String := 4`), it is a compile-time error. Otherwise
>     it is refutable and follows §5.2: write `s := v as String`,
>     `if s: String := v { ... }`, or `s: String := v else { ... }`.

## 4. §5.2.3 / §5.2.4 struct patterns, Semantics

Current (§5.2.3):
> If `StructTypeName` is present, the value must be an instance of that struct type; otherwise evaluation fails (`"struct type mismatch in destructuring"`). ... Type annotations assert compatibility on the bound identifier (widening allowed, narrowing diagnosed).

Proposed:
> If `StructTypeName` is present, the pattern matches only instances of that
> struct type; whether that can fail is decided statically (§5.2). ... Type
> annotations on fields are typed patterns (§5.2.7): widening is irrefutable,
> narrowing makes the pattern refutable.

§5.2.4: "otherwise the match fails" becomes the same wording. The field-count
and "expected positional struct value" mismatches are compile-time errors for
statically checked code (they are impossible patterns).

## 5. §5.2.5 Array pattern, Semantics

Current:
> Matches elements by position. Fails if the array has fewer elements than required by the non-rest patterns.

Proposed:
> Matches elements by position; a pattern without a rest matches only arrays
> of exactly that length, and one with a rest only arrays at least that long.
> Because an `Array` type does not fix its length, an array pattern is
> refutable unless it is `[...]` or `[...rest]`.

(The current wording does not say whether `[a, b]` matches a three-element
array. The interpreters require the exact length; the proposed text states
it.)

## 6. §5.2.7 Typed Patterns: refutability paragraphs and `:=`/`=` bullets

Current:
> Refutable patterns remain legal in assignment and declaration. Static
> irrefutability is a positive optimization fact, not an acceptance requirement.
> When no proof is available, implementations retain the runtime mismatch path.
>
> Typed patterns in `:=`/`=`:
>
> - Typed patterns are also permitted on the left-hand side of `:=` and `=` within struct, array, or standalone identifier patterns. The assignment/declaration succeeds only if the runtime value conforms to the annotated type; otherwise evaluation yields an `Error` value (for example `"Typed pattern mismatch in assignment"`).
> - Compile-time checkers **may** surface diagnostics when they can statically prove the mismatch (e.g., in warn-mode runs), but these diagnostics are advisory. ...
>
> (examples `_ = { x: i32 } = val` and `{ n: i32 } := next_value()`)
>
> Union values are destructured with `match` (§8.1.2). Assignment/declaration does not perform variant selection; use `match` to branch on variants, then use typed patterns inside the selected branch as needed.

Proposed (keeps the existing irrefutability definitions above it, and adds
the impossible case):
> A pattern is impossible when no value of the subject's static type can
> match it (§5.2.8). A pattern that is neither irrefutable nor impossible is
> refutable; §5.2 says where refutable patterns are allowed.
>
> Typed patterns may appear on the left of `:=` and `=` (standalone or inside
> struct and array patterns). Narrowing a union to one member is refutable:
>
> ```able
> v: i32 | String := read()
> n: ?i32 := 5                       ## widening: irrefutable
> s := v as String                   ## assert (raises if v is an i32)
> if s: String = v { use(s) }        ## branch
> s: String := v else { return nil } ## or leave
> s: String := v                     ## error: refutable
> y: String := 4                     ## error: impossible
> ```

The last current paragraph ("does not perform variant selection") is
removed: the forms above select a variant explicitly.

## 7. §5.2.8 Impossible Patterns (NEW)

> A pattern is impossible, and a compile-time error, when it cannot match any
> value of the subject's static type:
>
> - a literal pattern whose type cannot hold any value of the subject type
>   (`case "a"` against `i32`), or `nil` against a type without `nil`;
> - a typed pattern or discard, struct pattern or array pattern whose type is
>   disjoint from every member of the subject type
>   (`case nil`, `case _: Square` against `u8 | IteratorEnd`).
>
> No pattern is impossible against an interface component, a type
> parameter, or a value of unknown type: dynamic code may add
> implementations at run time (§6.10), so disjointness cannot be proven, just
> as enumerating implementations never exhausts an interface (§8.1.2).

## 8. §5.3 Semantics of Assignment/Declaration, item 2

Current:
> *   If `LHS` is a destructuring pattern, all identifiers within it must already exist as accessible, mutable bindings. Otherwise, it is a compile-time error. Use `:=` to declare new bindings.
> ...
> *   **Match Failure**: If the value's structure or type does not match the pattern/LHS, the assignment/declaration expression evaluates to an `Error` value (a value whose type implements `Error`).

Proposed:
> *   If `LHS` is a destructuring pattern, identifiers that exist are
>     reassigned and the others are declared in the current scope (§5.1,
>     §5.3.1).
> ...
> *   **Match Failure**: Only the forms in §5.2 can fail to match. In a
>     condition, failure selects the other branch (§8.1.1, §8.2.1); with an
>     `else` block, the block runs (§5.4). No binding changes on failure.

Item 6, "Failure: If the match fails, the expression evaluates to an `Error`
value ... programs may branch on success/failure using `if/elsif/else`",
becomes: "Failure: see item 2."

§5.3.1 "Snapshot matching ... surfaces the usual `Error` value for failed
assignment" becomes "... and only commits if the entire pattern succeeds;
otherwise nothing changes and the failure is handled as in §5.3."

## 9. §5.4 Declarations with `else` (NEW)

> ```able
> Pattern := Expression else { Block }
> Pattern = Expression else { Block }
> ```
>
> The pattern may be refutable. If the value matches, the bindings are made
> as usual and remain in scope after the statement. If it does not, no
> binding changes and `Block` runs. `Block` must not complete normally: every
> path ends in `return`, `raise`, `rethrow`, `break` or `continue`.
>
> The `else` responds only to match failure, not to truthiness:
> `s: ?String := v else { ... }` binds `nil` without running the block.
>
> When `Expression` is an `if` chain it must be parenthesized, since a
> trailing `else` would otherwise belong to the `if`.
>
> ```able
> [a, b] := parts else { return nil }
> for pair in pairs {
>   [a, b] := pair else { continue }
>   print(a + b)
> }
> ```

## 10. §6.3.1 precedence table

Row 11.5 becomes `as`, `as?` (Type Cast, Optional Type Cast).

## 11. §6.3.5 Type Cast Operator

Current C1 rules 1–4 and "All other casts are rejected by the typechecker."

Proposed: add rule 5 and a numeric note, and a new subsection.

> 5.  The target overlaps the source's static type: it is (or contains) a
>     member of a union or nullable source, or the source has an interface
>     component. The cast narrows: it yields the value when it has the target
>     type and raises otherwise.
>
> Numeric conversion (N2) applies only when the source's static type is a
> primitive numeric type. A cast from a union whose members do not overlap
> the target is rejected, not converted: with `v: i32 | String`,
> `v as i64` is an error; write `(v as i32) as i64`.
>
> **6.3.5.1 Optional cast (`as?`)** (NEW). `Expression as? Type` follows the
> same typing rules as `as`, but evaluates to `?Type`: the value when it has
> the target type, `nil` otherwise. `Type` may not contain `nil`
> (`v as? ?String` is an error: `nil` would be ambiguous). It composes with
> `or`, `!` and `!!`:
>
> ```able
> name := v as? String or { "" }
> name := (v as? String)!
> ```

## 12. §6.5 Control Flow Expressions

Current:
> Assignment/Declaration results: Both `=` and `:=` evaluate to the RHS value on successful matching/binding. If the pattern fails to match, the expression evaluates to an `Error` value (see §5.3).

Proposed:
> Assignment/Declaration results: Both `=` and `:=` evaluate to the RHS value.
> A pattern that may fail appears only in the forms of §5.2, which say what
> failure does.

## 13. §6.11 Truthiness, examples

Current:
> ```able
> if maybe_user { login(maybe_user!) } or { show_login() }
> if data = load() { render(data) } or { |e| log(e.message()) }
> if { x, y } = try_pair() { use(x, y) } or { handle_fail() }
> ```

Proposed:
> ```able
> if maybe_user { login(maybe_user!) } else { show_login() }
> if data = load() { render(data) } else { show_empty() }
> if { x, y } = try_pair() { use(x, y) } else { handle_fail() }
> ```
>
> A declaration in a condition is truthy when its pattern matched and the
> bound value is truthy; a matched `false` or `nil` takes the `else` branch
> (use `match` to tell them apart). `or { }` handles a `nil`/`Error` value
> (§11.2.4) and is not a substitute for `else`: it would also run when the
> `if` body evaluates to `nil`.

## 14. §8.1.1 Conditional Chain: new Semantics item (NEW)

> 6.  **Declarations in conditions:** A condition may be a declaration or
>     assignment (`if s: String = v { ... }`); its pattern may be refutable.
>     The condition is true when the pattern matched and the value is truthy
>     (§6.11). New names it introduces are in scope only in that branch's
>     block; `=` to a name that already exists updates that binding.

## 15. §8.1.2 Pattern Matching Expression

Syntax gains `SubjectExpression match? { ... }`.

Current item 4 (Exhaustiveness), "Compatibility" bullet:
> Failure to prove exhaustiveness does not make an ordinary v12 match invalid.
> A checker MAY warn, but the runtime no-match path remains and raises
> `Non-exhaustive match`. A compiler MAY omit that path only when the positive
> proof succeeds.

Proposed:
> *   `match` must be exhaustive: it is a compile-time error when the
>     coverage rules above cannot prove that some clause matches every value
>     of the subject's static type. Its type is the common type of its
>     clauses.
> *   `match?` need not be exhaustive. When no clause matches it evaluates to
>     `nil`, and its type is `?T` for the clauses' common type `T`, as for an
>     `if` without `else` (§8.1.1).

New item 6:
> 6.  **Unreachable clauses:** A clause is a compile-time error when the
>     unguarded clauses before it already cover its domain under the coverage
>     rules of item 4, for example any clause after `case _`. Patterns
>     follow §5.2.8 (impossible patterns are errors).

## 16. §8.2.1 While Loop

`Condition` "`bool` expression" becomes "condition as in §8.1.1, including a
declaration": `while [a, b] := next_pair() { ... }` repeats while the pattern
matches and the value is truthy; new names are scoped to the body and bound
afresh each iteration.

## 17. §8.2.2 For Loop

Current:
> -   If an element yielded by the iterator does not match the `Pattern`, the loop expression evaluates to an `Error` value (a value implementing `Error`).

Proposed:
> -   `Pattern` must be irrefutable for the element type (§5.2). To handle
>     only some elements, test them in the body:
>     `for s in shapes { if Point { x, y } = s { ... } }` or
>     `[a, b] := pair else { continue }`.

## 18. §11.3.2 rescue

Unchanged: a rescue clause list may be partial, and an unmatched error keeps
propagating. Impossible patterns (§5.2.8) and unreachable clauses (§8.1.2
item 6) are errors in rescue clauses too; the subject is the open `Error`
interface.

## 19. §6.10 dynamic code (NEW paragraph)

> Dynamic items are not statically checked, so the static rules above become
> run-time checks that fail loudly: a declaration, assignment or `for`
> pattern that fails to match, and a `match` with no matching clause, raise
> `MatchError` (a new standard error in `able.core.errors`, alongside
> `UnwrapError`; its message says which). `match?`, `as?`, conditions and
> `else` blocks behave as in static code.

## Not changed

`!`, `!!`, `or`, `if` without `else` evaluating to `nil`, struct pattern
grammar, `rescue` partiality, and irrefutability definitions in §5.2.7.

## Effect on existing code (to be measured before landing)

- Declarations and `for` loops with refutable patterns: rewrite with `as`, a
  condition or `else`.
- Non-exhaustive `match`: add a catch-all or use `match?`.
- Fixtures expecting run-time mismatch `Error` values become diagnostics
  fixtures or use the condition form.
