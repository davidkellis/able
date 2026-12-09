# Choosing an implementation for generic code (`using`): proposal

Status: approved 2026-12-04 and written into the spec (§10.3.5, §10.3.6).
The checker and three runtimes support direct call selection for direct
bounds. The owner approved the direction in principle:
per-call selection (B) as the primary feature, a scope-wide convenience (A)
only if it needs no new way to rename imports, and no first-class impl
values yet. The implementation status below tracks the remaining work.

Companion note: [derive.md](derive.md). `ByX = derive Ord for Point` makes a
named impl that this note lets generic code use.

Notation: "Current spec:" quotes `spec/full_spec_v12.md` as it is today.
"Proposed:" is new text. Everything else is discussion.

## Why

A type can have several implementations of one interface, but generic code
can only use the unnamed one:

```able
struct Point { x: i64, y: i64 }
derive Eq, Hash, Ord for Point                  ## the usual meaning
ByX = impl Ord for Point {                      ## a second ordering
  fn partial_cmp(self: Self, other: Self) -> Ordering { self.x.cmp(other.x) }
  fn cmp(self: Self, other: Self) -> Ordering { self.x.cmp(other.x) }
}

ByX.cmp(p, q)          ## works today (§10.3.3)
sort(points)           ## always uses the unnamed Ord; no way to pass ByX
```

(`sort<T: Ord>(xs: Array T) -> void` is a stand-in; the stdlib has no `sort`
yet.) Today's workaround is a wrapper struct per ordering.

## Proposal

**B. Per call: `call using ImplName`.** A `using` clause after a call names
named impls that the call should use for its generic bounds instead of the
implicit ones:

```able
sort(points) using ByX                     ## sorts by x
points.max() using ByX                     ## method calls too
s: HashSet User := HashSet.new() using ByEmailEq, ByEmailHash   ## static calls

Desc = impl<T> Ord for T where T: Ord {    ## reverse any ordering
  fn partial_cmp(self: Self, other: Self) -> Ordering { other.cmp(self) }
  fn cmp(self: Self, other: Self) -> Ordering { other.cmp(self) }
}
sort(numbers) using Desc                   ## largest first
```

It is resolved at compile time: the checker picks the impl, and generic code
receives it exactly where it would have received the implicit one.

**Values keep their choice.** A value whose struct declares bounds keeps the
impls chosen when it was built, the way an interface value keeps the
dictionary captured at its upcast (§10.3.4):

```able
emails: HashSet User := HashSet.new() using ByEmailEq, ByEmailHash
emails.add(alice)                          ## compares by email
store.remember(emails)                     ## another package, other impls in scope
emails.contains(alice2)                    ## still by email, wherever it is called
```

**A. Per scope: a `using` declaration.** The same word as a statement makes an
already-visible named impl the implicit one for the rest of that scope (a
package's top level or a block), without renaming it:

```able
import geo.{Point, ByX}

fn report(points: Array Point) -> void {
  using ByX
  sort(points)                             ## by x
  print(points.max())                      ## by x
  p < q                                    ## by x: operators use the implicit impl
}
```

A designates; it does not bind or rename anything. `ByX` must already be in
scope under its own name through an ordinary import (or be written
`geo.ByX`). The owner's constraint is met: the only renaming mechanism stays
`import pkg.{Name::Alias}` (§13.4), used unchanged.

## Rules

Per call (B):

1. **Form.** `Call using ImplRef, ...` where `Call` is a function call, method
   call, static call (`Type.f()`) or a call with a trailing lambda, and each
   `ImplRef` is the name of a named impl in scope, or a package-qualified one
   (`geo.ByX`). The clause starts on the line where the call ends. It is
   part of the call, so `(parse(s) using Strict)!` needs the parentheses.
2. **Inference first.** Overloads and type arguments are resolved without
   looking at `using` (§7.1.4, §7.7). Then the listed impls are matched.
3. **What it applies to.** The call's obligations: the bounds of the callee's
   type parameters (inline or `where`), the `where` clauses of the `methods`
   block or impl that supplies the callee, and every obligation needed to
   prove those (proving `Pair Point Point: Ord` through `impl Ord for Pair A B
   where A: Ord` needs `Point: Ord`, which `using ByX` also supplies).
   A listed impl of interface `I` for target `P` supplies every obligation
   `T: I` whose `T` unifies with `P`.
4. **One impl per interface and type per call.** All obligations `Point: Ord`
   in one call use the same impl. Two listed impls that both fit one
   obligation are a compile-time error.
5. **Every listed impl must be used.** `sort(names) using ByX` (no `Point`
   obligation) is an error: `ByX (Ord for Point) matches no bound of this
   call`.
6. **No self-use.** A named impl never satisfies an obligation from its own
   `where` clause; that obligation is resolved as if the impl were not
   listed. So `Desc` above compares with the implicit `Ord`.
7. **Base interfaces.** An impl of `Eq` also satisfies `PartialEq Self`, and
   an impl of `Ord` also `PartialOrd Self` (the general rule is proposed for
   §10.2.2 below).
8. **Only the call's bounds.** Concrete code inside the callee is unaffected:
   if `sort` itself compares two `Point`s by name, it uses its own scope's
   impls. Generic code sees the selection only through its type parameters.
9. **Partial application** (§7.5) fixes the selection in the resulting
   callable. A call of a callable value has no bounds, so `using` on it is
   an error under rule 5.
10. **`Hash` and `Eq` go together.** If a call's obligations include both
    `T: Hash` and `T: Eq` and `using` replaces only one of them, it is a
    compile-time error, because the `Eq` contract requires equal values to
    hash equally (open question 2).

Values keep their choice:

11. **Capture.** When a struct literal is evaluated for a struct whose
    declaration has bounds (`struct HashSet T where T: Hash + Eq`), the
    implementations selected for those bounds at the literal are stored with
    the new value. Inside `HashSet.new() using ByEmailEq, ByEmailHash`, the
    literal's `T: Eq` is `new`'s own bound, so it is `ByEmailEq`.
12. **Use.** In a method called on such a value (`self`), obligations on the
    struct's type parameters from the struct's own bounds are satisfied by
    the value's stored impls, not by the caller's scope. Copies, arguments,
    returns and storage keep the stored choice.
13. **Not part of the type.** `HashSet User` built by email and one built by
    the default impls have the same type (open question 1). A method that
    combines two values (`a.union(b)`) uses the receiver's impls.
14. Map literals (§6.1.9) and other non-call constructions use the implicit
    impls of their scope (rule 15 included).

Per scope (A):

15. **Form.** `using ImplRef, ...` as a declaration at a package's top level or
    as a statement in a block, wherever `import` may appear. It covers the
    same region as an `import` in that position.
16. **Effect.** In that region each designated impl is an implicit impl: it
    takes part in §10.2.5 selection (method calls, operators, generic bounds,
    upcasts), and it hides every unnamed impl of the same interface whose
    target overlaps its own, including kernel impls for primitives. Operators use the implementation in scope for the expression (approved 2026-12-04; spec §6.3.3), and literal patterns compare like `==` in scope. An
    inner designation hides an outer one it overlaps. Two overlapping
    designations in one region are resolved by specificity (§10.2.5); a tie
    is a compile-time error.
17. **Local only.** A designation is not exported, re-exported or imported,
    and it adds no name. Values built in the region carry its impls out by
    rules 11-12 and §10.3.4, and impl bodies written in the region (including
    derived ones) use it for their fields.
18. A per-call `using` overrides a designation for that call's bounds.

Not adopted: impls as values. `using` takes names that the compiler resolves;
nothing at run time holds or chooses an impl. This leaves room for later: the
operand of `using` could accept an expression of a future impl type
(`using pick_order(config)`), and rules 11-12 already treat a selection as
data that travels with a value, which is what a stored impl would be.

## Proposed spec text (by section)

**§2 Keywords.** Current spec: "`fn`, `struct`, `union`, `interface`, `impl`,
`methods`, ..." Proposed: add `using`.

**§7.4.1 Standard Call.** After the example block, proposed: "A call may end
with a `using` clause naming named implementations for its generic bounds:
`sort(points) using ByX` (§10.3.5)."

**§10.1.1 (1. As Constraints).** Proposed sentence at the end: "Which
implementation satisfies a constraint is chosen at the call site: the
implicit one in scope, or one named in a `using` clause (§10.3.5)."

**§10.2.2 Semantic Effect of `impl`.** Proposed new bullet: "**Base
interfaces:** An implementation of an interface declared with base interfaces
(`interface Eq for T : PartialEq T`) also implements those bases for the same
target. Its methods supply the bases' methods (an `Eq` impl's `eq` serves
`PartialEq`); a base method it does not define comes from a default or is a
compile-time error."

**§10.2.5 Applicability set.** Current spec: "Consider only visible, unnamed
impls for `(Interface, TargetType)` that unify with the receiver type
(including generic substitutions)." and "Named impls are never chosen
implicitly; they require explicit qualification." Proposed: "Consider only
the *implicit* impls for `(Interface, TargetType)` that unify with the
receiver type: the visible unnamed impls, and named impls designated by a
`using` declaration in scope (which hide the unnamed impls they overlap,
§10.3.5)." and "Named impls are otherwise chosen only by explicit
qualification (§10.3.3) or a `using` clause (§10.3.5)." Same change to the
"Ambiguity handling" sentence "Named impls remain opt-in via explicit
qualification and are not considered in implicit selection."

**§10.3.1 Static Dispatch.** Current spec: "the compiler generates specialized
versions of `process` for each concrete type `T` used". Proposed: "... for
each concrete type `T` used together with the implementations selected for
its bounds".

**§10.3.3.** Current spec: "When method call resolution ... or when you need
to explicitly choose a non-default implementation, use more qualified
syntax:". Proposed addition after item 2: "3. **Generic code:** to make
generic code use a named implementation, use a `using` clause or declaration
(§10.3.5)."

**§10.3.4 Interface Types.** Current spec: "Every implicit or explicit upcast
whose concrete source type is known selects one visible unnamed
implementation using §10.2.5." Proposed: "... selects one implicit
implementation (§10.2.5, including `using` designations)".

**New §10.3.5 Selecting Implementations (`using`)** (proposed): Rules 1-10
and 15-18 above, with the `sort`/`Desc` and `report` examples.

**New §10.3.6 Implementations Captured by Values** (proposed): Rules 11-14,
with the `HashSet` example, ending: "This is the struct counterpart of the
dictionary an interface value captures at upcast (§10.3.4)."

**§4.5.2 Declaration, `[where ...]`.** After "its callers must still satisfy
them." proposed: "A value of the struct keeps the implementations that
satisfied these constraints where it was constructed (§10.3.6)."

**§9.4 step 2.** Current spec: "Interface methods for interfaces that
`ReceiverType` implements and whose impls are in scope." Proposed: "... whose
implicit impls are in scope (§10.2.5)."

**§7.7 Non-participating surfaces** and **§9.4 Precedence.** Current spec:
"Named implementations are never chosen implicitly via instance syntax; use
the impl name in function position ..." Proposed: append "or designate it with
`using` (§10.3.5)". Same for "named impls still require explicit selection".

**§13.5 Implementations Visibility.** Current spec: "Unnamed coherence (per
package scope): For any visible pair `(Interface, TargetType)`, at most one
unnamed (default) `impl` may be in scope." Proposed: "... at most one unnamed
(default) `impl` may be in scope, not counting unnamed impls hidden by a
`using` designation (§10.3.5)." Current spec: "Named implementations are never
chosen implicitly. They require explicit selection using the function-position
form defined in §10.3.3 ..." Proposed: "Named implementations are chosen only
explicitly: in function position (§10.3.3), by a `using` clause, or by a
`using` designation (§10.3.5). A designation is local to its scope; it is not
exported and binds no name." The renaming sentence ("use selective import
with renaming (`import pkg.{ImplName::Alias}`)") stays as is.

**§14.1.5.** Current spec: "kernel `HashMap` and stdlib `HashSet` always
dispatch to user-defined `Hash`/`Eq` implementations for keys." Proposed:
"... use the `Hash`/`Eq` implementations captured when the map or set was
created (§10.3.6); select others with `HashMap.new() using KeyEq, KeyHash`."

**§14.1.7 Built-in implementations.** Current spec: "These are always in scope
and cannot be redefined by user code." Proposed: "These are always in scope
and user code cannot declare another unnamed implementation for the same
pair. Named implementations for primitives are allowed (`CaseInsensitive =
impl Eq for String`) and may be selected with `using` (§10.3.5)."

**§6.10.** Proposed sentence under Static vs Dynamic Realms: "`using` clauses
and declarations in dynamic code are resolved when the code runs; an unknown
or unmatched impl raises an `Error`."

## Reconciliation

| Spec part | Result |
| :-- | :-- |
| §2 keywords | `using` must be reserved. As an identifier: 0 in able-stdlib/src, 0 in v12/kernel/src, 0 in v12/fixtures, 0 in v12/examples. It appears only in 3 `##` comments (2 fixtures, 1 example). |
| §6.9 line joining | Newlines end statements, so a `using` clause must start on the call's last line; a line starting with `using` is a declaration (A). No ambiguity. |
| §6.3 operators | Operators get no clause; they use the implicit impl, which A can change. `ByX.cmp(p, q)` remains for one-off calls. |
| §5.2 / §8.1.2 literal patterns | Not defined through `Eq` today; this proposal leaves them comparing intrinsically, so `using CaseInsensitive` does not change `case "a"`. Worth one sentence when the spec text lands. |
| §6.1.9 map literals | Use the scope's implicit impls (rule 14); A covers custom keys. |
| §6.10 dynamic code | Resolved at run time (proposed sentence). Dynamic → compiled calls use the dynamic scope's impls. |
| §4.5 / §4.6 fields | No field visibility involved. Struct bounds gain capture (rule 11). Unions have no bound clause, so nothing is captured for them. |
| §7.1.4, §7.5, §7.7 | `<...>` unchanged; no selection form inside `<>` (open question 3). Inference and overload choice ignore `using` (rule 2); expected-interface inference sees designations as implicit impls; partial application fixes the selection (rule 9). |
| §9.4 method resolution, UFCS | Designated impls count as impls in scope; named impls stay out of instance syntax unless designated. |
| §10.1.3 proof graph | Nested obligations (rule 3) and no self-use (rule 6) fit the anchored proof rules. |
| §10.2 syntax, naming | Unchanged; named impls are declared as today. |
| §10.2.2 base interfaces | The spec never says an `Eq` impl implements `PartialEq`; checker and stdlib assume it. Proposed bullet makes it normative (also used by derive.md). |
| §10.2.5 specificity, coherence | Applicability set = implicit impls; hiding by designation; designations compete by specificity. |
| §10.3.3 named calls | Unchanged and still available. |
| §10.3.4 dictionary capture | Upcasts use implicit impls (A applies). Rules 11-12 extend capture to bounded structs. |
| §13.4 imports, renaming, re-exports | Unchanged; `using` refers to names imports already bound. No new renaming. |
| §13.5 visibility, coherence | Two bullets amended; coherence counts only unhidden unnamed impls. |
| §14.1.5 Eq/Hash contracts | Rule 10 prevents replacing only one of a `Hash`/`Eq` pair for a call. |
| §14.1.7 primitives | Named impls for primitives allowed; designation may hide kernel impls in a scope (sentence amended). |
| Kernel/stdlib collections | `HashMap`, `HashSet`, `PersistentMap`, `PersistentSet`, `PersistentSortedSet` declare their bounds on the struct, so capture works unchanged. `TreeSet`, `TreeMap` and `Heap` declare `Ord` only on their `methods` blocks: move the bound to the struct, or a set built `using ByX` would be reordered by each caller's scope. No other signature changes. No stdlib `sort` exists. |

### Conflicts found and resolutions

1. **"Named impls are never chosen implicitly"** (§10.2.5, §13.5, §7.7, §9.4):
   the core of B and A. Resolved by redefining the applicability set as
   *implicit* impls and listing `using` as an explicit selection.
2. **Unnamed coherence vs designation**: designating `CaseInsensitive` while
   the kernel `impl Eq for String` is in scope would be two candidates.
   Resolved by hiding (rule 16) and the amended coherence bullet.
3. **"cannot be redefined by user code"** (§14.1.7) could forbid named impls
   for primitives. Clarified: only a second unnamed impl is forbidden.
4. **Hash containers dispatch by key type** (§14.1.5) and the Go runtimes look
   up `Hash`/`Eq` by the key's runtime type. A map built under one impl and
   used under another would break silently. This is already possible today
   when two packages see different unnamed impls (no orphan rule); rules
   11-12 fix both cases.
5. **Base-interface implementation is unstated** (§10.2.2): needed by rule 7.
   Resolved by the new bullet, matching current checker behaviour.
6. **Renaming**: A could have been `import geo.{ByX::default}`-style, which
   would be a second renaming mechanism. Rejected; A designates by existing
   name.

## Decision: designations inside generic bodies (2026-12-08)

The owner chose "nearest selection wins": a type parameter's bound acts as
a designation made at the signature, so a `using` statement in the body whose
target fits the type parameter as written (`impl<T> Ord for T`) hides it, and
a concrete-target designation (`impl Ord for i32`) never applies to `T`
values. Reasons: one shadowing rule for all code; no silently ignored `using`
lines; blanket impls such as `Desc` compose with the caller's choice (their
own `T: Ord` resolves to it); generic bodies stay parametric. Rejected: the
caller's evidence always wins (makes `using Desc` a no-op on `T`), and an
error on overlap (forbids a reasonable program). Spec: §10.3.5 "Type
parameters".

## Decision: a designation applies only to the types it covers (2026-12-09)

The owner chose to replace "hides every unnamed implementation whose target
overlaps its own" with "for the types its target covers". Under the old text
`using BySecond` (target `Pair T i32`) hid the derived `Ord` for every `Pair`,
so `Pair i32 String` lost its ordering in the region: the rule's only visible
effect was to break code the designation never mentioned. Later designations
likewise hide earlier ones only for the types they cover. Two overlapping
designations taking effect at the same point remain a compile-time error.

## Open questions

**1. Should the captured choice be part of the type?**

```able
by_email: HashSet User := HashSet.new() using ByEmailEq, ByEmailHash
by_id: HashSet User := HashSet.new()
by_id.union(by_email)        ## same type today; uses by_id's impls
```

Recommendation: no, not now. Putting the impl in the type would add
type-level syntax and change every signature that mentions a collection
(Scala's sorted sets also keep their ordering in the value, not the type). Document that combining
operations use the receiver's choice; revisit if real code hits it.

**2. Hard error or warning when only one of `Hash`/`Eq` is replaced?**

```able
s: HashSet User := HashSet.new() using ByEmailEq   ## Hash still hashes every field
```

Recommendation: error (rule 10). A finer `Hash` with a coarser `Eq` loses
entries; the fix is to name both. If a legitimate case appears, allow an
explicit pair only.

**3. Also allow selection inside explicit type arguments?**

```able
sort<Point using ByX>(points)           ## alternative form
```

Recommendation: no. The clause form works when type arguments are inferred
(the usual case) and for methods whose type parameters belong to the struct
(`HashSet.new()` has no `<...>` to attach to). One form is easier to learn.

**4. Should A be allowed in blocks, or only at package top level?**

```able
fn report(points: Array Point) -> void {
  using ByX
  ...
}
```

Recommendation: both, matching `import`, which may appear in any scope
(§13.4). Block scope keeps the effect visible next to its use.

**5. Should `using` apply to an upcast or a map literal?**

```able
d: Display := p using Fancy             ## not a call: rejected
counts := #{ alice: 1 } using ByEmailEq, ByEmailHash   ## rejected
```

Recommendation: no. Wrap in a block with a `using` declaration
(`do { using Fancy; p as Display }`) or call a constructor. Revisit with
first-class impls.

**6. Drop A?**

Recommendation: keep it. It satisfies the no-renaming constraint, reuses the
same keyword, and is the only way to make operators (`<`, `==`) and upcasts
use a named impl without a call.

## Implementation impact

The grammar and Go AST represent file and block declarations and selections
on calls, including calls with a trailing lambda. The parser rejects a call
clause attached to a non-call. The checker validates call selections against
direct and transitive obligations after inference. It diagnoses unknown,
unused and overlapping selections, self-dependent proofs without an implicit
implementation, and a selection of only one of a required `Eq`/`Hash` pair.
Graal specializes a generic function call with the selected dictionaries for
direct bounds. Both Go runtimes install selections on the invocation
environment. All three apply selections after resolving an overload and
preserve selections made while forming a partial application. The shared
`10_37_using_direct` fixture exercises
primitive comparisons, unary negation, member calls through the selected
bound, concrete comparisons in the same body, a later call with ordinary
dispatch, and forwarding the selected bound to another generic function.
It also checks explicit selection on a pipe's call.
`10_38_using_after_overload` covers a generic overload with only a named
proof. `10_39_using_partial` checks a returned callable, generic bytecode
branches and returns, and spawned calls. `10_40_using_qualified` selects a
named implementation and calls a generic function through a package
namespace. `10_41_using_implementation_prerequisite` checks that the generic
`Descending` implementation obtains its own ordinary `Ord` prerequisite.
Graal materializes generic named implementations when an explicit reference
requests them, using the prerequisites of that instantiation.
`10_42_using_generic_methods` exercises instance, static, safe and spawned
method calls, including a bound on the instance's methods block. Lexical
`using`, proofs for composite subjects, generic factory and partial-method
cases, and bounded struct capture remain open.

- **Parser**: `using` in `KEYWORDS`; an optional `using_clause` on call
  expressions (including trailing-lambda calls), same-line only; a
  `using_declaration` statement allowed where `import_statement` is. AST:
  `Using []ImplRef` on `FunctionCall`, a new `UsingDeclaration` node.
- **Checker** (`pkg/typechecker`): after callee and type arguments are fixed,
  enumerate the call's obligations and match listed impls (rules 3-7, 10);
  record the chosen impl per obligation on the call for the runtimes. Keep a
  scope table of designations consulted by implicit selection
  (`constraint_solver_impls.go`, `implementation_validation.go`, upcasts).
  The proof cache (`canonicalConstraintProofKey` in
  `constraint_proof_graph.go`) must include the active selection, since the
  same `(Point, Ord)` resolves differently in different scopes. Base
  interfaces already work (`derived_interface_impls.go`).
- **Go interpreters** (`pkg/interpreter`, tree-walker and bytecode): implicit
  dispatch today looks methods up by the runtime value's type
  (`resolveInterfaceMethod`, `findMethodCached`), not through passed
  dictionaries. Needed: per-frame bindings from the checker's per-call record
  for receivers typed by a type parameter; scope-aware lookup honouring
  designations (lookups already take an explicit environment/package); a
  captured-impl slot on struct values with declaration bounds; and `HashMap`
  host state that stores its key `Hash`/`Eq` at creation instead of resolving
  by key type, skipping `fastPrimitiveHashMapHash` when a non-kernel impl was
  captured. Bytecode inline caches must key on the selected impl.
- **Graal** (`pkg/graal`): types already carry implementation proofs
  (`valType.dictionaries` in `lower_types.go`, serialized as
  declaration-owned proof graphs in `polymorphic_dictionary.go`), and generic
  code is specialized per type plus proof. Named impl dictionaries exist but
  are excluded from implicit selection (graalvm-named-implementations.md);
  `using` substitutes them for an obligation, giving separate
  specializations (`sort` default vs `ByX`). Capture needs a runtime field on
  bounded struct values when the static type cannot pin the proof, and the
  hash bridges (`kernel_hash_bridges.go`) must take key `Hash`/`Eq` from the
  map rather than the static key type. Benchmark `HashMap` hot paths; keep
  a direct path when the captured proof is the kernel's.
- **Stdlib**: move `Ord` bounds onto `TreeSet`, `TreeMap`, `Heap` structs.
- **Fixtures**: per-call selection, capture across packages, designations
  hiding a kernel impl, and errors for rules 4, 5, 10 and designation ties.
