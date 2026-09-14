# Live Semantic String-to-Builtin Primitive Retained

Date: 2026-08-18

Decision: retain live semantic-runtime support for the language primitive
`__able_String_to_builtin/1`. The reserved builtin now converts a native
semantic `Array<u8>` directly into a fresh semantic String without importing
legacy interpreter or runtime ownership. The production-neutral native-input
composition still prepares all seven unlike applications when this live stage
replaces its prior mask.

This is a primitive language bridge defined by the v12 spec and typechecker.
It is not a `String.split`, application, benchmark, named-container, or other
non-primitive nominal rule. No compiler, stdlib, semantic ABI, legacy runtime,
language, dependency, or WASM change was required.

## Live rule

Exact reserved-name recognition dispatches `__able_String_to_builtin` to a
94-line semantic String module. The operation:

- requires exactly one semantic Array argument after recursively unwrapping a
  well-formed interface value;
- borrows the initialized semantic Array record and requires every element to
  be a direct immediate integer with `u8` aux 6 and payload at most 255;
- copies and validates the complete UTF-8 byte sequence before allocating the
  result;
- allocates exactly one fresh semantic String for each successful conversion;
- isolates the String from later Array mutation and gives repeated calls
  distinct identities;
- rejects wrong arity/tag/layout/element carriers, invalid UTF-8, malformed or
  released Arrays/interfaces, and interface cycles without allocating an
  output; and
- performs zero ordinary crossings, zero host crossings, and retains no host
  object.

Recognition is exact: similar names and the still-pending
`__able_String_from_builtin` bridge remain unsupported. The existing legacy
bytecode and compiled erased compatibility paths are unchanged. The semantic
runtime dependency graph contains neither `pkg/interpreter` nor `pkg/runtime`.

## Production-backed breadth evidence

The retained feasibility tests now call the production builtin dispatcher.
The seven-application composition masks only the pending
`__able_String_from_builtin/1` and `__able_char_from_codepoint/1` bridges; it
does not mask the newly live reverse String bridge. All seven applications
still prepare with seven exact frozen static-Array associations each.

Three repetitions reproduce the prior canonical 822-byte admission result at
SHA-256
`82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656`.
This proves that live recognition replaces the modeled stage without lowering
the authorized breadth ceiling.

## Current live frontier

A second census removes every pending primitive mask and every modeled
static-Array association. All seven unlike applications now reject first on
the same live dependency:

| Application | Unlike family | Next owner |
| --- | --- | --- |
| channel rollup | channel-text-rollup | `__able_String_from_builtin/1` |
| concurrent document pipeline | document-record-pipeline | `__able_String_from_builtin/1` |
| concurrent policy callbacks | callable-policy-pipeline | `__able_String_from_builtin/1` |
| concurrent signal dispatch | signal-union-dispatch | `__able_String_from_builtin/1` |
| concurrent stencil reduction | numeric-stencil-reduction | `__able_String_from_builtin/1` |
| concurrent transform chain | callable-transform-chain | `__able_String_from_builtin/1` |
| sensor calibration | floating-record-calibration | `__able_String_from_builtin/1` |

The canonical 857-byte blocker inventory repeats at SHA-256
`62a6d3f8c291d9c335b53e86aafb32fe2664b1236ba374262de22add8b27d0ae`.
No newly admitted application can yet execute end to end, so this tranche
makes no verifier-backed application-performance claim.

## Verification and footprint

- The production-backed semantic contract, checked call inventory, composed
  admission, exact recognition, and live blocker census passed three times in
  22.592 test seconds and 23.24 command seconds at 193,764 KiB peak RSS. All
  three repetitions reproduced both exact digests.
- Legacy String bridge behavior passed three times in 0.055 test seconds and
  0.80 command seconds at 230,644 KiB peak RSS.
- Compiler native String carrier, UTF-8, canonical split, and fresh-Array
  guards passed in 6.281 test seconds and 6.97 command seconds at 306,064 KiB
  peak RSS.
- Existing nominal/static-call fail-closed and eight-application inventory
  guards passed three times in 9.321 test seconds and 9.94 command seconds at
  198,376 KiB peak RSS.
- The governing semantic parity and zero-ordinary-crossing guard passed in
  20.251 test seconds and 20.86 command seconds at 198,108 KiB peak RSS.
- The full semantic-runtime package passed in 109.089 test seconds and 110.10
  command seconds at 216,140 KiB peak RSS. The full `cmd/able` package passed
  in 88.615 test seconds and 93.09 command seconds at 755,628 KiB peak RSS.
  No verification command swapped.
- The final 50,821,968-byte CLI built in 3.06 seconds at 426,696 KiB peak RSS
  and hashes to
  `ae4a5ab23bc70dbf2510b4083cd1aa083822ab933f1d6bcf5d9a0fc70fd23ab1`.
  That is an 11,144-byte or 0.021932% increase from the prior retained binary.
- Production and retained test files remain below 1,000 lines. All work used
  CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed `/var/tmp`; the
  exact disposable workspace was removed.

## Next recommendation

Implement the general primitive `__able_String_from_builtin/1` operation in
the live semantic runtime.

Why: it is now the first actual pre-start blocker in all seven authorized
families. Its earlier feasibility model already established the exact
primitive carrier and ownership contract, and the completed seven-stage model
authorizes landing the dependencies one at a time.

What it entails: add exact reserved-name recognition for the statically
declared `String -> Array<u8>` path; recursively unwrap semantic interface
values; borrow the immutable semantic String bytes; materialize one fresh
native semantic Array whose elements are immediate aux-6 `u8` cells without
revalidating UTF-8; preserve empty/all-byte/large inputs, sibling/source
mutation isolation, malformed/released/cyclic failures, collection, and zero
ordinary/host crossings; keep legacy and erased compatibility routes
unchanged; then repeat the seven-program live blocker census and all focused
and broad guards.

Why it is important: every authorized input-dependent application needs to
decode native semantic Strings into byte Arrays before canonical validation
and parsing can proceed. Closing this primitive link advances all seven
families together while retaining native String, Array, and integer carriers
and avoiding any interpreter boundary.
