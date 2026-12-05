# Derived implementations (`derive`): proposal

Status: approved 2026-12-04 and written into the spec (§10.2.6). The shared
expansion pass supplies implementation methods to both Go interpreters and
Graal. This note replaces the 2026-11-13 comparison of syntaxes.

The parser corpus and four shared fixtures cover the recipes, a cross-package
alias, dynamic definition and a missing field implementation. All four passed
in Graal and both Go modes. The full asusrog gate passed at Able `124da6f4`
and stdlib `207e095`. Graal still needs
structural union equality dispatch in the HashMap key bridge. The named union
fixtures exercise the derived dictionaries directly.

Companion note: [impl-selection.md](impl-selection.md) (choosing a named impl
for generic code). The two are independent, but a named derive is most useful
together with it.

Notation: "Current spec:" quotes `spec/full_spec_v12.md` as it is today.
"Proposed:" is new text. Everything else is discussion.

## Why

Since 2026-11-13 a struct has `==` only through an `impl` (§14.1.5). Writing
the obvious one by hand for every record is boilerplate:

```able
struct Point { x: i64, y: i64 }

impl Eq for Point {
  fn eq(self: Self, other: Self) -> bool { self.x == other.x && self.y == other.y }
}
impl Hash for Point {
  fn hash(self: Self, hasher: Hasher) -> void { self.x.hash(hasher); self.y.hash(hasher) }
}
```

With this proposal those eight lines become one, and equality still has to be
asked for (it is never automatic for structs):

```able
derive Eq, Hash for Point
```

## Proposal

A `derive` declaration is an `impl` whose methods the compiler writes. It is
written where an `impl` could be written, it can be named and made `private`
like an `impl`, and once declared it is an ordinary implementation: imports,
coherence, specificity, method calls, generic code, `HashMap` keys and dynamic
code treat it exactly like the hand-written `impl` it stands for.

```able
struct Point { x: i64, y: i64 }
derive Eq, Hash for Point            ## two unnamed impls: Eq (and PartialEq), Hash

struct Pair A B { first: A, second: B }
derive Eq for Pair A B               ## impl Eq for Pair A B where A: Eq, B: Eq

private derive Clone for Point       ## visible only in this package

ByX = derive Ord for Point           ## a named impl, used only when selected
ByX.cmp(p, q)                        ## explicit call, as for any named impl (§10.3.3)

union Shape = Circle | Square
derive Hash for Shape                ## Shape already has Eq when Circle and Square do
```

It can be declared in another package than the type, exactly as an `impl` can
(no orphan rule, §13.5), as long as that package can name the type:

```able
package reports
import geo.{Point}
derive Ord for Point                 ## reports' own ordering of geo's Point
```

What gets written for each interface (the "recipe"):

| Interface | Struct | Union |
| :-- | :-- | :-- |
| `PartialEq`, `Eq` | every field equal, in declaration order | built in already (§14.1.5); see Rules 8 |
| `Hash` | each field hashed in declaration order | the held member's hash |
| `Clone` | a new struct of the fields' clones | the held value's clone |
| `Default` | each field's `Default.default()` | not derivable (no obvious member) |
| `PartialOrd`, `Ord` | fields compared in declaration order | not derivable (§4.6.1: member order has no meaning) |

`Display` is not derivable: `print` already shows `Point { x: 1, y: 2 }` for
any struct.

As plain code, `derive Eq, Hash, Ord for Point` is exactly:

```able
impl Eq for Point {
  fn eq(self: Self, other: Self) -> bool { self.x == other.x && self.y == other.y }
}
impl Hash for Point {
  fn hash(self: Self, hasher: Hasher) -> void { self.x.hash(hasher); self.y.hash(hasher) }
}
impl Ord for Point {
  fn partial_cmp(self: Self, other: Self) -> Ordering { self.cmp(other) }
  fn cmp(self: Self, other: Self) -> Ordering {
    self.x.cmp(other.x) match {
      case Equal => self.y.cmp(other.y),
      case result => result
    }
  }
}
```

(The real expansion calls through the interfaces, `Hash.hash(self.x, hasher)`,
so a local function named `hash` cannot capture it; see Implementation.)

## Rules

1. **Form.** `[ImplName =] [private] derive InterfaceList for Target [where
   Constraints]`, at the top level of a package (where `impl` may appear).
   `InterfaceList` is one or more interface names separated by commas.
2. **Same as `impl`.** A derive declares, for each listed interface, the
   implementation `[ImplName =] [private] impl Interface for Target [where ...]`
   with the recipe above as its body. Every `impl` rule applies unchanged:
   naming (§10.2.1), visibility and export (§13.5), import-scoped resolution,
   unnamed coherence, specificity (§10.2.5), no orphan restriction, and
   dictionary capture by interface values (§10.3.4).
3. **Named derives take one interface.** `ByX = derive Ord for Point` is valid;
   `ByX = derive Ord, Hash for Point` is a compile-time error (one name would
   denote two implementations).
4. **Allowed where the hand-written impl would compile.** The target must be a
   struct or union type (after alias expansion, §4.7) that is visible at the
   declaration, and the interface must be visible. Able has no private fields
   (§4.5), so a visible struct's fields are always accessible. Deriving for a
   primitive, `Array`, an interface type, a type parameter, or an inline union
   (`i32 | String`) is a compile-time error: `derive needs a struct or union
   type: Array i64`.
5. **Every field must implement the interface**, using the implementations in
   scope at the derive declaration (the same ones a hand-written body there
   would use). Otherwise: `cannot derive Eq for Line: field 'start' of type
   Vec2 does not implement Eq`.
6. **Bounds for generic targets.** Free type names in `Target` become the
   impl's generic parameters, as for `impl` (§7.1.5). Each parameter used in a
   field type gets the derived interface as a bound (`derive Eq for Pair A B`
   gives `where A: Eq, B: Eq`). A parameter used in no field (a phantom tag)
   gets no bound. An explicit `where` clause replaces the inferred bounds
   (see open question 3).
7. **Base interfaces.** Deriving `Eq` also gives `PartialEq Self`, and `Ord`
   also gives `PartialOrd Self`, through the one derived impl: its `eq`
   serves both, and the derived `Ord` impl writes `partial_cmp` as well as
   `cmp`. This is how a hand-written `impl Eq for R` already behaves in the
   checker (it makes `R` a `PartialEq R`). Listing both (`derive PartialEq,
   Eq`) is the same as listing `Eq`. If the package already declares an
   unnamed `PartialEq`/`PartialOrd` impl for the target by hand, it is kept
   and the derived `Eq`/`Ord` impl does not replace it.
8. **Built-in equality is not re-derived.** Unions already compare when all
   members do, and singleton structs already have `Eq` and `Hash` (§14.1.5).
   An unnamed `derive PartialEq`/`Eq` for a union, or `derive PartialEq`/`Eq`/
   `Hash` for a singleton struct, is a compile-time error (`Shape already
   implements Eq (§14.1.5); remove 'Eq' from this derive`). A named derive of
   these is allowed (it can differ: the members' impls are chosen in the
   deriving scope).
9. **Duplicates.** A derived impl and a hand-written impl of the same
   interface for the same target are two impls and follow the ordinary rules:
   two unnamed ones in one scope violate unnamed coherence (§13.5), exactly
   as two hand-written ones do.
10. **Only the listed interfaces are derivable.** `derive Display for Point`
    is a compile-time error: `Display is not derivable (derivable: PartialEq,
    Eq, Hash, Clone, Default, PartialOrd, Ord)`.
11. **Recipes.** Field order is declaration order; positional fields by
    position. `eq` uses `&&` and stops at the first unequal field. `cmp` and
    `partial_cmp` return the first result that is not `Equal`. A struct with
    no fields: `eq` is `true`, `cmp` is `Equal`, `hash` writes nothing,
    `clone`/`default` return a new empty struct. A union's `hash` and `clone`
    dispatch on the held member. A derived `Eq` and `Hash` agree whenever the
    fields' own `Eq` and `Hash` agree, as the `Eq` contract requires.
12. **Recursive types** work through the existing anchored proof rule
    (§10.1.3): `struct Node { value: i64, next: ?Node }` with `derive Eq for
    Node` needs `?Node: Eq`, which closes on the impl being declared. A cyclic
    value graph loops forever in a derived `eq`, as in a hand-written one;
    `same(a, b)` short-circuits only identical operands (§14.1.5).

## Proposed spec text (by section)

**§2 Lexical Structure, Keywords.** Current spec: "Reserved words that cannot
be used as identifiers: `fn`, `struct`, `union`, `interface`, `impl`,
`methods`, ..." Proposed: add `derive` after `impl`. (No Able source uses
`derive` as an identifier; see the reconciliation table.)

**§10.2.1 Implementation Declaration.** After the first paragraph ("`impl` may
be declared `private` to restrict visibility to the defining package."),
proposed: "An implementation may also be declared with `derive` (§10.2.6); the
compiler then writes its body."

**New §10.2.6 Derived Implementations** (proposed, whole section):

> A `derive` declaration declares implementations whose method bodies the
> compiler writes.
>
> ```able
> [ImplName =] [private] derive Interface1, Interface2, ... for Target [where <ConstraintList>]
> ```
>
> ```able
> derive Eq, Hash for Point
> derive Eq for Pair A B                ## impl Eq for Pair A B where A: Eq, B: Eq
> ByX = derive Ord for Point            ## named: used only when selected
> ```
>
> For each listed interface it declares
> `[ImplName =] [private] impl Interface for Target [where ...]` with the body
> defined below. That implementation is an ordinary implementation: every rule
> of §10.2, §10.3 and §13.5 applies to it unchanged, and it may appear
> wherever the equivalent `impl` may.
>
> - `Target` must be a struct or union type after alias expansion, visible at
>   the declaration. Free type names in `Target` become generic parameters as
>   in an `impl`.
> - A named derive lists exactly one interface.
> - Without a `where` clause, each type parameter that occurs in a field (or
>   union member) type is constrained by the derived interface. A `where`
>   clause replaces these inferred constraints.
> - Every field (or member) type must implement the interface with the
>   implementations in scope at the declaration, or it is a compile-time
>   error naming the field.
> - Derivable interfaces and bodies (fields in declaration order; positional
>   fields by position):
>   - `PartialEq`, `Eq` (structs): `true` when every field is equal, checked
>     with `&&` in order. Deriving `Eq` also implements `PartialEq Self`;
>     listing both is the same as listing `Eq`.
>   - `Hash`: each field's `hash` in order; for a union, the held member's.
>   - `Clone`: a new struct of the fields' `clone()`; for a union, the held
>     value's `clone()`.
>   - `Default` (structs only): each field's `Default.default()`.
>   - `PartialOrd`, `Ord` (structs only): the first field comparison that is
>     not `Equal`, or `Equal`. Deriving `Ord` also implements
>     `PartialOrd Self`.
> - Unions and singleton structs already implement equality (§14.1.5): an
>   unnamed derive of `PartialEq` or `Eq` for a union, or of `PartialEq`,
>   `Eq` or `Hash` for a singleton struct, is a compile-time error.
> - Any other interface is not derivable; naming one is a compile-time error.

**§13.5 Implementations Visibility.** Current spec: "`impl` is a top-level
definition and follows the same visibility rules as other top-level items."
Proposed: "`impl` and `derive` (§10.2.6) are top-level definitions and follow
the same visibility rules as other top-level items." (`private derive ...` is
covered by the existing `private impl` bullet once this sentence names it.)

**§14.1.5 Comparison & Hashing.** Current spec: "Other structs (including
positional structs) and other user-defined types have `==` only through an
`impl` of `PartialEq` or `Eq`." Proposed: "... only through an implementation
of `PartialEq` or `Eq`, written by hand or derived (§10.2.6):
`derive Eq, Hash for Point`."

**§14.1.7 Clone, Default.** After "`Default` provides fallback initialization
(`fn default() -> Self`)." proposed: "Structs may derive `Clone` and `Default`,
and unions `Clone` (§10.2.6)."

**§6.10 Package Objects and Definition.** Current spec: "Valid constructs:
interfaces, impls, package-level functions, structs, unions, methods."
Proposed: "Valid constructs: interfaces, impls (including `derive`),
package-level functions, structs, unions, methods." In dynamic code the
field checks of §10.2.6 run when `def` evaluates the declaration and fail as
an `Error` from `def`.

**Table of contents.** Add "10.2.6. Derived Implementations". (The TOC's
§10.2/§10.3 numbering is already stale and should be regenerated.)

No change: §4.5 and §4.6 (definitions keep their syntax), §7, §9.4, §10.2.5,
§10.3.

## Reconciliation

| Spec part | Result |
| :-- | :-- |
| §2 keywords | `derive` must be reserved. Code uses as an identifier: 0 in able-stdlib/src, 0 in v12/kernel/src, 0 in v12/fixtures, 0 in v12/examples (no occurrences at all, comments included). The tree-sitter `KEYWORDS` list gains it. |
| §3 blocks | A derive has no body; nothing new. |
| §4.5 struct fields | No field visibility exists (fields are always accessible), so "the deriving package can access every field" reduces to "the struct is visible there". No syntax change to struct definitions. |
| §4.5.1 singleton structs | Already `Eq` + `Hash` (§14.1.5): rule 8 forbids an unnamed re-derive. `Clone`/`Default` derive normally. |
| §4.6 unions | Member order is not meaningful, so `PartialOrd`/`Ord` are not derivable; no default member, so `Default` is not. Unions already have equality (§14.1.5), conflict resolved by rule 8. `Hash` and `Clone` derive. |
| §4.7 aliases | `derive Eq for UserID` derives for the canonical type; an alias of a primitive is rejected by rule 4. Coherence through aliases (§4.7.2) applies unchanged. |
| §6.10 dynamic code | `p.def("derive Eq for Point")` defines impls as `impl` does; one word added to the construct list. |
| §7.1.5 implicit generics | `derive Eq for Pair A B` uses the same free-name rule as `impl Eq for Array T`. |
| §7 constraints | Inferred bounds per rule 6; explicit `where` replaces them. |
| §9.4 method resolution, UFCS | Unchanged: derived methods are interface methods of an ordinary impl. |
| §10.1.3 recursive proofs | Recursive types close on the impl being declared (rule 12). |
| §10.2.1 syntax, naming | Mirrors `[ImplName =] [private] impl` (the grammar already places `private` after `Name =`). One interface per named derive. |
| §10.2.5 specificity | Unchanged; a derived impl has the target it is written for, so `derive Eq for Pair A B` loses to a hand-written `impl Eq for Pair i64 i64`. |
| §10.3.3 named impls | `ByX = derive Ord for Point` is called as `ByX.cmp(p, q)`. Using it in generic code needs impl-selection.md. |
| §10.3.4 interface values | Capture the derived impl like any other. |
| §13.4 imports, re-exports | Unchanged. A derive in a re-exporting package extends the original type (§13.4 "Method or `impl` blocks declared for a re-exported struct..."). |
| §13.5 visibility, coherence, orphans | Unchanged rules; one sentence names `derive`. Two unnamed `derive Eq for Point` in packages both imported by a third package conflict there, as two `impl`s do. |
| §14.1.5 Eq/Hash contracts | A derived `Eq`/`Hash` pair agrees when the fields' pairs agree. Base-interface rule (rule 7) matches the checker's behaviour for `impl Eq for R`. |
| §14.1.7 primitives | Derive targets are never primitives, so "cannot be redefined" is untouched. |
| Kernel/stdlib collections | No API change. Stdlib can replace hand-written field-wise impls later (none required now). |

### Conflicts found and resolutions

1. **Unions already have `==`** (§14.1.5: "A union whose members all implement
   `PartialEq` implements it too"); the old note listed union `Eq` as
   derivable, which would declare a second unnamed impl. Resolved by rule 8:
   unnamed re-derive is an error, named is allowed.
2. **Singleton structs already have `Eq` and `Hash`** (§14.1.5). Same rule.
3. **Base interfaces are implemented by one impl.** The spec never states that
   `impl Eq for R` also makes `R` a `PartialEq R`, but the checker
   (`typechecker/derived_interface_impls.go`) and the stdlib (`impl Ord for
   Ratio` writes `partial_cmp`) rely on it. Rule 7 follows that behaviour; the
   general sentence is proposed in impl-selection.md (§10.2.2), because named
   selection depends on it too. Without it, "deriving Eq also derives
   PartialEq" would need two impls, and a named derive would need two names.
4. **The old note required the type's own package** ("Deriving is only allowed
   in the package that defines the type"). That contradicts §13.5's "no orphan
   restriction" for `impl`. Dropped, per the owner's decision.
5. **`nil` has no `Hash`** (§14.1.7), so `derive Hash for Maybe T` with
   `union Maybe T = nil | T` fails rule 5. See open question 4.

## Open questions

**1. Should `derive` be a reserved word or contextual?**

```able
derive := 3            ## legal today; an error if `derive` is reserved
```

Recommendation: reserve it. Nothing uses it, every other declaration keyword
(`impl`, `methods`, `extern`, `prelude`) is reserved, and a contextual keyword
at statement start would make `derive Eq for Point` parse differently from an
expression statement only by lookahead.

**2. Should a derive be allowed inside a function body?**

```able
fn main() -> void {
  derive Eq for Point     ## local impl?
}
```

Recommendation: no. `impl` is a top-level definition (§13.5), and rule 2 says a
derive is allowed exactly where an `impl` is.

**3. Inferred bounds versus an explicit `where`.**

```able
struct Keyed K V { key: K, cache: HashMap K V }
derive Eq for Keyed K V                     ## infers K: Eq, V: Eq
derive Eq for Keyed K V where V: Eq         ## K is already Hash + Eq via HashMap
```

Recommendation: an explicit `where` replaces the inferred bounds entirely (no
merging), and rule 5 still checks every field under it. Simple to explain,
and it is the escape hatch when the inferred bounds are too strong.

**4. `nil` members and `Hash`.**

```able
union Maybe T = nil | T
derive Hash for Maybe T      ## nil does not implement Hash (§14.1.7)
```

Recommendation: let a derived union `Hash` write one fixed byte for a `nil`
member instead of requiring `nil: Hash`. Union equality already treats two
`nil`s as equal (§14.1.5), so this keeps `Eq` and `Hash` in agreement. The
alternative, giving `nil` a kernel `Hash` impl, changes §14.1.7 for everyone.

**5. Should `derive Debug`-style display come later?**

```able
derive Display for Point     ## error today
```

Recommendation: keep it out (owner's decision). `print` already formats any
struct; a format choice belongs in a hand-written impl.

## Implementation impact

- **Parser** (`v12/parser/tree-sitter-able`): add `derive` to `KEYWORDS`
  (`grammar/helpers.js`); add `derive_definition` (`optional("private")`,
  `"derive"`, interface list, `"for"`, type, optional where) and a named form
  beside `named_implementation_definition`. Regenerate the parser.
- **AST** (`pkg/ast`): reuse `ImplementationDefinition` with a `Derived` flag
  and no `Definitions`, one node per listed interface, so every later stage
  sees an impl. The parser-to-AST step splits `derive Eq, Hash` into two
  nodes and rejects a named multi-interface derive.
- **Expansion pass** (new, shared): after declarations are collected and
  before checking bodies, write the method bodies as AST using fully
  qualified calls (`PartialEq.eq(self.x, other.x)`, `Hash.hash(self.x,
  hasher)`, a `match` over members for unions). One Go pass serves the
  checker, both Go interpreters and the Graal compiler, which all consume
  the Go AST, so no runtime needs derive-specific code.
- **Checker** (`pkg/typechecker`): target kind checks (rule 4), inferred
  bounds (rule 6), per-field obligations with field-naming diagnostics (rule
  5), rules 3, 8 and 10. Coherence and specificity need no change.
- **Interpreters** (`pkg/interpreter`, tree-walker and bytecode): nothing
  beyond the expansion pass; `dyn` `def` runs the same pass on dynamic
  source.
- **Graal** (`pkg/graal`): nothing beyond the expansion pass; derived impls
  lower and specialize like hand-written ones.
- **Fixtures**: a shared exec fixture per recipe (struct, positional, generic
  with inferred bounds, union `Hash`/`Clone`, named derive with explicit call,
  derive in a non-owning package) and error fixtures for rules 3, 4, 5, 8, 10.
