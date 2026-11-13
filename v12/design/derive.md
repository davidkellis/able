# Deriving Eq, Hash and friends (proposal, needs approval)

Status: proposal, 2026-11-13. Nothing here is implemented.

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
| `Hash` | each field hashed in declaration order | member index, then the member's hash |
| `Clone` | each field cloned | the held value cloned |
| `Default` | each field's `Default` | not derivable (no obvious member) |
| `PartialOrd`, `Ord` | fields compared in declaration order | member order first, then the values |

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
