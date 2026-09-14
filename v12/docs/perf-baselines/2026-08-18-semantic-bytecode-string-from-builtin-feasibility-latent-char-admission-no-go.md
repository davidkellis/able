# Semantic String-to-Byte-Array Feasibility Finds a Latent Char Admission No-Go

Date: 2026-08-18

Decision: do not authorize a live `__able_String_from_builtin/1` or
structured-filesystem implementation. The primitive bridge is semantically
feasible, but the composed filesystem-plus-String rule prepares only three of
seven unlike executors. The other four expose
`__able_char_from_codepoint/1` inside canonical UTF-8 validation, leaving the
cohort below the required six applications.

The admission-only recognizer, test-owned model, and inventory were removed.
This tranche retains no production or test code and changes no semantic ABI,
compiler, stdlib, legacy runtime, language, dependency, nominal rule,
benchmark rule, or WASM path.

## Exact primitive contract

The typechecker and kernel declare
`__able_String_from_builtin(String) -> Array u8`. The canonical Go
interpreter recursively unwraps interface values, reads the String's raw
bytes without validating UTF-8, creates one `u8` value per byte, and returns a
fresh mutable Array. The semantic form is narrower and more direct:

- the primitive input is a shared-heap semantic String, never a legacy
  nominal String representation;
- each byte becomes an immediate integer cell with `u8` aux `6`, so no byte
  object or runtime-value box is allocated; and
- the result is one native semantic Array allocation with an independent
  mutable identity.

The compiler already applies the equivalent carrier rule: statically typed
String conversion calls the native Go string-to-`[]uint8` helper, while an
erased/dynamic boundary retains the compatibility helper.

## Temporary ownership model

A 514-line test-owned model covered empty, ASCII, multi-byte Unicode, invalid
UTF-8, every byte value, and a 96 KiB String. It recursively unwrapped nested
semantic interface existentials and rejected wrong arity, wrong tags,
malformed layouts, stale identities, and interface cycles deterministically.

Every successful result contained only immediate `u8` cells. Repeated calls
returned different Array identities. Mutating one result changed neither the
immutable source String nor a sibling result, and mutating the caller's
original byte slice did not change the semantic String. The model used zero
ordinary interpreter crossings, zero host crossings, and zero host-registry
objects; all Strings, interfaces, definitions, and Arrays collected after the
last root closed.

## Composed corpus gate

The exact seven-row inventory composed the candidate with modeled
`fs_read_lines_prefix_text_fast` and `fs_split_lines_fast` support. Its
canonical 643-byte encoding repeated at SHA-256
`29a8206f152cd97d8f7849d463daa9d3ac505658f7ec1375b42b1d96439d712b`.

A temporary admission-only builtin recognition allowed executor preparation
to proceed past the String bridge without implementing execution. The next
layer repeated exactly three times:

| Result | Applications | Count |
| --- | --- | ---: |
| Executor prepared | concurrent signal dispatch, concurrent stencil reduction, concurrent transform chain | 3 |
| Rejected on `__able_char_from_codepoint/1` | channel rollup, concurrent document pipeline, concurrent policy callbacks, sensor calibration | 4 |

The blocked call is reached through `validated_bytes -> utf8_validate ->
utf8_decode`. This is another explicit primitive kernel bridge, not a
non-primitive nominal or named-container branch. Nevertheless, three prepared
applications do not satisfy the six-application authorization gate. No
modeled application was executed, so this record makes no verifier or
performance claim.

## Verification

- three focused model and composed-admission repetitions passed in 11.60
  seconds at 196,140 KiB peak RSS;
- canonical legacy String-from-builtin and metadata guards passed three times
  in 1.21 seconds at 230,776 KiB peak RSS;
- compiler native-carrier and erased-compatibility guards passed in 14.87
  seconds at 948,400 KiB peak RSS;
- the canonical `io.test.able` suite passed through the tree-walker in 0.65
  seconds and legacy bytecode in 0.52 seconds;
- after removing the recognizer and model, the governing four-program semantic
  parity and zero-ordinary-crossing guard passed in 20.637 seconds (21.25
  seconds command wall) at 197,544 KiB peak RSS;
- the final 50,810,824-byte CLI reproduces retained SHA-256
  `8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`,
  proving the temporary recognition is absent; and
- all work used CPU 15, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; the exact disposable build directory was removed.

## Why no code remains

Landing the String bridge now would increase modeled preparation from zero to
only three applications. It would not create the six-unlike-program cohort
required to validate the filesystem effect-result machinery or collect a
broad semantic profile frontier. Retaining the isolated model would also make
the forward plan look authorized when the corpus gate explicitly failed, so
the model and recognizer were removed after evidence capture.

## Next recommendation

Build a production-neutral semantic feasibility model for
`__able_char_from_codepoint/1`, composed with the filesystem pair and the
String-to-byte-Array model.

Why: three applications already prepare under the current composition, and
the same general primitive char bridge blocks the remaining four. If it is the
last shared pre-start dependency, the composed cohort reaches seven and
finally clears the six-application breadth gate.

What it entails: model recursively unwrapped `i32` input, the immediate
semantic char carrier, Unicode bounds, surrogate rejection, wrong-type and
arity diagnostics, and zero heap/host/interpreter ownership. Add a removable
admission-only recognition for both primitive bridges, then rerun all seven
programs three times. Authorize a live dependency sequence only if at least
six executors prepare; otherwise remove all temporary code and record the next
shared layer.

Why it is important: the semantic runtime must close the complete primitive
input-decoding chain before filesystem effects can select real applications.
This preserves native String, Array, integer, and char carriers without
boxing, legacy interpreter crossings, or benchmark/container special cases.
