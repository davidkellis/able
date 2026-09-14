# Live Semantic String-from-Builtin Primitive Retained

Date: 2026-08-18

Decision: retain live semantic-runtime support for the language primitive
`__able_String_from_builtin/1`. The reserved builtin now borrows the bytes of
an immutable semantic String and creates one fresh native semantic Array whose
elements are direct immediate aux-6 `u8` cells. It performs no legacy runtime
boxing or interpreter crossing.

This is the v12 spec/typechecker primitive `String -> Array<u8>`. It is not an
application, stdlib-function, benchmark, named-container, or non-primitive
nominal rule. No compiler, stdlib, semantic ABI, legacy runtime, language,
dependency, or WASM change was required.

## Live rule

Exact reserved-name recognition dispatches `__able_String_from_builtin` to
the shared semantic String module. The operation:

- requires exactly one semantic String after recursively unwrapping a
  well-formed interface value;
- borrows the immutable initialized String record and reads its owned byte
  field directly;
- creates one immediate integer cell with `u8` aux 6 for every source byte;
- returns exactly one fresh mutable semantic Array per successful conversion;
- preserves empty, ASCII, embedded-NUL, multibyte, invalid-UTF-8, all 256 byte
  values, and a 100,000-byte input without revalidating UTF-8;
- isolates the source and sibling Arrays from caller-buffer and result
  mutation;
- rejects wrong arity/tag/layout, malformed or released Strings/interfaces,
  and interface cycles without allocating an output; and
- preserves collection, zero ordinary crossings, zero host crossings, and
  zero host-object retention.

Both String bridge recognitions are exact; similar names remain unsupported.
Legacy bytecode and compiled erased compatibility paths are unchanged. The
semantic-runtime dependency graph contains neither `pkg/interpreter` nor
`pkg/runtime`.

## Production-backed breadth evidence

The seven-application composed admission now leaves both String bridges live
and masks only pending `__able_char_from_codepoint/1`. It retains the general
frozen static-Array association and paired filesystem feature declarations.
All seven applications still prepare with seven exact Array associations.

Three repetitions reproduce the canonical 822-byte admission result at
SHA-256
`82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656`.
Thus the live forward bridge replaces its modeled stage without lowering the
authorized seven-family ceiling.

## Current live frontier

A second pre-start census removes the char mask and modeled static-Array
association while retaining only the paired filesystem feature declarations.
The live primitive frontier is now:

| Result | Applications | Count |
| --- | --- | ---: |
| Executor prepared | concurrent signal dispatch, concurrent stencil reduction, concurrent transform chain | 3 |
| Rejected on `__able_char_from_codepoint/1` | channel rollup, concurrent document pipeline, concurrent policy callbacks, sensor calibration | 4 |

The canonical 841-byte frontier repeats at SHA-256
`8e50dbb9d360c01060cd86fb12ba5f9130e18789627a2abfebda62a5834459ec`.
The filesystem adapters and full remaining dependency chain are not live, so
no prepared application was executed and this tranche makes no verifier-backed
application-performance claim.

## Verification and footprint

- The production-backed String contracts, exact recognition, checked call
  inventory, composed admission, and live frontier passed three times in
  22.367 test seconds and 22.99 command seconds at 196,336 KiB peak RSS. All
  repetitions reproduced both exact digests.
- Legacy String bridge behavior passed three times in 0.058 test seconds and
  0.78 command seconds at 227,108 KiB peak RSS.
- Compiler native/erased String carriers, unwrap normalization, UTF-8,
  canonical split, and fresh-Array guards passed in 6.325 test seconds and
  7.03 command seconds at 267,876 KiB peak RSS.
- Existing nominal/static-call fail-closed and eight-application inventory
  guards passed three times in 9.399 test seconds and 10.01 command seconds at
  197,372 KiB peak RSS.
- The governing semantic parity and zero-ordinary-crossing guard passed in
  20.433 test seconds and 21.04 command seconds at 192,180 KiB peak RSS.
- The full semantic-runtime package passed in 109.298 test seconds and 110.34
  command seconds at 205,724 KiB peak RSS. The full `cmd/able` package passed
  in 73.780 test seconds and 78.20 command seconds at 754,476 KiB peak RSS.
  No verification command swapped.
- The final 50,823,616-byte CLI built in 2.70 seconds at 423,908 KiB peak RSS
  and hashes to
  `d734b8c39f5a08782bba037f9548bef3e7fd17daaceaec40f6aad8bdded65c3b`.
  That is a 1,648-byte or 0.003243% increase from the prior live-bridge binary.
- Production and test files remain below 1,000 lines. All work used CPU 2,
  `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed `/var/tmp`; the exact
  disposable workspace was removed.

## Next recommendation

Implement the general primitive `__able_char_from_codepoint/1` operation in
the live semantic runtime.

Why: the two live String bridges already allow three unlike executors to
prepare, while the same primitive char bridge blocks the other four. Its
earlier feasibility model defines the required carrier and Unicode contract,
and the seven-stage composition authorizes the live sequence.

What it entails: add exact reserved-name recognition for the statically
declared `i32 -> char` path; recursively unwrap semantic interface values;
accept the declared `i32` and canonical widened immediate integer carriers;
return an immediate semantic char without heap allocation; reject negative
values, values above
`0x10FFFF`, surrogate code points, wrong widths/types, indirect integers,
malformed/released/cyclic interfaces, and wrong arity; prove zero heap output,
ordinary crossings, host crossings, and retained hosts; preserve legacy and
erased compatibility routes; then repeat the seven-program frontier and all
focused/broad guards.

Why it is important: canonical UTF-8 validation must turn decoded code points
into native semantic chars before four more input-dependent families can
prepare. Closing this primitive link advances the broad cohort without
boxing, heap ownership, interpreter crossings, or a String/container-specific
rule.
