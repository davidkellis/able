# Semantic Char-From-Codepoint Feasibility Finds a Latent Array Constructor No-Go

Date: 2026-08-18

Decision: do not authorize live `__able_char_from_codepoint/1`,
`__able_String_from_builtin/1`, or structured-filesystem support. The primitive
char bridge is semantically feasible, but the complete composition prepares
only five of seven unlike executors. The other two next reject the canonical
`Array.new()` call in `String.split`, leaving the cohort below the required six
applications.

The admission-only recognizers and 472-line test-owned model were removed.
This tranche retains no production or test code and changes no semantic ABI,
compiler, stdlib, legacy runtime, language, dependency, nominal rule,
benchmark rule, or WASM path.

## Exact primitive contract

The typechecker and kernel declare
`__able_char_from_codepoint(i32) -> char`. The direct compiled path already
passes a native Go `int32` to a helper returning a native rune. The generated
erased compatibility helper recursively unwraps interface values, accepts an
integer that fits in 64 bits, enforces the Unicode range, rejects surrogate
halves, and returns a boxed legacy char only because that path is explicitly
erased.

The semantic form is narrower on output: a successful result is one immediate
cell with `TagKindChar`, aux zero, and the Unicode scalar in its payload. It
allocates no semantic object and retains no host or interpreter owner. The
model accepted the statically declared `i32` carrier and the widened immediate
integer carriers used by canonical UTF-8 decoding, after recursively unwrapping
semantic interface existentials.

## Temporary ownership model

The model covered NUL, ASCII, two- and three-byte boundaries, both sides of
the surrogate interval, a non-BMP scalar, `U+10FFFF`, and canonical widened
`u8` input. It rejected negative and above-range values, both surrogate
endpoints, wrong tags, wrong arity, and wide values that cannot use the direct
64-bit lane with deterministic diagnostics.

Nested semantic interfaces resolved to the same immediate char without
allocating. Malformed, released, and cyclic interface graphs failed closed and
repeated the same errors. The direct conversion measured zero Go allocations;
semantic heap and host counts did not grow; ordinary and host crossings stayed
zero; and definitions and interface values fully collected after the pinned
root closed.

## Composed corpus gate

The seven-row inventory composed admission-only support for:

- `fs_read_lines_prefix_text_fast`;
- `fs_split_lines_fast`;
- `__able_String_from_builtin/1`; and
- `__able_char_from_codepoint/1`.

Its canonical 887-byte encoding repeated at SHA-256
`ea44611525e5e034059bebb29ea083480d8b1fbca5e0e7ae05b9800138a564c3`.
The exact result repeated three times:

| Result | Applications | Count |
| --- | --- | ---: |
| Executor prepared | channel rollup, concurrent document pipeline, concurrent signal dispatch, concurrent stencil reduction, concurrent transform chain | 5 |
| Rejected on `String.split -> Array.new/0` | concurrent policy callbacks, sensor calibration | 2 |

The blocked source is canonical `text/string.able`: `String.split` initializes
its `Array String` result with `Array.new()`. This is a primitive/static-Array
constructor association issue, not authorization for an application,
`String.split`, or non-primitive named-container rule. No modeled application
was executed, so this record makes no verifier or performance claim.

## Verification

- three focused model and composed-admission repetitions passed in 13.90
  seconds at 270,572 KiB peak RSS;
- canonical legacy char-from-codepoint and builtin-metadata guards passed
  three times in 0.78 seconds at 230,164 KiB peak RSS;
- compiler direct-native, execution, local-shadowing, and static-kernel-call
  guards passed in 4.92 seconds at 326,584 KiB peak RSS;
- the canonical String split suite passed through the tree-walker in 0.59
  seconds at 134,412 KiB and legacy bytecode in 0.57 seconds at 125,520 KiB;
- after removing the recognizers and model, the governing four-program
  semantic parity and zero-ordinary-crossing guard passed in 20.565 seconds
  (21.19 seconds command wall) at 191,408 KiB peak RSS;
- the final 50,810,824-byte CLI reproduces retained SHA-256
  `8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`,
  proving the temporary recognition is absent; and
- all work used CPU 15, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; the exact disposable workspace was removed.

## Why no code remains

Five prepared applications do not satisfy the six-application breadth gate.
Landing any earlier dependency would therefore expose an incomplete native
input chain without authorizing broad semantic execution or profiles. Keeping
the test model would likewise imply an authorization that the composed corpus
did not grant, so both recognizers and the entire model were removed.

## Next recommendation

Build a production-neutral feasibility model for the general frozen static
Array constructor association behind `Array.new/0`, composed with the
filesystem, String, and char models.

Why: five unlike applications already prepare, and the same canonical
static-Array constructor call blocks the remaining two. If this association is
the final shared pre-start dependency, the complete cohort reaches seven and
clears the six-application breadth gate.

What it entails: inventory the typed `Array String` receiver, the stdlib
`Array T` alias/re-export of kernel `Array`, generic argument substitution,
the exact `new/0` method identity, static shadowing and ambiguity failures, and
the existing `__able_array_new` native carrier result. Build only a test-owned
association model, add removable admission support for the prior primitive
bridges, and rerun all seven applications three times. Do not add a
`String.split` rule or any non-primitive named-container rule.

Why it is important: the semantic runtime cannot profile a broad,
input-dependent cohort until canonical Array construction remains on the same
native String/Array/integer/char path. Resolving this through frozen general
static-call identity preserves native carriers and zero interpreter crossings
while testing the last currently shared admission layer.
