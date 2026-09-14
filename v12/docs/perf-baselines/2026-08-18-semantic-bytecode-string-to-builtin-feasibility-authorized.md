# Semantic String-to-Builtin Feasibility Authorizes the Native Input Sequence

Date: 2026-08-18

Decision: authorize the live semantic native-input dependency sequence. A
production-neutral model for primitive `__able_String_to_builtin/1`, composed
with the previously modeled filesystem pair, String-from-builtin, char, and
frozen static-Array association, prepares all seven unlike applications. This
clears the required six-application breadth gate.

This tranche retains two test-owned feasibility contracts and no production
path. It changes no semantic ABI, compiler, stdlib, legacy runtime, language,
dependency, nominal rule, benchmark rule, or WASM path. None of the seven
modeled applications was executed, so this record makes no verifier-backed
runtime or performance claim.

## Primitive carrier contract

The retained model accepts exactly one native semantic Array value. It:

- recursively unwraps well-formed semantic interface values while rejecting
  malformed, released, and cyclic graphs;
- requires the semantic Array layout and initialized direct immediate `u8`
  elements, rejecting other tags, integer widths, indirect integers, and
  payloads above 255;
- copies the byte sequence, validates UTF-8, and creates one fresh semantic
  String object per successful conversion;
- preserves empty, ASCII, embedded-NUL, multibyte, and large inputs;
- isolates the result from later Array mutation and gives repeated conversions
  distinct String identities;
- allocates no output on carrier or UTF-8 failure; and
- performs zero ordinary crossings, zero host crossings, and retains no host
  object.

The interface cases are compatibility guards. A live fast path remains
restricted to the statically declared primitive `Array<u8> -> String`
signature; it must not turn erased or dynamically typed integers into a new
implicit conversion route.

## Checked call inventory

Canonical `String.split` contains three `__able_String_to_builtin/1` call
sites at `text/string.able` lines 254, 285, and 295. The encoded flow image
retains one `Array<u8>` argument type and erases two arguments to `dynamic`.
For all three, the checked source assigns the argument from the unique local
`slice_bytes` function, whose explicit return type is `Array<u8>`; the
typechecker builtin signature returns `String`.

Each flow site has exactly one matching unselected whole-program builtin
record by caller, source, name, arity, flags, and target state. This is a
checked source contract for admission, not permission for a dynamic bridge.

## Composed breadth gate

The admission test composes:

- `fs_read_lines_prefix_text_fast`;
- `fs_split_lines_fast`;
- `__able_String_from_builtin/1`;
- `__able_char_from_codepoint/1`;
- the general frozen static-Array association; and
- `__able_String_to_builtin/1`.

The prior primitive bridges are masked only inside test-owned encoded function
images, and every static-Array association still satisfies the exact general
source/package/normalized-owner/name/arity/unique-member model. No admission
recognizer or dispatcher branch is present in production.

Every row receives seven canonical primitive/static Array associations. The
canonical 822-byte result repeated three times at SHA-256
`82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656`:

| Application | Unlike family | Prepared |
| --- | --- | ---: |
| channel rollup | channel-text-rollup | yes |
| concurrent document pipeline | document-record-pipeline | yes |
| concurrent policy callbacks | callable-policy-pipeline | yes |
| concurrent signal dispatch | signal-union-dispatch | yes |
| concurrent stencil reduction | numeric-stencil-reduction | yes |
| concurrent transform chain | callable-transform-chain | yes |
| sensor calibration | floating-record-calibration | yes |

The result is 7/7, above the 6/7 authorization gate. The gate authorizes
landing the general dependencies one at a time with their own correctness and
zero-crossing guards. Verifier-backed execution and repeated performance A/B
measurements remain mandatory after the complete live chain prepares.

## Retained evidence and verification

- The semantic model, exact call inventory, and seven-application admission
  passed three times in 11.491 test seconds and 12.10 command seconds at
  195,832 KiB peak RSS. All three admissions reproduced 7/7, 822 bytes, and
  the exact digest above.
- Legacy String bridge behavior passed three times in 0.054 test seconds and
  0.77 command seconds at 230,272 KiB peak RSS.
- Compiler native String carrier, UTF-8, canonical split, and fresh-Array
  guards passed in 6.159 test seconds and 6.87 command seconds at 348,760 KiB
  peak RSS.
- Existing nominal/static-call fail-closed and eight-application inventory
  guards passed three times in 9.052 test seconds and 9.64 command seconds at
  197,264 KiB peak RSS.
- The governing semantic parity and zero-ordinary-crossing guard passed in
  20.468 test seconds and 21.09 command seconds at 198,724 KiB peak RSS.
- The full semantic-runtime package passed in 216.566 test seconds. The full
  `cmd/able` package passed in 105.361 test seconds and 108.74 command seconds
  at 723,796 KiB peak RSS, with no swap.
- The final 50,810,824-byte CLI built in 1.79 seconds at 427,100 KiB peak RSS
  and reproduced retained SHA-256
  `8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`.
  The unchanged production dispatcher reproduced SHA-256
  `94d47bc99903e4dcf328894343ea78e08df6c9fe1bb398e0c152c519198273ac`.
- The retained model and admission files contain 454 and 462 lines,
  respectively. All work used CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and
  disk-backed `/var/tmp`; the exact disposable workspace was removed.

## Next recommendation

Implement the first live dependency as the general primitive
`__able_String_to_builtin/1` semantic-runtime operation.

Why: the retained model now defines its carrier, validation, ownership,
failure, lifecycle, and zero-crossing contract, and the full modeled chain has
cleared the breadth gate. Landing this bridge first is the smallest live step
that directly corresponds to the newly completed feasibility proof.

What it entails: add exact builtin recognition and dispatcher execution for
the statically declared `Array<u8> -> String` path; reuse the semantic Array
and String ownership primitives; preserve UTF-8 validation, fresh identity,
mutation isolation, deterministic graph failures, collection, and zero
ordinary/host crossings; keep erased/dynamic compatibility on its existing
route; run the focused, governing, compiler, legacy, and full package guards;
and confirm the seven-program composition still prepares. Do not add a
`String.split`, application, or non-primitive nominal rule.

Why it is important: this reverse primitive bridge is the last newly exposed
shared admission owner and is required to keep canonical split segments in
the semantic String/Array path. It is the first concrete live link toward the
broad native-input cohort that can support honest verifier-backed profiles.
