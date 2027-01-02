# Functor, applicative and monad

The exercises of [Functor, Applicative, Monad](https://vitez.me/functor-applicative-monad)
by Mitchell Vitez, written in Able. Run them in this folder with `able run main.able`.
The expected result stands beside each example.

| File | Shows |
|---|---|
| `interfaces.able` | the three interfaces |
| `generic.able` | functions for every container: `sum_both`, `flatten`, `traverse`, `sequence` |
| `maybe.able`, `either.able` | a value that may be missing, with or without a reason |
| `lists.able` | `Array`, and `NonEmpty`, which always has a first element |
| `reader_writer_state.able` | a value that needs a setting, keeps a log, or changes a state |
| `io.able` | an action that is described first and runs later |

## Haskell and Able

| Haskell | Able |
|---|---|
| `class Functor f where` | `interface Functor A for F _ {` |
| `instance Functor Maybe where` | `impl Functor A for Maybe {` |
| `instance Functor (Either l) where` | `impl Functor A for Either L {` |
| `fmap f xs`, `f <$> xs` | `xs.fmap(f)` |
| `xs >>= f` | `xs.then(f)` |
| `fs <*> xs` | `xs.apply(fs)` |
| `pure 7 :: Maybe Int` | `Maybe.pure(7)` |
| `join xss` | `flatten(xss)` |
| `f :: Functor f => f Int -> f Int` | `fn f(x: F i32) -> F i32 where F: Functor` |
| `traverse f xs`, `sequence xs` | `xs.traverse(f)`, `sequence(xs)` |
| `do { a <- x; b <- y; pure (a + b) }` | `x.then { a => y.fmap { b => a + b } }` |

## What is different

- There is no `do` notation for monads: `then` blocks stand inside each other.
- A function type such as `R -> T` cannot implement these interfaces. `Reader`
  is a struct around a function and can.
- `?T` and `!T` cannot implement them either, since they have syntax of their own.
- `Just { value: 3 }` is a `Just i32`. Use `just(3)` where the methods of `Maybe`
  are wanted.

## Everyday Able

Most programs need none of this. `?T` takes the place of `Maybe`, `!T` that of
`Either`, and `!` after a call does what `>>=` does there: it goes on with the
value or returns the error.

```able
fn adult_age(text: String) -> !i32 {
  age := parse_i32(text)!
  if age < 18 { return Failure { message: "too young" } }
  age
}
```

Arrays have `map` and `flat_map`, and an action runs when it is called.
