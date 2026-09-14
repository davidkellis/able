# Live Semantic Char-From-Codepoint Primitive Retained

Date: 2026-08-18

Decision: retain live semantic-runtime support for the language primitive
`__able_char_from_codepoint/1`. Exact reserved-name dispatch now converts a
recognized direct immediate integer carrier to an immediate native semantic
char after enforcing Unicode scalar semantics. The successful direct path
allocates neither a Go object nor a semantic object and crosses neither the
legacy interpreter nor a host boundary.

This is the v12 spec/typechecker primitive `i32 -> char`. Its widened immediate
input acceptance covers the canonical `u8` carrier passed by ASCII UTF-8
decoding and the other recognized direct integer carriers up to 64 bits. It is
not an application, stdlib function, String method, benchmark rule, named
container rule, or non-primitive nominal lowering rule. No compiler, stdlib,
semantic ABI, legacy runtime, language, dependency, or WASM change was needed.

## Live rule

The operation:

- requires exactly one recursively unwrapped semantic integer value;
- accepts recognized signed and unsigned direct immediate integer carriers up
  to 64 bits, including declared/default `i32` and widened `u8`;
- interprets signed widths before applying the scalar bounds;
- accepts NUL, ASCII, multibyte boundaries, non-BMP values, and `U+10FFFF`;
- rejects negative values, values above `0x10FFFF`, the complete surrogate
  range, unknown aux values, 128-bit or indirect/wide carriers, and wrong
  arity/type without allocating an output;
- returns exactly one immediate `TagKindChar` cell with aux zero and the scalar
  payload;
- recursively resolves nested interface existentials and rejects malformed,
  released, or cyclic interface graphs deterministically; and
- preserves complete collection, zero ordinary crossings, zero host crossings,
  and zero retained hosts.

The shared String-interface unwrap helper was generalized to primitive bridges;
both live String operations retain their prior behavior and tests. Exact
recognition rejects similar char and String names. Legacy bytecode and compiled
native/erased compatibility paths remain unchanged. The semantic-runtime
dependency graph contains neither `pkg/interpreter` nor `pkg/runtime`.

## Production-backed breadth evidence

The seven-application composed admission leaves all three primitive bridges
live and applies only the retained test-owned general frozen static-Array
association model plus paired filesystem feature declarations. No pending
primitive is masked. All seven applications prepare with seven exact Array
associations apiece.

Three repetitions enforce and reproduce the canonical 822-byte admission
result at SHA-256
`82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656`.
The live char operation therefore replaces its modeled stage without reducing
the authorized seven-family ceiling.

## Current live frontier

A second pre-start census removes the modeled static-Array association while
retaining the live primitive bridges and paired filesystem feature
declarations:

| Result | Applications | Count |
| --- | --- | ---: |
| Executor prepared | channel rollup, concurrent document pipeline, concurrent signal dispatch, concurrent stencil reduction, concurrent transform chain | 5 |
| Rejected on general `Array.new/0` static association | concurrent policy callbacks, sensor calibration | 2 |

The exact 755-byte frontier repeats at SHA-256
`db6a68df65ba7b3e1d10cee86ae8373b03f5e1edbb727f1d7170a64b77fd16e5`.
The filesystem adapters and full remaining dependency chain are not live. No
application was executed, so this tranche makes no verifier-backed application
performance claim.

## Verification and footprint

- Production char/String contracts, exact recognition, checked bridge
  inventory, composed admission, and live frontier passed three times in
  21.490 test seconds and 25.56 command seconds at 291,796 KiB peak RSS. Both
  digests are now assertions, so all repetitions proved the exact inventories.
- Canonical legacy char behavior and builtin metadata passed three times in
  0.051 test seconds and 0.75 command seconds at 229,908 KiB peak RSS.
- Compiler direct-native, local-shadow, native execution, erased compatibility,
  String bridge, UTF-8, and canonical split guards passed in 19.696 test
  seconds and 20.38 command seconds at 892,628 KiB peak RSS.
- Existing static-call and nominal fail-closed guards passed three times in
  28.501 test seconds and 29.12 command seconds at 196,608 KiB peak RSS.
- Governing semantic parity and zero-ordinary-crossing verification passed in
  20.672 test seconds and 21.29 command seconds at 198,396 KiB peak RSS.
- The full semantic-runtime package passed in 129.348 test seconds and 129.94
  command seconds at 197,660 KiB peak RSS. The full `cmd/able` package passed
  in 87.083 test seconds and 90.62 command seconds at 752,664 KiB peak RSS.
- The final 50,825,104-byte CLI built in 2.63 seconds at 430,576 KiB peak RSS
  and hashes to
  `5222e1e7775b2fa90d390fdc455da208b218c802d57ad909a02126a679fd8fbc`.
  That is a 1,488-byte or 0.002928% increase from the prior retained binary.
- No command swapped. Production and test files remain below 1,000 lines. All
  work used CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; the exact disposable workspace was removed.

## Next recommendation

Implement the live general frozen static-Array constructor association already
proved by the composed admission model.

Why: five unlike applications now prepare with all three primitive bridges
live. Policy callbacks and sensor calibration consistently stop at the same
canonical `Array.new/0` association in `String.split`; the modeled association
lifts the complete cohort to seven.

What it entails: reconcile an imported flow-image target with its unselected
whole-program placeholder and one unique normalized nominal member only when
exact source, package, owner, name, arity, and flags agree. Preserve generic
alias/re-export normalization and the existing native `__able_array_new`
carrier. Fail closed for dynamic calls, shadowing, ambiguity, malformed
metadata, and any non-primitive nominal selection. Add no `String.split`,
application, benchmark, or named-container rule; rerun the seven-program
frontier and all static/nominal/governing/package guards.

Why it is important: this association can complete the seven-family
pre-execution native-input frontier while keeping canonical static Arrays on
their native carrier and ordinary execution at zero interpreter crossings.
