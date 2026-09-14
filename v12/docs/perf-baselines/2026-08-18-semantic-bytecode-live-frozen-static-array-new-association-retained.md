# Live Frozen Static-Array `new/0` Association Retained

Date: 2026-08-18

Decision: retain one general semantic-runtime association for the language's
canonical static `able.kernel Array.new/0` constructor. An imported call target
inside a self-contained flow image may now select the corresponding frozen
whole-program function when the program record is still an unselected builtin
placeholder and every available identity agrees.

This is a static-Array/native-carrier kernel exception. It is not a
`String.split`, application, benchmark, named-container, user-nominal, or
non-primitive lowering rule. No compiler, semantic ABI format, stdlib, legacy
interpreter/runtime, language, dependency, or WASM change was needed.

## Retained rule

Association requires all of the following:

- the image target is an unflagged imported `able.kernel` call for exact
  `Array.new/0`;
- the whole-program record is an unflagged, unselected builtin placeholder
  with no capability, interface, upcast, constraint, or dynamic metadata;
- exact source identity agrees between the image and whole-program record;
- image and program package, name, and arity agree;
- both owners normalize through the immutable alias/re-export index to the
  canonical static Array carrier;
- exactly one normalized nominal member is available; and
- the selected function agrees on package, name, arity, and a canonical
  static-Array result carrier.

Every mismatch fails closed. Adversarial guards cover wrong kinds and flags,
dynamic or already-selected records, interface/capability metadata, source,
package, name, arity, owner, user nominal shadows, ambiguity, malformed
indexes, selected-function identity, and result carrier. The rule deliberately
does not admit `Array.with_capacity/1` or any other static member.

## Seven-family result

The former test-owned association model is now a read-only inventory checked
against production. Restricting the inventory to the live `Array.new/0` rule
finds four exact associations per application. With the three retained
primitive bridges and paired filesystem feature declarations, all seven
unlike applications prepare:

- channel rollup;
- concurrent document pipeline;
- concurrent policy callbacks;
- concurrent signal dispatch;
- concurrent stencil reduction;
- concurrent transform chain; and
- sensor calibration.

Three repetitions reproduce the 822-byte admission inventory at SHA-256
`0c9bddb72a0057989de10fc0860eb420506af4855e8f5bae633832f6a2a02ab0`.
The independently encoded fully live frontier is 661 bytes at SHA-256
`7483f7132bef3f79f85bc040f4625e96f43afff32600dd36a0b0df30dbd99a45`.

The filesystem effects remain declarations rather than live adapters, so none
of these seven applications executed. This tranche therefore makes no new
verifier-backed application performance claim.

## Rejected broader association

A temporary broader static-Array factory rule also admitted the frozen
`Array.with_capacity/1` records in concurrent graph visitors and versioned
telemetry. That changed the existing eight-application inventory from 20 to 22
selected functions and prepared all eight, but graph execution then failed in
the general native Array path:

```text
Deque<T>.grow -> Array<T>.read_slot -> __able_array_read:
Array index 15 outside length 15
```

The broader rule was removed. The retained eight-application containment guard
continues to report the two `with_capacity/1` sites as unresolved and preserves
safe preflight rejection. No Queue, Deque, TelemetryWindow, application, or
named-container correction was added.

## Verification and footprint

- The new adversarial contract, seven-family admission/frontier, and existing
  eight-application preparation/execution containment guards passed three
  times in 46.416 test seconds and 47.01 wall seconds at 197,800 KiB peak RSS.
- Structural association, static/nominal indexes, governing semantic parity,
  zero ordinary crossings, program construction, and dependency-package
  guards passed three times in 90.935 test seconds and 91.53 wall seconds at
  195,500 KiB peak RSS.
- The complete semantic-runtime package passed in 105.689 test seconds and
  106.29 wall seconds at 197,700 KiB peak RSS.
- `internal/semanticabi` passed in 0.002 seconds and `programlower` passed in
  58.240 seconds; the combined command used 60.05 wall seconds and 118,792 KiB
  peak RSS.
- The complete `cmd/able` package passed in 72.667 test seconds and 108.04
  wall seconds at 753,812 KiB peak RSS.
- The final 50,834,680-byte CLI built in 2.58 seconds at 426,920 KiB peak RSS
  and hashes to
  `c95dc82e84cfd6042eb496f9ff1877ccc555297f0ad331d465cd7e85a649be66`.
  That is 9,576 bytes, or 0.018841%, above the prior retained binary.
- All commands used CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; no command swapped. Production and test files remain below 1,000
  lines. The exact disposable workspace was removed after recording evidence.

## Next recommendation

Diagnose the general `Array.with_capacity/1` semantic correctness boundary
before implementing the filesystem adapters.

Why: the broader exact association is structurally valid, but it changes graph
visitors from safe preflight rejection to a native Array bounds failure. A
pre-start-selected semantic path may not replace fallback with a runtime error.

What it entails: keep `with_capacity/1` fail-closed in production; reproduce
capacity, length, argument-carrier, nominal-field, and future-ownership behavior
across graph visitors and at least two unlike static-Array programs; compare
against legacy bytecode/tree-walker and canonical verifier output; and retain
only a general primitive/static-Array runtime correction with adversarial and
zero-crossing guards. Add no Queue, Deque, named-container, or application
special case. If no shared general correction survives the breadth gate,
retain no code and document the result.

Why it is important: safe selection is a correctness prerequisite, and a
general fix would unlock capacity-backed native Arrays without boxing or
interpreter crossings before the seven filesystem-dependent applications begin
end-to-end execution and performance measurement.
