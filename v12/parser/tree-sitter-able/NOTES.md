# Able v12 Parsing Notes

This workspace tracks reference data pulled from `spec/full_spec_v12.md` while
the grammar comes together. Nothing here is authoritative; the spec remains the
source of truth.

## Reserved keywords

The spec (§2) reserves `fn`, `struct`, `union`, `interface`, `impl`, `derive`,
`methods`, `type`, `package`, `import`, `dynimport`, `using`, `extern`,
`prelude`, `private`, `Self`, `do`, `return`, `if`, `elsif`, `else`, `or`,
`while`, `for`, `in`, `match`, `case`, `as`, `breakpoint`, `break`, `raise`,
`rescue`, `ensure`, `rethrow`, `spawn`, `nil`, `void`, `true`, `false`.

`RESERVED_WORDS` in `grammar/helpers.js` rejects them as identifiers. Function,
member and package names use the smaller `callable_names` set, because the
stdlib defines methods such as `match`, `union`, `or` and `spawn`. `fn` is not
in the set because function types read it as a type name.

## Regenerating

`tree-sitter generate` with CLI 0.25.10 (`node_modules/tree-sitter-cli`)
reproduces `src/` byte for byte. Then put the SHA-256 of `src/parser.c`
followed by `src/scanner.c` (`cat src/parser.c src/scanner.c | sha256sum`) in
`v12/interpreters/go/pkg/parser/language/language.go`, so that Go relinks it.

## Line breaks

`src/scanner.c` decides what a line break means: a separator (`_newline`), or
nothing, when the next line goes on with an operator, `.`, `else` and so on; then
the `lineOp`/`lineKeyword` token takes the line break with it. It looks past
empty lines and comments. `_commented_line_break` skips a line break before
such a comment. Comments are hidden (`_comment`), so no mapping code meets them.

## Operator precedence (v12)

Pulled from §6.3.1. Highest precedence is listed first.

| Prec | Operators                                                                 | Notes                                |
|------|---------------------------------------------------------------------------|--------------------------------------|
| 15   | `.`                                                                        | Member access                        |
| 14   | `()`, `[]`, postfix `!`                                                   | Calls, indexing, error propagation   |
| 13   | `^`                                                                        | Exponentiation (right-associative)   |
| 12   | unary `-`, `!`, `.~`                                                      | Arithmetic / logical / bitwise NOT   |
| 11   | `*`, `/`, `//`, `%`, `/%`                                                 | Multiplicative                       |
| 10   | `+`, `-`                                                                  | Additive                             |
| 9    | `.<<`, `.>>`                                                              | Shifts                               |
| 8    | `.&`                                                                      | Bitwise AND                          |
| 7    | `.^`                                                                      | Bitwise XOR                          |
| 6    | `.|`                                                                      | Bitwise OR                           |
| 5.5  | `>`, `<`, `>=`, `<=`                                                      | Comparisons (non-associative)        |
| 5    | `==`, `!=`                                                                | Equality (non-associative)           |
| 4    | `&&`                                                                      | Logical AND                          |
| 3    | `||`                                                                      | Logical OR                           |
| 2    | `..`, `...`                                                               | Range constructors                   |
| 1    | `:=`, `=`, `+=`, `-=`, `*=`, `/=`, `.&=`, `.|=`, `.^=`, `.<<=`, `.>>=` | Assignment family (right-assoc)      |
| 0    | `\\|>`                                                                    | Pipe-forward                          |

Notes:
- Safe navigation (`?.`) is *not* part of v12; postpone until the v12 grammar.
- Equality/comparison operators are non-associative (no chaining without
  explicit parentheses).
- Pipe-forward is the only operator defined below assignment.

## Immediate parser TODOs

1. Confirm the v12 story for `type` aliases / module metadata before adding
   syntax; declaration generics + composite interfaces + host interop are now
   covered.
2. Thread placeholder tokens and enriched async/error nodes through the AST
   builders once the parser integration layer is in place.
3. Expand corpus coverage once grammar stabilises (declarations, async/error
   expressions, advanced patterns) and start mapping parser output to AST
   builders for integration tests.
