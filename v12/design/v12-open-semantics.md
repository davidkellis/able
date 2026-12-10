# Open v12 semantics

The owner approved the proposals for package headers, void in unions and the
Error interface, and arithmetic error fields on 2026-12-09; the spec now
states them (§4.1.7, §6.10, §11.3.2). The same day the owner approved the
propagation rules in §11.2.2: an omitted return type includes the failure
members of every `!` operand in the body (`main` keeps its omitted `void`),
and `!` at package level is a compile-time error.

## Float comparisons and hash keys

Sections 14.1.5 and 14.1.7 specify IEEE equality for floats, including unequal
NaNs and equal signed zeroes. Floats supply `PartialEq` and `PartialOrd`.
`HashMap` and `HashSet` require `Eq` and `Hash` on their keys.

```able
nan := 0.0 / 0.0
print(nan == nan)    ## false
print(0 == -0.0)    ## true
keys: HashMap f64 i32 := HashMap.new()    ## missing Eq and Hash
```

`14_02_hash_eq_float` checks the comparison rules and passed the asusrog sweep
and both Go fixture modes. `14_02_hash_map_key_bound_diag` separately checks the
key requirements. A wrapper that rejects NaN and normalizes signed zero can
provide `Eq` and `Hash` when a program needs floating-point keys. The current
spec covers both fixtures.

## Package headers inside `def`

Section 6.10 allows a relative header such as `package tools` within `def` and
describes dotted absolute headers conditionally. Section 13.2 allows one
segment in source headers. The parser accepts the relative form and rejects
the dotted form today.

```able
root := dyn.def_package("root")!
root.def("package tools\nfn version() -> i32 { 1 }")!  ## root.tools

tools := dyn.def_package("other.tools")!
tools.def("fn version() -> i32 { 2 }")!                 ## other.tools
```

Proposal for §6.10. A header within `def` or `eval` follows the single-segment
grammar of §13.2 and appends that segment to the package object's path. To
choose an absolute destination, obtain its package object by fully qualified
name. This preserves existing relative routing and gives an absolute path
through the dynamic API.

## Void in unions and the Error interface

Section 4.1 allows an expression to be discarded when the expected type is
`void`. Section 11.2.2 requires the enclosing return type to accept every
failure propagated by `!`. Sections 11.2.2 and 11.2.4 treat the actual `void`
value as successful completion.

```able
fn discard() -> void { 42 }
fn complete() -> !void { void }
fn ambiguous() -> (String | void) { 42 }
```

Proposal. Apply discard coercion when the expected type is plain `void`.
Inject values into a union only when they fit a member without that coercion.
The first two declarations above compile and the third requires an explicit
`void` expression or a value that fits `String`. A value that fits an ordinary
member keeps its value, including a returned Error in `!void`.

Also reserve both `nil` and `void` from implementations of `Error`. With
`impl Error for void`, the same `void` completion in the example would satisfy
the success branch and qualify for propagation or `or` handling as a failure.
With `impl Error for nil`, `nil` could flow from `!T` as an Error even where
the surrounding code relies on nil indicating absence. A named Error struct
can carry an empty payload while preserving both control meanings.

## Arithmetic error fields

The spec uses `message` field examples for `OverflowError` and
`ShiftOutOfRangeError`. The canonical stdlib declares `operation: String`
and `shift: i32` respectively. Both declarations provide `Error.message()`.

```able
case ShiftOutOfRangeError { shift } => print(shift)
case error: OverflowError => print(error.message())
```

Proposal. Specify the existing structured fields and document the message
through `Error.message()`. This keeps existing destructuring and gives callers
the operation or shift count in addition to the error message. The stdlib
declarations are unchanged.
