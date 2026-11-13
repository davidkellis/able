# Deriving Eq, Hash and friends (proposal, needs approval)

Status: option A chosen 2026-11-13; spec text below awaits approval. Nothing
here is implemented.

## Why

Since 2026-11-13 a struct has `==` only through an `impl` (spec 14.1.5).
Writing one by hand for every record is boilerplate:

```able
struct Point { x: i64, y: i64 }

impl Eq for Point {
  fn eq(self: Self, other: Self) -> bool { self.x == other.x && self.y == other.y }
}
impl Hash for Point {
  fn hash(self: Self, hasher: Hasher) -> void { self.x.hash(hasher); self.y.hash(hasher) }
}
```

The goal is to ask for the obvious implementation in one line, while it
stays something you choose (content equality is never automatic).

## What gets derived

| Interface | Struct | Union |
| :-- | :-- | :-- |
| `PartialEq`, `Eq` | every field equal | same member, and that member's values equal |
| `Hash` | each field hashed in declaration order | the member's hash (members with equal values are the same member) |
| `Clone` | each field cloned | the held value cloned |
| `Default` | each field's `Default` | not derivable (no obvious member) |
| `PartialOrd`, `Ord` | fields compared in declaration order | not derivable (§4.6.1: member order has no meaning) |

Each field (or union member) must implement the interface; otherwise it is a
compile error naming the field: `cannot derive Eq for Point: field 'pos' of
type Vec2 does not implement Eq`. A derived `Eq` and `Hash` agree, as the Eq
contract requires. `Display` is not derivable: `print` already shows
`Point { x: 1, y: 2 }` for any struct.

Generic types get bounds automatically: deriving `Eq` for `Pair A B` produces
`impl Eq for Pair A B where A: Eq, B: Eq`.

## Syntax: three options

**A. A `derive` clause on the definition (like Rust's `#[derive]`).**

```able
struct Point derive Eq, Hash { x: i64, y: i64 }
struct Pair A B derive Eq { first: A, second: B }       ## bounds inferred
union Shape derive Eq = Circle | Square
```

Visible where the type is defined; bounds are inferred; new syntax.

**B. An empty `impl` asks for the derived one (like Swift's synthesized
conformances).**

```able
struct Point { x: i64, y: i64 }
impl Eq for Point {}
impl Hash for Point {}
impl Eq for Pair A B where A: Eq, B: Eq {}               ## bounds written out
```

No new syntax: an `impl` of a derivable interface that writes none of its
methods gets the derived ones. Bounds for generic types must be written. An
empty `impl` that was meant to be filled in silently gets the derived version.

**C. A standalone `derive` declaration.**

```able
struct Point { x: i64, y: i64 }
derive Eq, Hash for Point
derive Eq for Pair A B                                   ## bounds inferred
```

Works the same for structs and unions and keeps definitions short; must be in
the type's own package. New syntax, but simpler grammar than A (one statement
form instead of a clause in struct and union definitions).

## Recommendation

**A.** It puts the decision on the type's definition, where readers look,
infers the bounds for generic types, and cannot be confused with a forgotten
implementation (B's risk). C is a close second if you prefer definitions to
stay untouched.

Shared rules for any option:
- Writing an explicit `impl` and deriving the same interface for the same
  type is a compile error (one implementation per interface and type).
- Deriving is only allowed in the package that defines the type.
- Derived implementations are ordinary implementations: visible to generic
  code, to `HashMap` keys, and to dynamic code.

## Proposed spec text (option A)

New section §10.2.6 "Derived Implementations", and a `[derive ...]` slot in the
struct (§4.5.1–4.5.3) and union (§4.6.1) declaration syntax:

```able
struct Identifier [GenericParamList] [derive InterfaceList] [where <ConstraintList>] { ... }
union Identifier [GenericParamList] [derive InterfaceList] = Variant1 | ... | VariantN
```

> #### 10.2.6. Derived Implementations
>
> A struct or union declaration may name kernel interfaces after `derive`;
> each one gets the implementation defined below, as if written as an
> ordinary `impl` in the declaring package. `derive` is recognized only in
> this position; elsewhere it is an ordinary identifier.
>
> ```able
> struct Point derive Eq, Hash { x: i64, y: i64 }
> struct Pair A B derive Eq { first: A, second: B }
> union Shape derive Eq = Circle | Square
> ```
>
> Derivable interfaces and their implementations:
>
> - `PartialEq`, `Eq`: structs compare field by field in declaration order
>   (`&&`, stopping at the first unequal field); positional fields by
>   position; singleton structs are always equal to themselves. Union values
>   are equal when they hold the same member and those values are equal.
> - `Hash`: each field's `hash` in declaration order; for a union, the held
>   member's `hash`.
> - `Clone`: a new value whose fields are the fields' `clone()`; for a union,
>   the held value's `clone()`.
> - `Default`: structs only; each field's `Default.default()`.
> - `PartialOrd`, `Ord`: structs only; fields compared in declaration order,
>   the first non-`Equal` result deciding.
>
> Rules:
>
> 1. Every field (or union member) must implement the derived interface for
>    the type's parameters, or it is a compile-time error naming the field:
>    `cannot derive Eq for Line: field 'start' of type Vec2 does not
>    implement Eq`.
> 2. For a generic type, each derived implementation is constrained by the
>    same interface on every type parameter used in a field (`Pair A B derive
>    Eq` gives `impl Eq for Pair A B where A: Eq, B: Eq`).
> 3. Deriving `Eq` also derives `PartialEq`, and `Ord` also `PartialOrd`,
>    unless the declaration names them itself.
> 4. A derived implementation and an explicit `impl` of the same interface for
>    the same type is a compile-time error.
> 5. Only the interfaces listed above are derivable; naming another one is a
>    compile-time error.
> 6. Derived implementations are ordinary implementations: generic code,
>    `HashMap` keys, `==`, ordering operators and dynamic code use them.
